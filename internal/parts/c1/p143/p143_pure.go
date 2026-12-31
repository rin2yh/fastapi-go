//go:build !arm64 && !amd64

package p143

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p142"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 74367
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
	N = c + 29262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, c+106450, b)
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
	Fn780(m, Q+74340, 1080, Q+2244)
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
	U = Fn927(m, l3, l1+l2<<2, b+56, s, b+72, l2, p, T+74367, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 74367
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 107070
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, f+106450, b+32)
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
	N = c + 107070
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
func Fn1793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[36])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[37])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[38])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[41])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[42])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[42])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[43])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn2476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[45])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[82])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 57949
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
	C = 57977
	goto q
f:
	Fn7040(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[84])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[85])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn7033(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[86])))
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
	m.Env.PyErr_SetString(m, Z, X+68036)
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
	Fn7008(m, S+94558, d, S+808)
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
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[87])))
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
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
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
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[91])))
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
	m.Env.PyErr_SetString(m, Z, X+68036)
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
	Fn7008(m, S+94558, d, S+808)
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
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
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
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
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
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[91])))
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
	m.Env.PyErr_SetString(m, Z, X+68036)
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
	Fn7008(m, S+94558, d, S+808)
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
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[93])))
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
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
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
	w = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[91])))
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[94])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[95])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 57949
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
	C = 57977
	goto q
f:
	Fn7187(m, l1, l2, l3, 0)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[96])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[97])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn7180(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[98])))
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[100])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 57949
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
	C = 57977
	goto q
f:
	Fn7343(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[101])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[102])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn7336(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[105])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 57949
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
	C = 57977
	goto q
f:
	Fn7488(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[106])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[107])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn7481(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[108])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[114])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn8742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, d, e, t, f, g, u, v, w, h, x, i, j int32
	var y, z, k, l, A, n, B, o, C, p, D, E, F, G, H, I int32
	var J, K, L, N, O, b int32
	_ = L
	q = m.G0
	c = q - 16
	m.G0 = c
	r = m.G5
	if l0 == r {
		goto e
	}
	s = m.G5
	if l1 == s {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(e) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = t * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto h
	}
	b = l0
a:
	m.G0 = c + 16
	return b
e:
	N = m.G5
	O = m.Env.PyNumber_Subtract(m, N, l1)
	a = m.M
	b = O
	goto a
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto b
	}
	A = m.G39
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if A != n {
		b = n
		goto a
	}
	B = m.G39
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < o {
		goto b
	}
	C = m.G39
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	if p != 0 {
		goto b
	}
	D = m.G39
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, I+106850, c)
	a = m.M
	b = 0
	goto a
d:
	x = m.G27
	i = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto c
	}
	y = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = y
	goto a
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w&1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = m.Env.PyLong_FromSsize_t(m, u*(1-d&3)-f)
	a = m.M
	b = v
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
}
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn9144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 40821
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
	N = c + 29262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, c+106450, b)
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
	Fn8855(m, Q+40756, 943, Q+1770)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = Fn9145(m, l0, ad, h)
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
	U = Fn9016(m, l3, l1+l2<<2, b+56, q, b+72, l2, n, T+40821, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 40821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107070
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, e+106450, b+32)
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
	N = c + 107070
	goto r
}
func Fn9192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn9447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn9538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn9700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn9838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn9929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn10296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn10477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn10696(m *base.Module) int32 {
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
func Fn11100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[177])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[178])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn11198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[179])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[179])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[180])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn11265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[181])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[181])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[182])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[183])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[183])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[184])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn11472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[185])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[185])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[186])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn11586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[187])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[188])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn11667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[189])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[190])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn11785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[191])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[192])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn12352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[193])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[194])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
func Fn12468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[195])))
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[195])))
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
	m.Env.PyErr_SetString(m, af, ad+53042)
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
	m.Env.PyErr_SetString(m, at, ar+53042)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[196])))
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
	m.Env.PyErr_SetString(m, aE, aC+53042)
	a = m.M
	return 0
}
