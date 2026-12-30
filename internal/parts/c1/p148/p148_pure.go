//go:build !arm64 && !amd64

package p148

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147"
	"unsafe"
)

func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&14 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, l, n, q, o, F, G, d, h, H, I, J, i int32
	var r, c, K, s, L, t, N, j, O, P, Q, u, v, R, e, w int32
	var x, S, T, U, f, y, z, g, A, B, C, k int32
	var V int64
	_, _ = J, Q
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	if l3 == p {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 13161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+106044, b)
	a = m.M
a:
	C = m.G1
	Fn277(m, C+13145, 429, C+2009)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if e == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	S = m.G5
	T = m.G26
	U = m.G14
	if e == S {
		goto l
	}
	f = T
m:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		g = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	g = f
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = R
	goto f
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if t == 0 {
		goto n
	}
	N = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = N
	goto f
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
e:
	o = 0
	F = m.G1
	G = Fn411(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, F+13161, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < o {
		goto o
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 13161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
k:
	z = m.G1
	Fn277(m, z+13145, 432, z+2009)
	a = m.M
	g = 0
	goto h
l:
	f = U
	goto m
}
func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, g, W, h, i, c, u, X, Y, Z, v, aa, ab, w, x, y int32
	var j, ac, z, o, b, k, d, ad, ae, A, af, p, B, q, C, r int32
	var D, s, E, F, ag, ah, ai, G, H, I, J, K, L, l, n, N int32
	var O, aj, t, ak, al, P, am, Q, an, R, ao, ap, f, S, aq, T int32
	var e, U int32
	_ = Z
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		U = 0
		goto i
	}
	h = 0
	if l2 == h {
		f = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto j
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 97854
	X = m.G43
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, u+10539, g)
	a = m.M
	f = 0
b:
	Fn236(m, f)
	a = m.M
	S = 0
	Fn236(m, S)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == S {
		e = h
		goto a
	}
	T = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, T+37055, 500, T+2009)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	U = e
i:
	m.G0 = g + 16
	return U
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G11
	if v == aa {
		goto k
	}
	ab = m.G13
	if v != ab {
		goto l
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= 1073741823 {
		goto m
	}
	o = 0
	b = c
	k = 0
d:
	d = o
n:
	if k != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != ae {
		goto p
	}
	if A <= d {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B < 1073741824 {
		r = p
		D = B
		goto e
	}
	s = p
f:
	L = d + 1
	l = s
q:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	if n == 0 {
		t = l
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		t = l
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = aj
g:
	ak = m.G5
	if t == ak {
		d = L
		goto n
	}
	al = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < P {
		goto s
	}
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(am))) = P + 1
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G14
	if 1073741823 < Q {
		e = an
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	ao = m.G14
	if R != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G14
	e = ap
	goto a
l:
	y = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == y {
		f = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if z == 0 {
		f = j
		goto b
	}
	o = -1
	b = j
	k = z
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	x = 0
	o = x
	b = c
	k = x
	goto d
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		e = I
		goto a
	}
	K = m.G26
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	e = K
	goto a
o:
	E = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if E != 0 {
		L = d
		l = E
		goto q
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto c
	}
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn276(m, F, ah)
	a = m.M
	if ai != 0 {
		goto t
	}
	f = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	s = r
	goto f
p:
	if A <= d {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		s = q
		goto f
	}
	r = q
	D = C
	goto e
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, r, s, ab, t, u, ac, ad, ae int32
	var v, af, w, x, ag, ah, ai, aj, b int32
	var ak, al, y, e, am float64
	_ = X
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G25
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G25
	if d != B {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, al))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	Y = m.G27
	if f != Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G27
	if Z != aa {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ab * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G27
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(am, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G39
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G39
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G39
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G39
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	if l2 == 0 {
		goto q
	}
	P = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(P)
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, U+106444, c)
	a = m.M
	b = 0
	goto a
i:
	if l2 == 0 {
		goto r
	}
	ai = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = ai
	goto a
c:
	ah = Fn471(m, l0, l1, l2)
	a = m.M
	b = ah
	goto a
f:
	af = m.G27
	w = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ag = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ag
	goto a
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ae&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto s
	}
	b = l0
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = m.Env.PyLong_FromSsize_t(m, ac*(1-r&3)-t)
	a = m.M
	b = ad
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
r:
	aj = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aj
	goto a
}
func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, g, V, h, i, c, s, W, X, Y, t, Z, aa, u, v, w int32
	var j, ab, x, n, b, k, d, ac, ad, y, ae, o, z, p, A, B int32
	var q, r, C, D, af, ag, ah, E, F, G, H, I, J, K, l, L int32
	var N, ai, aj, ak, al, O, am, P, an, Q, ao, ap, f, R, aq, S int32
	var e, T int32
	_ = Y
	U = m.G0
	g = U - 16
	m.G0 = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if V != 0 {
		T = 0
		goto i
	}
	h = 0
	if l2 == h {
		f = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto j
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 97854
	W = m.G43
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, s+10539, g)
	a = m.M
	f = 0
b:
	Fn236(m, f)
	a = m.M
	R = 0
	Fn236(m, R)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == R {
		e = h
		goto a
	}
	S = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, S+37055, 900, S+2009)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	T = e
i:
	m.G0 = g + 16
	return T
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G11
	if t == Z {
		goto k
	}
	aa = m.G13
	if t != aa {
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto m
	}
	n = 0
	b = c
	k = 0
e:
	d = n
n:
	if k != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != ad {
		goto p
	}
	if y <= d {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ae+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
q:
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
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
d:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&1 == 0 {
		d = J
		goto n
	}
	al = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < O {
		goto r
	}
	am = m.G26
	*(*int32)(unsafe.Add(a, uint32(am))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G26
	if 1073741823 < P {
		e = an
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ao = m.G26
	if Q != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G26
	e = ap
	goto a
l:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		f = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if x == 0 {
		f = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	G = m.G14
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G14
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
o:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto q
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn276(m, D, ag)
	a = m.M
	if ah != 0 {
		goto s
	}
	f = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
p:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn805(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn804(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn805(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn746(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, G, b, H, k, l, r, n, I, J, e, h, K, L, N, i int32
	var s, d, o, c, t, u, O, P, v, w, p, x, y, z, A, f int32
	var B, C, j, Q, R, S, D, E, F, g int32
	var T int64
	_, _ = N, S
	q = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	H = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	if l3 == q {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 14950
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+106044, b)
	a = m.M
a:
	F = m.G1
	Fn780(m, F+14796, 157, F+2244)
	a = m.M
	g = 0
b:
	m.G0 = b + 64
	return g
i:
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
c:
	o = 0
	c = Fn948(m, d, o, o)
	a = m.M
	if c == o {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
k:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, P, b+56, int32(-2147483647), u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto d
	}
	p = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		y = p
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto d
	}
	y = x
l:
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if v != 0 {
		f = v
		goto m
	}
j:
	A = m.G1
	Fn780(m, A+14796, 158, A+2244)
	a = m.M
	f = 0
m:
	if d == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
e:
	if l2 != 1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	d = i
	goto c
f:
	n = 0
	I = m.G1
	J = Fn927(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, I+14950, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < n {
		goto i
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 14950
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+106044, b+32)
	a = m.M
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G11
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn951(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G13
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G10
	if c != P {
		goto n
	}
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn949(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn950(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn949(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, F, b, G, l, n, r, o, H, I, e, g, J, K, L, h int32
	var s, d, N, t, O, u, P, i, Q, R, S, v, w, T, c, U int32
	var V, W, x, y, z, X, j, p, A, B, f, C, D, E, k int32
	var Y int64
	_, _ = L, S
	q = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	G = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	if l3 == q {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 18039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106664
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+106044, b)
	a = m.M
a:
	E = m.G1
	Fn780(m, E+18003, 923, E+2244)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = m.G11
	if U != V {
		goto i
	}
	W = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if W == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 1073741823 {
		goto m
	}
	f = c
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		k = f
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = f
	goto d
n:
	T = m.Env.PyObject_GetAttr(m, d, t)
	a = m.M
	c = T
	goto g
o:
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
	N = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if u == 0 {
		goto n
	}
	P = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	c = P
	goto g
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	d = h
	goto c
f:
	o = 0
	H = m.G1
	I = Fn927(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, H+18039, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 18039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106664
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, g+106044, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn746(m, c)
	a = m.M
	B = m.G1
	Fn780(m, B+18003, 925, B+2244)
	a = m.M
	f = 0
	goto b
j:
	if 1073741823 < p {
		f = j
		goto b
	}
	A = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto b
i:
	z = m.Env.PySequence_List(m, c)
	a = m.M
	if z == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	j = z
	p = X
	goto j
m:
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	j = c
	p = y
	goto j
}
func Fn1156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, e, D, E, f, F, g, h, G, H, I, J, i, j, K int32
	var L, k, N, l, O, n, P, Q, o, R, S, T, p, q, U, r int32
	var s, V, W, X, t, Y, u, v, Z, aa, w, x, ab, y, ac, z int32
	var ad, A, ae, af, ag, ah, ai, aj, ak, al, am, an, b int32
	var B, d, ao float64
	_ = am
	C = m.G0
	c = C - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G25
	if e != D {
		goto g
	}
	E = m.G5
	if l1 == E {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = F * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	S = m.G27
	if e != S {
		goto l
	}
	T = m.G5
	if l1 == T {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = U * (1 - q&3)
	if r != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= 1073741823 {
		goto o
	}
	b = l0
	goto a
h:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	K = m.G39
	L = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if K != k {
		b = k
		goto a
	}
	N = m.G39
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < l {
		goto b
	}
	O = m.G39
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	if n != 0 {
		goto b
	}
	P = m.G39
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	Q = m.G1
	o = 0
	R = m.G5
	Fn925(m, l0, R, Q+105956, o)
	a = m.M
	b = o
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.Env.PyFloat_FromDouble(m, base.F64_sub(ao, d))
	a = m.M
	b = H
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	B = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(B, float64(-1)) != 0 {
		d = B
		goto e
	}
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	an = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = an
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ab = m.G39
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != y {
		b = y
		goto a
	}
	ac = m.G39
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < z {
		goto c
	}
	ad = m.G39
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	if A != 0 {
		goto c
	}
	ae = m.G39
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+106444, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G27
	u = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto d
	}
	Z = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X&1 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.Env.PyLong_FromSsize_t(m, V*(1-p&3)-r)
	a = m.M
	b = W
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, j, k, q, J, K, c, f, L, N, O, g, r int32
	var e, P, s, Q, t, R, h, S, T, U, u, v, V, d, l, w int32
	var x, y, z, n, A, B, C, D, i, E, F, G, o int32
	var W int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	I = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == p {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 91477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106664
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+106044, b)
	a = m.M
a:
	G = m.G1
	Fn1193(m, G+91335, 527, G+2429)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
f:
	l = 0
	if d == l {
		n = l
		goto g
	}
	w = m.Env.PyObject_Size(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn1179(m, n)
	a = m.M
	A = m.G1
	Fn1193(m, A+91335, 528, A+2429)
	a = m.M
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == B {
		o = l
		goto e
	}
	D = B
	i = C
m:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	o = D
	goto e
n:
	V = m.Env.PyObject_GetAttr(m, e, s)
	a = m.M
	d = V
	goto f
o:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, s)
	a = m.M
	d = R
	goto f
c:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	e = g
	goto b
d:
	J = m.G1
	K = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+91477)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
		goto o
	}
	if l2 != 0 {
		e = c
		goto b
	}
	if c != 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 91477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106664
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+106044, b+32)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	z = m.Env.PyLong_FromSsize_t(m, w)
	a = m.M
	if z != 0 {
		D = z
		i = e
		goto m
	}
	n = 0
	goto g
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, k, l, p, n, G, H, d, f, I, J, K, g int32
	var q, c, r, s, L, N, e, t, u, O, v, w, x, y, h, z int32
	var A, i, P, Q, R, B, C, D, j int32
	var S int64
	_, _ = K, R
	o = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	F = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == o {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 10142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106664
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106044, b)
	a = m.M
a:
	D = m.G1
	Fn1659(m, D+10121, 86, D+2352)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
j:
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
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
k:
	s = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, N, b+56, int32(-2147483646), int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	O = m.G42
	v = Fn1658(m, O, b+60, -2147483647)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v != 0 {
		h = v
		goto m
	}
l:
	y = m.G1
	Fn1659(m, y+10121, 93, y+2352)
	a = m.M
	h = 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		j = h
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = h
	goto c
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
	goto b
e:
	n = 0
	G = m.G1
	H = Fn1705(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, G+10142, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H < n {
		goto j
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 10142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106664
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, f+106044, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto e
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var d, K, r, L, s, N, j, O, P, Q, t, u, R, c, S, T int32
	var v, U, w, V, W, X, Y, f, x, y, z, g, A, B, C, k int32
	var Z int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == o {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 43081
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+106044, b)
	a = m.M
a:
	C = m.G1
	Fn1914(m, C+43048, 68, C+2217)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = m.G11
	if S != T {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v <= U>>1 {
		goto m
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V+w<<2)))
	f = W
i:
	if f == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		g = f
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		g = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = R
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto n
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = N
	goto g
e:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	d = i
	goto b
f:
	F = m.G1
	G = Fn2001(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+43081)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 43081
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106044, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn1893(m, c)
	a = m.M
	z = m.G1
	Fn1914(m, z+43048, 69, z+2217)
	a = m.M
	g = 0
	goto d
l:
	Y = Fn2009(m, c)
	a = m.M
	f = Y
	goto i
m:
	X = Fn2008(m, c)
	a = m.M
	f = X
	goto i
}
func Fn2052(m *base.Module) int32 {
	a := m.M
	var y, b, j, z, k, A, l, n, B, C, D, E, F, e, G, o int32
	var H, p, q, I, J, K, L, N, f, O, r, P, s, Q, R, S int32
	var T, U, V, g, W, t, X, u, Y, Z, aa, ab, ac, ad, h, ae int32
	var v, af, w, ag, ah, ai, aj, ak, al, c, am, i, x, d int32
	_, _, _, _, _, _, _, _, _, _ = A, F, H, N, P, U, X, ac, af, ak
	y = m.G0
	b = y - 80
	m.G0 = b
	j = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	A = m.Env.PyObject_GetOptionalAttr(m, z, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = l
		G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
		H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+76)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = p
			O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
			P = m.Env.PyObject_GetOptionalAttr(m, O, r, b+76)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = s
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
				X = m.Env.PyObject_GetOptionalAttr(m, W, t, b+76)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))) = u
					ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
					af = m.Env.PyObject_GetOptionalAttr(m, ae, v, b+76)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if w != 0 {
						c = m.G1
						am = m.G11
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = am
						i = m.G9
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = w
						x = c + 922088
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = x
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = c + 922212
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = x
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = c + 921976
						d = 0
					} else {
						ag = m.Env.PyErr_Occurred(m)
						a = m.M
						if ag != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							ah = m.G1
							ai = m.G17
							aj = *(*int32)(unsafe.Add(a, uint32(ai)))
							ak = m.Env.PyErr_Format(m, aj, ah+77078, b+64)
							a = m.M
						}
						al = m.G1
						*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[27]))) = 0
						d = -1
					}
				} else {
					Y = m.Env.PyErr_Occurred(m)
					a = m.M
					if Y != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						Z = m.G1
						aa = m.G17
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = m.Env.PyErr_Format(m, ab, Z+77078, b+48)
						a = m.M
					}
					ad = m.G1
					*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[21]))) = 0
					d = -1
				}
			} else {
				Q = m.Env.PyErr_Occurred(m)
				a = m.M
				if Q != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					R = m.G1
					S = m.G17
					T = *(*int32)(unsafe.Add(a, uint32(S)))
					U = m.Env.PyErr_Format(m, T, R+77078, b+32)
					a = m.M
				}
				V = m.G1
				*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19]))) = 0
				d = -1
			}
		} else {
			q = -1
			I = m.Env.PyErr_Occurred(m)
			a = m.M
			if I != 0 {
				d = q
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				J = m.G1
				K = m.G17
				L = *(*int32)(unsafe.Add(a, uint32(K)))
				N = m.Env.PyErr_Format(m, L, J+77078, b+16)
				a = m.M
				d = q
			}
		}
	} else {
		n = -1
		B = m.Env.PyErr_Occurred(m)
		a = m.M
		if B != 0 {
			d = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			C = m.G1
			D = m.G17
			E = *(*int32)(unsafe.Add(a, uint32(D)))
			F = m.Env.PyErr_Format(m, E, C+77078, b)
			a = m.M
			d = n
		}
	}
	m.G0 = b + 80
	return d
}
func Fn2246(m *base.Module) int32 {
	a := m.M
	var v, b, j, w, k, x, l, y, z, A, B, C, D, e, E, n int32
	var F, o, G, H, I, J, K, L, f, N, p, O, q, P, Q, R int32
	var S, T, U, g, V, r, W, s, X, Y, Z, aa, ab, ac, h, ad int32
	var t, ae, u, af, ag, ah, ai, aj, ak, c, i, d int32
	_, _, _, _, _, _, _, _, _, _ = x, C, F, K, O, T, W, ab, ae, aj
	v = m.G0
	b = v - 80
	m.G0 = b
	j = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	x = m.Env.PyObject_GetOptionalAttr(m, w, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = l
		E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
		n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
		F = m.Env.PyObject_GetOptionalAttr(m, E, n, b+76)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if o != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = o
			N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
			p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
			O = m.Env.PyObject_GetOptionalAttr(m, N, p, b+76)
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if q != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))) = q
				V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
				r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
				W = m.Env.PyObject_GetOptionalAttr(m, V, r, b+76)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if s != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40]))) = s
					ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
					t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
					ae = m.Env.PyObject_GetOptionalAttr(m, ad, t, b+76)
					a = m.M
					u = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if u != 0 {
						c = m.G1
						i = m.G9
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = u
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = c + 924052
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = c + 923964
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = c + 923856
						d = 0
					} else {
						af = m.Env.PyErr_Occurred(m)
						a = m.M
						if af != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
							ag = m.G1
							ah = m.G17
							ai = *(*int32)(unsafe.Add(a, uint32(ah)))
							aj = m.Env.PyErr_Format(m, ai, ag+77078, b+64)
							a = m.M
						}
						ak = m.G1
						*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[45]))) = 0
						d = -1
					}
				} else {
					X = m.Env.PyErr_Occurred(m)
					a = m.M
					if X != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
						Y = m.G1
						Z = m.G17
						aa = *(*int32)(unsafe.Add(a, uint32(Z)))
						ab = m.Env.PyErr_Format(m, aa, Y+77078, b+48)
						a = m.M
					}
					ac = m.G1
					*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40]))) = 0
					d = -1
				}
			} else {
				P = m.Env.PyErr_Occurred(m)
				a = m.M
				if P != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
					Q = m.G1
					R = m.G17
					S = *(*int32)(unsafe.Add(a, uint32(R)))
					T = m.Env.PyErr_Format(m, S, Q+77078, b+32)
					a = m.M
				}
				U = m.G1
				*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[38]))) = 0
				d = -1
			}
		} else {
			G = m.Env.PyErr_Occurred(m)
			a = m.M
			if G != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
				H = m.G1
				I = m.G17
				J = *(*int32)(unsafe.Add(a, uint32(I)))
				K = m.Env.PyErr_Format(m, J, H+77078, b+16)
				a = m.M
			}
			L = m.G1
			*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36]))) = 0
			d = -1
		}
	} else {
		y = m.Env.PyErr_Occurred(m)
		a = m.M
		if y != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			z = m.G1
			A = m.G17
			B = *(*int32)(unsafe.Add(a, uint32(A)))
			C = m.Env.PyErr_Format(m, B, z+77078, b)
			a = m.M
		}
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34]))) = 0
		d = -1
	}
	m.G0 = b + 80
	return d
}
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, F, b, G, l, n, r, o, H, I, e, g, J, K, L, h int32
	var s, d, N, t, O, u, P, i, Q, R, S, v, w, T, c, U int32
	var V, x, y, z, W, j, p, A, B, f, C, D, E, k int32
	var X int64
	_, _ = L, S
	q = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	G = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == q {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 18083
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106664
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+106044, b)
	a = m.M
a:
	E = m.G1
	Fn2266(m, E+18051, 207, E+777)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = m.G13
	if U != V {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 1073741823 {
		goto m
	}
	f = c
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		k = f
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = f
	goto d
n:
	T = m.Env.PyObject_GetAttr(m, d, t)
	a = m.M
	c = T
	goto g
o:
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
	N = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if u == 0 {
		goto n
	}
	P = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	c = P
	goto g
e:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	d = h
	goto c
f:
	o = 0
	H = m.G1
	I = Fn2356(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, H+18083, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 18083
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106664
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, g+106044, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn2243(m, c)
	a = m.M
	B = m.G1
	Fn2266(m, B+18051, 209, B+777)
	a = m.M
	f = 0
	goto b
i:
	if 1073741823 < p {
		f = j
		goto b
	}
	A = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto b
l:
	z = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if z == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	j = z
	p = W
	goto i
m:
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	j = c
	p = y
	goto i
}
func Fn2475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2479(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2478(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2479(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2440(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2616(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2615(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2616(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2567(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, l, n, q, o, F, G, d, h, H, I, J, i int32
	var r, c, K, s, L, t, N, j, O, P, Q, u, v, R, e, S int32
	var T, w, x, U, V, f, y, z, g, A, B, C, k int32
	var W int64
	_, _ = J, Q
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == p {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 8555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+106044, b)
	a = m.M
a:
	C = m.G1
	Fn2591(m, C+8533, 217, C+2886)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if e == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	U = m.G14
	V = m.G26
	if T&33554432 != 0 {
		goto l
	}
	f = U
m:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		g = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	g = f
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = R
	goto f
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[52])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if t == 0 {
		goto n
	}
	N = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = N
	goto f
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
e:
	o = 0
	F = m.G1
	G = Fn2694(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, F+8555, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < o {
		goto o
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 8555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
k:
	z = m.G1
	Fn2591(m, z+8533, 219, z+2886)
	a = m.M
	g = 0
	goto h
l:
	f = V
	goto m
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, I, b, J, j, k, r, l, K, L, c, f, N, O, P, g int32
	var s, e, Q, t, R, u, S, h, T, U, V, v, w, W, d, n int32
	var x, y, z, A, o, B, C, D, E, i, F, G, H, p int32
	var X int64
	_, _ = P, V
	q = 0
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	J = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == q {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 91477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106664
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+106044, b)
	a = m.M
a:
	H = m.G1
	Fn2591(m, H+91406, 418, H+2886)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
f:
	n = 0
	if d == n {
		o = n
		goto g
	}
	x = m.Env.PyObject_Size(m, d)
	a = m.M
	if x != -1 {
		goto l
	}
	o = d
g:
	Fn2567(m, o)
	a = m.M
	B = m.G1
	Fn2591(m, B+91406, 420, B+2886)
	a = m.M
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == C {
		p = n
		goto e
	}
	E = C
	i = D
m:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	p = E
	goto e
n:
	W = m.Env.PyObject_GetAttr(m, e, t)
	a = m.M
	d = W
	goto f
o:
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	Q = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if u == 0 {
		goto n
	}
	S = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, t)
	a = m.M
	d = S
	goto f
c:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	e = g
	goto b
d:
	l = 0
	K = m.G1
	L = Fn2694(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, K+91477, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L < l {
		goto o
	}
	if l2 != 0 {
		e = c
		goto b
	}
	if c != 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 91477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106664
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, f+106044, b+32)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
l:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	A = m.Env.PyLong_FromSsize_t(m, x)
	a = m.M
	if A != 0 {
		E = A
		i = e
		goto m
	}
	o = 0
	goto g
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn3265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3261(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn3267(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn3261(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3213(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3839(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn3845(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn3839(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3769(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4078(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4083(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4078(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4034(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4196(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4201(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4196(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4151(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4370(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4376(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4370(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4322(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, B, b, C, k, l, o, D, E, d, f, F, G, H, g, p int32
	var c, I, q, J, r, K, h, L, N, O, s, t, P, e, Q, R int32
	var u, v, w, x, i, y, z, A, j int32
	var S int64
	_, _ = H, O
	n = 0
	B = m.G0
	b = B - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	C = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == n {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106664
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+106044, b)
	a = m.M
a:
	A = m.G1
	Fn4497(m, A+94250, 69, A+1938)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
f:
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	u = Fn4495(m, R, b+60, -2147483647)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if u != 0 {
		i = u
		goto k
	}
j:
	x = m.G1
	Fn4497(m, x+94250, 70, x+1938)
	a = m.M
	i = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		j = i
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
l:
	P = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = P
	goto f
m:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if r == 0 {
		goto l
	}
	K = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = K
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	D = m.G1
	E = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, k, D+94604)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E < 0 {
		goto m
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 94604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106664
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+106044, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto e
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4688(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4694(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4688(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4616(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn4989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, g, W, l, h, c, s, X, Y, Z, t, aa, ab, u, v, w int32
	var i, ac, x, n, b, j, d, ad, ae, y, af, o, z, p, A, B int32
	var q, r, C, D, ag, ah, ai, E, F, G, H, I, J, K, k, L int32
	var N, aj, ak, al, am, O, an, P, ao, Q, ap, aq, f, R, ar, S int32
	var T, e, U int32
	_ = Z
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		U = 0
		goto i
	}
	l = 0
	if l2 == l {
		f = l
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c != 0 {
		goto j
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 97854
	X = m.G43
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, s+10539, g)
	a = m.M
	f = 0
b:
	Fn4616(m, f)
	a = m.M
	R = 0
	Fn4616(m, R)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == R {
		e = l
		goto a
	}
	S = 0
	Fn4949(m, S)
	a = m.M
	T = m.G1
	Fn4659(m, T+37055, 642, T+1823)
	a = m.M
	e = S
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	U = e
i:
	m.G0 = g + 16
	return U
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G11
	if t == aa {
		goto k
	}
	ab = m.G13
	if t != ab {
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto m
	}
	n = 0
	b = c
	j = 0
e:
	d = n
n:
	if j != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != ae {
		goto p
	}
	if y <= d {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
q:
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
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
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if al&16 != 0 {
		d = J
		goto n
	}
	am = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < O {
		goto r
	}
	an = m.G14
	*(*int32)(unsafe.Add(a, uint32(an))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = m.G14
	if 1073741823 < P {
		e = ao
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ap = m.G14
	if Q != 0 {
		e = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aq = m.G14
	e = aq
	goto a
l:
	w = 0
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == w {
		f = w
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if x == 0 {
		f = i
		goto b
	}
	n = -1
	b = i
	j = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	j = v
	goto e
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	G = m.G26
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G26
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
o:
	C = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto q
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn4694(m, D, ah)
	a = m.M
	if ai != 0 {
		goto s
	}
	f = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
p:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, p, j, q, G, H, c, d, e, k, r, I, J, K int32
	var L, N, s, t, l, O, P, Q, R, n, u, v, w, x, y, z int32
	var f, S, T, U, g, A, B, h, C, D, E, i int32
	var V, W int64
	_, _, _ = N, R, U
	o = 0
	F = m.G0
	b = F - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	p = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	q = 0
	G = m.G1
	H = Fn4926(m, l3, l1+l2<<2, b+64, b+80, q, j, G+75465)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H < q {
		goto j
	}
	if c != 0 {
		goto k
	}
	k = b + 64
g:
	r = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 75465
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, r+96156, b+48)
	a = m.M
j:
	if c == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	E = m.G1
	Fn4659(m, E+75438, 1480, E+1823)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + 75465
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 29040
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, f+106044, b+16)
	a = m.M
	goto a
l:
	n = Fn5047(m, c, d, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto i
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		i = n
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		i = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto d
e:
	if l2 != 0 {
		goto f
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 75465
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, l+96156, b)
	a = m.M
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == 0 {
		k = b + 64 | 4
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if e != 0 {
		goto l
	}
	k = b + 64 | 8
	goto g
}
func Fn5203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5199(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5204(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5199(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5160(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5417(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5422(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5417(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5379(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, U, l, p, V, W, d, q, X, n, Y, g, r, s, Z int32
	var aa, ab, t, b, ac, ad, j, e, u, v, w, x, ae, y, o, af int32
	var z, f, h, i, A, B, C, D, E, F, G, H, I, J, K, L int32
	var k, N, O, P, Q, R, S int32
	T = m.G0
	c = T - 16
	m.G0 = c
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		d = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	d = W
j:
	q = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, X, n, Y)
	a = m.M
	if g == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	b = g
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = m.G32
	if ac != ad {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
m:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ae = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65])))
	if y == 0 {
		goto o
	}
	f = y
	h = j
	i = e
	A = c + 8
	B = 1
p:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
q:
	D = m.Env.PyObject_Vectorcall(m, h, A, B, f)
	a = m.M
	if i == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if D == 0 {
		goto a
	}
	Q = D
r:
	if d == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	m.G0 = c + 16
	return Q
a:
	P = m.G1
	Fn5524(m, P+52389, 389, P+2186)
	a = m.M
	Q = 0
	goto r
k:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s == 0 {
		goto s
	}
	Z = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_GivenExceptionMatches(m, s, aa)
	a = m.M
	if ab == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	t = Fn5565(m, n)
	a = m.M
	if t == 0 {
		goto a
	}
	b = t
	goto d
h:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	k = j
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	af = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[65])))
	if z == o {
		k = b
		goto h
	}
	f = z
	h = b
	i = o
	A = c + 12
	B = -2147483648
	goto p
}
func Fn5590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[66])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[67])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = e
		goto b
	}
	if l1 == 0 {
		c = u
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, af, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
q:
	if l2 == 3 {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	c = d
a:
	if e != 0 {
		k = e
		goto r
	}
	ag = m.Env.PyImport_ImportModuleLevelObject(m, l0, ab, j, c, l4)
	a = m.M
	k = ag
r:
	if c == 0 {
		f = k
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		f = k
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		l = f
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
s:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		e = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		e = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto t
	}
	return 0
k:
	if l1 == 0 {
		goto u
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
v:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ad)
	a = m.M
	if y != 0 {
		goto w
	}
	z = 6
x:
	if y == -1 {
		goto y
	}
	s = z
z:
	if s == 0 {
		goto A
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto s
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
u:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto B
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto C
	}
	F = 0
D:
	q = F
B:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
A:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto v
	}
	n = b
	goto d
w:
	z = 0
	goto x
y:
	s = 5
	goto z
C:
	F = -1
	goto D
t:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[68])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&14 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6286(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn6292(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn6286(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6160(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn6511(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, b, o, p, c, q, r, d, s, t int32
	var e, u, v, f, w, x, g, y, z, h, A, B, i, C, D, j int32
	var E, F, k, G, H, l, I, J, U, K, n, V, L, W int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+196))
	if O == 0 {
		goto a
	}
	P = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S != Q+3452 {
		goto a
	}
	T = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if T != 0 {
		goto m
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	U = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	if 7 < n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if V != 52 {
		goto n
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69]))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(L+957284+n<<2)+uint32(_consts[70]))) = l0
	return
m:
	return
n:
	W = *(*int32)(unsafe.Add(a, uint32(K)+160))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto m
}
func Fn6597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var b int32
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	b = 0
a:
	return b
}
func Fn7187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn7690(m *base.Module) int32 {
	a := m.M
	var D, b, c, E, F, G, H, n, d, I, J, K, o, e, L, N int32
	var O, p, f, P, q, g, Q, R, r, s, S, t, u, T, v, h int32
	var U, V, w, W, X, x, i, Y, Z, y, j, aa, ab, z, k, ac int32
	var ad, A, l, ae, af, B, C int32
	var ag, ah int64
	D = m.G0
	b = D - 32
	m.G0 = b
	c = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	n = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	o = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	p = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ah = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93]))) = w
	if w == 0 {
		goto a
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[94]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100]))) = z
	if z == 0 {
		goto a
	}
	k = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105]))) = B
	if B != 0 {
		C = 0
		goto b
	}
a:
	C = -1
b:
	m.G0 = b + 32
	return C
}
func Fn7864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7860(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn7866(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn7860(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7806(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8185(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn8191(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn8185(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8127(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8259(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, b, o, p, c, q, r, d, s, t int32
	var e, u, v, f, w, x, g, y, z, h, A, B, i, C, D, j int32
	var E, F, k, G, H, l, I, J, U, K, n, V, L, W int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+196))
	if O == 0 {
		goto a
	}
	P = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S != Q+4652 {
		goto a
	}
	T = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if T != 0 {
		goto m
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	U = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	if 7 < n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if V != 52 {
		goto n
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[106]))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(L+975636+n<<2+2228))) = l0
	return
m:
	return
n:
	W = *(*int32)(unsafe.Add(a, uint32(K)+160))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto m
}
func Fn8666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, c, f, C, d, D, E, F, g, G, h, i, H, I, J, K int32
	var j, k, L, l, n, N, o, O, p, P, q, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, r, ac, s, t, u, ad, v, w, ae int32
	var af, x, ag, y, z, ah, ai, aj, b int32
	var ak, al, A, e, am float64
	_ = Y
	B = m.G0
	c = B - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G25
	if f != C {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G25
	if d != D {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_add(ak, al))
	a = m.M
	b = E
a:
	m.G0 = c + 16
	return b
g:
	Z = m.G27
	if f != Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G27
	if aa != ab {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = ac * (1 - r&3)
	if s != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 1073741823 {
		goto l
	}
	b = l1
	goto a
h:
	F = m.G27
	if d != F {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = G * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if J&1 == 0 {
		goto d
	}
	K = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto d
	}
	L = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = L
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(e, am))
	a = m.M
	b = I
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	A = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		e = A
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto b
	}
	N = m.G39
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if N != o {
		b = o
		goto a
	}
	O = m.G39
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < p {
		goto b
	}
	P = m.G39
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	if q != 0 {
		goto b
	}
	Q = m.G39
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+106444, c)
	a = m.M
	b = 0
	goto a
i:
	aj = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aj
	goto a
c:
	ai = Fn8668(m, l0, l1)
	a = m.M
	b = ai
	goto a
f:
	ag = m.G27
	y = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	ah = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ah
	goto a
j:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af&1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ad * (1 - u&3)
	if v != 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto s
	}
	b = l0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	b = l1
	goto a
r:
	ae = m.Env.PyLong_FromSsize_t(m, v+s)
	a = m.M
	b = ae
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
}
func Fn8806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn9050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, e, D, E, f, F, g, h, G, H, I, J, i, j, K int32
	var L, k, N, l, O, n, P, Q, o, R, S, T, p, q, U, r int32
	var s, V, W, X, t, Y, u, v, Z, aa, w, x, ab, y, ac, z int32
	var ad, A, ae, af, ag, ah, ai, aj, ak, al, am, an, b int32
	var B, d, ao float64
	_ = am
	C = m.G0
	c = C - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G25
	if e != D {
		goto g
	}
	E = m.G5
	if l1 == E {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = F * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	S = m.G27
	if e != S {
		goto l
	}
	T = m.G5
	if l1 == T {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = U * (1 - q&3)
	if r != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= 1073741823 {
		goto o
	}
	b = l0
	goto a
h:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	K = m.G39
	L = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if K != k {
		b = k
		goto a
	}
	N = m.G39
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < l {
		goto b
	}
	O = m.G39
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	if n != 0 {
		goto b
	}
	P = m.G39
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	Q = m.G1
	o = 0
	R = m.G5
	Fn9045(m, l0, R, Q+105956, o)
	a = m.M
	b = o
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.Env.PyFloat_FromDouble(m, base.F64_sub(ao, d))
	a = m.M
	b = H
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	B = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(B, float64(-1)) != 0 {
		d = B
		goto e
	}
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	an = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = an
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ab = m.G39
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != y {
		b = y
		goto a
	}
	ac = m.G39
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < z {
		goto c
	}
	ad = m.G39
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	if A != 0 {
		goto c
	}
	ae = m.G39
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+106444, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G27
	u = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto d
	}
	Z = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X&1 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.Env.PyLong_FromSsize_t(m, V*(1-p&3)-r)
	a = m.M
	b = W
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
}
func Fn9052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var K, c, L, N, O, P, Q, e, q, r, f, s, R, t, S, g int32
	var u, T, v, w, h, x, U, y, z, V, i, W, X, j, Y, Z int32
	var k, A, B, aa, l, C, D, n, b, ab, ac, E, o, F, p, G int32
	var H, I, J, ad, d int32
	K = m.G0
	c = K - 16
	m.G0 = c
	if l6 == 0 {
		goto g
	}
	L = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == L {
		goto h
	}
	N = m.G1
	O = m.G6
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	m.Env.PyErr_SetString(m, P, N+48936)
	a = m.M
	d = -1
a:
	m.G0 = c + 16
	return d
b:
	d = 1
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = m.G13
	if z != V {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < W {
		goto j
	}
	d = 0
	goto a
h:
	Q = m.Env.PyDict_Next(m, l0, l2, c+12, c+8)
	a = m.M
	if Q == 0 {
		d = 0
		goto a
	}
	if l5 == 0 {
		goto k
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto l
	}
	d = -1
	goto a
k:
	if l3 == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		v = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = T
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
m:
	w = 1
	if l4 == 0 {
		d = w
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		y = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = U
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	d = w
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
p:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		t = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = R
q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto b
c:
	if l5 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	b = n
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0+i<<2+16)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= C {
		b = l
		goto c
	}
	D = C
	n = l
	goto d
i:
	X = m.G11
	if z != X {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < Y {
		goto t
	}
	d = 0
	goto a
s:
	B = m.Env.PyIter_Next(m, l0)
	a = m.M
	if B != 0 {
		b = B
		goto c
	}
	aa = Fn9020(m)
	a = m.M
	d = aa
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(Z+j<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A < 1073741824 {
		D = A
		n = k
		goto d
	}
	b = k
	goto c
r:
	if l3 == 0 {
		goto e
	}
	if l4 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if ac&4 == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 2 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	goto b
e:
	if l3 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto b
u:
	ad = Fn9054(m, b, l3, l4)
	a = m.M
	if ad == 0 {
		goto b
	}
	d = -1
	goto a
v:
	J = -1
	if E < 0 {
		d = J
		goto a
	}
	Fn9053(m, b)
	a = m.M
	d = J
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	goto b
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, g, V, h, i, c, s, W, X, Y, t, Z, aa, u, v, w int32
	var j, ab, x, n, b, k, d, ac, ad, y, ae, o, z, p, A, B int32
	var q, r, C, D, af, ag, ah, E, F, G, H, I, J, K, l, L int32
	var N, ai, aj, ak, al, O, am, P, an, Q, ao, ap, f, R, aq, S int32
	var e, T int32
	_ = Y
	U = m.G0
	g = U - 16
	m.G0 = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if V != 0 {
		T = 0
		goto i
	}
	h = 0
	if l2 == h {
		f = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto j
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 97854
	W = m.G43
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, s+10539, g)
	a = m.M
	f = 0
b:
	Fn8783(m, f)
	a = m.M
	R = 0
	Fn8783(m, R)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == R {
		e = h
		goto a
	}
	S = m.G1
	Fn9059(m)
	a = m.M
	Fn8824(m, S+37055, 941, S+1770)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8837(m, l0)
	a = m.M
	T = e
i:
	m.G0 = g + 16
	return T
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G11
	if t == Z {
		goto k
	}
	aa = m.G13
	if t != aa {
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto m
	}
	n = 0
	b = c
	k = 0
e:
	d = n
n:
	if k != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != ad {
		goto p
	}
	if y <= d {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ae+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
q:
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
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
d:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if ak < 0 {
		d = J
		goto n
	}
	al = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < O {
		goto r
	}
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(am))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G14
	if 1073741823 < P {
		e = an
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ao = m.G14
	if Q != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G14
	e = ap
	goto a
l:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		f = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if x == 0 {
		f = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	G = m.G26
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G26
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
o:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto q
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn8848(m, D, ag)
	a = m.M
	if ah != 0 {
		goto s
	}
	f = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
p:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 95582
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106044, b)
	a = m.M
a:
	D = m.G1
	Fn8824(m, D+95546, 1122, D+1770)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[110])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[109])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn8985(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+95582, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 95582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn8783(m, d)
	a = m.M
	A = m.G1
	Fn8824(m, A+95546, 1124, A+1770)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 40678
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106044, b)
	a = m.M
a:
	D = m.G1
	Fn8824(m, D+40568, 1126, D+1770)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[111])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[109])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn8985(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+40678, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 40678
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn8783(m, d)
	a = m.M
	A = m.G1
	Fn8824(m, A+40568, 1128, A+1770)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn9191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9193(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn9192(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn9193(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9136(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn9257(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, b, o, p, c, q, r, d, s, t int32
	var e, u, v, f, w, x, g, y, z, h, A, B, i, C, D, j int32
	var E, F, k, G, H, l, I, J, U, K, n, V, L, W int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+196))
	if O == 0 {
		goto a
	}
	P = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S != Q+5229 {
		goto a
	}
	T = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if T != 0 {
		goto m
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	U = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[112])))
	if 7 < n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if V != 60 {
		goto n
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[112]))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(L+984068+n<<2+1808))) = l0
	return
m:
	return
n:
	W = *(*int32)(unsafe.Add(a, uint32(K)+160))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto m
}
func Fn9410(m *base.Module) int32 {
	a := m.M
	var x, b, l, e, c, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, n, h, L, N, O, P, Q, R, o, f, S, T, U, V int32
	var W, X, Y, p, g, Z, aa, ab, ac, ad, ae, af, q, d, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, r, s, t, j, u, k, v int32
	var w, i int32
	x = m.G0
	b = x - 80
	m.G0 = b
	l = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		i = l
		goto a
	}
	c = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	n = Fn9426(m, b+28, b+32, I, J, K, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = n
	if n == 0 {
		goto b
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	o = Fn9426(m, b+24, b+32, P, Q, R, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))) = o
	if o == 0 {
		goto b
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	p = Fn9426(m, b+20, b+32, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))) = p
	if p == 0 {
		goto b
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	q = Fn9426(m, b+16, b+32, ad, ae, af, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))) = q
	if q == 0 {
		goto b
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	r = Fn9426(m, b+12, b+32, an, ao, ap, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))) = r
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		i = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	j = 0
	if t == j {
		w = j
		goto c
	}
	i = j
a:
	m.G0 = b + 80
	return i
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = w
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		i = l
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		i = k
		goto a
	}
	w = k
	goto c
}
func Fn9533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9516(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn9534(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn9516(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9490(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn9636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, J, f, K, L, N, O, g, h, P, Q, i, R, j, S int32
	var k, T, U, V, W, l, X, n, o, p, Y, q, r, Z, aa, s int32
	var ab, t, u, ac, v, w, x, ad, y, ae, z, af, A, ag, B, C int32
	var D, ah, E, ai, aj, b, c, ak, F, al int32
	var G, d, H float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = m.G25
	if e != I {
		goto i
	}
	J = m.G5
	if l1 == J {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = base.F64_convert_i32_s(K * (1 - f&3))
f:
	H = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(H, float64(0)) != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= 1073741823 {
		goto m
	}
	return l0
c:
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	return ak
d:
	return b
i:
	V = m.G27
	if e != V {
		goto n
	}
	W = m.G5
	if l1 == W {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(l) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = X * (1 - l&3)
	if n != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= 1073741823 {
		goto q
	}
	return l0
j:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 0 {
		goto a
	}
	P = m.G39
	Q = m.G5
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, Q)
	a = m.M
	if P != i {
		b = i
		goto d
	}
	R = m.G39
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j {
		goto a
	}
	S = m.G39
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	if k != 0 {
		goto a
	}
	T = m.G39
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a:
	U = m.G5
	Fn9640(m, l0, U)
	a = m.M
	return 0
k:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		d = G
		goto f
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		d = float64(-1)
		goto f
	}
	return 0
n:
	aj = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = aj
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto b
	}
	ad = m.G39
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != y {
		b = y
		goto d
	}
	ae = m.G39
	z = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < z {
		goto b
	}
	af = m.G39
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	if A != 0 {
		goto b
	}
	ag = m.G39
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(D) {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ah * (1 - D&3)
	goto c
h:
	ab = m.G27
	t = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		goto e
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return ac
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aa&1 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= 1073741823 {
		goto s
	}
	return l1
p:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(p) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Y * (1 - p&3)
	if q != 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= 1073741823 {
		goto u
	}
	return l1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	return l0
t:
	Z = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(q)*base.I64_extend_i32_s(n))
	a = m.M
	return Z
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	return l1
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	return l1
g:
	Fn9640(m, l0, l1)
	a = m.M
	return 0
r:
	E = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if E != -1 {
		c = E
		goto c
	}
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		c = -1
		goto c
	}
	return 0
l:
	al = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, H))
	a = m.M
	return al
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
	return l0
}
func Fn9773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, I, b, J, j, k, r, K, L, e, N, l, s, O, n, t int32
	var f, P, u, v, Q, R, S, w, x, o, y, p, g, c, T, d int32
	var z, U, V, W, A, X, Y, B, C, D, E, h, F, G, H, i int32
	var Z int64
	_, _ = S, W
	q = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	J = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	if l3 == q {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j <= -1 {
		goto a
	}
	if j == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 41272
	P = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	if -1 < l2 {
		goto k
	}
	u = f + 8377
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if -1 < l2 {
		goto m
	}
	v = f + 29040
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, f+106044, b)
	a = m.M
a:
	H = m.G1
	Fn9664(m, H+41243, 47, H+3039)
	a = m.M
	i = 0
c:
	m.G0 = b + 48
	return i
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if d != 0 {
		goto o
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 71328
	U = m.G17
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, z+67147, b+32)
	a = m.M
g:
	E = m.G1
	Fn9664(m, E+41243, 48, E+3039)
	a = m.M
	h = 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		i = h
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = h
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
q:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= y {
		c = o
		goto b
	}
	p = y
	g = o
	goto d
r:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	switch l2 {
	case 0:
		goto s
	case 1:
		goto q
	default:
		goto j
	}
f:
	K = m.G1
	L = Fn9766(m, l3, l1+l2<<2, b+40, b+36, l2, j, K+41272)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L < 0 {
		goto r
	}
	if e != 0 {
		c = e
		goto b
	}
	N = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s < 1073741824 {
		p = s
		g = l
		goto d
	}
	c = l
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	goto f
s:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t < 1073741824 {
		p = t
		g = n
		goto d
	}
	c = n
	goto b
k:
	u = f + 7696
	goto l
m:
	v = f + 106664
	goto n
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	B = m.Env.PyObject_VectorcallMethod(m, Y, b+40, int32(-2147483646), int32(0))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if B != 0 {
		h = B
		goto p
	}
	goto g
	goto g
}
func Fn9962(m *base.Module) int32 {
	a := m.M
	var w, b, j, x, k, y, l, z, A, B, C, D, E, e, F, n int32
	var G, o, H, I, J, K, L, N, f, O, p, P, q, Q, R, S int32
	var T, U, V, g, W, r, X, s, Y, Z, aa, ab, ac, ad, h, ae int32
	var t, af, u, v, ag, ah, ai, aj, ak, c, i, d int32
	_, _, _, _, _, _, _, _, _, _ = y, D, G, L, P, U, X, ac, af, ak
	w = m.G0
	b = w - 80
	m.G0 = b
	j = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	y = m.Env.PyObject_GetOptionalAttr(m, x, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158]))) = l
		F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
		n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
		G = m.Env.PyObject_GetOptionalAttr(m, F, n, b+76)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if o != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160]))) = o
			O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
			p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
			P = m.Env.PyObject_GetOptionalAttr(m, O, p, b+76)
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if q != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162]))) = q
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
				r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
				X = m.Env.PyObject_GetOptionalAttr(m, W, r, b+76)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if s != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164]))) = s
					ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
					t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
					af = m.Env.PyObject_GetOptionalAttr(m, ae, t, b+76)
					a = m.M
					u = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if u != 0 {
						c = m.G1
						i = m.G9
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = u
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = c + 1010520
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = c + 1010256
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = c + 1010088
						d = 0
					} else {
						v = -1
						ag = m.Env.PyErr_Occurred(m)
						a = m.M
						if ag != 0 {
							d = v
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
							ah = m.G1
							ai = m.G17
							aj = *(*int32)(unsafe.Add(a, uint32(ai)))
							ak = m.Env.PyErr_Format(m, aj, ah+77078, b+64)
							a = m.M
							d = v
						}
					}
				} else {
					Y = m.Env.PyErr_Occurred(m)
					a = m.M
					if Y != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
						Z = m.G1
						aa = m.G17
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = m.Env.PyErr_Format(m, ab, Z+77078, b+48)
						a = m.M
					}
					ad = m.G1
					*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164]))) = 0
					d = -1
				}
			} else {
				Q = m.Env.PyErr_Occurred(m)
				a = m.M
				if Q != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
					R = m.G1
					S = m.G17
					T = *(*int32)(unsafe.Add(a, uint32(S)))
					U = m.Env.PyErr_Format(m, T, R+77078, b+32)
					a = m.M
				}
				V = m.G1
				*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[162]))) = 0
				d = -1
			}
		} else {
			H = m.Env.PyErr_Occurred(m)
			a = m.M
			if H != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
				I = m.G1
				J = m.G17
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				L = m.Env.PyErr_Format(m, K, I+77078, b+16)
				a = m.M
			}
			N = m.G1
			*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[160]))) = 0
			d = -1
		}
	} else {
		z = m.Env.PyErr_Occurred(m)
		a = m.M
		if z != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			A = m.G1
			B = m.G17
			C = *(*int32)(unsafe.Add(a, uint32(B)))
			D = m.Env.PyErr_Format(m, C, A+77078, b)
			a = m.M
		}
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[158]))) = 0
		d = -1
	}
	m.G0 = b + 80
	return d
}
func Fn10029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn10127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, b, r, J, k, l, s, n, K, L, t, N, u, O, v, o int32
	var P, d, Q, R, S, e, w, x, p, y, T, z, U, A, q, V int32
	var f, g, B, C, h, D, E, i, W, X, Y, j, F, G, H, c int32
	var Z int64
	_, _ = S, Y
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Z = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 49718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106664
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+106044, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	H = m.G1
	Fn9992(m, H+49693, 338, H+1036)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = Fn10128(m, V, q)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		c = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = f
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		c = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = f
	goto b
g:
	if l2 != 1 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < z {
		goto l
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = z + 1
l:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	q = A
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	n = 0
	K = m.G1
	L = Fn10093(m, l3, l1+l2<<2, b+56, n, b+72, l2, k, K+49718, n)
	a = m.M
	if L < n {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t != 0 {
		o = t
		goto m
	}
	N = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < u {
		goto n
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = u + 1
n:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	o = v
m:
	if l2 != 0 {
		q = o
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 49718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 106664
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, d+106044, b+32)
	a = m.M
	goto c
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	goto h
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, l, n, q, o, F, G, d, h, H, I, J, i int32
	var r, c, K, s, L, t, N, j, O, P, Q, u, v, R, e, w int32
	var x, S, T, U, f, y, z, g, A, B, C, k int32
	var V int64
	_, _ = J, Q
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	if l3 == p {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 76776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+106044, b)
	a = m.M
a:
	C = m.G1
	Fn9992(m, C+76751, 477, C+1036)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if e == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	S = m.G5
	T = m.G14
	U = m.G26
	if e == S {
		goto l
	}
	f = T
m:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		g = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	g = f
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = R
	goto f
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if t == 0 {
		goto n
	}
	N = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = N
	goto f
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
e:
	o = 0
	F = m.G1
	G = Fn10093(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, F+76776, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < o {
		goto o
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 76776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
k:
	z = m.G1
	Fn9992(m, z+76751, 485, z+1036)
	a = m.M
	g = 0
	goto h
l:
	f = U
	goto m
}
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, r, s, ab, t, u, ac, ad, ae int32
	var v, af, w, x, ag, ah, ai, aj, b int32
	var ak, al, y, e, am float64
	_ = X
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G25
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G25
	if d != B {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, al))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	Y = m.G27
	if f != Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G27
	if Z != aa {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ab * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G27
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(am, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G39
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G39
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G39
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G39
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	if l2 == 0 {
		goto q
	}
	P = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(P)
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, U+106444, c)
	a = m.M
	b = 0
	goto a
i:
	if l2 == 0 {
		goto r
	}
	ai = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = ai
	goto a
c:
	ah = Fn10157(m, l0, l1, l2)
	a = m.M
	b = ah
	goto a
f:
	af = m.G27
	w = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ag = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ag
	goto a
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ae&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto s
	}
	b = l0
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = m.Env.PyLong_FromSsize_t(m, ac*(1-r&3)-t)
	a = m.M
	b = ad
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
r:
	aj = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aj
	goto a
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn10912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69829
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106044, b)
	a = m.M
a:
	D = m.G1
	Fn10704(m, D+69799, 227, D+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[179])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn10893(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+69829, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 69829
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10661(m, d)
	a = m.M
	A = m.G1
	Fn10704(m, A+69799, 229, A+3421)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn10913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 29104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106044, b)
	a = m.M
a:
	D = m.G1
	Fn10704(m, D+29074, 231, D+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn10893(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+29104, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 29104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10661(m, d)
	a = m.M
	A = m.G1
	Fn10704(m, A+29074, 233, A+3421)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn10922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, I, b, J, n, o, t, p, K, L, d, i, N, O, P, j int32
	var u, c, v, Q, R, w, k, S, T, U, x, y, q, V, W, l int32
	var X, Y, f, r, z, A, g, B, C, D, E, e, F, G, H, h int32
	var Z int64
	_, _ = P, U
	s = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	J = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 8030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 106664
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, k+106044, b)
	a = m.M
a:
	H = m.G1
	Fn10704(m, H+8000, 279, H+3421)
	a = m.M
	h = 0
c:
	m.G0 = b + 64
	return h
e:
	if c == 0 {
		h = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		h = e
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto c
j:
	C = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		e = C
		goto e
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = D + 1
	e = E
	goto e
b:
	B = m.G1
	Fn10704(m, B+8000, g, B+3421)
	a = m.M
	e = v
	goto e
k:
	if w != 1 {
		goto j
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	l = 289
	X = m.G34
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	f = Fn10696(m, Y, b+60, -2147483647, q)
	a = m.M
	if f == q {
		g = l
		goto b
	}
	r = 0
	Fn10738(m, f, r, r, r)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		g = l
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = l
	goto b
l:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	v = 0
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[182])))
	w = m.Env.PySequence_Contains(m, c, R)
	a = m.M
	if v <= w {
		goto k
	}
	g = 288
	goto b
f:
	if l2 != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto d
g:
	p = 0
	K = m.G1
	L = Fn10893(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, K+8030, p)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L < p {
		goto l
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 8030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106664
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, i+106044, b+32)
	a = m.M
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
}
func Fn10973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, w int32
	var T, U, x, V, W, X, g, y, z, A, f, B, C, D, k int32
	var Y int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106044, b)
	a = m.M
a:
	D = m.G1
	Fn10704(m, D+69598, 558, D+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = m.G9
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[185])))
	if w == T {
		goto k
	}
	V = m.G10
	if w != V {
		goto l
	}
k:
	W = Fn10974(m, d, x)
	a = m.M
	g = W
m:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
o:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[184])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn10893(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+69645, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 69645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10661(m, d)
	a = m.M
	A = m.G1
	Fn10704(m, A+69598, 561, A+3421)
	a = m.M
	f = 0
	goto d
l:
	X = m.Env.PyObject_GetItem(m, d, x)
	a = m.M
	g = X
	goto m
}
func Fn10976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, w int32
	var T, U, x, V, W, X, g, y, z, A, f, B, C, D, k int32
	var Y int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106044, b)
	a = m.M
a:
	D = m.G1
	Fn10704(m, D+49539, 568, D+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = m.G9
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[186])))
	if w == T {
		goto k
	}
	V = m.G10
	if w != V {
		goto l
	}
k:
	W = Fn10974(m, d, x)
	a = m.M
	g = W
m:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
o:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[184])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn10893(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+49598, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 49598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10661(m, d)
	a = m.M
	A = m.G1
	Fn10704(m, A+49539, 571, A+3421)
	a = m.M
	f = 0
	goto d
l:
	X = m.Env.PyObject_GetItem(m, d, x)
	a = m.M
	g = X
	goto m
}
func Fn11440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11444(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn11443(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn11444(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11404(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn11795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G28
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+67456)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+61007)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+47793)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96214, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+47745)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn12144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 54525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+106044, b)
	a = m.M
a:
	C = m.G1
	Fn11761(m, C+54501, 1423, C+1278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[188])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn11947(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+54525)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 54525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn11720(m, d)
	a = m.M
	z = m.G1
	Fn11761(m, z+54501, 1425, z+1278)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn12198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 54525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106664
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+106044, b)
	a = m.M
a:
	C = m.G1
	Fn11761(m, C+54468, 2217, C+1278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[188])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn11947(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+54525)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 54525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106664
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106044, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn11720(m, d)
	a = m.M
	z = m.G1
	Fn11761(m, z+54468, 2219, z+1278)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
