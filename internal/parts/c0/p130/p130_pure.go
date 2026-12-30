//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p129"
	"unsafe"
)

func Fn576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, j, w, W, g, o, x, p, y, z int32
	var A, B, h, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, c, ab, ac, ad, ae, af, k, H, I, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, l, O, P, b, az, aA, i, Q, n int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if v != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ge(aB, aC) == 0 {
		goto c
	}
	return 1
d:
	return int32(uint32(n^-1) >> 31)
e:
	if i != 0 {
		goto j
	}
	return 1
c:
	return 0
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto l
	}
	return -1
h:
	V = m.G36
	if f != V {
		goto m
	}
	j = 1
	if l0 == l1 {
		b = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G36
	if w != W {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto o
	}
	h = int32(uint32(g) >> 3)
p:
	if h == 0 {
		b = j
		goto a
	}
	if h == 1 {
		goto k
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
q:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X - Y
	if uint32(s) < 2 {
		i = t
		goto e
	}
	D = -4
	if t == 0 {
		q = q + D
		r = r + D
		s = s + -1
		goto q
	}
	i = t
	goto e
i:
	T = m.G36
	if v != T {
		goto b
	}
	U = Fn584(m, l0, l1)
	a = m.M
	return U
m:
	ag = m.G17
	if f != ag {
		goto r
	}
	if l0 != l1 {
		goto s
	}
	return 1
n:
	Z = m.G35
	if w != Z {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto t
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto c
o:
	x = 3
	p = g & x
	y = o & x
	if !(uint32(p) <= uint32(y)) {
		n = -1
		goto d
	}
	if !(uint32(y) <= uint32(p)) {
		n = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(o)>>(uint(z)%32))) * (1 - p)
	if B != 0 {
		n = B
		goto d
	}
	h = A
	goto p
t:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto u
	}
	if base.F64_le(e, float64(0)) == 0 {
		goto c
	}
	b = j
	goto a
u:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	G = 1
	if uint32(G) < uint32(F) {
		goto c
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = G
		goto a
	}
w:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto x
	}
	return -1
v:
	if F == 0 {
		b = j
		goto a
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto w
x:
	ab = m.G31
	if c == ab {
		goto f
	}
	ac = m.G30
	if c == ac {
		goto f
	}
	ad = m.G5
	if c != ad {
		goto y
	}
f:
	ae = m.G31
	k = base.B2i32(c == ae)
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return k
y:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	k = af
	goto z
r:
	ak = m.G37
	if f != ak {
		goto A
	}
	if l0 != l1 {
		goto B
	}
	return 1
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G17
	if ah != ai {
		goto b
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
C:
	return int32(uint32(K^-1) >> 31)
A:
	ap = m.G38
	if f != ap {
		goto b
	}
	if l0 != l1 {
		goto D
	}
	return 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G37
	if L == al {
		am = Fn585(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G38
	if L != an {
		goto b
	}
	ao = Fn586(m, l0, l1)
	a = m.M
	return ao
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N == aq {
		ar = Fn587(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G37
	if N != as {
		goto b
	}
	at = Fn588(m, l0, l1)
	a = m.M
	return at
l:
	au = m.G31
	if d == au {
		goto g
	}
	av = m.G30
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G31
	l = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = l
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = l
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ay
	goto F
j:
	if g&2 != 0 {
		goto G
	}
	Q = i
H:
	n = Q
	goto d
G:
	Q = 0 - i
	goto H
}
func Fn650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, g, k, f, l, d, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn1078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 111905
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn938(m, H+111701, 24, H+789)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn938(m, L+111701, 24, L+789)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	p = Fn1080(m, ai, ah+427, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 32 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+923540+A<<2)+1000))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn1071(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+111905)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 111905
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, s, t, y, u, V, W, f, n, X, Y, Z, o int32
	var z, h, A, p, B, aa, C, D, i, ab, q, ac, ad, ae, E, F int32
	var af, G, H, I, J, K, L, d, N, j, ag, ah, ai, aj, c, v int32
	var w, O, k, e, g, P, Q, r, R, S, l int32
	var ak int64
	_, _, _ = Z, ab, ae
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == x {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43994
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125401
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+124823, b)
	a = m.M
a:
	L = m.G1
	Fn1374(m, L+43967, 537, L+2848)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		l = e
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	O = m.G1
	Fn1374(m, O+43967, v, O+2848)
	a = m.M
	e = 0
	g = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
n:
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	c = Fn1367(m, j+675160, 0, ag, d, ah, ai, aj)
	a = m.M
	if c != 0 {
		goto m
	}
	v = 538
	w = d
	goto d
j:
	af = *(*int32)(unsafe.Add(a, uint32(p)+152))
	G = m.T0[af].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	H = 537
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		v = H
		w = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	v = H
	w = K
	goto d
o:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	A = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if B < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aa != 12 {
		goto j
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))) = D
	i = *(*int32)(unsafe.Add(a, uint32(C+926532+D<<2)+2564))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn1500(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, V+43994, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < u {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43994
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, s, t, y, u, V, W, f, n, X, Y, Z, o int32
	var z, h, A, p, B, aa, C, D, i, ab, q, ac, ad, ae, E, F int32
	var af, G, H, I, J, K, L, d, N, j, ag, ah, ai, aj, c, v int32
	var w, O, k, e, g, P, Q, r, R, S, l int32
	var ak int64
	_, _, _ = Z, ab, ae
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == x {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125401
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+124823, b)
	a = m.M
a:
	L = m.G1
	Fn1374(m, L+43833, 562, L+2848)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		l = e
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	O = m.G1
	Fn1374(m, O+43833, v, O+2848)
	a = m.M
	e = 0
	g = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
n:
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	c = Fn1367(m, j+675176, 0, ag, d, ah, ai, aj)
	a = m.M
	if c != 0 {
		goto m
	}
	v = 563
	w = d
	goto d
j:
	af = *(*int32)(unsafe.Add(a, uint32(p)+152))
	G = m.T0[af].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	H = 562
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		v = H
		w = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	v = H
	w = K
	goto d
o:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	A = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	if B < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aa != 12 {
		goto j
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))) = D
	i = *(*int32)(unsafe.Add(a, uint32(C+926532+D<<2)+2600))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn1500(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, V+43860, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < u {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, s, t, y, u, V, W, f, n, X, Y, Z, o int32
	var z, h, A, p, B, aa, C, D, i, ab, q, ac, ad, ae, E, F int32
	var af, G, H, I, J, K, L, d, N, j, ag, ah, ai, aj, c, v int32
	var w, O, k, e, g, P, Q, r, R, S, l int32
	var ak int64
	_, _, _ = Z, ab, ae
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == x {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125401
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+124823, b)
	a = m.M
a:
	L = m.G1
	Fn1374(m, L+77221, 587, L+2848)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		l = e
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	O = m.G1
	Fn1374(m, O+77221, v, O+2848)
	a = m.M
	e = 0
	g = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
n:
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	c = Fn1367(m, j+675192, 0, ag, d, ah, ai, aj)
	a = m.M
	if c != 0 {
		goto m
	}
	v = 588
	w = d
	goto d
j:
	af = *(*int32)(unsafe.Add(a, uint32(p)+152))
	G = m.T0[af].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	H = 587
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		v = H
		w = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	v = H
	w = K
	goto d
o:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	A = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	if B < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aa != 12 {
		goto j
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = D
	i = *(*int32)(unsafe.Add(a, uint32(C+926532+D<<2)+2636))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn1500(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, V+77248, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < u {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, U, s, t, y, u, V, W, f, n, X, Y, Z, o int32
	var z, h, A, p, B, aa, C, D, i, ab, q, ac, ad, ae, E, F int32
	var af, G, H, I, J, K, L, d, N, j, ag, ah, ai, aj, c, v int32
	var w, O, k, e, g, P, Q, r, R, S, l int32
	var ak int64
	_, _, _ = Z, ab, ae
	x = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == x {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 44140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125401
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, q+124823, b)
	a = m.M
a:
	L = m.G1
	Fn1374(m, L+44113, 610, L+2848)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		l = e
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto c
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= k {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	g = d
	goto b
d:
	O = m.G1
	Fn1374(m, O+44113, v, O+2848)
	a = m.M
	e = 0
	g = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
n:
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	c = Fn1367(m, j+675232, 0, ag, d, ah, ai, aj)
	a = m.M
	if c != 0 {
		goto m
	}
	v = 611
	w = d
	goto d
j:
	af = *(*int32)(unsafe.Add(a, uint32(p)+152))
	G = m.T0[af].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if G != 0 {
		d = G
		goto i
	}
	H = 610
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		v = H
		w = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	v = H
	w = K
	goto d
o:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	A = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	if B < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aa != 12 {
		goto j
	}
	C = m.G1
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24]))) = D
	i = *(*int32)(unsafe.Add(a, uint32(C+926532+D<<2)+2672))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = m.Env.PyObject_Init(m, i, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn1500(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, V+44140, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < u {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 44140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1778(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+843 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[27])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 64 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[27]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+929412+q<<2+1248))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn1997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, V, r, s, u, W, X, d, k, Y, Z, aa, l, v int32
	var g, w, n, x, ab, y, z, f, ac, o, ad, ae, af, A, B, ag int32
	var C, D, E, F, G, e, H, ah, h, ai, aj, ak, al, am, p, I int32
	var J, i, K, L, N, O, P, Q, c, q, R, S, j int32
	var an, T int64
	_, _, _ = aa, ac, af
	t = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == t {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 110382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	G = m.G1
	Fn1884(m, G+109930, 126, G+1201)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		j = c
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = P
	goto b
d:
	K = m.G1
	Fn1884(m, K+109930, 126, K+1201)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = 0
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	O = 0
	if N != 0 {
		c = O
		goto b
	}
	P = O
	Q = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	p = Fn1999(m, ai, ah+995, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		c = p
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J == 0 {
		P = p
		Q = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	C = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if C != 0 {
		e = C
		goto i
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		i = D
		goto d
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	i = F
	goto d
n:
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
e:
	w = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	if x < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 20 {
		goto j
	}
	y = m.G1
	z = x + -1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))) = z
	f = *(*int32)(unsafe.Add(a, uint32(y+931444+z<<2)+616))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	ac = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn1985(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+110382)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 110382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, D, al, E, F, d, am, q, an, G, c, ao, r int32
	var H, ap, e, I, J, l, K, n, o, L, aq, N, ar, as, at, s int32
	var O, P, t, u, Q, au, R, S, i, T, av, v, w, x, U, aw int32
	var V, y, W, ax, X, Y, ay, az, Z, aA, aa, ab, f, aB, z, aC int32
	var ac, j, ad, ae, k, A, af, p, ag, ah, ai, g int32
	var B, C int64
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[36])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 28 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+933140+F<<2)+640))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	am = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	g = d
a:
	m.G0 = b + 32
	return g
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if G == q {
		g = q
		goto a
	}
	g = G
	goto a
k:
	r = c + h
	if r < 6 {
		e = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if H != 0 {
		e = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	I = c & 3
	if uint32(c) < 4 {
		O = 0
		goto l
	}
	J = 0
	l = J
	K = J
m:
	n = e + l
	o = l1 + l
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+L)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = K + N
	if c&2147483644 != s {
		l = l + L
		K = s
		goto m
	}
	if I == 0 {
		goto f
	}
	O = s
l:
	P = O << 2
	t = e + P
	u = P + l1 + 16
	Q = I
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	R = 4
	S = Q + -1
	if S != 0 {
		t = t + R
		u = u + R
		Q = S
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
	A = e + c<<2
	af = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ai = af + 1
	if ai < r {
		A = A + 4
		af = ai
		goto q
	}
p:
	if e == b {
		g = k
		goto a
	}
	m.Env.PyMem_Free(m, e)
	a = m.M
	g = k
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	v = i + 16
	w = e + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		V = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		X = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	Y = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + Y
		w = w + Y
		goto s
	}
r:
	az = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[36])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 28 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36]))) = ab
	f = *(*int32)(unsafe.Add(a, uint32(aa+933140+ab<<2)+640))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	aB = m.Env.PyObject_Init(m, f, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	j = f
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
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
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if ac == z {
		j = z
		goto h
	}
	j = ac
	goto h
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, V, b, d, W, X, r, Y, Z, aa, s, e, t, u, ab, ac int32
	var h, v, w, x, y, z, A, ad, k, B, C, p, l, D, E, i int32
	var ae, af, ag, ah, F, G, q, H, ai, j, n, I, J, aj, K, L int32
	var N, O, ak, al, P, Q, R, S, T, am, o, c, an, U, ao, f int32
	g = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch W {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		f = g
	}
b:
	m.G0 = b + 16
	return f
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = ao
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto h
a:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if an == 0 {
		goto c
	}
	Fn2890(m, 1)
	a = m.M
	U = m.G1
	Fn2382(m, U+111515, c, U+2328)
	a = m.M
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	if l == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = m.G31
	if i == ae {
		goto i
	}
	af = m.G30
	if i == af {
		goto i
	}
	ag = m.G5
	if i != ag {
		goto p
	}
i:
	ah = m.G31
	G = base.B2i32(i == ah)
q:
	if G == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		j = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = ai
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[38])))
	if K == 0 {
		goto t
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(L+933860+N<<2)+uint32(_consts[39])))
	m.Env.X_Py_NewReference(m, O)
	a = m.M
	o = O
u:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	f = o
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
v:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	h = m.Env.PyObject_VectorcallMethod(m, ac, b+4, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	x = 111
	if h == 0 {
		c = x
		goto a
	}
	y = Fn2889(m, l0, h, b+12)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto l
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if y == 1 {
		goto w
	}
	if y != 0 {
		c = x
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = ad
	goto d
o:
	if l2 != 0 {
		goto j
	}
	c = 113
	goto a
n:
	if l2 != 0 {
		goto x
	}
	c = 111
	goto a
m:
	X = m.G5
	if l2 == X {
		goto j
	}
	r = 109
	if l2 == 0 {
		c = r
		goto a
	}
	Y = m.G1
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+34790)
	a = m.M
	c = r
	goto a
x:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		p = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
	p = l2
	goto d
w:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
p:
	F = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= F {
		G = F
		goto q
	}
	c = 112
	goto a
r:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto c
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = T + 1
	goto c
t:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[40])))
	P = m.Env.X_PyObject_GC_New(m, al)
	a = m.M
	if P != 0 {
		o = P
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		f = g
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = g
	goto b
}
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn2382(m, H+73921, 117, H+2328)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn2382(m, L+73921, 117, L+2328)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	p = Fn2895(m, ai, ah+1376, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+933860+A<<2)+3460))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn2878(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+73993)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, f, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 38165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn2382(m, H+38140, 596, H+2328)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn2382(m, L+38140, 596, L+2328)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	p = Fn2895(m, ai, ah+1407, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 24 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50]))) = A
	f = *(*int32)(unsafe.Add(a, uint32(z+933860+A<<2)+uint32(_consts[54])))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(f))) = t
	ac = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn2878(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+38165)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 38165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn3030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, j, Y, Z, aa, k, w int32
	var g, x, l, y, ab, z, A, e, ac, n, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, o, ai, aj, ak, al, p, J, K int32
	var h, L, N, O, P, Q, R, c, q, S, T, i int32
	var am, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 35790
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+124823, b)
	a = m.M
a:
	H = m.G1
	Fn2382(m, H+35765, 744, H+2328)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		i = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn2382(m, L+35765, 744, L+2328)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	o = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	p = Fn2888(m, ah+1423, ai, f, aj, ak, al)
	a = m.M
	if p == 0 {
		h = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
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
e:
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+933860+A<<2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	W = m.G1
	X = Fn2878(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+35790)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 35790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, D, al, E, F, d, am, s, an, G, c, ao, t int32
	var H, ap, e, I, J, l, K, n, o, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, i, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, f, aB, B, aC int32
	var ac, j, ad, ae, k, C, af, p, ag, ah, ai, g int32
	var q, r int64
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 32 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+941460+F<<2)+292))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	am = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	g = d
a:
	m.G0 = b + 32
	return g
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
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
	t = c + h
	if t < 6 {
		e = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		e = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	I = c & 3
	if uint32(c) < 4 {
		O = 0
		goto l
	}
	J = 0
	l = J
	K = J
m:
	n = e + l
	o = l1 + l
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+L)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	u = K + N
	if c&2147483644 != u {
		l = l + L
		K = u
		goto m
	}
	if I == 0 {
		goto f
	}
	O = u
l:
	P = O << 2
	v = e + P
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
	C = e + c<<2
	af = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ai = af + 1
	if ai < t {
		C = C + 4
		af = ai
		goto q
	}
p:
	if e == b {
		g = k
		goto a
	}
	m.Env.PyMem_Free(m, e)
	a = m.M
	g = k
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = i + 16
	y = e + c<<2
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
	if aA != 32 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[61]))) = ab
	f = *(*int32)(unsafe.Add(a, uint32(aa+941460+ab<<2)+292))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	aB = m.Env.PyObject_Init(m, f, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	j = f
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		j = B
		goto h
	}
	j = ac
	goto h
}
func Fn3722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 19434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn3449(m, H+19398, 947, H+1025)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn3449(m, L+19398, 947, L+1025)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	p = Fn3656(m, ai, ah+2124, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+942068+A<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn3645(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+19434)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 19434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn3724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 19434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn3449(m, H+19312, 967, H+1025)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn3449(m, L+19312, 967, L+1025)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	p = Fn3656(m, ai, ah+2125, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+942068+A<<2)+2528))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn3645(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+19434)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 19434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4584(m *base.Module) int32 {
	a := m.M
	var I, b, p, J, q, r, s, h, K, L, t, u, N, v, k, O int32
	var w, c, P, x, i, y, d, l, Q, R, z, e, A, S, f, n int32
	var T, U, B, g, j, V, W, X, C, D, Y, E, Z, aa, F, o int32
	var G, H int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	I = m.G0
	b = I - 32
	m.G0 = b
	p = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	t = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	ad = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	w = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = w
	if w == 0 {
		goto a
	}
	c = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	ae = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	x = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	y = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95]))) = y
	if y == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	l = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	z = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	A = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = A
	if A == 0 {
		goto a
	}
	S = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	B = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))) = B
	if B == 0 {
		goto a
	}
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	C = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107]))) = E
	if E == 0 {
		goto a
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = m.G1
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[108]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	G = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111]))) = G
	if G != 0 {
		H = 0
		goto b
	}
a:
	H = -1
b:
	m.G0 = b + 32
	return H
}
func Fn4931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, c, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, d, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 36539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn4633(m, H+36496, 322, H+2676)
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
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn4633(m, L+36496, 322, L+2676)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	p = Fn4903(m, ai, ah+2905, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	d = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 36 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+950436+A<<2)+1832))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ac = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn4894(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+36539)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 36539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn4972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 43095
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn4633(m, H+43054, 519, H+2676)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn4633(m, L+43054, 519, L+2676)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	p = Fn4903(m, ai, ah+2923, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+950436+A<<2)+2480))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn4894(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+43095)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43095
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn5490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, r, s, v, X, w, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, t int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 10451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+124823, b)
	a = m.M
a:
	I = m.G1
	Fn5252(m, I+10417, 129, I+2253)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn5252(m, N+10417, 129, N+2253)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	p = Fn5479(m, aj, ai+3307, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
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
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[127]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+954404+B<<2)+1900))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	X = m.G1
	w = 0
	Y = Fn5469(m, l3, l1+l2<<2, b+64, b+76, l2, r, X+10451, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < w {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn5825(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+3606 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[133])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 64 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+957700+q<<2+1472))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn6135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, f, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn5984(m, H+96534, 35, H+1449)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn5984(m, L+96534, 35, L+1449)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	p = Fn6137(m, ai, ah+3783, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 24 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136]))) = A
	f = *(*int32)(unsafe.Add(a, uint32(z+959476+A<<2)+780))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(f))) = t
	ac = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn6130(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+96630)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 96630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, f, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn5984(m, H+96593, 131, H+1449)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn5984(m, L+96593, 131, L+1449)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	p = Fn6137(m, ai, ah+3787, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 24 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143]))) = A
	f = *(*int32)(unsafe.Add(a, uint32(z+959476+A<<2)+924))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(f))) = t
	ac = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn6130(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+96630)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 96630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, T, b, h, U, V, q, W, X, Y, e, r, s, Z, aa, f int32
	var t, u, v, w, x, y, k, z, A, i, B, C, D, ab, E, l int32
	var ac, F, ad, ae, c, n, G, af, ag, ah, g, H, o, I, J, K int32
	var L, N, O, j, P, Q, d, ai, R, aj, S int32
	var ak int64
	p = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch U {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		S = p
	}
o:
	m.G0 = b + 32
	return S
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = aj
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6566(m, l0)
	a = m.M
	goto c
a:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ai == 0 {
		goto b
	}
	R = m.G1
	Fn6730(m)
	a = m.M
	Fn6553(m, R+98952, d, R+2799)
	a = m.M
	goto b
g:
	ab = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[147])))
	l = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if F == 0 {
		goto p
	}
	ad = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l, E)
	a = m.M
	c = ad
q:
	n = 212
	if c == 0 {
		d = n
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
r:
	ak = *(*int64)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ak
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = m.Env.PyObject_VectorcallMethod(m, ah, b, int32(-2147483644), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto d
	}
	o = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		J = o
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto d
	}
	J = I
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if g == 0 {
		d = n
		goto a
	}
	L = Fn6729(m, l0, g, b+28)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if L == 1 {
		goto t
	}
	if L != 0 {
		d = n
		goto a
	}
	goto b
n:
	if l2 != 0 {
		goto u
	}
	d = 212
	goto a
m:
	if l2 != 0 {
		goto g
	}
	d = 211
	goto a
l:
	V = m.G5
	if l2 == V {
		goto v
	}
	q = 205
	if l2 == 0 {
		d = q
		goto a
	}
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+79133)
	a = m.M
	d = q
	goto a
v:
	e = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
w:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = m.Env.PyObject_VectorcallMethod(m, aa, b, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto i
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	v = 211
	if f == 0 {
		d = v
		goto a
	}
	w = Fn6729(m, l0, f, b+28)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if w == 1 {
		goto x
	}
	if w != 0 {
		d = v
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto k
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto g
x:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
u:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
p:
	ae = m.Env.PyObject_GetAttr(m, l, E)
	a = m.M
	c = ae
	goto q
t:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn6916(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+4301 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 76 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[149]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+965044+q<<2+1368))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, b, c, ar, as, u, at, au, av, H, h, I, aw, ax, ay, J int32
	var K, L, d, v, f, w, N, g, e, i, az, aA, aB, aC, aD, O int32
	var x, P, Q, aE, R, aF, aG, y, S, aH, aI, aJ, z, T, U, aK int32
	var V, W, X, Y, n, k, j, o, p, l, Z, aa, ab, ac, ad, A int32
	var ae, q, af, ag, ah, ai, r, aj, ak, aL, B, al, aM, aN, am, aO int32
	var s, an, ao, C, D, E, F, aP, ap, t, G int32
	_ = ay
	aq = m.G0
	b = aq - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ar {
	case 0:
		goto o
	case 1:
		goto p
	default:
		G = 0
	}
j:
	m.G0 = b + 16
	return G
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6833(m, l0)
	a = m.M
	G = t
	goto j
d:
	Fn6794(m, E)
	a = m.M
	Fn6794(m, D)
	a = m.M
	F = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == F {
		t = F
		goto a
	}
	ap = m.G1
	Fn6970(m)
	a = m.M
	Fn6820(m, ap+33882, 153, ap+1532)
	a = m.M
	t = F
	goto a
e:
	D = C
	E = 0
	goto d
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	if r == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		am = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	am = aN
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aO
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = am
	goto j
b:
	af = w
	ag = q
	ah = d
	ai = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
	q = A
	goto b
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		t = ab
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	t = ad
	goto a
c:
	switch p + 1 {
	case 0:
		D = k
		E = j
		goto d
	case 1:
		l = j
		goto h
	default:
		af = n
		ag = k
		ah = j
		ai = o
		goto k
	}
n:
	n = V
	k = 0
	j = W
	o = X
	p = Y
	goto c
r:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G21
	if R != aF {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG <= f {
		l = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 1
	y = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= S {
		q = y
		goto b
	}
	A = y
	ae = S
	goto l
i:
	az = m.Env.PyDict_Size(m, e)
	a = m.M
	if g == az {
		goto t
	}
	aA = m.G1
	aB = m.G6
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+51312)
	a = m.M
	V = g
	W = e
	X = i
	Y = -1
	goto n
p:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if l2 == v {
		D = v
		E = d
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if N == 0 {
		goto r
	}
	g = w
	e = d
	i = N
	goto i
o:
	as = m.G5
	if l2 == as {
		goto u
	}
	u = 0
	if l2 == u {
		C = u
		goto e
	}
	at = m.G1
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+34698)
	a = m.M
	C = u
	goto e
u:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = I + 117654
		aw = m.G27
		ax = *(*int32)(unsafe.Add(a, uint32(aw)))
		ay = m.Env.PyErr_Format(m, ax, I+11197, b)
		a = m.M
		C = H
		goto e
	}
	J = m.Env.PyDict_Size(m, h)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		g = J
		e = h
		i = 1
		goto i
	}
	L = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K + L
	g = J
	e = h
	i = L
	goto i
t:
	aD = m.Env.PyDict_Next(m, e, b+4, b+12, b+8)
	a = m.M
	if aD == 0 {
		O = 0
		n = g
		k = O
		j = e
		o = i
		p = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		n = g
		k = x
		j = e
		o = i
		p = 1
		goto c
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = P + Q
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = g
	k = aE
	j = e
	o = i
	p = Q
	goto c
s:
	aH = m.G20
	if R != aH {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI <= f {
		l = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(aJ+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if T < 1073741824 {
		A = z
		ae = T
		goto l
	}
	q = z
	goto b
v:
	U = m.Env.PyIter_Next(m, d)
	a = m.M
	if U != 0 {
		q = U
		goto b
	}
	aK = Fn6987(m)
	a = m.M
	V = w
	W = d
	X = 0
	Y = aK
	goto n
}
func Fn7008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, s, ae, o, af, h, t, u, ag, ah, ai, v, c, aj, ak int32
	var l, e, w, x, y, z, al, am, A, an, p, ao, B, f, i, j int32
	var C, D, E, d, F, G, H, I, J, K, ap, aq, q, r, L, N int32
	var O, P, k, g, Q, R, S, T, U, V, W, X, Y, n, Z, aa int32
	var ab, ac int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	s = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ae, o, af)
	a = m.M
	if h == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	c = h
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G43
	if aj != ak {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
n:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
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
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[152])))
	if A == 0 {
		goto p
	}
	f = A
	i = l
	j = e
	C = b + 8
	D = 1
q:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
r:
	d = m.Env.PyObject_Vectorcall(m, i, C, D, f)
	a = m.M
	if j == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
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
	if d == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = m.G43
	if ap == aq {
		goto s
	}
	k = d
	g = 0
	Q = b + 12
	R = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	S = Fn6812(m, k, Q, R)
	a = m.M
	if g == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if S == 0 {
		goto a
	}
	ac = S
u:
	m.G0 = b + 16
	return ac
a:
	ab = m.G1
	Fn6820(m, ab+83117, 273, ab+1532)
	a = m.M
	ac = 0
	goto u
l:
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		goto v
	}
	ag = m.G11
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, u, ah)
	a = m.M
	if ai == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	v = Fn6823(m, o)
	a = m.M
	if v == 0 {
		goto a
	}
	c = v
	goto d
i:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
p:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	n = l
	goto i
m:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	ao = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[152])))
	if B == p {
		n = c
		goto i
	}
	f = B
	i = c
	j = p
	C = b + 12
	D = -2147483648
	goto q
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
w:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
x:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	k = q
	g = r
	Q = b + 8
	R = 2
	goto t
}
func Fn7231(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+4451 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[153])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 68 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[153]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+966500+q<<2+2064))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn7320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 96630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+124823, b)
	a = m.M
a:
	H = m.G1
	Fn7068(m, H+96441, 57, H+1506)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn7068(m, L+96441, 57, L+1506)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	q = Fn7323(m, ai, ah+4474, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[156])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 40 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+966500+A<<2)+1560))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn7321(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+96630)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 96630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn7342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, f, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn7068(m, H+96490, 124, H+1506)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn7068(m, L+96490, 124, L+1506)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	p = Fn7323(m, ai, ah+4476, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[163])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 24 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[163]))) = A
	f = *(*int32)(unsafe.Add(a, uint32(z+966500+A<<2)+1632))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(f))) = t
	ac = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn7321(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+96630)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 96630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, r, s, v, X, Y, e, k, Z, aa, ab, l, w int32
	var h, x, n, y, ac, z, A, c, ad, o, ae, af, ag, B, C, ah int32
	var D, E, F, G, H, f, I, ai, t, aj, J, ak, p, K, L, i int32
	var N, O, P, Q, R, S, d, q, T, U, j int32
	var al, g int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 75118
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn7068(m, H+75102, 469, H+1506)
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
	Fn7068(m, N+75102, 469, N+1506)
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
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
m:
	ai = m.G2
	t = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[169])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	p = Fn7348(m, ai+4490, aj, f, J, J, ak)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[168])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 56 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+966500+A<<2)+2136))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	h = l
	goto e
g:
	X = m.G1
	Y = Fn7321(m, l3, l1+l2<<2, b+64, b+76, l2, r, X+75118)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 75118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn7417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, r, s, ab, o, p, ac, ad, e, ae, t, af, u, g, ag int32
	var ah, ai, v, w, x, y, z, A, aj, B, h, C, i, D, ak, E int32
	var F, j, al, am, G, H, I, J, c, K, L, an, q, ao, N, ap int32
	var k, O, P, f, Q, R, S, T, U, V, d, l, W, X, Y, Z int32
	var n int32
	var aq int64
	_, _ = ai, al
	aa = m.G0
	b = aa - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	if l2 == 0 {
		goto f
	}
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o <= -1 {
		goto a
	}
	if o == 0 {
		goto f
	}
	p = 0
	ac = m.G1
	ad = Fn7321(m, l2, p, b+32, b+44, p, o, ac+7318)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad < p {
		goto l
	}
	if e != 0 {
		h = e
		goto m
	}
	ae = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= t {
		goto g
	}
	A = t
n:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
g:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	h = B
m:
	C = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	if D < 1 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ak != 88 {
		goto h
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173]))) = F
	j = *(*int32)(unsafe.Add(a, uint32(E+966500+F<<2)+2424))
	base.MemoryFill(m, j, int32(0), int32(88))
	al = m.Env.PyObject_Init(m, j, i)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
q:
	an = m.G2
	q = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	N = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	k = Fn7348(m, an+4497, ao, c, N, N, ap)
	a = m.M
	if k == 0 {
		f = c
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		d = k
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		U = c
		V = k
		goto i
	}
	d = k
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Y {
		n = d
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	if Z != 0 {
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	n = d
e:
	m.G0 = b + 48
	return n
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
j:
	z = m.G1
	Fn7068(m, z+7302, 596, z+1506)
	a = m.M
	n = 0
	goto e
l:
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
f:
	if s < 0 {
		goto r
	}
	af = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	if u < 1073741824 {
		A = u
		goto n
	}
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7318
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30796
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+124823, b)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	goto b
c:
	Q = m.G1
	Fn7068(m, Q+7302, 596, Q+1506)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		d = 0
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	T = 0
	if S != 0 {
		d = T
		goto b
	}
	U = f
	V = T
	goto i
h:
	am = *(*int32)(unsafe.Add(a, uint32(i)+152))
	G = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	if G != 0 {
		c = G
		goto o
	}
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		f = H
		goto c
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	f = J
	goto c
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 70083
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+124823, b)
	a = m.M
a:
	H = m.G1
	Fn7794(m, H+69793, 116, H+729)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn7794(m, L+69793, 116, L+729)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	q = Fn7919(m, ai, ah+4907, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 44 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+971748+A<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn7905(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+70083)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 70083
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8077(m *base.Module, l0 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, b, r, s, c, t, u, d, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int32
	var H, I, k, J, K, l, L, N, n, O, P, o, Q, R, p, S int32
	var T, ad, U, q, ae, V, af int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+196))
	if X == 0 {
		goto a
	}
	Y = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if Y != 0 {
		goto a
	}
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab != Z+5018 {
		goto a
	}
	ac = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ac != 0 {
		goto p
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ad = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	if 7 < q {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ae != 64 {
		goto q
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[184]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(V+973012+q<<2+1096))) = l0
	return
p:
	return
q:
	af = *(*int32)(unsafe.Add(a, uint32(U)+160))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto p
}
func Fn8157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn7979(m, H+73466, 150, H+2741)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn7979(m, L+73466, 150, L+2741)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	p = Fn8120(m, ai, ah+5032, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[186])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+973012+A<<2)+1132))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn8118(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+73993)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn8379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 47930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn8198(m, H+47902, 183, H+1478)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn8198(m, L+47902, 183, L+1478)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	p = Fn8370(m, ai, ah+5168, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[195]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+974228+A<<2)+1448))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn8368(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+47930)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, c, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, d, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn8198(m, H+73803, 254, H+1478)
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
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn8198(m, L+73803, 254, L+1478)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	p = Fn8370(m, ai, ah+5171, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	d = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 36 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[202]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+974228+A<<2)+1556))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ac = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn8368(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+73993)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn8198(m, H+66716, 277, H+1478)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn8198(m, L+66716, 277, L+1478)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	p = Fn8370(m, ai, ah+5174, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[206])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+974228+A<<2)+1664))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn8368(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+66744)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 66744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn8417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 19434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+124823, b)
	a = m.M
a:
	H = m.G1
	Fn8198(m, H+19357, 438, H+1478)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn8198(m, L+19357, 438, L+1478)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	q = Fn8370(m, ai, ah+5179, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[211])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 40 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+974228+A<<2)+1916))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn8368(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+19434)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 19434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, D, al, E, F, d, am, q, an, G, c, ao, r int32
	var H, ap, e, I, J, l, K, n, o, L, aq, N, ar, as, at, s int32
	var O, P, t, u, Q, au, R, S, i, T, av, v, w, x, U, aw int32
	var V, y, W, ax, X, Y, ay, az, Z, aA, aa, ab, f, aB, z, aC int32
	var ac, j, ad, ae, k, A, af, p, ag, ah, ai, g int32
	var B, C int64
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[216])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 28 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[216]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+978260+F<<2)+412))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	am = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	g = d
a:
	m.G0 = b + 32
	return g
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	q = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if G == q {
		g = q
		goto a
	}
	g = G
	goto a
k:
	r = c + h
	if r < 6 {
		e = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, r<<2)
	a = m.M
	if H != 0 {
		e = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	I = c & 3
	if uint32(c) < 4 {
		O = 0
		goto l
	}
	J = 0
	l = J
	K = J
m:
	n = e + l
	o = l1 + l
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+L)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	s = K + N
	if c&2147483644 != s {
		l = l + L
		K = s
		goto m
	}
	if I == 0 {
		goto f
	}
	O = s
l:
	P = O << 2
	t = e + P
	u = P + l1 + 16
	Q = I
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	R = 4
	S = Q + -1
	if S != 0 {
		t = t + R
		u = u + R
		Q = S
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
	A = e + c<<2
	af = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ai = af + 1
	if ai < r {
		A = A + 4
		af = ai
		goto q
	}
p:
	if e == b {
		g = k
		goto a
	}
	m.Env.PyMem_Free(m, e)
	a = m.M
	g = k
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	v = i + 16
	w = e + c<<2
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		V = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aw
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		X = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = ax
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	Y = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		v = v + Y
		w = w + Y
		goto s
	}
r:
	az = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[216])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 28 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[216]))) = ab
	f = *(*int32)(unsafe.Add(a, uint32(aa+978260+ab<<2)+412))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	aB = m.Env.PyObject_Init(m, f, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	j = f
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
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
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	if ac == z {
		j = z
		goto h
	}
	j = ac
	goto h
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, g, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, h, O, P, Q, R, S, T, d, r, U, V, i int32
	var an, j int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 29543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+124823, b)
	a = m.M
a:
	I = m.G1
	Fn8873(m, I+29539, 304, I+775)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		i = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn8873(m, O+29539, 304, O+775)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	q = Fn9031(m, ak, aj+5542, al, f, K, K, am)
	a = m.M
	if q == 0 {
		h = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
n:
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 40 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[219]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+978756+B<<2)+1980))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn8992(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+29543, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 29543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn9056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, t, Y, Z, d, j, aa, ab, ac, k int32
	var w, g, x, l, y, ad, z, A, f, ae, n, af, ag, ah, B, C int32
	var ai, D, E, F, G, H, e, I, aj, o, ak, al, J, am, p, K int32
	var L, h, N, O, P, Q, R, S, c, q, T, U, i int32
	var an, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+124823, b)
	a = m.M
a:
	H = m.G1
	Fn8873(m, H+59363, 422, H+775)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		i = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn8873(m, N+59363, 422, N+775)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	aj = m.G2
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227])))
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	p = Fn9031(m, ak, aj+5544, al, e, J, J, am)
	a = m.M
	if p == 0 {
		h = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		R = p
		S = e
		goto h
	}
	c = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		h = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	h = G
	goto d
n:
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
e:
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ad != 20 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[225]))) = A
	f = *(*int32)(unsafe.Add(a, uint32(z+978756+A<<2)+2052))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	ae = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	t = 0
	Y = m.G1
	Z = Fn8992(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Y+59397, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < t {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 59397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn9561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 36868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+124823, b)
	a = m.M
a:
	I = m.G1
	Fn9193(m, I+36841, 371, I+967)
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
	Fn9193(m, N+36841, 371, N+967)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	p = Fn9518(m, aj, ai+5769, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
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
n:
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[229])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[230]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+981428+B<<2)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn9492(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+36868, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 36868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn9591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, s, t, w, u, V, W, d, n, X, Y, Z, o int32
	var x, e, aa, y, ab, z, ac, p, ad, ae, af, A, B, ag, c, C int32
	var D, ah, ai, aj, ak, E, F, G, H, q, al, am, r, an, ao, i int32
	var f, I, J, g, h, K, L, N, O, P, j, k, Q, R, S, l int32
	var ap int64
	_, _ = Z, af
	v = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 89736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+124823, b)
	a = m.M
a:
	S = m.G1
	Fn9193(m, S+89702, 553, S+967)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
h:
	C = 554
	D = 0
	if c != 0 {
		goto m
	}
	g = 0
	h = C
b:
	Fn9145(m, g)
	a = m.M
	K = m.G1
	Fn9193(m, K+89702, h, K+967)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L != 0 {
		j = L
		k = D
		goto d
	}
	l = D
	goto c
n:
	ag = m.Env.PyObject_GetAttr(m, e, y)
	a = m.M
	c = ag
	goto h
o:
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
e:
	aa = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[237])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if z == 0 {
		goto n
	}
	ac = m.T0[z].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	c = ac
	goto h
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn9492(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, V+89736, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < u {
		goto o
	}
	if l2 != 0 {
		e = d
		goto e
	}
	if d != 0 {
		e = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 89736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+124823, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto g
d:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		l = k
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto c
r:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		j = e
		k = N
		goto d
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	j = e
	k = P
	goto d
m:
	ah = m.G31
	if c == ah {
		goto i
	}
	ai = m.G30
	if c == ai {
		goto i
	}
	aj = m.G5
	if c != aj {
		goto s
	}
i:
	ak = m.G31
	F = base.B2i32(c == ak)
t:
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
	if F == 0 {
		goto r
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	r = 555
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	i = Fn9203(m, ao, b+60, -2147483647, q)
	a = m.M
	if i == q {
		g = q
		h = r
		goto b
	}
	f = 0
	Fn9242(m, i, f, f, f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		g = f
		h = r
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		g = f
		h = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = f
	h = r
	goto b
s:
	E = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if E < 0 {
		g = c
		h = C
		goto b
	}
	F = E
	goto t
}
func Fn9592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, s, t, w, u, V, W, d, n, X, Y, Z, o int32
	var x, e, aa, y, ab, z, ac, p, ad, ae, af, A, B, ag, c, C int32
	var D, ah, ai, aj, ak, E, F, G, H, q, al, am, r, an, ao, i int32
	var f, I, J, g, h, K, L, N, O, P, j, k, Q, R, S, l int32
	var ap int64
	_, _ = Z, af
	v = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 34256
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+124823, b)
	a = m.M
a:
	S = m.G1
	Fn9193(m, S+34222, 557, S+967)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
h:
	C = 558
	D = 0
	if c != 0 {
		goto m
	}
	g = 0
	h = C
b:
	Fn9145(m, g)
	a = m.M
	K = m.G1
	Fn9193(m, K+34222, h, K+967)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L != 0 {
		j = L
		k = D
		goto d
	}
	l = D
	goto c
n:
	ag = m.Env.PyObject_GetAttr(m, e, y)
	a = m.M
	c = ag
	goto h
o:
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
e:
	aa = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[239])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if z == 0 {
		goto n
	}
	ac = m.T0[z].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	c = ac
	goto h
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto e
g:
	u = 0
	V = m.G1
	W = Fn9492(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, V+34256, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < u {
		goto o
	}
	if l2 != 0 {
		e = d
		goto e
	}
	if d != 0 {
		e = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 34256
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, n+124823, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto g
d:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		l = k
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto c
r:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		j = e
		k = N
		goto d
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	j = e
	k = P
	goto d
m:
	ah = m.G31
	if c == ah {
		goto i
	}
	ai = m.G30
	if c == ai {
		goto i
	}
	aj = m.G5
	if c != aj {
		goto s
	}
i:
	ak = m.G31
	F = base.B2i32(c == ak)
t:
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
	if F == 0 {
		goto r
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	r = 559
	an = m.G6
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	i = Fn9203(m, ao, b+60, -2147483647, q)
	a = m.M
	if i == q {
		g = q
		h = r
		goto b
	}
	f = 0
	Fn9242(m, i, f, f, f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		g = f
		h = r
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		g = f
		h = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = f
	h = r
	goto b
s:
	E = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if E < 0 {
		g = c
		h = C
		goto b
	}
	F = E
	goto t
}
func Fn9595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, e, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 25533
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+124823, b)
	a = m.M
a:
	I = m.G1
	Fn9193(m, I+25499, 575, I+967)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn9193(m, N+25499, 575, N+967)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	p = Fn9518(m, aj, ai+5772, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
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
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[241])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+981428+B<<2)+uint32(_consts[246])))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ad = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn9492(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+25533, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 25533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn9775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, V, o, p, u, W, X, d, j, Y, Z, aa, k, v int32
	var c, ab, w, ac, x, ad, l, ae, af, ag, y, z, ah, e, A, q int32
	var ai, aj, B, C, D, r, E, ak, F, al, G, am, an, f, H, I int32
	var J, K, L, N, O, ao, ap, aq, n, P, s, Q, g, h, R, S int32
	var T, i int32
	var ar int64
	_, _ = aa, ag
	t = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	V = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	if l3 == t {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 75907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125401
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+124823, b)
	a = m.M
a:
	T = m.G1
	Fn9736(m, T+75886, 13, T+1928)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	A = 20
	q = 0
	if e == q {
		H = A
		goto h
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[249])))
	B = m.Env.PyObject_HasAttrWithError(m, e, aj)
	a = m.M
	if B == -1 {
		I = e
		J = A
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if B != 0 {
		goto o
	}
	r = m.G30
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E < 1073741824 {
		s = r
		Q = E
		goto k
	}
	g = r
	h = c
c:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		i = g
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto b
p:
	ah = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	e = ah
	goto g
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
d:
	ab = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[248])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if x == 0 {
		goto p
	}
	ad = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	e = ad
	goto g
e:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	W = m.G1
	X = Fn9776(m, l3, l1+l2<<2, b+64, b+76, l2, o, W+75907)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 75907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+124823, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
	g = s
	h = c
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ao = m.G5
	ap = m.G31
	aq = m.G30
	if f == ao {
		goto u
	}
	n = ap
v:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= P {
		g = n
		h = c
		goto c
	}
	s = n
	Q = P
	goto k
i:
	Fn9726(m, I)
	a = m.M
	K = m.G1
	Fn9736(m, K+75886, J, K+1928)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		g = q
		h = L
		goto c
	}
	i = q
	goto b
h:
	I = 0
	J = H
	goto i
o:
	ak = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[249])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if G == 0 {
		goto w
	}
	am = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	f = am
x:
	if f != 0 {
		goto t
	}
	H = 21
	goto h
w:
	an = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	f = an
	goto x
u:
	n = aq
	goto v
}
func Fn10460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, r int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn10270(m, H+77024, 90, H+1767)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn10270(m, L+77024, 90, L+1767)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	p = Fn10445(m, ai, ah+6393, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[251])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[252])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 32 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[252]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+990932+A<<2)+1428))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn10443(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+77164)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 77164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn10494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn10270(m, H+77093, 386, H+1767)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn10270(m, L+77093, 386, L+1767)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	p = Fn10445(m, ai, ah+6399, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[258])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[259])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+990932+A<<2)+1644))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn10443(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+77164)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 77164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn10510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var h, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, i, ai, aj, ak, al, am, q, J int32
	var K, j, L, N, O, P, Q, R, d, r, S, T, k int32
	var an, g int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14515
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+124823, b)
	a = m.M
a:
	H = m.G1
	Fn10270(m, H+14322, 511, H+1767)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		k = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn10270(m, L+14322, 511, L+1767)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = j
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
m:
	ah = m.G2
	i = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	q = Fn10445(m, ai, ah+6402, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		j = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		j = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	j = G
	goto d
n:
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
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[262])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[263])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 48 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+990932+A<<2)+1752))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	W = m.G1
	X = Fn10443(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+14515)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn10531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14836
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+124823, b)
	a = m.M
a:
	H = m.G1
	Fn10270(m, H+14786, 577, H+1767)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn10270(m, L+14786, 577, L+1767)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	q = Fn10445(m, ai, ah+6406, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[267])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[268])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 44 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+990932+A<<2)+1896))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn10443(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+14836)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14836
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn10533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, s, t, v, W, X, e, l, Y, Z, aa, n, w int32
	var g, x, o, y, ab, z, A, c, ac, p, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, q, J int32
	var K, i, L, N, O, P, Q, R, d, r, S, T, j int32
	var an, k int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 9275
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, p+124823, b)
	a = m.M
a:
	H = m.G1
	Fn10270(m, H+9253, 592, H+1767)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		j = d
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = Q
	goto b
d:
	L = m.G1
	Fn10270(m, L+9253, 592, L+1767)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		d = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	q = Fn10445(m, ai, ah+6407, aj, f, ak, al, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		d = q
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = q
		R = f
		goto h
	}
	d = q
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[272])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[273])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ab != 44 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[273]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+990932+A<<2)+1932))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ac = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	W = m.G1
	X = Fn10443(m, l3, l1+l2<<2, b+64, b+76, l2, s, W+9275)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 9275
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+124823, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn10852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, W, X, d, k, Y, Z, aa, l, w int32
	var g, x, n, y, ab, z, A, e, ac, o, ad, ae, af, B, C, ag int32
	var D, E, F, G, H, f, I, ah, h, ai, aj, ak, al, am, p, J int32
	var K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an, t int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 18358
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn10708(m, H+18337, 172, H+1833)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn10708(m, L+18337, 172, L+1833)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284])))
	p = Fn10842(m, ai, ah+6656, aj, f, ak, al, am)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		Q = p
		R = f
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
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
n:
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
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[278])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[279])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 28 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[279]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(z+993876+A<<2)+972))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	ac = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	W = m.G1
	X = Fn10815(m, l3, l1+l2<<2, b+64, b+76, l2, r, W+18358)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < 0 {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 18358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn11436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, j, w, W, g, o, x, p, y, z int32
	var A, B, h, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, c, ab, ac, ad, ae, af, k, H, I, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, l, O, P, b, az, aA, i, Q, n int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if v != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ge(aB, aC) == 0 {
		goto c
	}
	return 1
d:
	return int32(uint32(n^-1) >> 31)
e:
	if i != 0 {
		goto j
	}
	return 1
c:
	return 0
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto l
	}
	return -1
h:
	V = m.G36
	if f != V {
		goto m
	}
	j = 1
	if l0 == l1 {
		b = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G36
	if w != W {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto o
	}
	h = int32(uint32(g) >> 3)
p:
	if h == 0 {
		b = j
		goto a
	}
	if h == 1 {
		goto k
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
q:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X - Y
	if uint32(s) < 2 {
		i = t
		goto e
	}
	D = -4
	if t == 0 {
		q = q + D
		r = r + D
		s = s + -1
		goto q
	}
	i = t
	goto e
i:
	T = m.G36
	if v != T {
		goto b
	}
	U = Fn11437(m, l0, l1)
	a = m.M
	return U
m:
	ag = m.G17
	if f != ag {
		goto r
	}
	if l0 != l1 {
		goto s
	}
	return 1
n:
	Z = m.G35
	if w != Z {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto t
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto c
o:
	x = 3
	p = g & x
	y = o & x
	if !(uint32(p) <= uint32(y)) {
		n = -1
		goto d
	}
	if !(uint32(y) <= uint32(p)) {
		n = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(o)>>(uint(z)%32))) * (1 - p)
	if B != 0 {
		n = B
		goto d
	}
	h = A
	goto p
t:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto u
	}
	if base.F64_le(e, float64(0)) == 0 {
		goto c
	}
	b = j
	goto a
u:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	G = 1
	if uint32(G) < uint32(F) {
		goto c
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = G
		goto a
	}
w:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto x
	}
	return -1
v:
	if F == 0 {
		b = j
		goto a
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto w
x:
	ab = m.G31
	if c == ab {
		goto f
	}
	ac = m.G30
	if c == ac {
		goto f
	}
	ad = m.G5
	if c != ad {
		goto y
	}
f:
	ae = m.G31
	k = base.B2i32(c == ae)
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return k
y:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	k = af
	goto z
r:
	ak = m.G37
	if f != ak {
		goto A
	}
	if l0 != l1 {
		goto B
	}
	return 1
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G17
	if ah != ai {
		goto b
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
C:
	return int32(uint32(K^-1) >> 31)
A:
	ap = m.G38
	if f != ap {
		goto b
	}
	if l0 != l1 {
		goto D
	}
	return 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G37
	if L == al {
		am = Fn11441(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G38
	if L != an {
		goto b
	}
	ao = Fn11442(m, l0, l1)
	a = m.M
	return ao
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N == aq {
		ar = Fn11443(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G37
	if N != as {
		goto b
	}
	at = Fn11444(m, l0, l1)
	a = m.M
	return at
l:
	au = m.G31
	if d == au {
		goto g
	}
	av = m.G30
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G31
	l = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = l
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = l
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ay
	goto F
j:
	if g&2 != 0 {
		goto G
	}
	Q = i
H:
	n = Q
	goto d
G:
	Q = 0 - i
	goto H
}
func Fn11452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Q, b, R, p, q, u, S, T, e, l, U, V, W, n, v int32
	var f, X, w, Y, x, Z, o, aa, ab, ac, y, z, ad, d, g, ae int32
	var A, af, B, ag, ah, c, C, D, ai, aj, ak, al, E, F, G, H int32
	var I, am, an, h, J, r, s, K, L, i, j, N, O, P, k int32
	var ao int64
	_, _ = W, ac
	t = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	R = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 64831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, o+124823, b)
	a = m.M
a:
	P = m.G1
	Fn11358(m, P+64694, 127, P+2301)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
f:
	g = 0
	if d == g {
		r = g
		s = g
		goto g
	}
	ae = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[287])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if B == 0 {
		goto n
	}
	ag = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	c = ag
o:
	if c != 0 {
		goto p
	}
	r = 0
	s = d
g:
	Fn11346(m, s)
	a = m.M
	Fn11346(m, r)
	a = m.M
	K = m.G1
	Fn11358(m, K+64694, 128, K+2301)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		k = g
		goto b
	}
	i = L
	j = g
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		k = j
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
q:
	ad = m.Env.PyObject_GetAttr(m, f, w)
	a = m.M
	d = ad
	goto f
r:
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
c:
	X = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[286])))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if x == 0 {
		goto q
	}
	Z = m.T0[x].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	d = Z
	goto f
d:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	f = n
	goto c
e:
	S = m.G1
	T = Fn11429(m, l3, l1+l2<<2, b+64, b+76, l2, p, S+64831)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto r
	}
	if l2 != 0 {
		f = e
		goto c
	}
	if e != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 64831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, l+124823, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
n:
	ah = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	c = ah
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ai = m.G31
	if c == ai {
		goto j
	}
	aj = m.G30
	if c == aj {
		goto j
	}
	ak = m.G5
	if c != ak {
		goto u
	}
j:
	al = m.G31
	G = base.B2i32(c == al)
v:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	am = m.G31
	an = m.G30
	if G != 0 {
		goto w
	}
	h = am
x:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		i = f
		j = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	i = f
	j = h
	goto h
u:
	E = 0
	F = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if F < E {
		r = c
		s = E
		goto g
	}
	G = F
	goto v
w:
	h = an
	goto x
}
func Fn11538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, v, S, T, U, V, j, w, W, g, o, x, p, y, z int32
	var A, B, h, C, q, r, s, X, Y, t, D, Z, u, E, aa, F int32
	var G, c, ab, ac, ad, ae, af, k, H, I, ag, ah, ai, J, K, aj int32
	var ak, L, al, am, an, ao, ap, N, aq, ar, as, at, d, au, av, aw int32
	var ax, ay, l, O, P, b, az, aA, i, Q, n int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G35
	if f != R {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G35
	if v != S {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aB, aC) == 0 {
		goto c
	}
	return 1
d:
	return base.B2i32(n < 1)
e:
	if i != 0 {
		goto j
	}
	return 1
c:
	return 0
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = az - aA
	goto e
a:
	return b
b:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto l
	}
	return -1
h:
	V = m.G36
	if f != V {
		goto m
	}
	j = 1
	if l0 == l1 {
		b = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G36
	if w != W {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto o
	}
	h = int32(uint32(g) >> 3)
p:
	if h == 0 {
		b = j
		goto a
	}
	if h == 1 {
		goto k
	}
	C = h<<2 + 8
	q = l0 + C
	r = l1 + C
	s = h
q:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X - Y
	if uint32(s) < 2 {
		i = t
		goto e
	}
	D = -4
	if t == 0 {
		q = q + D
		r = r + D
		s = s + -1
		goto q
	}
	i = t
	goto e
i:
	T = m.G36
	if v != T {
		goto b
	}
	U = Fn11473(m, l0, l1)
	a = m.M
	return U
m:
	ag = m.G17
	if f != ag {
		goto r
	}
	if l0 != l1 {
		goto s
	}
	return 1
n:
	Z = m.G35
	if w != Z {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(u) {
		goto t
	}
	E = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ge(e, base.F64_convert_i32_s(aa*(E-u&3))) != 0 {
		b = E
		goto a
	}
	goto c
o:
	x = 3
	p = g & x
	y = o & x
	if !(uint32(p) <= uint32(y)) {
		n = -1
		goto d
	}
	if !(uint32(y) <= uint32(p)) {
		n = 1
		goto d
	}
	z = 3
	A = int32(uint32(g) >> (uint(z) % 32))
	B = (A - int32(uint32(o)>>(uint(z)%32))) * (1 - p)
	if B != 0 {
		n = B
		goto d
	}
	h = A
	goto p
t:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto u
	}
	if base.F64_ge(e, float64(0)) == 0 {
		goto c
	}
	b = j
	goto a
u:
	F = u & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	G = 1
	if uint32(G) < uint32(F) {
		b = G
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto c
	}
w:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto x
	}
	return -1
v:
	if F == 0 {
		goto c
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = j
		goto a
	}
	goto w
x:
	ab = m.G31
	if c == ab {
		goto f
	}
	ac = m.G30
	if c == ac {
		goto f
	}
	ad = m.G5
	if c != ad {
		goto y
	}
f:
	ae = m.G31
	k = base.B2i32(c == ae)
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return k
y:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	k = af
	goto z
r:
	ak = m.G37
	if f != ak {
		goto A
	}
	if l0 != l1 {
		goto B
	}
	return 1
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G17
	if ah != ai {
		goto b
	}
	J = -1
	K = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if K != J {
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		b = J
		goto a
	}
C:
	return base.B2i32(K < 1)
A:
	ap = m.G38
	if f != ap {
		goto b
	}
	if l0 != l1 {
		goto D
	}
	return 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G37
	if L == al {
		am = Fn11539(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G38
	if L != an {
		goto b
	}
	ao = Fn11540(m, l0, l1)
	a = m.M
	return ao
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G38
	if N == aq {
		ar = Fn11541(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G37
	if N != as {
		goto b
	}
	at = Fn11542(m, l0, l1)
	a = m.M
	return at
l:
	au = m.G31
	if d == au {
		goto g
	}
	av = m.G30
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto E
	}
g:
	ax = m.G31
	l = base.B2i32(d == ax)
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		b = l
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = l
	goto a
E:
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ay
	goto F
j:
	if g&2 != 0 {
		goto G
	}
	Q = i
H:
	n = Q
	goto d
G:
	Q = 0 - i
	goto H
}
func Fn11553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, N, b, O, n, o, q, P, Q, e, i, R, S, T, j, r int32
	var d, U, V, W, s, X, t, Y, k, Z, aa, ab, u, v, ac, c int32
	var g, ad, ae, af, ag, w, x, y, z, ah, ai, aj, A, ak, B, al int32
	var am, an, ao, C, D, E, F, G, H, f, I, h, J, K, L, l int32
	var ap int64
	_, _ = T, ab
	p = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	O = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == p {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 62938
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+124823, b)
	a = m.M
a:
	L = m.G1
	Fn11358(m, L+62909, 909, L+2301)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		l = h
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = h
	goto d
b:
	I = m.G1
	Fn11358(m, I+62909, f, I+2301)
	a = m.M
	h = 0
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		f = g
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = g
	goto b
h:
	aj = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[289])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	if B == 0 {
		goto o
	}
	al = m.G31
	am = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, d, A, al)
	a = m.M
	C = am
p:
	if 0 <= C {
		goto q
	}
	f = 914
	goto b
i:
	g = 913
	if c == 0 {
		f = g
		goto b
	}
	ad = m.G31
	if c == ad {
		goto j
	}
	ae = m.G30
	if c == ae {
		goto j
	}
	af = m.G5
	if c != af {
		goto r
	}
j:
	ag = m.G31
	x = base.B2i32(c == ag)
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto k
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if x == 0 {
		goto h
	}
	ah = m.G23
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn11430(m, ai)
	a = m.M
	f = g
	goto b
t:
	ac = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = ac
	goto i
u:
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
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[288])))
	if V == 0 {
		goto h
	}
	W = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[289])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if t == 0 {
		goto t
	}
	Y = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = Y
	goto i
f:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	d = j
	goto c
g:
	P = m.G1
	Q = Fn11429(m, l3, l1+l2<<2, b+64, b+76, l2, n, P+62938)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q < 0 {
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 62938
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125401
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, i+124823, b+32)
	a = m.M
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto g
r:
	w = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if w < 0 {
		goto n
	}
	x = w
	goto s
o:
	an = m.G31
	ao = m.Env.PyObject_SetAttr(m, d, A, an)
	a = m.M
	C = ao
	goto p
q:
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		h = D
		goto e
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	h = F
	goto e
}
func Fn12182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, r, s, w, t, Y, Z, d, j, aa, ab, ac, k int32
	var x, g, y, l, z, ad, A, B, e, ae, n, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, o, ak, al, K, am, p, L int32
	var N, h, O, P, Q, R, S, T, c, q, U, V, i int32
	var an, u int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 13360
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125401
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+124823, b)
	a = m.M
a:
	I = m.G1
	Fn11952(m, I+13346, 545, I+1743)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		i = c
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = S
	goto b
d:
	O = m.G1
	Fn11952(m, O+13346, 545, O+1743)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		c = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		c = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	aj = m.G2
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[293])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[294])))
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[295])))
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	p = Fn12165(m, ak, aj+7415, al, f, K, K, am)
	a = m.M
	if p == 0 {
		h = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		c = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = p
		T = f
		goto h
	}
	c = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[291])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[292])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ad != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[292]))) = B
	e = *(*int32)(unsafe.Add(a, uint32(A+1003508+B<<2)+2276))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	ae = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto e
g:
	t = 0
	Y = m.G1
	Z = Fn12121(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Y+13360, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < t {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 13360
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125401
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn12293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, D, al, E, F, d, am, s, an, G, c, ao, t int32
	var H, ap, e, I, J, l, K, n, o, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, i, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, f, aB, B, aC int32
	var ac, j, ad, ae, k, C, af, p, ag, ah, ai, g int32
	var q, r int64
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[297])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 32 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[297]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+1006196+F<<2)+304))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	am = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	g = d
a:
	m.G0 = b + 32
	return g
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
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
	t = c + h
	if t < 6 {
		e = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		e = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	I = c & 3
	if uint32(c) < 4 {
		O = 0
		goto l
	}
	J = 0
	l = J
	K = J
m:
	n = e + l
	o = l1 + l
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(o+L)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(n+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = at
	u = K + N
	if c&2147483644 != u {
		l = l + L
		K = u
		goto m
	}
	if I == 0 {
		goto f
	}
	O = u
l:
	P = O << 2
	v = e + P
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
	C = e + c<<2
	af = c
q:
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	ai = af + 1
	if ai < t {
		C = C + 4
		af = ai
		goto q
	}
p:
	if e == b {
		g = k
		goto a
	}
	m.Env.PyMem_Free(m, e)
	a = m.M
	g = k
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = i + 16
	y = e + c<<2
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[297])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 32 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[297]))) = ab
	f = *(*int32)(unsafe.Add(a, uint32(aa+1006196+ab<<2)+304))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	aB = m.Env.PyObject_Init(m, f, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	j = f
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		j = B
		goto h
	}
	j = ac
	goto h
}
func Fn13162(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, e, C, D, E, F, G, H, I, J, K, L, p int32
	var f, N, O, P, Q, R, S, T, U, V, q, g, W, X, Y, Z int32
	var aa, ab, ac, ad, r, i, ae, af, ag, ah, ai, s, d, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, t, j, av, aw, ax, ay, az int32
	var u, h, aA, aB, aC, aD, aE, aF, aG, aH, v, w, x, l, y, n int32
	var z, A, k int32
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
	e = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	p = Fn13173(m, b+28, b+32, J, K, L, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	q = Fn13173(m, b+24, b+32, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	r = Fn13173(m, b+20, b+32, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[320])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[321])))
	s = Fn13173(m, b+16, b+32, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	t = Fn13173(m, b+12, b+32, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[320])))
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	u = Fn13173(m, b+8, b+32, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[334])))
	v = Fn13173(m, b+4, b+32, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[335]))) = v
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
func Fn13435(m *base.Module) int32 {
	a := m.M
	var z, b, k, A, l, B, n, C, D, E, F, G, H, e, I, o int32
	var J, p, K, L, N, O, P, Q, f, R, q, S, r, T, U, V int32
	var W, X, Y, g, Z, s, aa, t, ab, ac, ad, ae, af, ag, h, ah int32
	var u, ai, v, aj, ak, al, am, an, ao, i, ap, w, aq, x, ar, as int32
	var at, au, av, aw, c, ax, ay, j, y, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = B, G, J, P, S, X, aa, af, ai, an, aq, av
	z = m.G0
	b = z - 96
	m.G0 = b
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[336])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[337])))
	B = m.Env.PyObject_GetOptionalAttr(m, A, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338]))) = n
		I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
		J = m.Env.PyObject_GetOptionalAttr(m, I, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[340]))) = p
			R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[336])))
			q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
			S = m.Env.PyObject_GetOptionalAttr(m, R, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[342]))) = r
				Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[336])))
				s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
				aa = m.Env.PyObject_GetOptionalAttr(m, Z, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[344]))) = t
					ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[336])))
					u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[345])))
					ai = m.Env.PyObject_GetOptionalAttr(m, ah, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346]))) = v
						ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
						w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[347])))
						aq = m.Env.PyObject_GetOptionalAttr(m, ap, w, b+92)
						a = m.M
						x = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if x != 0 {
							c = m.G1
							ax = m.G56
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[348]))) = ax
							ay = m.G20
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[349]))) = ay
							j = m.G9
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[350]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[351]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[352]))) = j
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[353]))) = x
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[354]))) = c + 1016432
							y = c + 1016316
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355]))) = y
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[356]))) = c + 1016440
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[357]))) = y
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[358]))) = c + 1016248
							d = 0
						} else {
							ar = m.Env.PyErr_Occurred(m)
							a = m.M
							if ar != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
								as = m.G1
								at = m.G15
								au = *(*int32)(unsafe.Add(a, uint32(at)))
								av = m.Env.PyErr_Format(m, au, as+90162, b+80)
								a = m.M
							}
							aw = m.G1
							*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[353]))) = 0
							d = -1
						}
					} else {
						aj = m.Env.PyErr_Occurred(m)
						a = m.M
						if aj != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							ak = m.G1
							al = m.G15
							am = *(*int32)(unsafe.Add(a, uint32(al)))
							an = m.Env.PyErr_Format(m, am, ak+90162, b+64)
							a = m.M
						}
						ao = m.G1
						*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[346]))) = 0
						d = -1
					}
				} else {
					ab = m.Env.PyErr_Occurred(m)
					a = m.M
					if ab != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ac = m.G1
						ad = m.G15
						ae = *(*int32)(unsafe.Add(a, uint32(ad)))
						af = m.Env.PyErr_Format(m, ae, ac+90162, b+48)
						a = m.M
					}
					ag = m.G1
					*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[344]))) = 0
					d = -1
				}
			} else {
				T = m.Env.PyErr_Occurred(m)
				a = m.M
				if T != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					U = m.G1
					V = m.G15
					W = *(*int32)(unsafe.Add(a, uint32(V)))
					X = m.Env.PyErr_Format(m, W, U+90162, b+32)
					a = m.M
				}
				Y = m.G1
				*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[342]))) = 0
				d = -1
			}
		} else {
			K = m.Env.PyErr_Occurred(m)
			a = m.M
			if K != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				L = m.G1
				N = m.G15
				O = *(*int32)(unsafe.Add(a, uint32(N)))
				P = m.Env.PyErr_Format(m, O, L+90162, b+16)
				a = m.M
			}
			Q = m.G1
			*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[340]))) = 0
			d = -1
		}
	} else {
		C = m.Env.PyErr_Occurred(m)
		a = m.M
		if C != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			D = m.G1
			E = m.G15
			F = *(*int32)(unsafe.Add(a, uint32(E)))
			G = m.Env.PyErr_Format(m, F, D+90162, b)
			a = m.M
		}
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[338]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn13491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, aw, c, E, ax, d, ay, az, aA, aB, F int32
	var aC, G, r, H, s, t, I, J, u, K, aD, g, L, v, w, N int32
	var aE, O, x, f, aF, aG, aH, l, y, P, z, Q, aI, R, A, S int32
	var aJ, T, h, B, aK, C, aL, U, V, W, n, X, Y, aM, aN, aO int32
	var Z, aP, aQ, aR, i, aa, ab, aS, ac, ad, o, ae, af, j, ag, ah int32
	var aT, D, p, ai, aj, aU, aV, k, ak, al, am, an, ao, q, ap, aq int32
	var e int32
	_, _ = aR, aV
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	if as == 0 {
		goto q
	}
	au = m.G1
	av = m.G25
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+62585)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ax = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l1 == d {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA&64 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < F {
		goto k
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aC&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aL = Fn13494(m, c)
	a = m.M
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
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aL {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ap = Fn13477(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 1 {
		goto y
	}
	e = aq
	goto a
e:
	Fn13495(m, l1, l2, l3)
	a = m.M
	goto x
w:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[359])))
	if aN != aO {
		goto z
	}
	Z = Fn13491(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = j
	goto a
f:
	aK = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aK
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aD = m.G14
	g = base.B2i32(d == aD)
	goto b
B:
	w = d + 16
	N = v
F:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aE {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aH&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aJ = m.G14
	if f == aJ {
		h = l
		goto d
	}
	goto c
N:
	Fn13482(m, l0)
	a = m.M
	goto e
z:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[360])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	o = Fn13451(m, i, b|4, ad+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		j = o
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = Fn13483(m, aU, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn13477(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = ao
		goto a
	}
	Fn13478(m, ak, ao, 0)
	a = m.M
	e = an
	goto a
y:
	Fn13478(m, ap, aq, 0)
	a = m.M
	e = q
	goto a
}
func Fn14373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, r, s, w, t, X, Y, d, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, f, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, e, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, c, q, T, U, j int32
	var ao, u int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 110382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+124823, b)
	a = m.M
a:
	I = m.G1
	Fn14065(m, I+109700, 271, I+2827)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = c
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = R
	goto b
d:
	N = m.G1
	Fn14065(m, N+109700, 271, N+2827)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		c = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[364])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[366])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[367])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[368])))
	p = Fn14332(m, aj, ai+8609, ak, e, al, am, an)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		R = p
		S = e
		goto h
	}
	c = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		e = E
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
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[362])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[363])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 24 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[363]))) = B
	f = *(*int32)(unsafe.Add(a, uint32(A+1019348+B<<2)+2320))
	u = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = u
	ad = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	t = 0
	X = m.G1
	Y = Fn14322(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+110382, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto n
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 110382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
