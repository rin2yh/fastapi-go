//go:build !arm64 && !amd64

package p132

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p131"
	"unsafe"
)

func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn315(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+16 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 56 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+783188+l<<2+3788))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, e, b, P, Q, n, R, S, T, r, s, U, V, W, g, X int32
	var t, u, v, Y, o, c, w, x, Z, aa, ab, y, z, A, B, C int32
	var h, D, E, ac, f, F, ad, ae, af, p, G, H, I, J, ag, ah int32
	var ai, aj, i, j, K, L, d, k, ak, N, l, q int32
	_, _ = W, af
	O = m.G0
	e = O - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch P {
	case 0:
		goto j
	case 1:
		goto k
	default:
		q = 0
	}
e:
	m.G0 = e + 32
	return q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn252(m, l0)
	a = m.M
	q = l
	goto e
a:
	Fn206(m, d)
	a = m.M
	k = 0
	Fn206(m, k)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ak == k {
		l = k
		goto b
	}
	N = m.G1
	Fn366(m)
	a = m.M
	Fn225(m, N+29050, 68, N+2828)
	a = m.M
	l = k
	goto b
f:
	w = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if w != 0 {
		goto l
	}
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto m
	}
	Z = m.G27
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = Fn263(m, x, aa)
	a = m.M
	if ab == 0 {
		d = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	A = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		l = A
		goto b
	}
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	l = C
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if l2 == v {
		d = u
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = Y
	c = u
	goto f
j:
	Q = m.G5
	if l2 == Q {
		goto n
	}
	n = 0
	if l2 == n {
		d = n
		goto a
	}
	R = m.G1
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+29677)
	a = m.M
	d = n
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = s + 99464
		U = m.G35
		V = *(*int32)(unsafe.Add(a, uint32(U)))
		W = m.Env.PyErr_Format(m, V, s+5851, e)
		a = m.M
		d = 0
		goto a
	}
	g = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if g == 0 {
		d = 0
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = *(*int32)(unsafe.Add(a, uint32(X)+112))
	if t == 0 {
		d = g
		goto a
	}
	o = t
	c = g
	goto f
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if h == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if f == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = F + 44986
		ad = m.G14
		ae = *(*int32)(unsafe.Add(a, uint32(ad)))
		af = m.Env.PyErr_Format(m, ae, F+50000, e+16)
		a = m.M
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+52))
	I = *(*int32)(unsafe.Add(a, uint32(G)+56))
	if I == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto h
	}
	ag = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	i = ag
i:
	if i == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	q = i
	goto e
h:
	if H == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ah != 0 {
		ai = Fn364(m, f, p)
		a = m.M
		i = ai
		goto i
	}
o:
	aj = Fn365(m, f, p)
	a = m.M
	i = aj
	goto i
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, b, g, l, O, n, o, h, p, q, r, i, s, t, P int32
	var j, e, c, u, Q, v, w, x, y, z, A, B, C, D, E, k int32
	var F, G, d, H, I, J, K, f int32
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, O)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
e:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = K
	goto a
c:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = d
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		f = d
		goto a
	}
	J = e
	K = d
	goto e
f:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto c
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		J = b
		K = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, Q, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
u:
	if l2 == 4 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
b:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, N, e, c, int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		d = k
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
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
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn1205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, o, b, x, ae, y, s, z, af, A, B, t, C, D, E int32
	var g, F, G, p, ag, H, q, I, J, h, i, K, L, u, N, O int32
	var d, v, j, f, P, ah, r, Q, R, S, T, U, w, V, W, X int32
	var c, ai, k, Y, Z, e, aa, ab, l, n int32
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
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
	x = 0
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto l
	}
	y = x
m:
	h = x
	i = y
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
	v = 0
	j = m.Env.PyFrozenDict_New(m, v)
	a = m.M
	if j == v {
		l = d
		goto a
	}
	if l1 == 0 {
		c = v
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
	P = l2 << 2
	if P == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ah, l1, P)
n:
	if l2 == 1 {
		V = 0
		goto o
	}
	r = l1
	Q = 0
p:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(r+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
r:
	w = Q + 2
	if l2&14 != w {
		r = r + 8
		Q = w
		goto p
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	V = w
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1+V<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	c = f
d:
	if d != 0 {
		k = d
		goto s
	}
	ai = m.Env.PyImport_ImportModuleLevelObject(m, l0, ad, j, c, l4)
	a = m.M
	k = ai
s:
	if c == 0 {
		e = k
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		e = k
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		l = e
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
t:
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		d = u
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		d = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = u
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K <= 1073741823 {
		goto u
	}
	return 0
k:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto c
	}
	s = l1
	z = l2
w:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	A = m.Env.PyObject_HasAttrWithError(m, b, af)
	a = m.M
	if A != 0 {
		goto x
	}
	B = 6
y:
	if A == -1 {
		goto z
	}
	t = B
A:
	if t == 0 {
		goto B
	}
	switch t + -5 {
	default:
		goto g
	case 1:
		goto t
	}
i:
	o = l3
	goto j
l:
	y = -1
	goto m
v:
	D = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch D + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	E = 0
	g = m.Env.PyUnicode_Substring(m, o, E, D)
	a = m.M
	if g == E {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto C
	}
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag != 0 {
		goto D
	}
	H = 0
E:
	q = H
C:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		h = p
		i = q
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
B:
	C = z + -1
	if C != 0 {
		s = s + 4
		z = C
		goto w
	}
	n = b
	goto c
x:
	B = 0
	goto y
z:
	t = 5
	goto A
D:
	H = -1
	goto E
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn1505(m *base.Module) int32 {
	a := m.M
	var f, c, i, z, X, o, p, q, r, s, t, u, v, b, A, B int32
	var C, D, E, F, G, H, I, J, w, Y, x, g, K, e, L, N int32
	var y, O, j, P, k, l, n, Q, R, d, S, T, h, Z, U, V int32
	var W int32
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		return -1
	}
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	b = m.Env.PyTuple_New(m, int32(8))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[17]))) = h
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	W = -1
g:
	return W
e:
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	I = m.Env.PyDict_SetDefault(m, f, b, b)
	a = m.M
	if I != 0 {
		goto p
	}
	d = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		h = d
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = d
	goto b
p:
	J = 0
	if i == J {
		e = J
		goto c
	}
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = Y<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, w, x)
	a = m.M
	if g == w {
		d = w
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto q
	}
	l = g
	n = 0
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		d = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
c:
	L = 1
	N = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	if e != 0 {
		goto s
	}
	O = y
t:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
	if i != 0 {
		goto u
	}
	P = y
v:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, L, L, int32(4), int32(8), int32(0), int32(3), O, j, j, I, j, j, X, z, z, int32(47), P, y)
	a = m.M
	if k == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
w:
	if e == 0 {
		d = k
		goto a
	}
	l = e
	n = k
	goto r
q:
	if x == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, K, int32(0), x)
	e = g
	goto c
s:
	O = e
	goto t
u:
	P = i
	goto v
f:
	W = 0
	goto g
}
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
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
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, o, b, x, ae, y, s, z, af, A, B, t, C, D, E int32
	var g, F, G, p, ag, H, q, I, J, h, i, K, L, u, N, O int32
	var d, v, j, f, P, ah, r, Q, R, S, T, U, w, V, W, X int32
	var c, ai, k, Y, Z, e, aa, ab, l, n int32
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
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
	x = 0
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto l
	}
	y = x
m:
	h = x
	i = y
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
	v = 0
	j = m.Env.PyFrozenDict_New(m, v)
	a = m.M
	if j == v {
		l = d
		goto a
	}
	if l1 == 0 {
		c = v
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
	P = l2 << 2
	if P == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ah, l1, P)
n:
	if l2 == 1 {
		V = 0
		goto o
	}
	r = l1
	Q = 0
p:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(r+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
r:
	w = Q + 2
	if l2&14 != w {
		r = r + 8
		Q = w
		goto p
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	V = w
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1+V<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	c = f
d:
	if d != 0 {
		k = d
		goto s
	}
	ai = m.Env.PyImport_ImportModuleLevelObject(m, l0, ad, j, c, l4)
	a = m.M
	k = ai
s:
	if c == 0 {
		e = k
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		e = k
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		l = e
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
t:
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		d = u
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		d = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = u
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K <= 1073741823 {
		goto u
	}
	return 0
k:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto c
	}
	s = l1
	z = l2
w:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	A = m.Env.PyObject_HasAttrWithError(m, b, af)
	a = m.M
	if A != 0 {
		goto x
	}
	B = 6
y:
	if A == -1 {
		goto z
	}
	t = B
A:
	if t == 0 {
		goto B
	}
	switch t + -5 {
	default:
		goto g
	case 1:
		goto t
	}
i:
	o = l3
	goto j
l:
	y = -1
	goto m
v:
	D = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch D + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	E = 0
	g = m.Env.PyUnicode_Substring(m, o, E, D)
	a = m.M
	if g == E {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto C
	}
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag != 0 {
		goto D
	}
	H = 0
E:
	q = H
C:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		h = p
		i = q
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
B:
	C = z + -1
	if C != 0 {
		s = s + 4
		z = C
		goto w
	}
	n = b
	goto c
x:
	B = 0
	goto y
z:
	t = 5
	goto A
D:
	H = -1
	goto E
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn2824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, i, Q, e, j, b, p, R, S, T, q, r, l, s, t, U int32
	var V, n, u, k, v, w, x, W, o, X, f, y, z, Y, Z, aa int32
	var A, B, C, D, E, F, c, ab, G, H, I, ac, J, ad, K, ae int32
	var L, af, ag, g, h, ah, N, d, O int32
	_ = T
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q != 0 {
		O = 0
		goto h
	}
	e = 0
	if l2 == e {
		g = e
		h = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b != 0 {
		goto i
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 99464
	R = m.G35
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, p+5851, i)
	a = m.M
	q = 0
	g = q
	h = q
b:
	Fn2410(m, h)
	a = m.M
	Fn2410(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ah == 0 {
		d = e
		goto a
	}
	N = m.G1
	Fn2807(m)
	a = m.M
	Fn2460(m, N+29050, 1483, N+2690)
	a = m.M
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2473(m, l0)
	a = m.M
	O = d
h:
	m.G0 = i + 16
	return O
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
j:
	l = 0
	s = -1
k:
	t = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U <= t {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(V+l)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
m:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	if k == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	x = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, W, o, X)
	a = m.M
	if f == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
d:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = m.Env.PyObject_IsInstance(m, ab, c)
	a = m.M
	if G == -1 {
		g = c
		h = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if G == 0 {
		l = l + 4
		s = t
		goto k
	}
	ac = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < J {
		goto o
	}
	ad = m.G12
	*(*int32)(unsafe.Add(a, uint32(ad))) = J + 1
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = m.G12
	if 1073741823 < K {
		d = ae
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	af = m.G12
	if L != 0 {
		d = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ag = m.G12
	d = ag
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	D = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		d = D
		goto a
	}
	F = m.G11
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	d = F
	goto a
n:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto g
	}
	Y = m.G17
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_GivenExceptionMatches(m, z, Z)
	a = m.M
	if aa != 0 {
		goto p
	}
	g = 0
	h = b
	goto b
g:
	A = Fn2463(m, o)
	a = m.M
	if A != 0 {
		c = A
		goto d
	}
	g = 0
	h = b
	goto b
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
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
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, F, b, G, l, n, s, H, I, d, h, J, K, L, i, t int32
	var c, N, O, P, Q, o, R, u, v, S, j, T, U, V, w, x int32
	var p, W, q, k, y, z, X, f, A, B, e, C, D, E, g int32
	var Y int64
	_, _ = L, V
	r = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	G = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104795
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, j+104387, b)
	a = m.M
a:
	E = m.G1
	Fn3004(m, E+59413, 105, E+2604)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
d:
	if c == 0 {
		g = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = e
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = e
	goto b
k:
	B = m.G1
	Fn3004(m, B+59413, 111, B+2604)
	a = m.M
	e = 0
	goto d
g:
	if 1073741823 < q {
		goto h
	}
	y = q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	z = m.G12
	X = m.G11
	if k == z {
		goto l
	}
	f = X
m:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	e = f
	goto d
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	q = W
	k = p
	goto g
o:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	P = m.Env.PyObject_GetOptionalAttr(m, c, O, b+64)
	a = m.M
	if P != 0 {
		goto n
	}
	Q = m.G11
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < o {
		v = o
		goto p
	}
	R = m.G11
	u = o + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = u
	v = u
p:
	S = m.G11
	q = v
	k = S
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	c = i
	goto c
f:
	H = m.G1
	I = Fn3099(m, l3, l1+l2<<2, b+64, b+76, l2, l, H+59458)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 59458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	J = m.G13
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+104387, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
l:
	f = z
	goto m
}
func Fn3174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn3497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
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
func Fn3689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn4288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn4724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, i, Q, e, j, b, p, R, S, T, q, r, s, l, t, U int32
	var V, n, u, k, v, w, x, W, o, X, f, y, z, Y, Z, aa int32
	var A, B, C, D, E, F, c, ab, G, H, I, ac, J, ad, K, ae int32
	var L, af, ag, g, h, ah, N, d, O int32
	_ = T
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q != 0 {
		O = 0
		goto h
	}
	e = 0
	if l2 == e {
		g = e
		h = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b != 0 {
		goto i
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 99464
	R = m.G35
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, p+5851, i)
	a = m.M
	q = 0
	g = q
	h = q
b:
	Fn4641(m, h)
	a = m.M
	Fn4641(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ah == 0 {
		d = e
		goto a
	}
	N = m.G1
	Fn4823(m)
	a = m.M
	Fn4675(m, N+29050, 153, N+1805)
	a = m.M
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4691(m, l0)
	a = m.M
	O = d
h:
	m.G0 = i + 16
	return O
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
j:
	s = -1
	l = 0
k:
	t = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U <= t {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(V+l)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
m:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	if k == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	x = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, W, o, X)
	a = m.M
	if f == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
d:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = m.Env.PySequence_Contains(m, c, ab)
	a = m.M
	if G < 0 {
		g = c
		h = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if G == 1 {
		s = t
		l = l + 4
		goto k
	}
	ac = m.G11
	J = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < J {
		goto o
	}
	ad = m.G11
	*(*int32)(unsafe.Add(a, uint32(ad))) = J + 1
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = m.G11
	if 1073741823 < K {
		d = ae
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	af = m.G11
	if L != 0 {
		d = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ag = m.G11
	d = ag
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		d = D
		goto a
	}
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	d = F
	goto a
n:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto g
	}
	Y = m.G17
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_GivenExceptionMatches(m, z, Z)
	a = m.M
	if aa != 0 {
		goto p
	}
	g = 0
	h = b
	goto b
g:
	A = Fn4680(m, o)
	a = m.M
	if A != 0 {
		c = A
		goto d
	}
	g = 0
	h = b
	goto b
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
}
func Fn5050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, o, b, x, ae, y, s, z, af, A, B, t, C, D, E int32
	var g, F, G, p, ag, H, q, I, J, h, i, K, L, u, N, O int32
	var d, v, j, f, P, ah, r, Q, R, S, T, U, w, V, W, X int32
	var c, ai, k, Y, Z, e, aa, ab, l, n int32
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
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
	x = 0
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto l
	}
	y = x
m:
	h = x
	i = y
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
	v = 0
	j = m.Env.PyFrozenDict_New(m, v)
	a = m.M
	if j == v {
		l = d
		goto a
	}
	if l1 == 0 {
		c = v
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
	P = l2 << 2
	if P == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ah, l1, P)
n:
	if l2 == 1 {
		V = 0
		goto o
	}
	r = l1
	Q = 0
p:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(r+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
r:
	w = Q + 2
	if l2&14 != w {
		r = r + 8
		Q = w
		goto p
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	V = w
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1+V<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	c = f
d:
	if d != 0 {
		k = d
		goto s
	}
	ai = m.Env.PyImport_ImportModuleLevelObject(m, l0, ad, j, c, l4)
	a = m.M
	k = ai
s:
	if c == 0 {
		e = k
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		e = k
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		l = e
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
t:
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		d = u
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		d = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = u
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K <= 1073741823 {
		goto u
	}
	return 0
k:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto c
	}
	s = l1
	z = l2
w:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	A = m.Env.PyObject_HasAttrWithError(m, b, af)
	a = m.M
	if A != 0 {
		goto x
	}
	B = 6
y:
	if A == -1 {
		goto z
	}
	t = B
A:
	if t == 0 {
		goto B
	}
	switch t + -5 {
	default:
		goto g
	case 1:
		goto t
	}
i:
	o = l3
	goto j
l:
	y = -1
	goto m
v:
	D = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch D + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	E = 0
	g = m.Env.PyUnicode_Substring(m, o, E, D)
	a = m.M
	if g == E {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto C
	}
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag != 0 {
		goto D
	}
	H = 0
E:
	q = H
C:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		h = p
		i = q
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
B:
	C = z + -1
	if C != 0 {
		s = s + 4
		z = C
		goto w
	}
	n = b
	goto c
x:
	B = 0
	goto y
z:
	t = 5
	goto A
D:
	H = -1
	goto E
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 99464
	W = m.G35
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, s+5851, g)
	a = m.M
	f = 0
b:
	Fn5298(m, f)
	a = m.M
	R = 0
	Fn5298(m, R)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == R {
		e = h
		goto a
	}
	S = m.G1
	Fn5457(m)
	a = m.M
	Fn5325(m, S+29050, 496, S+878)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5338(m, l0)
	a = m.M
	T = e
i:
	m.G0 = g + 16
	return T
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G37
	if t == Z {
		goto k
	}
	aa = m.G32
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
	ad = m.G37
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
	if ak&16 != 0 {
		d = J
		goto n
	}
	al = m.G11
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < O {
		goto r
	}
	am = m.G11
	*(*int32)(unsafe.Add(a, uint32(am))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G11
	if 1073741823 < P {
		e = an
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ao = m.G11
	if Q != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G11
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G12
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
	af = m.G27
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn5349(m, D, ag)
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
func Fn5501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, o, b, x, ae, y, s, z, af, A, B, t, C, D, E int32
	var g, F, G, p, ag, H, q, I, J, h, i, K, L, u, N, O int32
	var d, v, j, f, P, ah, r, Q, R, S, T, U, w, V, W, X int32
	var c, ai, k, Y, Z, e, aa, ab, l, n int32
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[28])))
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
	x = 0
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto l
	}
	y = x
m:
	h = x
	i = y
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
	v = 0
	j = m.Env.PyFrozenDict_New(m, v)
	a = m.M
	if j == v {
		l = d
		goto a
	}
	if l1 == 0 {
		c = v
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
	P = l2 << 2
	if P == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ah, l1, P)
n:
	if l2 == 1 {
		V = 0
		goto o
	}
	r = l1
	Q = 0
p:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(r+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
r:
	w = Q + 2
	if l2&14 != w {
		r = r + 8
		Q = w
		goto p
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	V = w
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1+V<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	c = f
d:
	if d != 0 {
		k = d
		goto s
	}
	ai = m.Env.PyImport_ImportModuleLevelObject(m, l0, ad, j, c, l4)
	a = m.M
	k = ai
s:
	if c == 0 {
		e = k
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		e = k
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		l = e
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
t:
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		d = u
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		d = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = u
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K <= 1073741823 {
		goto u
	}
	return 0
k:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto c
	}
	s = l1
	z = l2
w:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	A = m.Env.PyObject_HasAttrWithError(m, b, af)
	a = m.M
	if A != 0 {
		goto x
	}
	B = 6
y:
	if A == -1 {
		goto z
	}
	t = B
A:
	if t == 0 {
		goto B
	}
	switch t + -5 {
	default:
		goto g
	case 1:
		goto t
	}
i:
	o = l3
	goto j
l:
	y = -1
	goto m
v:
	D = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch D + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	E = 0
	g = m.Env.PyUnicode_Substring(m, o, E, D)
	a = m.M
	if g == E {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto C
	}
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag != 0 {
		goto D
	}
	H = 0
E:
	q = H
C:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		h = p
		i = q
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
B:
	C = z + -1
	if C != 0 {
		s = s + 4
		z = C
		goto w
	}
	n = b
	goto c
x:
	B = 0
	goto y
z:
	t = 5
	goto A
D:
	H = -1
	goto E
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, r, s, aa, t, u, ab, ac, ad, v int32
	var ae, w, x, af, ag, ah, b int32
	var ai, aj, y, e, ak float64
	_ = W
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G23
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G23
	if d != B {
		goto h
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ai, aj))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	X = m.G24
	if f != X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = m.G24
	if Y != Z {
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
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = aa * (1 - s&3)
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
	D = m.G24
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
	I = m.G23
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
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, e))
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
	K = m.G34
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G34
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G34
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G34
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, T+104640, c)
	a = m.M
	b = 0
	goto a
i:
	ah = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = ah
	goto a
c:
	ag = Fn5848(m, l0, l1)
	a = m.M
	b = ag
	goto a
f:
	ae = m.G24
	w = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = af
	goto a
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ad&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.Env.PyLong_FromSsize_t(m, ab*(1-r&3)-t)
	a = m.M
	b = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn5922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29])))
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
func Fn6283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn6295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, o, b, x, ae, y, s, z, af, A, B, t, C, D, E int32
	var g, F, G, p, ag, H, q, I, J, h, i, K, L, u, N, O int32
	var d, v, j, f, P, ah, r, Q, R, S, T, U, w, V, W, X int32
	var c, ai, k, Y, Z, e, aa, ab, l, n int32
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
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
	x = 0
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto l
	}
	y = x
m:
	h = x
	i = y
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
	v = 0
	j = m.Env.PyFrozenDict_New(m, v)
	a = m.M
	if j == v {
		l = d
		goto a
	}
	if l1 == 0 {
		c = v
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
	P = l2 << 2
	if P == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ah, l1, P)
n:
	if l2 == 1 {
		V = 0
		goto o
	}
	r = l1
	Q = 0
p:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(r+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
r:
	w = Q + 2
	if l2&14 != w {
		r = r + 8
		Q = w
		goto p
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	V = w
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1+V<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	c = f
d:
	if d != 0 {
		k = d
		goto s
	}
	ai = m.Env.PyImport_ImportModuleLevelObject(m, l0, ad, j, c, l4)
	a = m.M
	k = ai
s:
	if c == 0 {
		e = k
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		e = k
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		l = e
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
t:
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		d = u
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		d = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = u
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K <= 1073741823 {
		goto u
	}
	return 0
k:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto c
	}
	s = l1
	z = l2
w:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	A = m.Env.PyObject_HasAttrWithError(m, b, af)
	a = m.M
	if A != 0 {
		goto x
	}
	B = 6
y:
	if A == -1 {
		goto z
	}
	t = B
A:
	if t == 0 {
		goto B
	}
	switch t + -5 {
	default:
		goto g
	case 1:
		goto t
	}
i:
	o = l3
	goto j
l:
	y = -1
	goto m
v:
	D = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch D + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	E = 0
	g = m.Env.PyUnicode_Substring(m, o, E, D)
	a = m.M
	if g == E {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto C
	}
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag != 0 {
		goto D
	}
	H = 0
E:
	q = H
C:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		h = p
		i = q
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
B:
	C = z + -1
	if C != 0 {
		s = s + 4
		z = C
		goto w
	}
	n = b
	goto c
x:
	B = 0
	goto y
z:
	t = 5
	goto A
D:
	H = -1
	goto E
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104387, b)
	a = m.M
a:
	G = m.G1
	Fn6406(m, G+86259, 145, G+1553)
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
	w = m.Env.PyObject_Hash(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn6378(m, n)
	a = m.M
	A = m.G1
	Fn6406(m, A+86259, 146, A+1553)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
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
	K = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+86934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104387, b+32)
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
func Fn6517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104387, b)
	a = m.M
a:
	G = m.G1
	Fn6406(m, G+86641, 413, G+1553)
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
	w = m.Env.PyObject_Hash(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn6378(m, n)
	a = m.M
	A = m.G1
	Fn6406(m, A+86641, 414, A+1553)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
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
	K = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+86934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104387, b+32)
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
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104387, b)
	a = m.M
a:
	G = m.G1
	Fn6406(m, G+86605, 1186, G+1553)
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
	w = m.Env.PyObject_Hash(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn6378(m, n)
	a = m.M
	A = m.G1
	Fn6406(m, A+86605, 1187, A+1553)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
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
	K = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+86934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104387, b+32)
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
func Fn6546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104387, b)
	a = m.M
a:
	G = m.G1
	Fn6406(m, G+86820, 1347, G+1553)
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
	w = m.Env.PyObject_Hash(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn6378(m, n)
	a = m.M
	A = m.G1
	Fn6406(m, A+86820, 1348, A+1553)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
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
	K = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+86934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104387, b+32)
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
func Fn6571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, j, k, p, I, J, d, g, K, L, N, h, q int32
	var c, O, P, Q, R, i, S, T, U, r, s, t, u, v, w, x int32
	var l, y, z, n, A, B, C, D, V, e, E, F, f int32
	var W int64
	_, _ = N, U
	o = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	H = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 3267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, i+104387, b)
	a = m.M
a:
	v = m.G1
	Fn6406(m, v+3252, 1749, v+1553)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
c:
	if c == 0 {
		f = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		f = e
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
g:
	if w == 0 {
		goto k
	}
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= y {
		e = l
		goto c
	}
	B = y
	C = l
	D = x + 850624
l:
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	e = V
	goto c
m:
	t = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if -1 < t {
		w = t
		goto g
	}
	u = m.G1
	Fn6406(m, u+3252, 1750, u+1553)
	a = m.M
	e = 0
	goto c
n:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	O = m.G12
	if c == O {
		goto h
	}
	P = m.G11
	if c == P {
		goto h
	}
	Q = m.G5
	if c != Q {
		goto m
	}
h:
	R = m.G12
	w = base.B2i32(c == R)
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto d
f:
	I = m.G1
	J = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, I+3267)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto n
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 3267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104795
	K = m.G13
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+104387, b+32)
	a = m.M
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto f
k:
	z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		e = n
		goto c
	}
	B = A
	C = n
	D = z + 850576
	goto l
}
func Fn6576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104387, b)
	a = m.M
a:
	G = m.G1
	Fn6406(m, G+83706, 1882, G+1553)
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
	Fn6378(m, n)
	a = m.M
	A = m.G1
	Fn6406(m, A+83706, 1883, A+1553)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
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
	K = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+83929)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104387, b+32)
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
func Fn6580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104387, b)
	a = m.M
a:
	G = m.G1
	Fn6406(m, G+83671, 1930, G+1553)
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
	Fn6378(m, n)
	a = m.M
	A = m.G1
	Fn6406(m, A+83671, 1931, A+1553)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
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
	K = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+83929)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104387, b+32)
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
func Fn6649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104387, b)
	a = m.M
a:
	G = m.G1
	Fn6406(m, G+86368, 2625, G+1553)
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
	w = m.Env.PyObject_Hash(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn6378(m, n)
	a = m.M
	A = m.G1
	Fn6406(m, A+86368, 2626, A+1553)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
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
	K = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+86934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104387, b+32)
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
func Fn6654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	S = m.G13
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104387, b)
	a = m.M
a:
	G = m.G1
	Fn6406(m, G+86478, 2724, G+1553)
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
	w = m.Env.PyObject_Hash(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn6378(m, n)
	a = m.M
	A = m.G1
	Fn6406(m, A+86478, 2725, A+1553)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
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
	K = Fn6510(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+86934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104387, b+32)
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
func Fn6787(m *base.Module) int32 {
	a := m.M
	var B, b, d, C, D, E, F, G, k, e, H, I, J, l, f, K int32
	var L, N, n, o, O, p, q, P, r, s, Q, t, h, R, S, u int32
	var i, T, U, v, j, V, W, w, c, X, Y, Z, aa, ab, ac, x int32
	var g, ad, y, ae, af, z, A int32
	var ag, ah int64
	B = m.G0
	b = B - 32
	m.G0 = b
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	k = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = k
	if k == 0 {
		goto a
	}
	e = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	l = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = l
	if l == 0 {
		goto a
	}
	f = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))) = w
	if w == 0 {
		goto a
	}
	c = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	x = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ag = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	y = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = y
	if y == 0 {
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = m.G1
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64]))) = z
	if z != 0 {
		A = 0
		goto b
	}
a:
	A = -1
b:
	m.G0 = b + 32
	return A
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[65])))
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
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn7077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, i, Q, e, j, b, p, R, S, T, q, r, s, l, t, U int32
	var V, n, u, k, v, w, x, W, o, X, f, y, z, Y, Z, aa int32
	var A, B, C, D, E, F, c, ab, G, H, I, ac, J, ad, K, ae int32
	var L, af, ag, g, h, ah, N, d, O int32
	_ = T
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q != 0 {
		O = 0
		goto h
	}
	e = 0
	if l2 == e {
		g = e
		h = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b != 0 {
		goto i
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 99464
	R = m.G35
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, p+5851, i)
	a = m.M
	q = 0
	g = q
	h = q
b:
	Fn6994(m, h)
	a = m.M
	Fn6994(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ah == 0 {
		d = e
		goto a
	}
	N = m.G1
	Fn7181(m)
	a = m.M
	Fn7028(m, N+29050, 115, N+1830)
	a = m.M
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7044(m, l0)
	a = m.M
	O = d
h:
	m.G0 = i + 16
	return O
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
j:
	s = -1
	l = 0
k:
	t = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U <= t {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(V+l)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
m:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	if k == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	x = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, W, o, X)
	a = m.M
	if f == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
d:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = m.Env.PySequence_Contains(m, c, ab)
	a = m.M
	if G < 0 {
		g = c
		h = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if G == 1 {
		s = t
		l = l + 4
		goto k
	}
	ac = m.G11
	J = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < J {
		goto o
	}
	ad = m.G11
	*(*int32)(unsafe.Add(a, uint32(ad))) = J + 1
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = m.G11
	if 1073741823 < K {
		d = ae
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	af = m.G11
	if L != 0 {
		d = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ag = m.G11
	d = ag
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		d = D
		goto a
	}
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	d = F
	goto a
n:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto g
	}
	Y = m.G17
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_GivenExceptionMatches(m, z, Z)
	a = m.M
	if aa != 0 {
		goto p
	}
	g = 0
	h = b
	goto b
g:
	A = Fn7031(m, o)
	a = m.M
	if A != 0 {
		c = A
		goto d
	}
	g = 0
	h = b
	goto b
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
}
func Fn7234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[69])))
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
func Fn7399(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+4029 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[70])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 48 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+861268+l<<2+1492))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn7781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[71])))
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
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn7968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[72])))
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
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, k, Y, l, n, g, b, z, j, A, Z, aa, ab, B, ac, ad int32
	var C, D, o, ae, E, F, c, s, h, af, ag, G, ah, t, H, u int32
	var I, J, v, w, K, L, ai, aj, ak, N, O, P, Q, p, R, S int32
	var al, i, am, x, an, y, T, U, q, d, e, f, ao, V, r, W int32
	_ = ab
	X = m.G0
	k = X - 16
	m.G0 = k
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Y != 0 {
		W = 0
		goto h
	}
	l = 0
	if l2 == l {
		d = l
		e = l
		f = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 0
	b = m.Env.PyList_New(m, g)
	a = m.M
	if b != 0 {
		goto i
	}
	z = 0
	d = z
	e = g
	f = z
a:
	Fn8116(m, d)
	a = m.M
	Fn8116(m, f)
	a = m.M
	Fn8116(m, e)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ao == 0 {
		goto j
	}
	V = m.G1
	Fn8229(m)
	a = m.M
	Fn8134(m, V+29050, 167, V+986)
	a = m.M
j:
	r = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8146(m, l0)
	a = m.M
	W = r
h:
	m.G0 = k + 16
	return W
i:
	j = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if j == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(k))) = A + 99464
		Z = m.G35
		aa = *(*int32)(unsafe.Add(a, uint32(Z)))
		ab = m.Env.PyErr_Format(m, aa, A+5851, k)
		a = m.M
		d = b
		e = g
		f = 0
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = m.G37
	if B == ac {
		goto k
	}
	ad = m.G32
	if B != ad {
		goto l
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		D = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	D = 0
m:
	F = 0
	c = j
	s = D
n:
	h = F
o:
	if s != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G37
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af != ag {
		goto q
	}
	if G <= h {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ah+h<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		J = H
		v = t
		goto f
	}
	w = t
g:
	P = h + 1
	Q = w
r:
	p = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	if p == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i = m.Env.PyObject_Repr(m, al)
	a = m.M
	if i == 0 {
		d = b
		e = g
		f = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am <= x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(an+x<<2))) = i
	q = 0
e:
	if q == 0 {
		h = P
		goto o
	}
	d = b
	e = i
	f = c
	goto a
l:
	o = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if o == 0 {
		d = b
		e = g
		f = 0
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if E == 0 {
		d = b
		e = g
		f = o
		goto a
	}
	F = -1
	c = o
	s = E
	goto n
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		r = b
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		r = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = b
	goto c
p:
	K = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if K != 0 {
		P = h
		Q = K
		goto r
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto b
	}
	ai = m.G27
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn8157(m, L, aj)
	a = m.M
	if ak == 0 {
		d = b
		e = g
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto g
q:
	if G <= h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto g
	}
	J = I
	v = u
	goto f
s:
	y = m.Env.PyList_Append(m, b, i)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		q = y
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		q = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = y
	goto e
}
func Fn8271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[73])))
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
func Fn8322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn8620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[74])))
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
func Fn8672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn8718(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, R, l, n, c, o, p, S, q, r, d, s, t, T int32
	var u, v, e, w, x, U, y, z, f, A, B, V, C, D, g, E int32
	var F, W, G, H, h, I, J, X, K, L, i, N, O, Y, P, Q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		R = m.G5
		*(*int32)(unsafe.Add(a, uint32(R))) = k + 1
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		S = m.G5
		*(*int32)(unsafe.Add(a, uint32(S))) = p + 1
	}
	if c == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		T = m.G5
		*(*int32)(unsafe.Add(a, uint32(T))) = t + 1
	}
	if d == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		U = m.G5
		*(*int32)(unsafe.Add(a, uint32(U))) = x + 1
	}
	if e == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		V = m.G5
		*(*int32)(unsafe.Add(a, uint32(V))) = B + 1
	}
	if f == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		W = m.G5
		*(*int32)(unsafe.Add(a, uint32(W))) = F + 1
	}
	if g == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		X = m.G5
		*(*int32)(unsafe.Add(a, uint32(X))) = J + 1
	}
	if h == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		Y = m.G5
		*(*int32)(unsafe.Add(a, uint32(Y))) = O + 1
	}
	if i == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, i, J, e, n, K, L, N, o, p, q, r, s, t, u, O int32
	var v, P, w, Q, R, d, x, S, y, T, z, U, V, b, A, B int32
	var W, g, X, Y, Z, l, aa, ab, ac, ad, ae, af, ag, ah, C, D int32
	var c, E, F, h, G, j, k, H, f int32
	_ = N
	I = m.G0
	i = I - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if e != 0 {
		goto h
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 19251
	K = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, n+50000, i)
	a = m.M
	G = 0
i:
	j = G
	k = 0
d:
	Fn8603(m, j)
	a = m.M
	Fn8603(m, k)
	a = m.M
	H = m.G1
	Fn8637(m, H+57074, 176, H+2181)
	a = m.M
	f = 0
a:
	m.G0 = i + 16
	return f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
j:
	p = m.Env.PyObject_IsInstance(m, l1, e)
	a = m.M
	if p == -1 {
		G = e
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if p == 0 {
		goto k
	}
	s = m.G12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
		f = s
		goto a
	}
	u = m.G12
	*(*int32)(unsafe.Add(a, uint32(u))) = t + 1
	f = u
	goto a
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[75])))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, v)
	a = m.M
	d = Q
m:
	x = 0
	if d != 0 {
		goto n
	}
	j = 0
	k = x
	goto d
l:
	R = m.Env.PyObject_GetAttr(m, l1, v)
	a = m.M
	d = R
	goto m
n:
	S = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[76])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if z == 0 {
		goto o
	}
	U = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = U
p:
	if b == 0 {
		j = d
		k = x
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	W = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[77])))
	X = m.G5
	if g != X {
		goto q
	}
	Y = m.G5
	Z = m.G12
	if b != Y {
		goto b
	}
	c = Z
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
o:
	V = m.Env.PyObject_GetAttr(m, d, y)
	a = m.M
	b = V
	goto p
b:
	D = m.Env.PyObject_RichCompare(m, b, g, int32(2))
	a = m.M
	if D != 0 {
		c = D
		goto c
	}
	j = 0
	k = b
	goto d
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = m.G23
	if l == aa {
		goto b
	}
	ab = m.G24
	if l != ab {
		goto r
	}
	ac = m.G12
	if b == g {
		c = ac
		goto c
	}
	goto b
r:
	ad = m.G25
	if l != ad {
		goto b
	}
	ae = m.G12
	if b == g {
		c = ae
		goto c
	}
	af = m.G11
	ag = m.G12
	ah = m.Env.PyUnicode_Equal(m, b, g)
	a = m.M
	if ah != 0 {
		goto s
	}
	C = af
t:
	c = C
	goto c
s:
	C = ag
	goto t
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, k, l, q, n, F, G, e, h, H, I, J, i int32
	var r, c, s, d, j, K, L, N, t, u, O, v, P, w, Q, R int32
	var o, x, y, z, A, f, B, C, g int32
	var S int64
	_, _ = J, N
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 97489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104795
	K = m.G13
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+104387, b)
	a = m.M
a:
	z = m.G1
	Fn8637(m, z+97370, 287, z+2181)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	if c == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn8603(m, d)
	a = m.M
	A = m.G1
	Fn8637(m, A+97370, 287, A+2181)
	a = m.M
	f = s
	goto f
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[76])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	o = Q
m:
	if o == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = o
	goto f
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
c:
	s = 0
	d = Fn8812(m, c, 1, s)
	a = m.M
	if d != 0 {
		goto k
	}
	goto g
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto c
e:
	n = 0
	F = m.G1
	G = Fn8768(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, F+97489, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < n {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 97489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	H = m.G13
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104387, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	R = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	o = R
	goto m
}
func Fn8884(m *base.Module) int32 {
	a := m.M
	var C, b, e, D, E, F, i, j, G, k, c, H, I, J, K, L int32
	var N, O, P, Q, R, l, f, S, n, o, T, p, q, r, U, s int32
	var d, V, W, X, Y, t, g, Z, aa, u, v, ab, w, ac, ad, x int32
	var y, ae, z, h, af, ag, A, B int32
	var ah, ai, aj int64
	C = m.G0
	b = C - 48
	m.G0 = b
	e = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	i = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	l = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = l
	if l == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	ah = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	p = m.G5
	q = m.Env.PySlice_New(m, T, p, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	ai = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	aj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	t = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))) = w
	if w == 0 {
		goto a
	}
	ac = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[108]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113]))) = A
	if A != 0 {
		B = 0
		goto b
	}
a:
	B = -1
b:
	m.G0 = b + 48
	return B
}
func Fn8895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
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
func Fn8945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G29
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50285)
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+47067)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G13
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37524)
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
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+91861, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37476)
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
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, C, b, D, f, q, k, r, l, E, F, n, G, H, I, g int32
	var J, K, L, o, s, c, t, N, O, P, u, v, w, d, h, x int32
	var y, i, Q, R, S, j, z, A, B, e int32
	var T int64
	_, _ = L, S
	p = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	D = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == p {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	q = l1 + l2<<2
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 9677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	Q = m.G13
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+104387, b)
	a = m.M
a:
	B = m.G1
	Fn8910(m, B+9506, 536, B+1306)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	t = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	O = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	P = m.Env.PyDict_SetItem(m, c, N, O)
	a = m.M
	if -1 < P {
		d = c
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	w = m.G1
	Fn8910(m, w+9506, 539, w+1306)
	a = m.M
	d = 0
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		e = d
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = d
	goto b
f:
	if l2 != 1 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto d
g:
	n = 0
	G = m.G1
	H = Fn9038(m, l3, q, b+64, n, b+76, l2, f, G+9677, n)
	a = m.M
	if H < n {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 9677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104795
	J = m.G13
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, g+104387, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	l = 0
	E = m.G1
	F = Fn9038(m, l3, q, b+64, l, b+76, l2, f, E+9677, l)
	a = m.M
	if l <= F {
		goto d
	}
	goto c
	goto c
}
func Fn9093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, f, q, k, r, l, F, G, n, H, I, J, g int32
	var K, L, N, o, s, c, t, O, P, Q, u, R, S, T, v, w int32
	var x, d, h, y, z, i, U, V, W, j, A, B, C, e int32
	var X int64
	_, _ = N, W
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	q = l1 + l2<<2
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 9677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+104387, b)
	a = m.M
a:
	C = m.G1
	Fn8910(m, C+9554, 546, C+1306)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	t = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	P = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	Q = m.Env.PyDict_SetItem(m, c, O, P)
	a = m.M
	if Q < 0 {
		goto j
	}
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	T = m.Env.PyDict_SetItem(m, c, R, S)
	a = m.M
	if -1 < T {
		d = c
		goto k
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	x = m.G1
	Fn8910(m, x+9554, 549, x+1306)
	a = m.M
	d = 0
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		e = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		e = d
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = d
	goto b
f:
	if l2 != 1 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto d
g:
	n = 0
	H = m.G1
	I = Fn9038(m, l3, q, b+64, n, b+76, l2, f, H+9677, n)
	a = m.M
	if I < n {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 9677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104795
	K = m.G13
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+104387, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	l = 0
	F = m.G1
	G = Fn9038(m, l3, q, b+64, l, b+76, l2, f, F+9677, l)
	a = m.M
	if l <= G {
		goto d
	}
	goto c
	goto c
}
func Fn9220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[119])))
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
