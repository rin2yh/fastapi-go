//go:build !arm64 && !amd64

package p144

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p143"
	"unsafe"
)

func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, p, q, x, r, y, s, T, U, z, V, e, A int32
	var t, W, f, X, Y, Z, g, B, C, h, D, u, v, E, aa, i int32
	var F, j, ab, k, l, G, H, n, I, J, c, ac, K, L, N, ad int32
	var ae, af, o, O, P, Q, d int32
	var ag int64
	_, _, _ = Z, ac, af
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ag = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 75126
	ac = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = c + 7868
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if l2 < 1 {
		goto o
	}
	L = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 < 1 {
		goto q
	}
	N = c + 29282
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, c+107209, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	Q = m.G1
	Fn780(m, Q+75099, 1080, Q+2244)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = Fn1073(m, ab, j)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		d = k
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = k
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		d = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = k
	goto b
g:
	switch l2 + -1 {
	case 0:
		u = 0
		goto j
	case 1:
		goto s
	default:
		goto l
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	s = 0
	T = m.G1
	U = Fn927(m, l3, l1+l2<<2, b+56, s, b+72, l2, p, T+75126, s)
	a = m.M
	if U < s {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		t = z
		goto t
	}
	V = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	t = e
t:
	if l2 != 0 {
		j = t
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W != 0 {
		j = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 75126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 107829
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, f+107209, b+32)
	a = m.M
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	goto h
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	if u != 0 {
		j = u
		goto c
	}
	aa = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = i
	goto c
s:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	u = h
	goto j
m:
	K = c + 8549
	goto n
o:
	L = 1
	goto p
q:
	N = c + 107829
	goto r
}
func Fn1182(m *base.Module) int32 {
	a := m.M
	var S, b, i, T, j, k, l, U, n, o, p, V, q, r, s, W int32
	var t, u, v, X, w, x, y, Y, z, A, B, Z, C, c, aa, ab int32
	var D, d, ac, ad, E, e, ae, af, F, G, H, I, ag, J, K, ah int32
	var f, ai, aj, L, ak, g, al, am, N, an, h, O, ao, ap, P, aq int32
	var ar, Q, R int32
	var as int64
	S = m.G0
	b = S - 16
	m.G0 = b
	i = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	j = m.G5
	k = m.Env.PySlice_New(m, T, j, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	n = m.G5
	o = m.Env.PySlice_New(m, U, n, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	q = m.G5
	r = m.Env.PySlice_New(m, q, V, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	t = m.G5
	u = m.Env.PySlice_New(m, t, W, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	w = m.G5
	x = m.Env.PySlice_New(m, w, X, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	z = m.G5
	A = m.Env.PySlice_New(m, z, Y, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	C = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15]))) = C
	if C == 0 {
		goto a
	}
	c = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	D = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = D
	if D == 0 {
		goto a
	}
	d = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	E = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = E
	if E == 0 {
		goto a
	}
	e = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	F = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	I = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[25]))) = I
	if I == 0 {
		goto a
	}
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	J = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = as
	K = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26]))) = K
	if K == 0 {
		goto a
	}
	ah = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	L = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = L
	if L == 0 {
		goto a
	}
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	g = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	N = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = N
	if N == 0 {
		goto a
	}
	an = m.G1
	h = m.G5
	O = m.Env.PySlice_New(m, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[33]))) = O
	if O == 0 {
		goto a
	}
	ao = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = m.G1
	P = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[34]))) = P
	if P == 0 {
		goto a
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = m.G1
	Q = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[35]))) = Q
	if Q != 0 {
		R = 0
		goto b
	}
a:
	R = -1
b:
	m.G0 = b + 16
	return R
}
func Fn1320(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 724872
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+724872)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+67674, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = T | 768
	u = m.Env.PyType_Ready(m, d+724872)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+67713, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[41])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[42])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn2767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, L, b, N, o, p, t, q, O, P, e, h, Q, R, S, i int32
	var u, d, T, v, U, w, V, j, W, X, Y, x, y, Z, c, z int32
	var A, aa, ab, f, B, r, C, D, E, k, l, F, G, H, g, I int32
	var J, K, n int32
	var ac int64
	_, _ = S, Y
	s = 0
	L = m.G0
	b = L - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	N = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == s {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 21216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107829
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, j+107209, b)
	a = m.M
a:
	K = m.G1
	Fn2591(m, K+21194, 530, K+2886)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ab, b+56, int32(-2147483647), A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto e
	}
	r = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		D = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto e
	}
	D = C
m:
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if f == 0 {
		goto b
	}
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto n
	}
	if 1073741823 < l {
		g = k
		goto f
	}
	F = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		g = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = k
f:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		n = g
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto d
o:
	Z = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = Z
	goto i
p:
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
c:
	T = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if w == 0 {
		goto o
	}
	V = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = V
	goto i
g:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	d = i
	goto c
h:
	q = 0
	O = m.G1
	P = Fn2694(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, O+21216, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P < q {
		goto p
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 21216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107829
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, h+107209, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
b:
	H = m.G1
	Fn2591(m, H+21194, 535, H+2886)
	a = m.M
	g = 0
	goto f
n:
	if 1073741823 < l {
		goto b
	}
	G = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn2848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[46])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[47])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[48])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[48])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn3260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[52])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn3796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[56])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[56])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[57])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn4045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn4163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[60])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[61])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn4342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[62])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn4495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[64])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[64])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[65])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn5078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[67])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[68])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[69])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn5416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[70])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[71])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn5544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[72])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[73])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn5718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[74])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[75])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn5978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[76])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[77])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn6102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[78])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[79])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn6236(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, O, e, P, p, Q, q, j, R, S, k, r, T, U, V int32
	var W, c, s, t, X, u, v, Y, w, Z, x, f, aa, ab, y, ac int32
	var ad, z, ae, d, af, A, B, ag, C, ah, D, g, ai, aj, E, F int32
	var ak, al, am, an, l, G, ao, ap, aq, ar, H, h, as, I, n, at int32
	var au, J, av, aw, ax, ay, i, az, K, aA, aB, L, N int32
	b = m.Env.PyTuple_New(m, int32(16))
	a = m.M
	if b == 0 {
		goto a
	}
	o = 1073741824
	O = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	if e < o {
		goto e
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	j = e
b:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(S)+8))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		c = j
		s = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c = U
	s = W
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = 1073741824
	if c < t {
		goto g
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	v = c
h:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	f = v
c:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = m.G26
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < y {
		goto i
	}
	ac = m.G26
	*(*int32)(unsafe.Add(a, uint32(ac))) = y + 1
i:
	ad = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	z = 1073741824
	ae = m.G14
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d < z {
		goto j
	}
	af = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	B = d
k:
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	g = B
d:
	ai = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	if 1073741823 < f {
		F = f
		goto l
	}
	aj = m.G5
	E = f + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	F = E
l:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	if 1073741823 < g {
		goto m
	}
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(al))) = g + 1
m:
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		H = l
		h = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = ar
	h = ap
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	if 1073741823 < h {
		n = h
		goto o
	}
	as = m.G5
	I = h + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = I
	n = I
o:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = m.G14
	J = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < J {
		goto p
	}
	av = m.G14
	*(*int32)(unsafe.Add(a, uint32(av))) = J + 1
p:
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	if 1073741823 < n {
		goto q
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = n + 1
q:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b
	az = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < K {
		goto r
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = K + 1
r:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aB
	return i
a:
	Fn6160(m, b)
	a = m.M
	L = 0
	Fn6160(m, L)
	a = m.M
	N = m.G1
	Fn6255(m, N+88589, 435, N+2714)
	a = m.M
	return L
e:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 1
	if e == 1073741823 {
		j = o
		goto b
	}
	Q = m.G5
	q = e + 2
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	j = q
	goto b
s:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(w))) = c + 2
	if 1073741821 < c {
		f = 1073741824
		goto c
	}
	Z = m.G5
	x = c + 3
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	f = x
	goto c
g:
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = c + 1
	if c != 1073741823 {
		goto s
	}
	v = t
	goto h
t:
	C = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = d + 2
	if 1073741821 < d {
		g = 1073741824
		goto d
	}
	ah = m.G14
	D = d + 3
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	g = D
	goto d
j:
	A = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(A))) = d + 1
	if d != 1073741823 {
		goto t
	}
	B = z
	goto k
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[80])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[80])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[81])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn7027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aq, b, o, C, D, p, c, E, d, F, e, G, ar, g, i int32
	var j, H, I, J, K, L, N, as, at, u, O, v, P, w, Q, k int32
	var R, S, T, au, U, x, V, W, y, X, av, Y, z, Z, aw, l int32
	var aa, ax, ay, ab, ac, az, aA, aB, aC, aD, A, ad, ae, af, n, ag int32
	var aE, q, ah, ai, h, aF, aj, aG, f, ak, al, am, an, aH, r, s int32
	var ao, ap, t int32
	B = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == B {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == E {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
g:
	ar = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	if d != g {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != d {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		T = j
		goto h
	}
	f = j
a:
	if e == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aH = Fn7028(m, l0, f, l1, 0)
	a = m.M
	r = aH
	s = f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		t = r
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		t = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
f:
	m.G0 = b + 16
	return t
j:
	aj = 0
	aG = Fn7028(m, l0, aj, l1, aj)
	a = m.M
	t = aG
	goto f
b:
	aF = Fn7028(m, l0, h, l1, 0)
	a = m.M
	r = aF
	s = h
	goto v
k:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ab == ac {
		goto l
	}
	az = m.Env.PyType_IsSubtype(m, ab, ac)
	a = m.M
	if az != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7036(m, p, aA, aB, aC)
	a = m.M
	goto j
w:
	U = 1
	if i == g {
		l = U
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if x == 0 {
		goto x
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if W < 1 {
		l = V
		goto c
	}
	y = x + 16
	X = W
y:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == g {
		goto z
	}
	Y = X + -1
	if Y == 0 {
		l = V
		goto c
	}
	y = y + 4
	X = Y
	goto y
s:
	au = Fn7041(m, d, g)
	a = m.M
	if au != 0 {
		goto k
	}
	Fn7036(m, p, d, c, e)
	a = m.M
	goto j
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = T
	goto a
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if as&4 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at < 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O < 1073741824 {
		w = u
		Q = O
		goto m
	}
	k = u
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = k
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = k
		goto a
	}
	T = k
	goto h
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
	k = w
	goto n
A:
	v = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		k = v
		goto n
	}
	w = v
	Q = P
	goto m
o:
	if aa == 0 {
		f = c
		goto a
	}
	goto k
c:
	aa = l
	goto o
x:
	z = i
B:
	if z == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if Z != g {
		z = Z
		goto B
	}
	l = U
	goto c
z:
	aa = 1
	goto o
C:
	aw = m.G23
	l = base.B2i32(g == aw)
	goto c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6989(m, aD)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aE
D:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = n
	goto b
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, ap, aq, B, ar, as, at, au, C, c, D, av, d, aw, ax int32
	var ay, az, E, aA, F, p, G, q, r, H, I, s, J, aB, h, K int32
	var t, u, L, aC, N, v, f, aD, aE, aF, l, w, O, x, P, aG int32
	var Q, y, R, aH, S, i, z, aI, A, aJ, T, U, V, n, W, X int32
	var aK, Y, aL, Z, aM, aN, aO, aa, aP, aQ, aR, j, ab, ac, aS, ad int32
	var ae, o, af, ag, g, ah, ai, aT, aj, ak, al, k, am, an, e int32
	_ = aR
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	if ap == 0 {
		goto o
	}
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 58629
q:
	m.Env.PyErr_SetString(m, au, B+C)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	av = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if l1 == d {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if -1 < ax {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if ay&64 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < E {
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aA&64 == 0 {
		goto i
	}
	F = 1
	if l1 == d {
		h = F
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= G {
		goto u
	}
	K = 0
v:
	A = K
j:
	if A == 0 {
		goto w
	}
s:
	aJ = Fn7039(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == V {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if 0 <= aJ {
		goto f
	}
x:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	am = Fn7028(m, l0, k, b, k)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(k)
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 1 {
		goto y
	}
	e = an
	goto a
p:
	C = 58657
	goto q
f:
	Fn7040(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[82])))
	if Y != aL {
		goto z
	}
	Z = Fn7033(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	g = Z
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = g
	goto a
g:
	aI = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aI
	goto j
i:
	if E&67108864 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto B
	}
	z = 0
m:
	A = z
	goto j
b:
	K = h
	goto v
t:
	s = l1
C:
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if J != d {
		s = J
		goto C
	}
	h = F
	goto b
u:
	q = p + 16
	r = G + -1
E:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == d)
	if H == d {
		h = I
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto E
	}
	h = I
	goto b
D:
	aB = m.G23
	h = base.B2i32(d == aB)
	goto b
B:
	u = d + 16
	L = t
F:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == aC {
		goto G
	}
	N = L + -1
	if N != 0 {
		u = u + 4
		L = N
		goto F
	}
	v = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aF&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		i = l
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O < 1 {
		goto c
	}
	x = w + 16
	P = O
J:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG == f {
		i = l
		goto d
	}
	Q = P + -1
	if Q == 0 {
		goto c
	}
	x = x + 4
	P = Q
	goto J
G:
	z = 1
	goto m
d:
	z = i
	goto m
K:
	i = 0
	goto d
c:
	S = v + 1
	if S != t {
		v = S
		goto H
	}
	goto K
I:
	y = l1
L:
	if y == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != f {
		y = R
		goto L
	}
	i = l
	goto d
M:
	aH = m.G23
	if f == aH {
		i = l
		goto d
	}
	goto c
N:
	Fn7029(m, l0)
	a = m.M
	goto f
z:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[83])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn7033(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[84])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto O
	}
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ad)
	e = ad
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ae = 1
Q:
	o = Fn7012(m, j, b|4, ae+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		g = o
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		g = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	goto e
P:
	ae = 2
	goto Q
A:
	aj = 0
	ak = Fn7027(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = al
		goto a
	}
	Fn7031(m, ak, al, 0)
	a = m.M
	e = aj
	goto a
y:
	Fn7031(m, am, an, 0)
	a = m.M
	e = k
	goto a
}
func Fn7118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, e, V, i, W, q, X, Y, Z, aa, r, j, ab, s, ac, ad int32
	var b, f, t, ae, u, k, af, v, ag, ah, c, ai, w, aj, x, ak int32
	var al, g, y, z, am, an, l, A, B, C, D, E, F, h, G, ao int32
	var H, ap, aq, I, J, K, L, n, N, O, P, Q, R, d, o, ar int32
	var S, p, T int32
	U = m.G0
	e = U - 16
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if V != 0 {
		T = 0
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.G5
	if l2 == W {
		goto k
	}
	q = 142
	if l2 == 0 {
		d = q
		goto a
	}
	X = m.G1
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+68759)
	a = m.M
	d = q
a:
	o = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == o {
		p = o
		goto c
	}
	S = m.G1
	Fn7120(m)
	a = m.M
	Fn7008(m, S+95317, d, S+808)
	a = m.M
	p = o
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7020(m, l0)
	a = m.M
	T = p
j:
	m.G0 = e + 16
	return T
k:
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[85])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if s == 0 {
		goto l
	}
	ac = m.T0[s].(func(*base.Module, int32, int32) int32)(m, j, r)
	a = m.M
	b = ac
m:
	f = 143
	if b == 0 {
		d = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
n:
	ae = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if v == 0 {
		goto o
	}
	ag = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	c = ag
p:
	if c == 0 {
		goto d
	}
	ai = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if x == 0 {
		goto q
	}
	ak = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	g = ak
r:
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	l = m.Env.PyObject_VectorcallMethod(m, an, e+8, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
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
	if l == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	h = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		H = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = ao
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	I = m.Env.PyObject_VectorcallMethod(m, aq, e+8, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if I != 0 {
		p = I
		goto c
	}
	d = 144
	goto a
l:
	ad = m.Env.PyObject_GetAttr(m, j, r)
	a = m.M
	b = ad
	goto m
o:
	ah = m.Env.PyObject_GetAttr(m, k, u)
	a = m.M
	c = ah
	goto p
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	n = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		O = n
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto b
	}
	O = N
t:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if c == 0 {
		d = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = f
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = f
	goto a
q:
	al = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	g = al
	goto r
}
func Fn7124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, e, V, i, W, q, X, Y, Z, aa, r, j, ab, s, ac, ad int32
	var b, f, t, ae, u, k, af, v, ag, ah, c, ai, w, aj, x, ak int32
	var al, g, y, z, am, an, l, A, B, C, D, E, F, h, G, ao int32
	var H, ap, aq, I, J, K, L, n, N, O, P, Q, R, d, o, ar int32
	var S, p, T int32
	U = m.G0
	e = U - 16
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if V != 0 {
		T = 0
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.G5
	if l2 == W {
		goto k
	}
	q = 230
	if l2 == 0 {
		d = q
		goto a
	}
	X = m.G1
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+68759)
	a = m.M
	d = q
a:
	o = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == o {
		p = o
		goto c
	}
	S = m.G1
	Fn7120(m)
	a = m.M
	Fn7008(m, S+95317, d, S+808)
	a = m.M
	p = o
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7020(m, l0)
	a = m.M
	T = p
j:
	m.G0 = e + 16
	return T
k:
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[90])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if s == 0 {
		goto l
	}
	ac = m.T0[s].(func(*base.Module, int32, int32) int32)(m, j, r)
	a = m.M
	b = ac
m:
	f = 231
	if b == 0 {
		d = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
n:
	ae = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if v == 0 {
		goto o
	}
	ag = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	c = ag
p:
	if c == 0 {
		goto d
	}
	ai = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if x == 0 {
		goto q
	}
	ak = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	g = ak
r:
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	l = m.Env.PyObject_VectorcallMethod(m, an, e+8, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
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
	if l == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	h = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		H = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = ao
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	I = m.Env.PyObject_VectorcallMethod(m, aq, e+8, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if I != 0 {
		p = I
		goto c
	}
	d = 232
	goto a
l:
	ad = m.Env.PyObject_GetAttr(m, j, r)
	a = m.M
	b = ad
	goto m
o:
	ah = m.Env.PyObject_GetAttr(m, k, u)
	a = m.M
	c = ah
	goto p
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	n = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		O = n
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto b
	}
	O = N
t:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if c == 0 {
		d = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = f
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = f
	goto a
q:
	al = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	g = al
	goto r
}
func Fn7127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, e, V, i, W, q, X, Y, Z, aa, r, j, ab, s, ac, ad int32
	var b, f, t, ae, u, k, af, v, ag, ah, c, ai, w, aj, x, ak int32
	var al, g, y, z, am, an, l, A, B, C, D, E, F, h, G, ao int32
	var H, ap, aq, I, J, K, L, n, N, O, P, Q, R, d, o, ar int32
	var S, p, T int32
	U = m.G0
	e = U - 16
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if V != 0 {
		T = 0
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.G5
	if l2 == W {
		goto k
	}
	q = 318
	if l2 == 0 {
		d = q
		goto a
	}
	X = m.G1
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+68759)
	a = m.M
	d = q
a:
	o = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == o {
		p = o
		goto c
	}
	S = m.G1
	Fn7120(m)
	a = m.M
	Fn7008(m, S+95317, d, S+808)
	a = m.M
	p = o
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7020(m, l0)
	a = m.M
	T = p
j:
	m.G0 = e + 16
	return T
k:
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[91])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if s == 0 {
		goto l
	}
	ac = m.T0[s].(func(*base.Module, int32, int32) int32)(m, j, r)
	a = m.M
	b = ac
m:
	f = 319
	if b == 0 {
		d = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
n:
	ae = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if v == 0 {
		goto o
	}
	ag = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	c = ag
p:
	if c == 0 {
		goto d
	}
	ai = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if x == 0 {
		goto q
	}
	ak = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	g = ak
r:
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	l = m.Env.PyObject_VectorcallMethod(m, an, e+8, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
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
	if l == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	h = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		H = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = ao
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	I = m.Env.PyObject_VectorcallMethod(m, aq, e+8, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if I != 0 {
		p = I
		goto c
	}
	d = 320
	goto a
l:
	ad = m.Env.PyObject_GetAttr(m, j, r)
	a = m.M
	b = ad
	goto m
o:
	ah = m.Env.PyObject_GetAttr(m, k, u)
	a = m.M
	c = ah
	goto p
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	n = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		O = n
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto b
	}
	O = N
t:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if c == 0 {
		d = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = f
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = f
	goto a
q:
	al = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	g = al
	goto r
}
func Fn7159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[93])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn7174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aq, b, o, C, D, p, c, E, d, F, e, G, ar, g, i int32
	var j, H, I, J, K, L, N, as, at, u, O, v, P, w, Q, k int32
	var R, S, T, au, U, x, V, W, y, X, av, Y, z, Z, aw, l int32
	var aa, ax, ay, ab, ac, az, aA, aB, aC, aD, A, ad, ae, af, n, ag int32
	var aE, q, ah, ai, h, aF, aj, aG, f, ak, al, am, an, aH, r, s int32
	var ao, ap, t int32
	B = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == B {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == E {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
g:
	ar = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	if d != g {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != d {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		T = j
		goto h
	}
	f = j
a:
	if e == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aH = Fn7175(m, l0, f, l1, 0)
	a = m.M
	r = aH
	s = f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		t = r
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		t = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
f:
	m.G0 = b + 16
	return t
j:
	aj = 0
	aG = Fn7175(m, l0, aj, l1, aj)
	a = m.M
	t = aG
	goto f
b:
	aF = Fn7175(m, l0, h, l1, 0)
	a = m.M
	r = aF
	s = h
	goto v
k:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ab == ac {
		goto l
	}
	az = m.Env.PyType_IsSubtype(m, ab, ac)
	a = m.M
	if az != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7183(m, p, aA, aB, aC)
	a = m.M
	goto j
w:
	U = 1
	if i == g {
		l = U
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if x == 0 {
		goto x
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if W < 1 {
		l = V
		goto c
	}
	y = x + 16
	X = W
y:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == g {
		goto z
	}
	Y = X + -1
	if Y == 0 {
		l = V
		goto c
	}
	y = y + 4
	X = Y
	goto y
s:
	au = Fn7188(m, d, g)
	a = m.M
	if au != 0 {
		goto k
	}
	Fn7183(m, p, d, c, e)
	a = m.M
	goto j
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = T
	goto a
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if as&4 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at < 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O < 1073741824 {
		w = u
		Q = O
		goto m
	}
	k = u
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = k
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = k
		goto a
	}
	T = k
	goto h
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
	k = w
	goto n
A:
	v = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		k = v
		goto n
	}
	w = v
	Q = P
	goto m
o:
	if aa == 0 {
		f = c
		goto a
	}
	goto k
c:
	aa = l
	goto o
x:
	z = i
B:
	if z == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if Z != g {
		z = Z
		goto B
	}
	l = U
	goto c
z:
	aa = 1
	goto o
C:
	aw = m.G23
	l = base.B2i32(g == aw)
	goto c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7137(m, aD)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aE
D:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = n
	goto b
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, ap, aq, B, ar, as, at, au, C, c, D, av, d, aw, ax int32
	var ay, az, E, aA, F, p, G, q, r, H, I, s, J, aB, h, K int32
	var t, u, L, aC, N, v, f, aD, aE, aF, l, w, O, x, P, aG int32
	var Q, y, R, aH, S, i, z, aI, A, aJ, T, U, V, n, W, X int32
	var aK, Y, aL, Z, aM, aN, aO, aa, aP, aQ, aR, j, ab, ac, aS, ad int32
	var ae, o, af, ag, g, ah, ai, aT, aj, ak, al, k, am, an, e int32
	_ = aR
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	if ap == 0 {
		goto o
	}
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 58629
q:
	m.Env.PyErr_SetString(m, au, B+C)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	av = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if l1 == d {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if -1 < ax {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if ay&64 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < E {
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aA&64 == 0 {
		goto i
	}
	F = 1
	if l1 == d {
		h = F
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= G {
		goto u
	}
	K = 0
v:
	A = K
j:
	if A == 0 {
		goto w
	}
s:
	aJ = Fn7186(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == V {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if 0 <= aJ {
		goto f
	}
x:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	am = Fn7175(m, l0, k, b, k)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(k)
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 1 {
		goto y
	}
	e = an
	goto a
p:
	C = 58657
	goto q
f:
	Fn7187(m, l1, l2, l3, 0)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94])))
	if Y != aL {
		goto z
	}
	Z = Fn7180(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	g = Z
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = g
	goto a
g:
	aI = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aI
	goto j
i:
	if E&67108864 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto B
	}
	z = 0
m:
	A = z
	goto j
b:
	K = h
	goto v
t:
	s = l1
C:
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if J != d {
		s = J
		goto C
	}
	h = F
	goto b
u:
	q = p + 16
	r = G + -1
E:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == d)
	if H == d {
		h = I
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto E
	}
	h = I
	goto b
D:
	aB = m.G23
	h = base.B2i32(d == aB)
	goto b
B:
	u = d + 16
	L = t
F:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == aC {
		goto G
	}
	N = L + -1
	if N != 0 {
		u = u + 4
		L = N
		goto F
	}
	v = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aF&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		i = l
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O < 1 {
		goto c
	}
	x = w + 16
	P = O
J:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG == f {
		i = l
		goto d
	}
	Q = P + -1
	if Q == 0 {
		goto c
	}
	x = x + 4
	P = Q
	goto J
G:
	z = 1
	goto m
d:
	z = i
	goto m
K:
	i = 0
	goto d
c:
	S = v + 1
	if S != t {
		v = S
		goto H
	}
	goto K
I:
	y = l1
L:
	if y == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != f {
		y = R
		goto L
	}
	i = l
	goto d
M:
	aH = m.G23
	if f == aH {
		i = l
		goto d
	}
	goto c
N:
	Fn7176(m, l0)
	a = m.M
	goto f
z:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[95])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn7180(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[96])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto O
	}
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ad)
	e = ad
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ae = 1
Q:
	o = Fn7159(m, j, b|4, ae+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		g = o
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		g = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	goto e
P:
	ae = 2
	goto Q
A:
	aj = 0
	ak = Fn7174(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = al
		goto a
	}
	Fn7178(m, ak, al, 0)
	a = m.M
	e = aj
	goto a
y:
	Fn7178(m, am, an, 0)
	a = m.M
	e = k
	goto a
}
func Fn7310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[97])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[98])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn7330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aq, b, o, C, D, p, c, E, d, F, e, G, ar, g, i int32
	var j, H, I, J, K, L, N, as, at, u, O, v, P, w, Q, k int32
	var R, S, T, au, U, x, V, W, y, X, av, Y, z, Z, aw, l int32
	var aa, ax, ay, ab, ac, az, aA, aB, aC, aD, A, ad, ae, af, n, ag int32
	var aE, q, ah, ai, h, aF, aj, aG, f, ak, al, am, an, aH, r, s int32
	var ao, ap, t int32
	B = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == B {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == E {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
g:
	ar = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	if d != g {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != d {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		T = j
		goto h
	}
	f = j
a:
	if e == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aH = Fn7331(m, l0, f, l1, 0)
	a = m.M
	r = aH
	s = f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		t = r
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		t = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
f:
	m.G0 = b + 16
	return t
j:
	aj = 0
	aG = Fn7331(m, l0, aj, l1, aj)
	a = m.M
	t = aG
	goto f
b:
	aF = Fn7331(m, l0, h, l1, 0)
	a = m.M
	r = aF
	s = h
	goto v
k:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ab == ac {
		goto l
	}
	az = m.Env.PyType_IsSubtype(m, ab, ac)
	a = m.M
	if az != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7339(m, p, aA, aB, aC)
	a = m.M
	goto j
w:
	U = 1
	if i == g {
		l = U
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if x == 0 {
		goto x
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if W < 1 {
		l = V
		goto c
	}
	y = x + 16
	X = W
y:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == g {
		goto z
	}
	Y = X + -1
	if Y == 0 {
		l = V
		goto c
	}
	y = y + 4
	X = Y
	goto y
s:
	au = Fn7344(m, d, g)
	a = m.M
	if au != 0 {
		goto k
	}
	Fn7339(m, p, d, c, e)
	a = m.M
	goto j
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = T
	goto a
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if as&4 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at < 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O < 1073741824 {
		w = u
		Q = O
		goto m
	}
	k = u
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = k
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = k
		goto a
	}
	T = k
	goto h
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
	k = w
	goto n
A:
	v = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		k = v
		goto n
	}
	w = v
	Q = P
	goto m
o:
	if aa == 0 {
		f = c
		goto a
	}
	goto k
c:
	aa = l
	goto o
x:
	z = i
B:
	if z == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if Z != g {
		z = Z
		goto B
	}
	l = U
	goto c
z:
	aa = 1
	goto o
C:
	aw = m.G23
	l = base.B2i32(g == aw)
	goto c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7290(m, aD)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aE
D:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = n
	goto b
}
func Fn7336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, ap, aq, B, ar, as, at, au, C, c, D, av, d, aw, ax int32
	var ay, az, E, aA, F, p, G, q, r, H, I, s, J, aB, h, K int32
	var t, u, L, aC, N, v, f, aD, aE, aF, l, w, O, x, P, aG int32
	var Q, y, R, aH, S, i, z, aI, A, aJ, T, U, V, n, W, X int32
	var aK, Y, aL, Z, aM, aN, aO, aa, aP, aQ, aR, j, ab, ac, aS, ad int32
	var ae, o, af, ag, g, ah, ai, aT, aj, ak, al, k, am, an, e int32
	_ = aR
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	if ap == 0 {
		goto o
	}
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 58629
q:
	m.Env.PyErr_SetString(m, au, B+C)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	av = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if l1 == d {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if -1 < ax {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if ay&64 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < E {
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aA&64 == 0 {
		goto i
	}
	F = 1
	if l1 == d {
		h = F
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= G {
		goto u
	}
	K = 0
v:
	A = K
j:
	if A == 0 {
		goto w
	}
s:
	aJ = Fn7342(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == V {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if 0 <= aJ {
		goto f
	}
x:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	am = Fn7331(m, l0, k, b, k)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(k)
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 1 {
		goto y
	}
	e = an
	goto a
p:
	C = 58657
	goto q
f:
	Fn7343(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[99])))
	if Y != aL {
		goto z
	}
	Z = Fn7336(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	g = Z
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = g
	goto a
g:
	aI = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aI
	goto j
i:
	if E&67108864 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto B
	}
	z = 0
m:
	A = z
	goto j
b:
	K = h
	goto v
t:
	s = l1
C:
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if J != d {
		s = J
		goto C
	}
	h = F
	goto b
u:
	q = p + 16
	r = G + -1
E:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == d)
	if H == d {
		h = I
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto E
	}
	h = I
	goto b
D:
	aB = m.G23
	h = base.B2i32(d == aB)
	goto b
B:
	u = d + 16
	L = t
F:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == aC {
		goto G
	}
	N = L + -1
	if N != 0 {
		u = u + 4
		L = N
		goto F
	}
	v = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aF&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		i = l
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O < 1 {
		goto c
	}
	x = w + 16
	P = O
J:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG == f {
		i = l
		goto d
	}
	Q = P + -1
	if Q == 0 {
		goto c
	}
	x = x + 4
	P = Q
	goto J
G:
	z = 1
	goto m
d:
	z = i
	goto m
K:
	i = 0
	goto d
c:
	S = v + 1
	if S != t {
		v = S
		goto H
	}
	goto K
I:
	y = l1
L:
	if y == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != f {
		y = R
		goto L
	}
	i = l
	goto d
M:
	aH = m.G23
	if f == aH {
		i = l
		goto d
	}
	goto c
N:
	Fn7332(m, l0)
	a = m.M
	goto f
z:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[100])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn7336(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[101])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto O
	}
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ad)
	e = ad
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ae = 1
Q:
	o = Fn7310(m, j, b|4, ae+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		g = o
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		g = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	goto e
P:
	ae = 2
	goto Q
A:
	aj = 0
	ak = Fn7330(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = al
		goto a
	}
	Fn7334(m, ak, al, 0)
	a = m.M
	e = aj
	goto a
y:
	Fn7334(m, am, an, 0)
	a = m.M
	e = k
	goto a
}
func Fn7460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[102])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[102])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[103])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn7475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aq, b, o, C, D, p, c, E, d, F, e, G, ar, g, i int32
	var j, H, I, J, K, L, N, as, at, u, O, v, P, w, Q, k int32
	var R, S, T, au, U, x, V, W, y, X, av, Y, z, Z, aw, l int32
	var aa, ax, ay, ab, ac, az, aA, aB, aC, aD, A, ad, ae, af, n, ag int32
	var aE, q, ah, ai, h, aF, aj, aG, f, ak, al, am, an, aH, r, s int32
	var ao, ap, t int32
	B = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == B {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(p)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == E {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
g:
	ar = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	if d != g {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != d {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		T = j
		goto h
	}
	f = j
a:
	if e == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aH = Fn7476(m, l0, f, l1, 0)
	a = m.M
	r = aH
	s = f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		t = r
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		t = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
f:
	m.G0 = b + 16
	return t
j:
	aj = 0
	aG = Fn7476(m, l0, aj, l1, aj)
	a = m.M
	t = aG
	goto f
b:
	aF = Fn7476(m, l0, h, l1, 0)
	a = m.M
	r = aF
	s = h
	goto v
k:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ab == ac {
		goto l
	}
	az = m.Env.PyType_IsSubtype(m, ab, ac)
	a = m.M
	if az != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7484(m, p, aA, aB, aC)
	a = m.M
	goto j
w:
	U = 1
	if i == g {
		l = U
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if x == 0 {
		goto x
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if W < 1 {
		l = V
		goto c
	}
	y = x + 16
	X = W
y:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == g {
		goto z
	}
	Y = X + -1
	if Y == 0 {
		l = V
		goto c
	}
	y = y + 4
	X = Y
	goto y
s:
	au = Fn7489(m, d, g)
	a = m.M
	if au != 0 {
		goto k
	}
	Fn7484(m, p, d, c, e)
	a = m.M
	goto j
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = T
	goto a
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if as&4 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at < 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O < 1073741824 {
		w = u
		Q = O
		goto m
	}
	k = u
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = k
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = k
		goto a
	}
	T = k
	goto h
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
	k = w
	goto n
A:
	v = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		k = v
		goto n
	}
	w = v
	Q = P
	goto m
o:
	if aa == 0 {
		f = c
		goto a
	}
	goto k
c:
	aa = l
	goto o
x:
	z = i
B:
	if z == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if Z != g {
		z = Z
		goto B
	}
	l = U
	goto c
z:
	aa = 1
	goto o
C:
	aw = m.G23
	l = base.B2i32(g == aw)
	goto c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7442(m, aD)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = aE
D:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = n
	goto b
}
func Fn7481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, ap, aq, B, ar, as, at, au, C, c, D, av, d, aw, ax int32
	var ay, az, E, aA, F, p, G, q, r, H, I, s, J, aB, h, K int32
	var t, u, L, aC, N, v, f, aD, aE, aF, l, w, O, x, P, aG int32
	var Q, y, R, aH, S, i, z, aI, A, aJ, T, U, V, n, W, X int32
	var aK, Y, aL, Z, aM, aN, aO, aa, aP, aQ, aR, j, ab, ac, aS, ad int32
	var ae, o, af, ag, g, ah, ai, aT, aj, ak, al, k, am, an, e int32
	_ = aR
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	if ap == 0 {
		goto o
	}
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 58629
q:
	m.Env.PyErr_SetString(m, au, B+C)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	av = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if l1 == d {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if -1 < ax {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if ay&64 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < E {
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aA&64 == 0 {
		goto i
	}
	F = 1
	if l1 == d {
		h = F
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= G {
		goto u
	}
	K = 0
v:
	A = K
j:
	if A == 0 {
		goto w
	}
s:
	aJ = Fn7487(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == V {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if 0 <= aJ {
		goto f
	}
x:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	am = Fn7476(m, l0, k, b, k)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(k)
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 1 {
		goto y
	}
	e = an
	goto a
p:
	C = 58657
	goto q
f:
	Fn7488(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[104])))
	if Y != aL {
		goto z
	}
	Z = Fn7481(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	g = Z
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = g
	goto a
g:
	aI = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aI
	goto j
i:
	if E&67108864 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto B
	}
	z = 0
m:
	A = z
	goto j
b:
	K = h
	goto v
t:
	s = l1
C:
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if J != d {
		s = J
		goto C
	}
	h = F
	goto b
u:
	q = p + 16
	r = G + -1
E:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == d)
	if H == d {
		h = I
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto E
	}
	h = I
	goto b
D:
	aB = m.G23
	h = base.B2i32(d == aB)
	goto b
B:
	u = d + 16
	L = t
F:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == aC {
		goto G
	}
	N = L + -1
	if N != 0 {
		u = u + 4
		L = N
		goto F
	}
	v = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aF&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		i = l
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O < 1 {
		goto c
	}
	x = w + 16
	P = O
J:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG == f {
		i = l
		goto d
	}
	Q = P + -1
	if Q == 0 {
		goto c
	}
	x = x + 4
	P = Q
	goto J
G:
	z = 1
	goto m
d:
	z = i
	goto m
K:
	i = 0
	goto d
c:
	S = v + 1
	if S != t {
		v = S
		goto H
	}
	goto K
I:
	y = l1
L:
	if y == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != f {
		y = R
		goto L
	}
	i = l
	goto d
M:
	aH = m.G23
	if f == aH {
		i = l
		goto d
	}
	goto c
N:
	Fn7477(m, l0)
	a = m.M
	goto f
z:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[105])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn7481(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[106])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto O
	}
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ad)
	e = ad
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ae = 1
Q:
	o = Fn7460(m, j, b|4, ae+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		g = o
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		g = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	goto e
P:
	ae = 2
	goto Q
A:
	aj = 0
	ak = Fn7475(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = al
		goto a
	}
	Fn7479(m, ak, al, 0)
	a = m.M
	e = aj
	goto a
y:
	Fn7479(m, am, an, 0)
	a = m.M
	e = k
	goto a
}
func Fn7624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[107])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[108])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn7829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[110])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn8069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[111])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[111])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[112])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, T, b, j, U, V, q, W, X, Y, r, Z, k, aa, f, s int32
	var t, ab, ac, ad, u, v, c, ae, af, ag, ah, l, n, w, x, y int32
	var z, e, g, A, B, ai, aj, ak, C, h, D, E, F, G, H, I int32
	var J, K, i, L, N, O, al, am, an, o, P, Q, d, ao, R, ap int32
	var S int32
	_ = an
	p = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch U {
	case 0:
		goto k
	case 1:
		goto l
	default:
		S = p
	}
m:
	m.G0 = b + 32
	return S
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = ap
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8177(m, l0)
	a = m.M
	goto f
a:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ao == 0 {
		goto b
	}
	R = m.G1
	Fn8396(m)
	a = m.M
	Fn8166(m, R+43392, d, R+1010)
	a = m.M
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.G32
	if ag == ah {
		goto o
	}
	e = 0
	g = c
	A = b + 20
	B = -2147483646
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	C = 0
	h = Fn8159(m, g, A, B, C)
	a = m.M
	if e == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	H = 515
	if h == 0 {
		d = H
		goto a
	}
	I = Fn8395(m, l0, h, b+28)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if I == 1 {
		goto q
	}
	if I != 0 {
		d = H
		goto a
	}
	goto b
l:
	if l2 != 0 {
		goto r
	}
	d = 515
	goto a
k:
	V = m.G5
	if l2 == V {
		goto s
	}
	q = 514
	if l2 == 0 {
		d = q
		goto a
	}
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+68759)
	a = m.M
	d = q
	goto a
s:
	r = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, Z, k, aa)
	a = m.M
	if f == 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	c = f
	goto c
t:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto i
	}
	ab = m.G20
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_GivenExceptionMatches(m, t, ac)
	a = m.M
	if ad != 0 {
		goto u
	}
	d = 515
	goto a
i:
	u = Fn8169(m, k)
	a = m.M
	if u != 0 {
		c = u
		goto c
	}
	d = 515
	goto a
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
r:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
n:
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 50821
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, O+68169, b)
	a = m.M
	o = 515
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		d = o
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		d = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto a
o:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
x:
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
	e = n
	g = l
	A = b + 16
	B = 3
	goto p
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[115])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[116])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn8624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[117])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[118])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[119])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[120])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn9203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, u, S, n, o, v, p, w, q, T, U, x, V, y, W int32
	var z, r, X, e, Y, Z, aa, f, A, B, g, C, s, t, D, ab int32
	var E, ac, F, h, ad, i, j, G, H, k, I, J, c, ae, K, L int32
	var N, af, ag, ah, l, O, P, Q, d int32
	var ai int64
	_, _, _ = aa, ae, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 40925
	ae = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	K = c + 7868
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if l2 < 1 {
		goto o
	}
	L = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 < 1 {
		goto q
	}
	N = c + 29282
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, c+107209, b)
	a = m.M
a:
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
	Fn8914(m, Q+40860, 943, Q+1770)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = Fn9204(m, l0, ad, h)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		d = i
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = i
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		d = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = i
	goto b
g:
	switch l2 + -1 {
	case 0:
		s = 0
		goto j
	case 1:
		goto s
	default:
		goto l
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
h:
	q = 0
	T = m.G1
	U = Fn9075(m, l3, l1+l2<<2, b+56, q, b+72, l2, n, T+40925, q)
	a = m.M
	if U < q {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x != 0 {
		r = x
		goto t
	}
	V = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < y {
		goto u
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = y + 1
u:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	r = z
t:
	if l2 != 0 {
		h = r
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 40925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107829
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, e+107209, b+32)
	a = m.M
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if s != 0 {
		h = s
		goto c
	}
	ab = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < E {
		goto y
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = E + 1
y:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	h = F
	goto c
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	s = g
	goto j
m:
	K = c + 8549
	goto n
o:
	L = 1
	goto p
q:
	N = c + 107829
	goto r
}
func Fn9251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[123])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[124])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn9506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[125])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[126])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn9597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[127])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[127])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[128])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn9759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[129])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[129])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[130])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[131])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[131])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[132])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn9988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[133])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[134])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn10355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[135])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[135])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[136])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn10536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[137])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[137])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[138])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn10755(m *base.Module) int32 {
	a := m.M
	var O, b, i, P, j, k, Q, l, c, R, S, T, n, o, U, p int32
	var q, V, r, s, W, t, u, v, w, X, x, y, Y, z, A, Z int32
	var B, d, aa, C, e, ab, ac, D, f, ad, ae, E, g, af, ag, F int32
	var h, ah, ai, G, aj, ak, H, I, al, J, K, am, L, N int32
	var an, ao int64
	O = m.G0
	b = O - 16
	m.G0 = b
	i = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142]))) = l
	if l == 0 {
		goto a
	}
	c = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ao = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	C = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171]))) = G
	if G == 0 {
		goto a
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = m.G1
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[172]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176]))) = L
	if L != 0 {
		N = 0
		goto b
	}
a:
	N = -1
b:
	m.G0 = b + 16
	return N
}
func Fn11013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, N, b, O, s, t, x, u, P, Q, d, i, R, S, T, j int32
	var y, c, U, z, V, A, W, k, X, Y, Z, B, C, aa, l, e int32
	var ab, D, ac, E, ad, ae, f, v, af, F, ag, G, ah, ai, n, g int32
	var o, p, H, I, q, r, J, K, L, h int32
	var aj int64
	_, _ = T, Z
	w = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	O = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == w {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 3977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107829
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+107209, b)
	a = m.M
a:
	L = m.G1
	Fn10794(m, L+3947, 295, L+3421)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	e = 0
	if l == e {
		o = e
		p = e
		goto c
	}
	ab = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if E == 0 {
		goto j
	}
	ad = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	f = ad
k:
	v = 0
	if f == v {
		o = v
		p = v
		goto c
	}
	af = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if G == 0 {
		goto l
	}
	ah = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	n = ah
m:
	if n != 0 {
		goto n
	}
	o = f
	p = 0
c:
	Fn10751(m, l)
	a = m.M
	Fn10751(m, o)
	a = m.M
	Fn10751(m, p)
	a = m.M
	H = m.G1
	Fn10794(m, H+3947, 296, H+3421)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		h = e
		goto b
	}
	q = I
	r = e
o:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		h = r
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		h = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
	goto b
p:
	aa = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	l = aa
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
	U = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if A == 0 {
		goto p
	}
	W = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	l = W
	goto g
e:
	if l2 != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = j
	goto d
f:
	u = 0
	P = m.G1
	Q = Fn10983(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, P+3977, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < u {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 3977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107829
	R = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+107209, b+32)
	a = m.M
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	q = c
	r = g
	goto o
j:
	ae = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	f = ae
	goto k
l:
	ai = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	n = ai
	goto m
n:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g != 0 {
		goto t
	}
	o = f
	p = n
	goto c
}
func Fn11127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, f, v, o, aa, ab, ac, g, q, ad, ae, af, ag, r, h, s int32
	var t, w, ah, ai, aj, x, y, z, A, B, k, C, ak, u, al, n int32
	var D, E, am, an, ao, F, e, ap, G, aq, H, ar, as, b, I, J int32
	var c, at, K, au, L, av, aw, N, ax, ay, az, aA, O, p, P, Q int32
	var R, S, T, i, j, U, l, V, W, X, Y, d int32
	_ = ac
	Z = m.G0
	f = Z - 32
	m.G0 = f
	if l2 < 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l2
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 20763
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o + 29282
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, o+107209, f)
	a = m.M
	d = v
a:
	m.G0 = f + 32
	return d
l:
	if l3 == 0 {
		goto e
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < g {
		d = g
		goto a
	}
	if q == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		r = q
		goto m
	}
	af = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if af == 0 {
		d = g
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = ag
m:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = g
		goto a
	}
	if r < 1 {
		k = h
		goto c
	}
	s = l1 + l2<<2
	t = l3 + 16
	w = r
n:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = m.Env.PyDict_SetItem(m, h, ah, ai)
	a = m.M
	if aj <= -1 {
		goto o
	}
	x = 4
	y = w + -1
	if y == 0 {
		k = h
		goto c
	}
	s = s + x
	t = t + x
	w = y
	goto n
f:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = X
	goto a
c:
	C = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, ak, u, al)
	a = m.M
	if n == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		e = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	e = n
g:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto q
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	b = ar
r:
	if b != 0 {
		goto s
	}
	i = e
	j = 0
b:
	Fn10751(m, i)
	a = m.M
	Fn10751(m, j)
	a = m.M
	U = m.G1
	Fn10794(m, U+20744, 1081, U+3421)
	a = m.M
	l = 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		d = l
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		d = l
		goto a
	}
	X = l
	Y = k
	goto f
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		k = B
		goto c
	}
	d = 0
	goto a
o:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		d = g
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A == 0 {
		X = g
		Y = h
		goto f
	}
	d = g
	goto a
h:
	T = 0
	i = T
	j = T
	goto b
p:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto t
	}
	am = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, E, an)
	a = m.M
	if ao == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	F = Fn10801(m, u)
	a = m.M
	if F == 0 {
		goto h
	}
	e = F
	goto g
q:
	as = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	b = as
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	c = m.Env.PyDict_Copy(m, k)
	a = m.M
	if c == 0 {
		i = 0
		j = b
		goto b
	}
	at = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[181])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(au)+64))
	if L == 0 {
		goto u
	}
	av = m.G1
	aw = m.Env.Py_EnterRecursiveCall(m, av+14230)
	a = m.M
	if aw != 0 {
		i = c
		j = b
		goto b
	}
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, b, K, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		p = N
		goto j
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		i = c
		j = b
		goto b
	}
	ay = m.G1
	az = m.G24
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+53462)
	a = m.M
	i = c
	j = b
	goto b
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		l = p
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		l = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = p
	goto d
u:
	O = m.Env.PyObject_Call(m, b, K, c)
	a = m.M
	if O == 0 {
		i = c
		j = b
		goto b
	}
	p = O
	goto j
}
func Fn11159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[182])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[182])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[183])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn11257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[184])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[184])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[185])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn11324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[186])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[186])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[187])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn11417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[188])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[188])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[189])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn11531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[190])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[190])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[191])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn11645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 3
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[192])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[192])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[193])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn11726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[194])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[194])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[195])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn11844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[196])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[196])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[197])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn12411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[198])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[198])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[199])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
func Fn12527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, T, U, g, j, k, s, t, l, u, v, V, w, W, n int32
	var x, X, y, z, A, Y, B, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var e, c, ah, o, p, D, E, q, F, G, ai, H, aj, r, I, ak int32
	var J, K, al, L, am, an, ao, ap, N, aq, ar, as, at, b, f, au int32
	var av, O, P, aw, ax, Q, R, ay, az, aA, S, aB, aC, aD, aE, aF int32
	var h int32
	i = l2 & 2147483647
	if i != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G22
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[200])))
	if d == T {
		goto b
	}
	if d == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j != 0 {
		goto g
	}
	k = d
h:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if s != g {
		k = s
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z&4 == 0 {
		b = d
		f = g
		goto a
	}
	A = 0
	if z&32 != 0 {
		B = A
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+14230)
	a = m.M
	if ab != 0 {
		h = A
		goto d
	}
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if C != 0 {
		h = C
		goto d
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto k
	}
	return 0
d:
	return h
a:
	if b != f {
		goto l
	}
	O = 24
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if P == 0 {
		goto e
	}
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return aw
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[200])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G22
	if c == ah {
		goto c
	}
	if c == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if o != 0 {
		goto n
	}
	p = c
o:
	if p == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != e {
		p = D
		goto o
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K&8 == 0 {
		b = c
		f = e
		goto a
	}
	if K&32 != 0 {
		L = 0
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = al
q:
	am = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G1
	ap = m.Env.Py_EnterRecursiveCall(m, ao+14230)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G23
	if g == W {
		goto b
	}
	n = d
s:
	if n == 0 {
		b = d
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+128))
	X = m.G22
	if x != X {
		n = x
		goto s
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t < 1 {
		b = d
		f = g
		goto a
	}
	l = j + 16
	u = t
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == g {
		goto b
	}
	V = m.G22
	if v == V {
		goto b
	}
	w = u + -1
	if w == 0 {
		b = d
		f = g
		goto a
	}
	l = l + 4
	u = w
	goto t
k:
	ad = m.G1
	ae = m.G24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+53462)
	a = m.M
	return 0
p:
	aj = m.G23
	if e == aj {
		goto c
	}
	r = c
u:
	if r == 0 {
		b = c
		f = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ak = m.G22
	if I != ak {
		r = I
		goto u
	}
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E < 1 {
		b = c
		f = e
		goto a
	}
	q = o + 16
	F = E
v:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto c
	}
	ai = m.G22
	if G == ai {
		goto c
	}
	H = F + -1
	if H == 0 {
		b = c
		f = e
		goto a
	}
	q = q + 4
	F = H
	goto v
r:
	N = m.T0[am].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if N != 0 {
		h = N
		goto d
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq != 0 {
		return 0
	}
	ar = m.G1
	as = m.G24
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+53462)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[201])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto x
	}
	ay = m.Env.PyObject_Call(m, l0, Q, int32(0))
	a = m.M
	return ay
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if au&8 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = av
	goto m
w:
	aF = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	h = aF
	goto d
x:
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+14230)
	a = m.M
	if aA != 0 {
		return 0
	}
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		h = S
		goto d
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		return 0
	}
	aC = m.G1
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+53462)
	a = m.M
	return 0
}
