//go:build !arm64 && !amd64

package p142

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p141"
	"math"
	"unsafe"
)

func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, r, Q, k, l, s, n, t, R, S, u, T, v, U, w int32
	var o, V, e, W, X, Y, f, x, y, g, z, p, h, A, Z, B int32
	var aa, C, q, ab, d, i, ac, ad, D, E, F, G, H, c, ae, I int32
	var J, K, af, ag, ah, j, L, N, O int32
	var ai int64
	_, _, _ = Y, ae, ah
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ai = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 106189
	ae = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto n
	}
	I = c + 6745
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l2 < 1 {
		goto p
	}
	J = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if l2 < 1 {
		goto r
	}
	K = c + 27635
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, c+124861, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	O = m.G1
	Fn609(m, O+106176, 213, O+1887)
	a = m.M
d:
	m.G0 = b + 80
	return 0
j:
	ac = m.G44
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn656(m, ad)
	a = m.M
	D = m.G1
	Fn609(m, D+106176, 220, D+1887)
	a = m.M
	if d == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = ab
	i = q
	goto j
g:
	switch l2 + -1 {
	case 0:
		p = 0
		goto k
	case 1:
		goto t
	default:
		goto m
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
h:
	R = m.G1
	S = Fn649(m, l3, l1+l2<<2, b+56, b+72, l2, k, R+106189)
	a = m.M
	if S < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u != 0 {
		o = u
		goto u
	}
	T = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < v {
		goto v
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = v + 1
v:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	o = w
u:
	if l2 != 0 {
		q = o
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		q = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 106189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, e+124861, b+32)
	a = m.M
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	goto h
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto i
k:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if p != 0 {
		d = h
		i = p
		goto j
	}
	Z = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < B {
		goto z
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = B + 1
z:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	q = C
	goto f
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	p = g
	goto k
n:
	I = c + 7219
	goto o
p:
	J = 1
	goto q
r:
	K = c + 125320
	goto s
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn692(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[8])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[11])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn1399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+962068+D<<2)+1092))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[18])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+962068+Z<<2)+1092))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn1503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+963492+D<<2)+1312))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+963492+Z<<2)+1312))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn1588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, d, k, s, t, Z, aa, ab, u, ac, ad, ae, v, af, l, ag int32
	var g, w, x, ah, ai, aj, y, e, ak, z, al, A, am, an, b, i int32
	var B, ao, ap, aq, n, o, C, D, E, F, f, h, G, H, ar, I int32
	var j, J, K, L, N, O, P, Q, R, S, p, T, U, as, at, au int32
	var q, V, W, c, X, r int32
	_, _ = ab, au
	Y = m.G0
	d = Y - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s != 0 {
		goto j
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 44049
	Z = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, t+62705, d)
	a = m.M
	c = 1005
a:
	X = m.G1
	Fn1491(m, X+45249, c, X+4270)
	a = m.M
	r = 0
c:
	m.G0 = d + 32
	return r
j:
	u = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	ae = m.Env.PyDict_SetItem(m, ac, ad, s)
	a = m.M
	if !(0 <= ae) {
		c = 1005
		goto a
	}
	v = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, af, l, ag)
	a = m.M
	if g == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	e = g
d:
	ak = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if A == 0 {
		goto l
	}
	am = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	b = am
m:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto n
	}
	if 1073741823 < i {
		goto e
	}
	B = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G12
	if ap == aq {
		goto p
	}
	f = 0
	h = b
	G = d + 28
	H = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ar
	I = 0
	j = Fn1483(m, h, G, H, I)
	a = m.M
	if f == I {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if j != 0 {
		goto r
	}
	c = 1008
	goto a
k:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto g
	}
	ah = m.G22
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, x, ai)
	a = m.M
	if aj != 0 {
		goto s
	}
	c = 1008
	goto a
g:
	y = Fn1493(m, l)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	c = 1008
	goto a
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
l:
	an = m.Env.PyObject_GetAttr(m, e, z)
	a = m.M
	b = an
	goto m
o:
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U + 44049
	as = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, U+62705, d+16)
	a = m.M
	q = 1008
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		c = q
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = q
	goto a
n:
	p = 1008
	if 1073741823 < i {
		c = p
		goto a
	}
	T = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = p
	goto a
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
t:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
u:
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
	f = o
	h = n
	G = d + 24
	H = 2
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		r = Q
		goto c
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	r = S
	goto c
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[26])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[27])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[28])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[29])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[30])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[31])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, r, Q, k, l, s, n, t, R, S, u, T, v, U, w int32
	var o, V, e, W, X, Y, f, x, y, g, z, p, q, A, Z, B int32
	var aa, C, c, ab, D, ac, h, E, F, G, ad, H, ae, af, d, ag int32
	var I, J, K, ah, ai, aj, i, L, N, O, j int32
	var ak int64
	_, _, _ = Y, ag, aj
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ak = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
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
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 69528
	ag = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	I = d + 6745
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l2 < 1 {
		goto o
	}
	J = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if l2 < 1 {
		goto q
	}
	K = d + 27635
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, d+124861, b)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	O = m.G1
	Fn2451(m, O+69498, 63, O+3214)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
b:
	ab = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < D {
		goto s
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = D + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = m.G5
	if 1073741823 < G {
		j = ad
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ae = m.G5
	if H != 0 {
		j = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = m.G5
	j = af
	goto e
g:
	switch l2 + -1 {
	case 0:
		p = 0
		goto j
	case 1:
		goto t
	default:
		goto l
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
h:
	R = m.G1
	S = Fn2537(m, l3, l1+l2<<2, b+56, b+72, l2, k, R+69528)
	a = m.M
	if S < 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u != 0 {
		o = u
		goto u
	}
	T = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < v {
		goto v
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = v + 1
v:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	o = w
u:
	if l2 != 0 {
		c = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 69528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, e+124861, b+32)
	a = m.M
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	goto h
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	if p != 0 {
		c = p
		goto b
	}
	Z = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < B {
		goto z
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = B + 1
z:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	c = C
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	p = g
	goto j
m:
	I = d + 7219
	goto n
o:
	J = 1
	goto p
q:
	K = d + 125320
	goto r
}
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, r, Q, k, l, s, n, t, R, S, u, T, v, U, w int32
	var o, V, e, W, X, Y, f, x, y, g, z, p, q, A, Z, B int32
	var aa, C, c, ab, D, ac, h, E, F, G, ad, H, ae, af, d, ag int32
	var I, J, K, ah, ai, aj, i, L, N, O, j int32
	var ak int64
	_, _, _ = Y, ag, aj
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ak = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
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
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 69528
	ag = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto m
	}
	I = d + 6745
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l2 < 1 {
		goto o
	}
	J = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if l2 < 1 {
		goto q
	}
	K = d + 27635
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, d+124861, b)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	O = m.G1
	Fn2451(m, O+69452, 538, O+3214)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
b:
	ab = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < D {
		goto s
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = D + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = m.G5
	if 1073741823 < G {
		j = ad
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ae = m.G5
	if H != 0 {
		j = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = m.G5
	j = af
	goto e
g:
	switch l2 + -1 {
	case 0:
		p = 0
		goto j
	case 1:
		goto t
	default:
		goto l
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
h:
	R = m.G1
	S = Fn2537(m, l3, l1+l2<<2, b+56, b+72, l2, k, R+69528)
	a = m.M
	if S < 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u != 0 {
		o = u
		goto u
	}
	T = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < v {
		goto v
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = v + 1
v:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	o = w
u:
	if l2 != 0 {
		c = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 69528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, e+124861, b+32)
	a = m.M
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	goto h
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	if p != 0 {
		c = p
		goto b
	}
	Z = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < B {
		goto z
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = B + 1
z:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	c = C
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	p = g
	goto j
m:
	I = d + 7219
	goto n
o:
	J = 1
	goto p
q:
	K = d + 125320
	goto r
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, O, b, P, p, q, u, Q, R, d, i, S, T, U, j, v int32
	var f, V, w, W, x, X, k, Y, Z, aa, y, z, ab, e, g, ac int32
	var l, ad, ae, af, A, c, B, C, D, ag, ah, ai, E, F, G, H int32
	var r, s, I, J, n, o, K, L, N, h int32
	var aj int64
	_, _ = U, aa
	t = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	P = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == t {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125320
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124861, b)
	a = m.M
a:
	N = m.G1
	Fn2451(m, N+98689, 581, N+3214)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	g = 0
	if e == g {
		r = g
		s = g
		goto g
	}
	ac = m.G1
	l = m.Env.PyObject_Repr(m, e)
	a = m.M
	if l == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = m.G27
	if ae == af {
		c = l
		goto m
	}
	A = Fn2612(m, l, ad)
	a = m.M
	if A == 0 {
		goto h
	}
	c = A
m:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	D = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = Fn2441(m, b+64, 3, ai+18, E<<25>>31+int32(uint32(E)>>2)&7)
	a = m.M
	if F != 0 {
		goto n
	}
	r = c
	s = 0
g:
	Fn2428(m, s)
	a = m.M
	Fn2428(m, r)
	a = m.M
	I = m.G1
	Fn2451(m, I+98689, 582, I+3214)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		h = g
		goto b
	}
	n = J
	o = g
o:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		h = o
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		h = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
	goto b
p:
	ab = m.Env.PyObject_GetAttr(m, f, w)
	a = m.M
	e = ab
	goto f
q:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	V = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if x == 0 {
		goto p
	}
	X = m.T0[x].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	e = X
	goto f
d:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	f = j
	goto c
e:
	Q = m.G1
	R = Fn2537(m, l3, l1+l2<<2, b+64, b+60, l2, p, Q+99445)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R < 0 {
		goto q
	}
	if l2 != 0 {
		f = d
		goto c
	}
	if d != 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	S = m.G15
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, i+124861, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto e
h:
	r = 0
	s = e
	goto g
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	n = f
	o = F
	goto o
}
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn2853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[44])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn3441(m *base.Module) int32 {
	a := m.M
	var y, b, k, z, l, A, n, B, C, D, E, F, G, e, H, o int32
	var I, p, J, K, L, N, O, P, f, Q, q, R, r, S, T, U int32
	var V, W, X, g, Y, s, Z, t, aa, ab, ac, ad, ae, af, h, ag int32
	var u, ah, v, ai, aj, ak, al, am, an, i, ao, w, ap, x, aq, ar int32
	var as, at, au, av, c, j, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = A, F, I, O, R, W, Z, ae, ah, am, ap, au
	y = m.G0
	b = y - 96
	m.G0 = b
	k = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	A = m.Env.PyObject_GetOptionalAttr(m, z, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = n
		H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
		I = m.Env.PyObject_GetOptionalAttr(m, H, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = p
			Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
			q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
			R = m.Env.PyObject_GetOptionalAttr(m, Q, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))) = r
				Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
				s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
				Z = m.Env.PyObject_GetOptionalAttr(m, Y, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))) = t
					ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
					u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
					ah = m.Env.PyObject_GetOptionalAttr(m, ag, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59]))) = v
						ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
						w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
						ap = m.Env.PyObject_GetOptionalAttr(m, ao, w, b+92)
						a = m.M
						x = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if x != 0 {
							c = m.G1
							j = m.G16
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = x
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = c + 980296
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = c + 979936
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = c + 979708
							d = 0
						} else {
							aq = m.Env.PyErr_Occurred(m)
							a = m.M
							if aq != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
								ar = m.G1
								as = m.G11
								at = *(*int32)(unsafe.Add(a, uint32(as)))
								au = m.Env.PyErr_Format(m, at, ar+71504, b+80)
								a = m.M
							}
							av = m.G1
							*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[64]))) = 0
							d = -1
						}
					} else {
						ai = m.Env.PyErr_Occurred(m)
						a = m.M
						if ai != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							aj = m.G1
							ak = m.G11
							al = *(*int32)(unsafe.Add(a, uint32(ak)))
							am = m.Env.PyErr_Format(m, al, aj+71504, b+64)
							a = m.M
						}
						an = m.G1
						*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[59]))) = 0
						d = -1
					}
				} else {
					aa = m.Env.PyErr_Occurred(m)
					a = m.M
					if aa != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ab = m.G1
						ac = m.G11
						ad = *(*int32)(unsafe.Add(a, uint32(ac)))
						ae = m.Env.PyErr_Format(m, ad, ab+71504, b+48)
						a = m.M
					}
					af = m.G1
					*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[57]))) = 0
					d = -1
				}
			} else {
				S = m.Env.PyErr_Occurred(m)
				a = m.M
				if S != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					T = m.G1
					U = m.G11
					V = *(*int32)(unsafe.Add(a, uint32(U)))
					W = m.Env.PyErr_Format(m, V, T+71504, b+32)
					a = m.M
				}
				X = m.G1
				*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55]))) = 0
				d = -1
			}
		} else {
			J = m.Env.PyErr_Occurred(m)
			a = m.M
			if J != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				K = m.G1
				L = m.G11
				N = *(*int32)(unsafe.Add(a, uint32(L)))
				O = m.Env.PyErr_Format(m, N, K+71504, b+16)
				a = m.M
			}
			P = m.G1
			*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53]))) = 0
			d = -1
		}
	} else {
		B = m.Env.PyErr_Occurred(m)
		a = m.M
		if B != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			C = m.G1
			D = m.G11
			E = *(*int32)(unsafe.Add(a, uint32(D)))
			F = m.Env.PyErr_Format(m, E, C+71504, b)
			a = m.M
		}
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn3614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, R, b, S, t, u, z, v, T, U, e, i, V, W, X, j int32
	var A, d, Y, B, Z, C, aa, k, ab, ac, ad, D, E, ae, l, f int32
	var af, F, ag, G, ah, ai, c, w, aj, ak, H, I, J, al, n, x int32
	var K, g, o, p, q, L, N, r, s, O, P, Q, h int32
	var am int64
	_, _ = X, ad
	y = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == y {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125320
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+124861, b)
	a = m.M
a:
	Q = m.G1
	Fn3457(m, Q+105945, 187, Q+4472)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	f = 0
	if l == f {
		p = f
		q = f
		goto c
	}
	af = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[70])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if G == 0 {
		goto l
	}
	ah = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	c = ah
m:
	w = 0
	if c == w {
		p = w
		q = w
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G13
	if aj != ak {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto o
	}
	g = c
d:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto p
	}
	p = g
	q = 0
c:
	Fn3438(m, l)
	a = m.M
	Fn3438(m, q)
	a = m.M
	Fn3438(m, p)
	a = m.M
	L = m.G1
	Fn3457(m, L+105945, 188, L+4472)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		h = f
		goto b
	}
	r = N
	s = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		h = s
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		h = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto b
r:
	ae = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	l = ae
	goto h
s:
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
	Y = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[69])))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if C == 0 {
		goto r
	}
	aa = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	l = aa
	goto h
f:
	if l2 != 1 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	d = j
	goto e
g:
	v = 0
	T = m.G1
	U = Fn3584(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, T+106073, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U < v {
		goto s
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+124861, b+32)
	a = m.M
	goto a
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	r = d
	s = o
	goto q
l:
	ai = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	c = ai
	goto m
i:
	if 1073741823 < x {
		g = n
		goto d
	}
	K = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		g = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = n
	goto d
n:
	J = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if J != 0 {
		goto v
	}
	p = 0
	q = c
	goto c
o:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	n = c
	x = I
	goto i
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	n = J
	x = al
	goto i
}
func Fn3820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[71])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[71])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[72])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[73])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+981220+D<<2)+788))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[73])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[73]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+981220+Z<<2)+788))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn4109(m *base.Module) int32 {
	a := m.M
	var A, b, k, B, l, C, n, D, E, F, G, H, I, e, J, o int32
	var K, p, L, N, O, P, Q, R, f, S, q, T, r, U, V, W int32
	var X, Y, Z, g, aa, s, ab, t, ac, ad, ae, af, ag, ah, h, ai int32
	var u, aj, v, w, ak, al, am, an, ao, i, ap, x, aq, y, ar, as int32
	var at, au, av, aw, c, ax, j, z, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, H, K, Q, T, Y, ab, ag, aj, ao, aq, av
	A = m.G0
	b = A - 96
	m.G0 = b
	k = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = n
		J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
		K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = p
			S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
			q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
			T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = r
				aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
				s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
				ab = m.Env.PyObject_GetOptionalAttr(m, aa, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82]))) = t
					ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
					u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
					aj = m.Env.PyObject_GetOptionalAttr(m, ai, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84]))) = v
						ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
						x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
						aq = m.Env.PyObject_GetOptionalAttr(m, ap, x, b+92)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if y != 0 {
							c = m.G1
							ax = m.G14
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = ax
							j = m.G16
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = y
							z = c + 986896
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = c + 987200
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = z
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = c + 986448
							d = 0
						} else {
							ar = m.Env.PyErr_Occurred(m)
							a = m.M
							if ar != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								as = m.G1
								at = m.G11
								au = *(*int32)(unsafe.Add(a, uint32(at)))
								av = m.Env.PyErr_Format(m, au, as+71504, b+80)
								a = m.M
							}
							aw = m.G1
							*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90]))) = 0
							d = -1
						}
					} else {
						w = -1
						ak = m.Env.PyErr_Occurred(m)
						a = m.M
						if ak != 0 {
							d = w
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							al = m.G1
							am = m.G11
							an = *(*int32)(unsafe.Add(a, uint32(am)))
							ao = m.Env.PyErr_Format(m, an, al+71504, b+64)
							a = m.M
							d = w
						}
					}
				} else {
					ac = m.Env.PyErr_Occurred(m)
					a = m.M
					if ac != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ad = m.G1
						ae = m.G11
						af = *(*int32)(unsafe.Add(a, uint32(ae)))
						ag = m.Env.PyErr_Format(m, af, ad+71504, b+48)
						a = m.M
					}
					ah = m.G1
					*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[82]))) = 0
					d = -1
				}
			} else {
				U = m.Env.PyErr_Occurred(m)
				a = m.M
				if U != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					V = m.G1
					W = m.G11
					X = *(*int32)(unsafe.Add(a, uint32(W)))
					Y = m.Env.PyErr_Format(m, X, V+71504, b+32)
					a = m.M
				}
				Z = m.G1
				*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[80]))) = 0
				d = -1
			}
		} else {
			L = m.Env.PyErr_Occurred(m)
			a = m.M
			if L != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				N = m.G1
				O = m.G11
				P = *(*int32)(unsafe.Add(a, uint32(O)))
				Q = m.Env.PyErr_Format(m, P, N+71504, b+16)
				a = m.M
			}
			R = m.G1
			*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78]))) = 0
			d = -1
		}
	} else {
		D = m.Env.PyErr_Occurred(m)
		a = m.M
		if D != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			E = m.G1
			F = m.G11
			G = *(*int32)(unsafe.Add(a, uint32(F)))
			H = m.Env.PyErr_Format(m, G, E+71504, b)
			a = m.M
		}
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn4130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[95])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[96])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, B, al, C, D, f, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, i, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, g, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[97])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 20 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97]))) = D
	f = *(*int32)(unsafe.Add(a, uint32(C+983748+D<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	am = m.Env.PyObject_Init(m, f, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + h
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	i = m.Env.PyTuple_New(m, h)
	a = m.M
	if i != 0 {
		goto o
	}
	k = 0
b:
	if h < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = i + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[97])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 20 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[97]))) = Z
	g = *(*int32)(unsafe.Add(a, uint32(Y+983748+Z<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(g))) = ai
	aB = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	j = g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn4364(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn4444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[101])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[101])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[102])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn4659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[103])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[104])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[105])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+990852+D<<2)+476))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[105])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+990852+Z<<2)+476))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[107])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = m.G23
	U = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[108])))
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
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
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
	e = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[108])))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 1 {
		b = c
		f = e
		goto a
	}
	ah = m.G23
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
	ap = m.Env.Py_EnterRecursiveCall(m, ao+12782)
	a = m.M
	if ap == 0 {
		goto r
	}
	return 0
i:
	W = m.G24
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
	X = m.G23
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
	V = m.G23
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
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
	return 0
p:
	aj = m.G24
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
	ak = m.G23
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
	ai = m.G23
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
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+51519)
	a = m.M
	return 0
e:
	if i != 0 {
		goto w
	}
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[109])))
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
	aA = m.Env.Py_EnterRecursiveCall(m, az+12782)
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
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+51519)
	a = m.M
	return 0
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	if h != v {
		goto f
	}
	j = 24
g:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto d
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
h:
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
		goto i
	}
	e = 0
a:
	m.G0 = c + 16
	return e
c:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
e:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto c
	}
	e = 0
	goto a
d:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto h
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto g
i:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto j
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if !(H <= -1) {
		e = b
		goto a
	}
j:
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
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, g, c, ac, ad, p, ae, af, ag, e, x, ah, ai, aj, y, ak int32
	var al, z, A, i, am, B, C, D, an, ao, j, b, h, f, ap, aq int32
	var E, ar, q, F, r, G, H, s, t, I, J, as, at, au, K, L int32
	var N, O, P, u, Q, k, R, S, av, T, U, aw, ax, ay, az, V int32
	var v, W, aA, X, l, Y, Z, d, n, aB, aa, o, w int32
	_, _ = aj, ay
	ab = m.G0
	g = ab - 32
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ac {
	case 0:
		goto l
	case 1:
		goto m
	default:
		w = 0
	}
g:
	m.G0 = g + 32
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6557(m, l0)
	a = m.M
	w = o
	goto g
a:
	Fn6522(m, d)
	a = m.M
	n = 0
	Fn6522(m, n)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aB == n {
		o = n
		goto b
	}
	aa = m.G1
	Fn6678(m)
	a = m.M
	Fn6546(m, aa+35888, 162, aa+2985)
	a = m.M
	o = n
	goto b
c:
	f = j
n:
	if h != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G14
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != aq {
		goto p
	}
	if E <= f {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ar+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F < 1073741824 {
		H = F
		s = q
		goto h
	}
	t = q
i:
	u = f + 1
	Q = t
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	if k == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if T != 0 {
		goto r
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U + 18334
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, U+62705, g+16)
	a = m.M
	d = b
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	if l2 == D {
		d = C
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = ao
	b = C
	h = an
	goto c
l:
	ad = m.G5
	if l2 == ad {
		goto s
	}
	p = 0
	if l2 == p {
		d = p
		goto a
	}
	ae = m.G1
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.Env.PyErr_SetString(m, ag, ae+36591)
	a = m.M
	d = p
	goto a
s:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = x + 117444
		ah = m.G41
		ai = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = m.Env.PyErr_Format(m, ai, x+9038, g)
		a = m.M
		d = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G14
	if y == ak {
		goto t
	}
	al = m.G13
	if y != al {
		goto u
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z <= 1073741823 {
		goto v
	}
	j = 0
	b = e
	h = 0
	goto c
u:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto w
	}
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	A = 0
	j = A
	b = e
	h = A
	goto c
w:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(am)+112))
	if B == 0 {
		d = i
		goto a
	}
	j = -1
	b = i
	h = B
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		X = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = aA
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	w = X
	goto g
d:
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
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		o = N
		goto b
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	o = P
	goto b
o:
	I = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		u = f
		Q = I
		goto q
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto d
	}
	as = m.G25
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = Fn6568(m, J, at)
	a = m.M
	if au == 0 {
		d = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	t = s
	goto i
p:
	if E <= f {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		t = r
		goto i
	}
	H = G
	s = r
	goto h
r:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = m.Env.PySequence_Contains(m, T, az)
	a = m.M
	if V < 0 {
		d = b
		goto a
	}
	if V != 0 {
		f = u
		goto n
	}
	goto j
	goto j
}
func Fn6794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+1013588+D<<2)+724))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[114])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[114]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+1013588+Z<<2)+724))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn7253(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, i, C, D, E, F, p, d, G, H, I, J, K int32
	var L, N, O, P, Q, q, f, R, S, T, U, V, W, X, Y, r int32
	var h, Z, aa, ab, ac, ad, ae, af, s, e, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, t, j, aq, ar, as, at, au, av, u, g, aw, ax int32
	var ay, az, aA, aB, aC, aD, v, w, x, l, y, n, z, A, k int32
	var aE, aF int64
	B = m.G0
	b = B - 64
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = o
		goto b
	}
	i = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(aF, int64(32))
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	p = Fn7264(m, b+28, b+32, D, E, F, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	q = Fn7264(m, b+24, b+32, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	r = Fn7264(m, b+20, b+32, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	s = Fn7264(m, b+16, b+32, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	t = Fn7264(m, b+12, b+32, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	u = Fn7264(m, b+8, b+32, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	v = Fn7264(m, b+4, b+32, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 64
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[156])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[156]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+1020724+D<<2)+1408))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[156])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[156]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+1020724+Z<<2)+1408))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn8102(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn8105(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, f, ai, B, aj, C, D, g, ak, q, al, E, c, am, r int32
	var F, an, d, G, H, l, I, n, o, J, ao, K, ap, aq, ar, s int32
	var L, N, t, u, O, as, P, Q, h, R, at, v, w, x, S, au int32
	var T, y, U, av, V, W, aw, ax, X, ay, Y, Z, i, az, z, aA int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	_, _, _, _ = ak, am, an, az
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[157])))
	if B < 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 12 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+1026756+D<<2)+908))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ak = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	am = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	an = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	ao = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	K = 4
	ap = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ar
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	at = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if at == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = au
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = av
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	aw = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if aw != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	ax = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[157])))
	if X < 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 12 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[157]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+1026756+Z<<2)+908))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn8975(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn8978(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn9502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G14
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G21
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43151, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn9599(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G13
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn9600(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G16
	if d != ai {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn9600(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G35
	if d != am {
		goto t
	}
	an = m.G35
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn9601(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn9600(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn9863(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn9867(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn9984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, f, ak, B, al, C, D, g, am, q, an, E, c, ao, r int32
	var F, ap, d, G, H, l, I, n, o, J, aq, K, ar, as, at, s int32
	var L, N, t, u, O, au, P, Q, h, R, av, v, w, x, S, aw int32
	var T, y, U, ax, V, W, ay, az, X, aA, Y, Z, i, aB, z, aC int32
	var aa, j, ab, ac, k, A, ad, p, ae, af, ag, e int32
	var ah, ai int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto j
	}
i:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[158])))
	if B < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 16 {
		goto d
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158]))) = D
	g = *(*int32)(unsafe.Add(a, uint32(C+1048852+D<<2)+436))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	am = m.Env.PyObject_Init(m, g, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-f {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if E == q {
		e = q
		goto a
	}
	e = E
	goto a
k:
	r = c + f
	if r < 6 {
		d = b
		goto e
	}
	F = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	e = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	G = c & 3
	if uint32(c) < 4 {
		L = 0
		goto l
	}
	H = 0
	l = H
	I = H
m:
	n = d + l
	o = l1 + l
	J = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+J)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	K = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+K))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = I + K
	if c&2147483644 != s {
		l = l + J
		I = s
		goto m
	}
	if G == 0 {
		goto f
	}
	L = s
l:
	N = L << 2
	t = d + N
	u = N + l1 + 16
	O = G
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	P = 4
	Q = O + -1
	if Q != 0 {
		t = t + P
		u = u + P
		O = Q
		goto n
	}
f:
	h = m.Env.PyTuple_New(m, f)
	a = m.M
	if h != 0 {
		goto o
	}
	k = 0
b:
	if f < 1 {
		goto p
	}
	A = d + c<<2
	ad = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ag = ad + 1
	if ag < r {
		A = A + 4
		ad = ag
		goto q
	}
p:
	if d == b {
		e = k
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	e = k
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == R {
		goto r
	}
	v = h + 16
	w = d + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		T = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		V = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	W = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + W
		w = w + W
		goto s
	}
r:
	az = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[158])))
	if X < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 16 {
		goto g
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[158]))) = Z
	i = *(*int32)(unsafe.Add(a, uint32(Y+1048852+Z<<2)+436))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = ai
	aB = m.Env.PyObject_Init(m, i, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	j = i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		k = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto b
g:
	z = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if aa == z {
		j = z
		goto h
	}
	j = aa
	goto h
}
func Fn10068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G14
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G21
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43151, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn10186(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G13
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn10187(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G16
	if d != ai {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn10187(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G35
	if d != am {
		goto t
	}
	an = m.G35
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn10188(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn10187(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn10196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, N, b, p, l, q, O, P, c, Q, r, R, s, n, S, T int32
	var t, U, V, W, X, u, Y, Z, aa, d, ab, v, ac, w, ad, x int32
	var g, ae, af, ag, y, z, h, A, B, i, C, D, E, e, ah, F int32
	var ai, G, H, j, I, J, aj, k, K, ak, L, al, am, f int32
	var an, ao int64
	_ = ag
	o = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	p = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	if l3 == o {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l <= -1 {
		goto a
	}
	if l == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	q = 0
	O = m.G1
	P = Fn10181(m, l3, l1+l2<<2, b+32, b+48, q, l, O+37064)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if P < q {
		goto l
	}
	if c != 0 {
		n = c
		goto m
	}
	Q = m.G17
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < r {
		goto n
	}
	R = m.G17
	*(*int32)(unsafe.Add(a, uint32(R))) = r + 1
n:
	s = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	n = s
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S != 0 {
		goto o
	}
	T = m.G17
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < t {
		goto p
	}
	U = m.G17
	*(*int32)(unsafe.Add(a, uint32(U))) = t + 1
p:
	V = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W != 0 {
		e = n
		goto h
	}
	X = m.G17
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < u {
		goto q
	}
	Y = m.G17
	*(*int32)(unsafe.Add(a, uint32(Y))) = u + 1
q:
	Z = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	e = n
h:
	ah = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < F {
		goto r
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = F + 1
r:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	aj = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		f = aj
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = m.G5
	if 1073741823 < K {
		f = ak
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	al = m.G5
	if L != 0 {
		f = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	am = m.G5
	f = am
b:
	m.G0 = b + 64
	return f
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	E = m.G1
	Fn10060(m, E+37035, 112, E+1596)
	a = m.M
	f = 0
	goto b
l:
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37064
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, g+124861, b)
	a = m.M
	goto a
f:
	if l2 != 0 {
		goto g
	}
	aa = m.G17
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	if d < 1073741824 {
		goto s
	}
	ab = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
j:
	ac = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
k:
	x = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	e = x
	goto h
t:
	w = m.G17
	*(*int32)(unsafe.Add(a, uint32(w))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	if 1073741821 < d {
		goto k
	}
	ad = m.G17
	*(*int32)(unsafe.Add(a, uint32(ad))) = d + 3
	goto k
s:
	v = m.G17
	*(*int32)(unsafe.Add(a, uint32(v))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	if d != 1073741823 {
		goto t
	}
	goto j
	goto j
}
func Fn10468(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn10471(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn10509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G14
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G21
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43151, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn10551(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G13
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn10552(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G16
	if d != ai {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn10552(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G35
	if d != am {
		goto t
	}
	an = m.G35
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn10553(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn10552(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn10657(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, n, ab, o, p, c, q, r, ac, s, t, d, u, v, ad int32
	var w, x, e, y, z, ae, A, B, f, C, D, af, E, F, g, G int32
	var H, ag, I, J, h, K, L, ah, N, O, i, P, Q, ai, R, S int32
	var j, T, U, aj, V, W, k, X, Y, ak, Z, aa int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
	} else {
		ab = m.G5
		*(*int32)(unsafe.Add(a, uint32(ab))) = n + 1
	}
	if b == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
	} else {
		ac = m.G5
		*(*int32)(unsafe.Add(a, uint32(ac))) = r + 1
	}
	if c == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
	} else {
		ad = m.G5
		*(*int32)(unsafe.Add(a, uint32(ad))) = v + 1
	}
	if d == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
	} else {
		ae = m.G5
		*(*int32)(unsafe.Add(a, uint32(ae))) = z + 1
	}
	if e == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		af = m.G5
		*(*int32)(unsafe.Add(a, uint32(af))) = D + 1
	}
	if f == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
	} else {
		ag = m.G5
		*(*int32)(unsafe.Add(a, uint32(ag))) = H + 1
	}
	if g == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		ah = m.G5
		*(*int32)(unsafe.Add(a, uint32(ah))) = L + 1
	}
	if h == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		ai = m.G5
		*(*int32)(unsafe.Add(a, uint32(ai))) = Q + 1
	}
	if i == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		aj = m.G5
		*(*int32)(unsafe.Add(a, uint32(aj))) = U + 1
	}
	if j == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		ak = m.G5
		*(*int32)(unsafe.Add(a, uint32(ak))) = Y + 1
	}
	if k == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	return 0
}
func Fn10851(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn10855(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn10909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G14
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G21
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43151, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn10967(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G13
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn10968(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G16
	if d != ai {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn10968(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G35
	if d != am {
		goto t
	}
	an = m.G35
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn10969(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn10968(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn11055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G14
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G21
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43151, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn11153(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G13
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn11154(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G16
	if d != ai {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn11154(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G35
	if d != am {
		goto t
	}
	an = m.G35
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn11155(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn11154(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn11171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, d, b, al, am, an, ao, ap, e, B, aq, ar, as, j, at, au int32
	var C, D, k, av, E, l, F, G, H, aw, f, s, c, ax, I, ay int32
	var t, J, u, K, L, v, w, N, g, x, O, P, az, aA, aB, h int32
	var Q, R, S, T, U, V, y, W, X, n, Y, Z, i, aa, ab, aC int32
	var aD, ac, ad, ae, o, af, ag, p, q, ah, ai, z, aE, aj, r, A int32
	_ = as
	ak = m.G0
	d = ak - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch al {
	case 0:
		goto p
	case 1:
		goto q
	default:
		A = 0
	}
h:
	m.G0 = d + 16
	return A
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11064(m, l0)
	a = m.M
	A = r
	goto h
a:
	z = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aE == z {
		r = z
		goto b
	}
	aj = m.G1
	Fn11173(m)
	a = m.M
	Fn11051(m, aj+35888, 118, aj+2158)
	a = m.M
	r = z
	goto b
i:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
d:
	if p == 0 {
		goto a
	}
	q = p
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	if n == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
r:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	ac = m.Env.PyObject_VectorcallMethod(m, aD, d+8, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if ac == 0 {
		p = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = ac
	goto h
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		r = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	r = U
	goto b
m:
	O = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if O != 0 {
		V = N
		y = g
		W = O
		X = x
		goto j
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		h = g
		goto c
	}
	az = m.G25
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn11075(m, P, aA)
	a = m.M
	if aB == 0 {
		p = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
g:
	ax = m.G14
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != ax {
		goto s
	}
	if I <= f {
		h = c
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ay+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J < 1073741824 {
		L = J
		v = t
		goto n
	}
	w = t
o:
	V = f + 1
	y = c
	W = w
	X = 0
	goto j
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if l2 == F {
		p = l
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H != 0 {
		N = G
		g = l
		x = H
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = G
	s = aw
	c = l
	goto g
p:
	am = m.G5
	if l2 == am {
		goto t
	}
	if l2 == 0 {
		goto a
	}
	an = m.G1
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+36591)
	a = m.M
	goto a
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = B + 117444
		aq = m.G41
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = m.Env.PyErr_Format(m, ar, B+9038, d)
		a = m.M
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = m.G14
	if j == at {
		goto u
	}
	au = m.G13
	if j != au {
		goto v
	}
u:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = C
		s = j
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	f = C
	s = j
	c = e
	goto g
v:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = *(*int32)(unsafe.Add(a, uint32(av)+112))
	if E == 0 {
		q = k
		goto i
	}
	N = -1
	g = k
	x = E
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	w = v
	goto o
s:
	if I <= f {
		h = c
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2+16)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		w = u
		goto o
	}
	L = K
	v = u
	goto n
}
func Fn11179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, P, b, Q, p, q, v, r, R, S, d, i, T, U, V, j int32
	var w, f, W, x, X, y, Y, k, Z, aa, ab, z, A, ac, e, g int32
	var ad, l, ae, af, ag, B, c, C, D, E, ah, ai, aj, F, G, H int32
	var I, s, t, J, K, n, o, L, N, O, h int32
	var ak int64
	_, _ = V, ab
	u = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	Q = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+124861, b)
	a = m.M
a:
	O = m.G1
	Fn11051(m, O+99279, 147, O+2158)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	g = 0
	if e == g {
		s = g
		t = g
		goto g
	}
	ad = m.G1
	l = m.Env.PyObject_Repr(m, e)
	a = m.M
	if l == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = m.G27
	if af == ag {
		c = l
		goto m
	}
	B = Fn11169(m, l, ae)
	a = m.M
	if B == 0 {
		goto h
	}
	c = B
m:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = Fn11170(m, b+64, 3, aj+32, F<<25>>31+int32(uint32(F)>>2)&7)
	a = m.M
	if G != 0 {
		goto n
	}
	s = c
	t = 0
g:
	Fn11025(m, t)
	a = m.M
	Fn11025(m, s)
	a = m.M
	J = m.G1
	Fn11051(m, J+99279, 148, J+2158)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		h = g
		goto b
	}
	n = K
	o = g
o:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		h = o
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		h = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, f, x)
	a = m.M
	e = ac
	goto f
q:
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
c:
	W = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[163])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if y == 0 {
		goto p
	}
	Y = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, x)
	a = m.M
	e = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	f = j
	goto c
e:
	r = 0
	R = m.G1
	S = Fn11157(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, R+99445, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < r {
		goto q
	}
	if l2 != 0 {
		f = d
		goto c
	}
	if d != 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+124861, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto e
h:
	s = 0
	t = e
	goto g
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	n = f
	o = G
	goto o
}
func Fn11205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, P, b, Q, p, q, v, r, R, S, d, i, T, U, V, j int32
	var w, f, W, x, X, y, Y, k, Z, aa, ab, z, A, ac, e, g int32
	var ad, l, ae, af, ag, B, c, C, D, E, ah, ai, aj, F, G, H int32
	var I, s, t, J, K, n, o, L, N, O, h int32
	var ak int64
	_, _ = V, ab
	u = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	Q = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+124861, b)
	a = m.M
a:
	O = m.G1
	Fn11051(m, O+99332, 322, O+2158)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
f:
	g = 0
	if e == g {
		s = g
		t = g
		goto g
	}
	ad = m.G1
	l = m.Env.PyObject_Repr(m, e)
	a = m.M
	if l == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = m.G27
	if af == ag {
		c = l
		goto m
	}
	B = Fn11169(m, l, ae)
	a = m.M
	if B == 0 {
		goto h
	}
	c = B
m:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = Fn11170(m, b+64, 3, aj+35, F<<25>>31+int32(uint32(F)>>2)&7)
	a = m.M
	if G != 0 {
		goto n
	}
	s = c
	t = 0
g:
	Fn11025(m, t)
	a = m.M
	Fn11025(m, s)
	a = m.M
	J = m.G1
	Fn11051(m, J+99332, 323, J+2158)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		h = g
		goto b
	}
	n = K
	o = g
o:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		h = o
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		h = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
	goto b
p:
	ac = m.Env.PyObject_GetAttr(m, f, x)
	a = m.M
	e = ac
	goto f
q:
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
c:
	W = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[167])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if y == 0 {
		goto p
	}
	Y = m.T0[y].(func(*base.Module, int32, int32) int32)(m, f, x)
	a = m.M
	e = Y
	goto f
d:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	f = j
	goto c
e:
	r = 0
	R = m.G1
	S = Fn11157(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, R+99445, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < r {
		goto q
	}
	if l2 != 0 {
		f = d
		goto c
	}
	if d != 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+124861, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto e
h:
	s = 0
	t = e
	goto g
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	n = f
	o = G
	goto o
}
func Fn11239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G14
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G21
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43151, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn11333(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G13
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn11334(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G16
	if d != ai {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn11334(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G35
	if d != am {
		goto t
	}
	an = m.G35
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn11335(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn11334(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn11518(m *base.Module) int32 {
	a := m.M
	var z, b, k, A, l, B, n, C, D, E, F, G, H, f, I, o int32
	var J, p, K, L, N, O, P, Q, g, R, q, S, r, T, U, V int32
	var W, X, Y, h, Z, s, aa, t, ab, ac, ad, ae, af, ag, i, ah int32
	var u, ai, v, w, aj, ak, al, am, an, j, ao, x, ap, y, aq, ar int32
	var as, at, au, av, c, e, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = B, G, J, P, S, X, aa, af, ai, an, ap, au
	z = m.G0
	b = z - 96
	m.G0 = b
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	B = m.Env.PyObject_GetOptionalAttr(m, A, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = n
		I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
		o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
		J = m.Env.PyObject_GetOptionalAttr(m, I, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173]))) = p
			R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
			q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
			S = m.Env.PyObject_GetOptionalAttr(m, R, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175]))) = r
				Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
				s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
				aa = m.Env.PyObject_GetOptionalAttr(m, Z, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177]))) = t
					ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
					u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
					ai = m.Env.PyObject_GetOptionalAttr(m, ah, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179]))) = v
						ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
						x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
						ap = m.Env.PyObject_GetOptionalAttr(m, ao, x, b+92)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if y != 0 {
							c = m.G1
							e = m.G16
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = y
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = c + 1065936
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = c + 1065652
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = c + 1065500
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = c + 1065392
							d = 0
						} else {
							aq = m.Env.PyErr_Occurred(m)
							a = m.M
							if aq != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								ar = m.G1
								as = m.G11
								at = *(*int32)(unsafe.Add(a, uint32(as)))
								au = m.Env.PyErr_Format(m, at, ar+71504, b+80)
								a = m.M
							}
							av = m.G1
							*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[185]))) = 0
							d = -1
						}
					} else {
						w = -1
						aj = m.Env.PyErr_Occurred(m)
						a = m.M
						if aj != 0 {
							d = w
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							ak = m.G1
							al = m.G11
							am = *(*int32)(unsafe.Add(a, uint32(al)))
							an = m.Env.PyErr_Format(m, am, ak+71504, b+64)
							a = m.M
							d = w
						}
					}
				} else {
					ab = m.Env.PyErr_Occurred(m)
					a = m.M
					if ab != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ac = m.G1
						ad = m.G11
						ae = *(*int32)(unsafe.Add(a, uint32(ad)))
						af = m.Env.PyErr_Format(m, ae, ac+71504, b+48)
						a = m.M
					}
					ag = m.G1
					*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[177]))) = 0
					d = -1
				}
			} else {
				T = m.Env.PyErr_Occurred(m)
				a = m.M
				if T != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					U = m.G1
					V = m.G11
					W = *(*int32)(unsafe.Add(a, uint32(V)))
					X = m.Env.PyErr_Format(m, W, U+71504, b+32)
					a = m.M
				}
				Y = m.G1
				*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[175]))) = 0
				d = -1
			}
		} else {
			K = m.Env.PyErr_Occurred(m)
			a = m.M
			if K != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				L = m.G1
				N = m.G11
				O = *(*int32)(unsafe.Add(a, uint32(N)))
				P = m.Env.PyErr_Format(m, O, L+71504, b+16)
				a = m.M
			}
			Q = m.G1
			*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[173]))) = 0
			d = -1
		}
	} else {
		C = m.Env.PyErr_Occurred(m)
		a = m.M
		if C != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			D = m.G1
			E = m.G11
			F = *(*int32)(unsafe.Add(a, uint32(E)))
			G = m.Env.PyErr_Format(m, F, D+71504, b)
			a = m.M
		}
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[171]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn11721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, J, r, K, L, N, i, O, P, Q, s, t, u, R, S, v int32
	var T, h, j, U, w, x, V, y, z, e, A, k, l, n, W, X int32
	var o, B, Y, p, Z, aa, ab, C, D, E, ac, ad, ae, af, ag, ah int32
	var ai, F, aj, G, ak, al, am, an, ao, H, ap, aq, ar, as, at, au int32
	var av, aw, q, ax, ay, c, I, b int32
	var az, aA, f, g float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G10
	if d != J {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G10
	if r != K {
		goto h
	}
	az = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	L = m.G18
	if base.F64_eq(aA, az) != 0 {
		goto b
	}
	b = L
a:
	return b
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	return c
f:
	ay = m.G17
	c = ay
	goto d
e:
	ax = m.G18
	if q != 0 {
		c = ax
		goto d
	}
	goto f
b:
	aw = m.G17
	return aw
i:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = au - av
	goto e
c:
	at = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	b = at
	goto a
g:
	S = m.G26
	if d != S {
		goto j
	}
	if l0 == l1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.G26
	if v != T {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != j {
		goto l
	}
	e = int32(uint32(h) >> 3)
m:
	if e == 0 {
		goto f
	}
	if e == 1 {
		goto i
	}
	A = e<<2 + 8
	k = l0 + A
	l = l1 + A
	n = e
n:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	o = W - X
	if uint32(n) < 2 {
		q = o
		goto e
	}
	B = -4
	if o == 0 {
		k = k + B
		l = l + B
		n = n + -1
		goto n
	}
	q = o
	goto e
h:
	N = m.G26
	if r != N {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = m.G18
	if base.F64_eq(f, base.F64_convert_i32_s(O*(1-i&3))) != 0 {
		goto b
	}
	b = P
	goto a
o:
	Q = m.G18
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(f)<<1) {
		b = Q
		goto a
	}
	s = i & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	t = m.G18
	if 1 < uint32(s) {
		b = t
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = t
		goto a
	}
q:
	R = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	return R
p:
	u = m.G18
	if s == 0 {
		b = u
		goto a
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		b = u
		goto a
	}
	goto q
j:
	ad = m.G27
	if d != ad {
		goto r
	}
	if l0 == l1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G27
	if ae != af {
		goto c
	}
	ag = m.G18
	ah = m.G17
	ai = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	if ai != 0 {
		goto s
	}
	F = ag
t:
	return F
k:
	Y = m.G10
	if v != Y {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = m.G18
	if base.F64_ne(g, base.F64_convert_i32_s(Z*(1-p&3))) != 0 {
		b = aa
		goto a
	}
	goto b
l:
	U = m.G18
	w = 3
	x = h & w
	if x != j&w {
		c = U
		goto d
	}
	V = m.G18
	y = 3
	z = int32(uint32(h) >> (uint(y) % 32))
	if base.B2i32(z-int32(uint32(j)>>(uint(y)%32)) != 0)&base.B2i32(x != 1) != 0 {
		c = V
		goto d
	}
	e = z
	goto m
u:
	ab = m.G18
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(g)<<1) {
		b = ab
		goto a
	}
	C = p & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	D = m.G18
	if 1 < uint32(C) {
		b = D
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = D
		goto a
	}
w:
	ac = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	return ac
v:
	E = m.G18
	if C == 0 {
		b = E
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = E
		goto a
	}
	goto w
r:
	aj = m.G31
	if d != aj {
		goto x
	}
	if l0 == l1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G31
	if G != ak {
		goto y
	}
	al = Fn11722(m, l0, l1)
	a = m.M
	return al
s:
	F = ah
	goto t
x:
	ao = m.G32
	if d != ao {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = m.G32
	if H != ap {
		goto z
	}
	aq = Fn11724(m, l0, l1)
	a = m.M
	return aq
y:
	am = m.G32
	if G != am {
		goto c
	}
	an = Fn11723(m, l0, l1)
	a = m.M
	return an
z:
	ar = m.G31
	if H != ar {
		goto c
	}
	as = Fn11725(m, l0, l1)
	a = m.M
	return as
}
func Fn11832(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var X, aI, c, s, b, e, g, Y, Z, o, aa, ab, h, i, ac, t int32
	var ad, d, aJ, aK, aL, aM, ae, aN, af, aO, j, ag, aP, aQ, aR, aS int32
	var ah, u, ai, aj, ak, al, v, p, aT, q, aU, aV, aW, w, x, am int32
	var an, y, ao, ap, aX, aq, ar, r, aY, z, A, B, C, as, D, E int32
	var F, at, G, k, au, H, I, av, aw, J, aZ, l, K, L, N, O int32
	var ax, P, Q, R, ay, S, n, az, T, U, aA, aB, V, a0, a1 int32
	var aC, aD, aE, aF, aG, aH, W, a2, f float64
	X = 0
	aI = m.G0
	c = aI - 48
	m.G0 = c
	s = X - l1
	b = X
g:
	e = l1 + b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	Y = l1 + l2
	Z = Y + -1
	if uint32(Z) <= uint32(e) {
		h = Y
		goto e
	}
	o = Z
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa+-9) < 5 {
		goto i
	}
	if aa != 32 {
		goto j
	}
i:
	ab = o + -1
	if uint32(e) < uint32(ab) {
		o = ab
		goto h
	}
	h = e + 1
e:
	i = h + s - b
	if i < 1 {
		goto a
	}
	ac = base.B2i32(g == 43) | base.B2i32(g == 45)
	t = h - ac + s
	ad = t + -3
	d = l1 + ac + b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aJ + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto k
	default:
	case 27, 59:
		goto l
	case 32, 64:
		goto m
	}
a:
	a2 = Fn11836(m, l0)
	a = m.M
	f = a2
b:
	m.G0 = c + 48
	return f
d:
	b = b + 1
	goto g
j:
	h = o + 1
	goto e
k:
	ah = 1
	if ah < i {
		goto n
	}
	u = ah
o:
	ai = u & 3
	aj = 0
	if i < 4 {
		am = aj
		an = aj
		goto p
	}
	ak = 0
	al = ak
	v = ak
q:
	p = e + v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 95
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	w = al + base.B2i32(aT != q) + base.B2i32(aU != q) + base.B2i32(aV != q) + base.B2i32(aW != q)
	x = v + 4
	if u&2147483644 != x {
		al = w
		v = x
		goto q
	}
	if ai == 0 {
		r = w
		goto r
	}
	am = w
	an = x
p:
	y = l1 + an + b
	ao = am
	ap = ai
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = ao + base.B2i32(aX != 95)
	ar = ap + -1
	if ar != 0 {
		y = y + 1
		ao = aq
		ap = ar
		goto s
	}
	r = aq
r:
	if h-r+s != b {
		goto t
	}
	aF = m.Env.PyOS_string_to_double(m, e, c+44, int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != h {
		W = aF
		goto c
	}
	f = aF
	goto b
l:
	if uint32(t-b) < 3 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = 223
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = base.B2i32(aM&ae == 78) & base.B2i32(aN&ae == 70)
	if ad != b {
		goto f
	}
	if af == 0 {
		goto f
	}
	if g == 45 {
		goto u
	}
	aD = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	f = aD
	goto b
m:
	if ad != b {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aK&223 != 65 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto w
	}
	aC = math.Float64frombits(uint64(0x7ff8000000000000))
x:
	f = aC
	goto b
w:
	aC = math.Float64frombits(uint64(0xfff8000000000000))
	goto x
f:
	if t+-8 != b {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = 223
	ag = 73
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	if af&(base.B2i32(aO&j == ag)&base.B2i32(aP&j == 78)&base.B2i32(aQ&j == ag)&base.B2i32(aR&j == 84)&base.B2i32(aS&j == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
z:
	f = aE
	goto b
u:
	aD = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
y:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto z
n:
	u = i
	goto o
c:
	if base.F64_ne(W, float64(-1)) != 0 {
		goto a
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		f = float64(-1)
		goto b
	}
	goto a
t:
	if 39 < uint32(r) {
		goto A
	}
	A = e
	C = c
	D = i
	F = 0
	G = 1
	z = A
	B = C
	as = D
	E = F
	at = G
B:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(k)
	au = 95
	H = base.B2i32(k == au) | base.B2i32(k == 46) | base.B2i32(k&223 == 69)
	I = B + base.B2i32(k != au)
	av = as + -1
	if av != 0 {
		A = z + 1
		C = I
		D = av
		F = at&H | E
		G = H
		z = A
		B = C
		as = D
		E = F
		at = G
		goto B
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if E|H != 0 {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto a
	}
	aG = m.Env.PyOS_string_to_double(m, c, c+44, int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ != J {
		W = aG
		goto c
	}
	f = aG
	goto b
A:
	l = m.Env.PyMem_Malloc(m, r+1)
	a = m.M
	if l == 0 {
		goto a
	}
	L = e
	O = l
	P = i
	R = 0
	S = 1
	K = L
	N = O
	ax = P
	Q = R
	ay = S
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(n)
	az = 95
	T = base.B2i32(n == az) | base.B2i32(n == 46) | base.B2i32(n&223 == 69)
	U = N + base.B2i32(n != az)
	aA = ax + -1
	if aA != 0 {
		L = K + 1
		O = U
		P = aA
		R = ay&T | Q
		S = T
		K = L
		N = O
		ax = P
		Q = R
		ay = S
		goto E
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	if Q|T != 0 {
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	m.Env.PyMem_Free(m, l)
	a = m.M
	goto a
C:
	J = aw
	goto D
H:
	aH = m.Env.PyOS_string_to_double(m, l, c+44, int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.Env.PyMem_Free(m, l)
	a = m.M
	if a0 == V {
		f = aH
		goto b
	}
	W = aH
	goto c
F:
	V = aB
	goto G
}
func Fn11845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G14
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G21
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43151, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn11853(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G13
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn11854(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G16
	if d != ai {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn11854(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G35
	if d != am {
		goto t
	}
	an = m.G35
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn11855(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn11854(m, l0, c)
	a = m.M
	b = ax
	goto a
}
