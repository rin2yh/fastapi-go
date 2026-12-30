//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p133"
	"unsafe"
)

func Fn364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, l, ai, aj, ak, n, A int32
	var i, B, o, C, al, D, E, g, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, q, r, h, s, ar, c, as, O, t int32
	var P, Q, j, R, S, T, U, V, W, X, Y, Z, aa, e, u, ab int32
	var ac, k int32
	var at, v, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 20938
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+124398, b)
	a = m.M
a:
	L = m.G1
	Fn248(m, L+20931, 121, L+3496)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto c
i:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if r == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if s == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		e = c
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		e = c
		goto b
	}
	Z = d
	aa = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	R = m.G1
	Fn248(m, R+20931, 121, R+3496)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = 0
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	U = 0
	if T != 0 {
		e = U
		goto b
	}
	Z = j
	aa = U
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
q:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 11
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if h == t {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	goto d
m:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if H != 0 {
		d = H
		goto l
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		j = I
		goto e
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	j = K
	goto e
t:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if C < 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 32 {
		goto m
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2]))) = E
	g = *(*int32)(unsafe.Add(a, uint32(D+940036+E<<2)+uint32(_consts[7])))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	am = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	d = g
	goto l
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	i = n
	goto f
h:
	ag = m.G1
	ah = Fn344(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+20938)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto t
	}
	if l2 != 0 {
		i = f
		goto f
	}
	if f != 0 {
		i = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 20938
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
}
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, x, Z, k, y, q, z, r, A, aa, ab, s, B, t, C int32
	var l, ac, ad, ae, af, ag, D, u, v, E, ah, F, G, w, d, e int32
	var ai, aj, ak, al, H, f, g, am, c, I, an, ao, ap, J, aq, ar int32
	var as, K, L, N, O, h, P, Q, R, S, i, n, at, au, av, o int32
	var T, U, p, V, W, X, j int32
	var aw int64
	_, _, _ = ae, ap, av
	Y = m.G0
	b = Y - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 85732
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 27538
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+124398, b+16)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	X = m.G1
	Fn433(m, X+85429, 292, X+2336)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 85732
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 27538
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+124398, b+48)
	a = m.M
	goto b
p:
	i = d + 2
	goto a
q:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if c != 0 {
		goto r
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 56813
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, I+62460, b)
	a = m.M
j:
	O = m.G1
	Fn433(m, O+85429, 292, O+2336)
	a = m.M
	h = 0
s:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		j = h
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		j = h
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto t
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
u:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if ah == 0 {
		i = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto u
	}
	w = F
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai == 0 {
		i = d
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aj != 0 {
		goto w
	}
	i = d + 1
	goto a
m:
	af = m.G1
	ag = Fn537(m, l3, y, b+80, b+72, l2, k, af+85732)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aa = m.G1
	ab = Fn537(m, l3, y, b+80, b+72, l2, k, aa+85732)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ak == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if al == 0 {
		goto q
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto v
	}
	goto e
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
B:
	aq = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = m.Env.PyObject_VectorcallMethod(m, as, b+80, int32(-2147483644), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if K != 0 {
		h = K
		goto s
	}
	goto j
	goto j
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ai, b, aj, t, u, D, ak, al, c, n, am, an, ao, o, E int32
	var d, ap, F, v, aq, G, ar, p, as, at, au, H, I, av, e, k int32
	var J, K, w, aw, L, ax, ay, g, N, O, P, Q, x, R, az, S int32
	var y, aA, T, aB, aC, f, z, U, V, A, aD, W, aE, aF, h, X int32
	var Y, Z, aa, aG, aH, q, ab, ac, B, r, s, ad, ae, i, j, af int32
	var ag, ah, l int32
	var aI int64
	_, _ = ao, au
	C = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	aj = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == C {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 27800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+124398, b)
	a = m.M
a:
	ah = m.G1
	Fn761(m, ah+27775, 23, ah+3916)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
h:
	k = 0
	if e == k {
		r = k
		s = k
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto p
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, K)
	a = m.M
	g = ax
q:
	if g != 0 {
		goto r
	}
	r = e
	s = 0
c:
	Fn742(m, r)
	a = m.M
	Fn742(m, s)
	a = m.M
	ad = m.G1
	Fn761(m, ad+27775, 24, ad+3916)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		l = k
		goto b
	}
	i = ae
	j = k
d:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		l = j
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto b
s:
	av = m.Env.PyObject_GetAttr(m, v, F)
	a = m.M
	e = av
	goto h
t:
	if c == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	ap = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[12])))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if G == 0 {
		goto s
	}
	ar = m.T0[G].(func(*base.Module, int32, int32) int32)(m, v, F)
	a = m.M
	e = ar
	goto h
f:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto e
g:
	ak = m.G1
	al = Fn848(m, l3, l1+l2<<2, b+64, b+76, l2, t, ak+27800)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto t
	}
	if l2 != 0 {
		d = c
		goto e
	}
	if c != 0 {
		d = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 27800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 124857
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+124398, b+32)
	a = m.M
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto g
p:
	ay = m.Env.PyObject_GetAttr(m, w, K)
	a = m.M
	g = ay
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if e == g {
		goto w
	}
	x = m.G18
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R < 1073741824 {
		ac = R
		B = x
		goto k
	}
	i = d
	j = x
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	i = d
	j = B
	goto d
w:
	az = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[14])))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if T == 0 {
		goto x
	}
	aB = m.T0[T].(func(*base.Module, int32, int32) int32)(m, y, S)
	a = m.M
	f = aB
y:
	z = 0
	if f == z {
		r = z
		s = z
		goto c
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	aD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if W == 0 {
		goto z
	}
	aE = m.T0[W].(func(*base.Module, int32, int32) int32)(m, A, V)
	a = m.M
	h = aE
A:
	if h != 0 {
		goto B
	}
	r = 0
	s = f
	goto c
x:
	aC = m.Env.PyObject_GetAttr(m, y, S)
	a = m.M
	f = aC
	goto y
z:
	aF = m.Env.PyObject_GetAttr(m, A, V)
	a = m.M
	h = aF
	goto A
B:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aG = m.G18
	aH = m.G17
	if f == h {
		goto C
	}
	q = aG
D:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= ab {
		i = d
		j = q
		goto d
	}
	ac = ab
	B = q
	goto k
C:
	q = aH
	goto D
}
func Fn1210(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, d, K, L, N, O, P, Q, R, t, h, S, T int32
	var U, V, W, X, u, e, Y, Z, aa, ab, ac, ad, ae, v, f, af int32
	var ag, ah, ai, aj, ak, al, w, l, am, an, ao, ap, aq, x, n, ar int32
	var as, at, au, av, y, g, aw, ax, ay, az, aA, aB, aC, z, i, aD int32
	var aE, aF, aG, aH, aI, A, j, aJ, aK, aL, aM, aN, aO, B, o, aP int32
	var aQ, aR, aS, aT, C, k, aU, aV, aW, aX, aY, aZ, D, E, F, q int32
	var G, r, H, I, p int32
	J = m.G0
	b = J - 64
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	d = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	t = Fn1224(m, b+48, b+52, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	u = Fn1224(m, b+44, b+52, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	v = Fn1224(m, b+40, b+52, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	w = Fn1224(m, b+36, b+52, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = w
	if w == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	x = Fn1224(m, b+32, b+52, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40]))) = x
	if x == 0 {
		goto a
	}
	n = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	y = Fn1224(m, b+28, b+52, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	z = Fn1224(m, b+24, b+52, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	A = Fn1224(m, b+20, b+52, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	B = Fn1224(m, b+16, b+52, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	C = Fn1224(m, b+12, b+52, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))) = C
	if C == 0 {
		goto a
	}
	k = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	D = Fn1224(m, b+8, b+52, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 64
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn1267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ac, b, A, f, B, p, C, q, D, r, E, ad, F, ae, s int32
	var G, t, H, u, I, g, af, ag, ah, ai, J, aj, K, L, v, w int32
	var ak, x, y, c, d, al, am, an, ao, N, ap, aq, O, h, P, Q int32
	var i, R, S, j, T, U, e, k, ar, as, at, l, V, W, n, X int32
	var Y, o, Z, aa, ab int32
	var au, av int64
	_, _ = ah, at
	z = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == z {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 101340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, g+124398, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ab = m.G1
	Fn1223(m, ab+101176, 11, ab+1388)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 101340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+124398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + w
	goto a
b:
	ap = m.G9
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn1269(m, aq)
	a = m.M
	O = m.G1
	Fn1223(m, O+101176, 12, O+1388)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto h
	}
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
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		y = l2
		goto t
	}
	v = b + 80 + l2<<2
	w = 0
u:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak == 0 {
		goto s
	}
	x = w + 1
	if L^x != 3 {
		v = v + 4
		w = x
		goto u
	}
	y = l2 + x
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + y<<2
	d = y
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al == 0 {
		e = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if am != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	ai = m.G1
	J = 0
	aj = Fn1268(m, l3, B, b+64, b+80, l2, f, ai+101340, J)
	a = m.M
	if aj < J {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	ad = m.G1
	F = 0
	ae = Fn1268(m, l3, B, b+64, b+80, l2, f, ad+101340, F)
	a = m.M
	if ae < F {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	goto l
w:
	an = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ao == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ah, b, ai, u, v, B, w, aj, ak, h, n, al, am, an, o int32
	var C, c, ao, D, ap, E, aq, p, ar, as, at, F, G, au, d, x int32
	var q, H, av, y, aw, j, I, J, ax, ay, az, K, i, L, N, O int32
	var P, Q, aA, R, aB, S, aC, aD, e, T, aE, U, aF, V, aG, aH int32
	var k, W, X, aI, z, Y, aJ, aK, Z, aa, ab, r, s, t, ac, ad int32
	var f, g, ae, af, ag, l int32
	var aL int64
	_, _ = an, at
	A = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ai = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == A {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 23666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+124398, b)
	a = m.M
a:
	ag = m.G1
	Fn2087(m, ag+23641, 142, ag+4378)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	x = 0
	q = 144
	if d == x {
		Z = q
		goto i
	}
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if j == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		i = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	i = j
j:
	L = m.Env.PyObject_IsInstance(m, d, i)
	a = m.M
	if L == -1 {
		r = d
		s = i
		t = q
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if L == 0 {
		goto r
	}
	aA = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[72])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if S == 0 {
		goto s
	}
	aC = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aC
t:
	T = 145
	if e == 0 {
		Z = T
		goto i
	}
	aE = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[75])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if V == 0 {
		goto u
	}
	aG = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	k = aG
v:
	if k == 0 {
		aa = e
		ab = T
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W <= 1073741823 {
		goto w
	}
	f = c
	g = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		l = g
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		l = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = g
	goto c
x:
	au = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = au
	goto h
y:
	if h == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	ao = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[72])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if E == 0 {
		goto x
	}
	aq = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = aq
	goto h
f:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto e
g:
	w = 0
	aj = m.G1
	ak = Fn2189(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, aj+23666, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak < w {
		goto y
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 23666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 124857
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
d:
	Fn2058(m, r)
	a = m.M
	Fn2058(m, s)
	a = m.M
	ac = m.G1
	Fn2087(m, ac+23641, t, ac+4378)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		l = x
		goto c
	}
	f = ad
	g = x
	goto b
m:
	r = 0
	s = aa
	t = ab
	goto d
i:
	aa = 0
	ab = Z
	goto m
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto n
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, J, ay)
	a = m.M
	if az != 0 {
		goto B
	}
	r = d
	s = 0
	t = q
	goto d
n:
	K = Fn2090(m, y)
	a = m.M
	if K != 0 {
		i = K
		goto j
	}
	r = d
	s = 0
	t = q
	goto d
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
r:
	aI = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[76])))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		f = c
		g = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[76])))
	f = c
	g = aK
	goto b
s:
	aD = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aD
	goto t
u:
	aH = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	k = aH
	goto v
w:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		f = c
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = k
	goto b
}
func Fn2559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, l, z, r, A, s, B, ac, ad, t, C, u, D int32
	var n, ae, af, ag, ah, ai, E, v, w, F, aj, G, H, x, d, e int32
	var ak, al, am, an, I, ao, J, h, f, ap, K, aq, ar, c, L, N int32
	var O, as, at, i, P, Q, g, R, S, T, U, j, o, au, av, aw int32
	var p, V, W, q, X, Y, Z, k int32
	var ax int64
	_, _ = ag, aw
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ax = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Z = m.G1
	Fn2443(m, Z+95611, 268, Z+3187)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 95715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+124398, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[79])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if K == 0 {
		goto s
	}
	aq = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = aq
t:
	if c == 0 {
		goto i
	}
	L = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if L < 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	as = m.G17
	at = m.G18
	if L == 1 {
		goto u
	}
	i = as
v:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	g = i
k:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		k = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak == 0 {
		j = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if al != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2528(m, l3, z, b+56, b+72, l2, l, ah+95715)
	a = m.M
	if ai < 0 {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ac = m.G1
	ad = Fn2528(m, l3, z, b+56, b+72, l2, l, ac+95715)
	a = m.M
	if ad < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if an == 0 {
		goto r
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
s:
	ar = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = ar
	goto t
i:
	Fn2420(m, c)
	a = m.M
	Q = m.G1
	Fn2443(m, Q+95611, 269, Q+3187)
	a = m.M
	g = 0
	goto k
u:
	i = at
	goto v
}
func Fn3419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, j, B, p, C, q, D, r, ae, af, s, E, t int32
	var F, k, ag, ah, ai, u, aj, ak, G, v, w, H, al, I, J, x int32
	var e, f, am, an, ao, ap, K, g, c, L, aq, d, N, ar, O, P int32
	var Q, R, y, z, S, T, U, V, W, h, l, as, at, au, n, X int32
	var Y, o, Z, aa, ab, i int32
	var av int64
	_, _ = ai, au
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124398, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ab = m.G1
	Fn3188(m, ab+5812, 395, ab+2677)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27538
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124398, b+32)
	a = m.M
	goto b
p:
	h = e + 2
	goto a
q:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
r:
	aq = m.G5
	d = m.Env.PyNumber_InPlacePower(m, c, g, aq)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn3188(m, N+5812, 397, N+2677)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ar
	z = c
t:
	if 1073741823 < y {
		goto g
	}
	S = y + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if g == 0 {
		i = d
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		i = d
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto v
	}
	x = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == 0 {
		h = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if an != 0 {
		goto x
	}
	h = e + 1
	goto a
m:
	u = 0
	aj = m.G1
	ak = Fn3302(m, l3, B, b+56, u, b+72, l2, j, aj+5821, u)
	a = m.M
	if ak < u {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ae = m.G1
	af = Fn3302(m, l3, B, b+56, r, b+72, l2, j, ae+5821, r)
	a = m.M
	if af < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
x:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ao == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ap == 0 {
		goto q
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto w
	}
	goto e
s:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	y = R
	z = d
	goto t
}
func Fn3603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, q, r, y, s, ad, ae, e, k, af, ag, ah, l int32
	var z, t, A, ai, u, aj, g, B, n, ak, al, am, C, D, E, an int32
	var ao, ap, F, c, aq, G, ar, H, as, at, d, o, I, au, av, v int32
	var w, J, K, L, N, h, f, O, P, Q, R, S, T, U, V, W int32
	var X, i, p, Y, Z, aa, j int32
	var aw int64
	_, _ = ah, am
	x = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ac = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == x {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 96485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 124857
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+124398, b)
	a = m.M
a:
	aa = m.G1
	Fn3445(m, aa+96468, 193, aa+4445)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = i
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
b:
	X = m.G1
	Fn3445(m, X+96468, 196, X+4445)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if H == 0 {
		goto o
	}
	as = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = as
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	I = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G12
	if au == av {
		goto r
	}
	h = d
	f = 0
	O = b + 60
	P = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	R = Fn3456(m, h, O, P, Q)
	a = m.M
	if f == Q {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if R == 0 {
		goto b
	}
	i = R
	goto i
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto u
	}
	an = m.G22
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, E, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn3464(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto d
v:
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
f:
	A = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, u, aj)
	a = m.M
	if g == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	c = g
	goto d
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	t = l
	goto f
h:
	s = 0
	ad = m.G1
	ae = Fn3571(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ad+96485, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < s {
		goto v
	}
	if l2 != 0 {
		t = e
		goto f
	}
	if e != 0 {
		t = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 96485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 124857
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+124398, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	at = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = at
	goto p
q:
	if 1073741823 < o {
		goto b
	}
	W = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
y:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	h = v
	f = w
	O = b + 56
	P = 2
	goto s
}
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, p, q, x, r, ad, ae, y, af, z, ag, A, s int32
	var ah, i, ai, aj, ak, j, B, C, t, D, al, E, am, F, f, c int32
	var u, G, v, an, e, H, ao, ap, d, I, J, K, L, aq, N, ar int32
	var O, as, k, at, au, av, l, P, Q, R, aw, h, n, S, T, U int32
	var V, W, g, X, Y, Z, aa, o int32
	var ax int64
	_, _ = ak, av
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 124857
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+124398, b)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	R = m.G1
	Fn3445(m, R+19653, 734, R+4445)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		o = g
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
	goto f
a:
	W = m.G1
	Fn3445(m, W+19653, 736, W+4445)
	a = m.M
	g = 0
	goto c
k:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto a
q:
	if 1073741823 < v {
		goto a
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	V = c
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto r
	}
	if 1073741823 < n {
		g = h
		goto c
	}
	S = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto c
s:
	aw = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	h = aw
	goto l
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		v = u
		goto t
	}
	G = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	v = G
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[88])))
	if e == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
u:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[89])))
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if O == 0 {
		goto s
	}
	as = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	h = as
	goto l
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G18
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < E {
		goto w
	}
	am = m.G18
	*(*int32)(unsafe.Add(a, uint32(am))) = E + 1
w:
	F = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	f = F
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	r = 0
	ad = m.G1
	ae = Fn3571(m, l3, l1+l2<<2, b+56, r, b+72, l2, p, ad+19667, r)
	a = m.M
	if ae < r {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		s = y
		goto x
	}
	af = m.G18
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto y
	}
	ag = m.G18
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
y:
	A = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	s = A
x:
	if l2 != 0 {
		f = s
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 19667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 124857
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+124398, b+32)
	a = m.M
	goto d
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto i
r:
	if 1073741823 < n {
		goto a
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		V = d
		goto k
	}
	goto a
	goto a
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, p, q, x, r, ad, ae, y, af, z, ag, A, s int32
	var ah, i, ai, aj, ak, j, B, C, t, D, al, E, am, F, f, c int32
	var u, G, v, an, e, H, ao, ap, d, I, J, K, L, aq, N, ar int32
	var O, as, k, at, au, av, l, P, Q, R, aw, h, n, S, T, U int32
	var V, W, g, X, Y, Z, aa, o int32
	var ax int64
	_, _ = ak, av
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 124857
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+124398, b)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	R = m.G1
	Fn3445(m, R+19683, 738, R+4445)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		o = g
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
	goto f
a:
	W = m.G1
	Fn3445(m, W+19683, 740, W+4445)
	a = m.M
	g = 0
	goto c
k:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto a
q:
	if 1073741823 < v {
		goto a
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	V = c
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto r
	}
	if 1073741823 < n {
		g = h
		goto c
	}
	S = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto c
s:
	aw = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	h = aw
	goto l
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		v = u
		goto t
	}
	G = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	v = G
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[88])))
	if e == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
u:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[89])))
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[91])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if O == 0 {
		goto s
	}
	as = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	h = as
	goto l
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G18
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < E {
		goto w
	}
	am = m.G18
	*(*int32)(unsafe.Add(a, uint32(am))) = E + 1
w:
	F = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	f = F
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	r = 0
	ad = m.G1
	ae = Fn3571(m, l3, l1+l2<<2, b+56, r, b+72, l2, p, ad+19697, r)
	a = m.M
	if ae < r {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		s = y
		goto x
	}
	af = m.G18
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto y
	}
	ag = m.G18
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
y:
	A = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	s = A
x:
	if l2 != 0 {
		f = s
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 19697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 124857
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+124398, b+32)
	a = m.M
	goto d
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto i
r:
	if 1073741823 < n {
		goto a
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		V = d
		goto k
	}
	goto a
	goto a
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, p, q, x, r, ad, ae, y, af, z, ag, A, s int32
	var ah, i, ai, aj, ak, j, B, C, t, D, al, E, am, F, f, c int32
	var u, G, v, an, e, H, ao, ap, d, I, J, K, L, aq, N, ar int32
	var O, as, k, at, au, av, l, P, Q, R, aw, h, n, S, T, U int32
	var V, W, g, X, Y, Z, aa, o int32
	var ax int64
	_, _ = ak, av
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 22078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 124857
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+124398, b)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	R = m.G1
	Fn3445(m, R+22064, 743, R+4445)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		o = g
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
	goto f
a:
	W = m.G1
	Fn3445(m, W+22064, 745, W+4445)
	a = m.M
	g = 0
	goto c
k:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto a
q:
	if 1073741823 < v {
		goto a
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	V = c
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto r
	}
	if 1073741823 < n {
		g = h
		goto c
	}
	S = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto c
s:
	aw = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	h = aw
	goto l
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		v = u
		goto t
	}
	G = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	v = G
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[88])))
	if e == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
u:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[89])))
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if O == 0 {
		goto s
	}
	as = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	h = as
	goto l
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G18
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < E {
		goto w
	}
	am = m.G18
	*(*int32)(unsafe.Add(a, uint32(am))) = E + 1
w:
	F = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	f = F
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	r = 0
	ad = m.G1
	ae = Fn3571(m, l3, l1+l2<<2, b+56, r, b+72, l2, p, ad+22078, r)
	a = m.M
	if ae < r {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		s = y
		goto x
	}
	af = m.G18
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto y
	}
	ag = m.G18
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
y:
	A = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	s = A
x:
	if l2 != 0 {
		f = s
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 22078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 124857
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+124398, b+32)
	a = m.M
	goto d
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto i
r:
	if 1073741823 < n {
		goto a
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		V = d
		goto k
	}
	goto a
	goto a
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ae, b, af, s, t, y, u, ag, ah, e, n, ai, aj, ak, o int32
	var z, c, A, B, al, am, d, C, D, E, p, F, an, G, H, f int32
	var ao, q, ap, aq, ar, I, J, as, K, L, N, O, P, g, Q, at int32
	var j, au, av, aw, ax, ay, r, R, S, T, U, k, V, W, X, Y int32
	var Z, aa, v, ab, h, i, ac, ad, l int32
	var az, w int64
	_, _, _ = ak, ao, ar
	x = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	af = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == x {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 39372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+124398, b)
	a = m.M
a:
	P = m.G1
	Fn3922(m, P+39345, 72, P+2454)
	a = m.M
	l = 0
b:
	m.G0 = b + 64
	return l
c:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		l = i
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		l = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = i
	goto b
d:
	aa = m.G1
	Fn3922(m, aa+39345, 74, aa+2454)
	a = m.M
	v = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == v {
		l = v
		goto b
	}
	h = ab
	i = v
	goto c
e:
	V = m.G1
	Fn3922(m, V+33827, 74, V+2454)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
p:
	at = m.G2
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	r = Fn4028(m, au, at+2075, av, g, aw, ax, ay)
	a = m.M
	if r == 0 {
		k = g
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		h = c
		i = r
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		h = c
		i = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	i = r
	goto c
l:
	as = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[as].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		g = K
		goto j
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		k = L
		goto e
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	k = O
	goto e
q:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
r:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, am, b+56, int32(-2147483647), B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto d
	}
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	if F < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != 28 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[96]))) = H
	f = *(*int32)(unsafe.Add(a, uint32(G+977460+H<<2)+1504))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	ao = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto j
g:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	u = 0
	ag = m.G1
	ah = Fn4005(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ag+39372, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < u {
		goto q
	}
	if l2 != 0 {
		c = e
		goto f
	}
	if e != 0 {
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 39372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 124857
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+124398, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
}
func Fn4302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 25885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn4106(m, aa+25869, 1031, aa+3479)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 25885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn4303(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn4198(m, l3, D, b+64, b+80, l2, j, ah+25885)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn4198(m, l3, D, b+64, b+80, l2, j, ac+25885)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn4305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19726
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn4106(m, aa+19710, 1078, aa+3479)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 19726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn4306(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn4198(m, l3, D, b+64, b+80, l2, j, ah+19726)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn4198(m, l3, D, b+64, b+80, l2, j, ac+19726)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, p, q, s, Z, aa, f, i, ab, ac, ad, j, t int32
	var c, u, v, ae, af, e, w, x, y, k, ag, ah, ai, z, A, aj int32
	var ak, B, C, d, al, am, D, l, E, an, ao, ap, F, n, G, H int32
	var aq, I, J, K, L, N, O, P, Q, R, h, S, T, g, U, V int32
	var W, o int32
	var ar int64
	_, _ = ad, ai
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 64915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 124857
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124398, b)
	a = m.M
a:
	W = m.G1
	Fn4106(m, W+64897, 1568, W+3479)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = g
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G13
	if aj != ak {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	d = e
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G14
	if al != am {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= l {
		goto i
	}
	if l <= D>>1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(an+l<<2))) = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		h = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	h = R
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = h
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
v:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto l
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e != 0 {
		goto r
	}
	y = m.G1
	Fn4106(m, y+64897, 1569, y+3479)
	a = m.M
	g = 0
	goto b
f:
	if l2 != 1 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto d
g:
	Z = m.G1
	aa = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, p, Z+64915)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto v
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 64915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 124857
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+124398, b+32)
	a = m.M
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
m:
	h = 0
	goto k
y:
	L = m.G1
	Fn4106(m, L+64897, 1570, L+3479)
	a = m.M
	goto m
s:
	C = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if C == 0 {
		goto y
	}
	d = C
	goto h
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	K = m.G1
	Fn4106(m, K+64897, 1570, K+3479)
	a = m.M
	goto m
i:
	aq = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aq {
		goto c
	}
	goto n
t:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = 0
	n = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483646), F)
	a = m.M
	if n == F {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
}
func Fn4375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, p, q, s, Z, aa, f, i, ab, ac, ad, j, t int32
	var c, u, v, ae, af, e, w, x, y, k, ag, ah, ai, z, A, aj int32
	var ak, B, C, d, al, am, D, l, E, an, ao, ap, F, n, G, H int32
	var aq, I, J, K, L, N, O, P, Q, R, h, S, T, g, U, V int32
	var W, o int32
	var ar int64
	_, _ = ad, ai
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10955
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 124857
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124398, b)
	a = m.M
a:
	W = m.G1
	Fn4106(m, W+10937, 1601, W+3479)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = g
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G48
	if aj != ak {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	d = e
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G14
	if al != am {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= l {
		goto i
	}
	if l <= D>>1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(an+l<<2))) = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		h = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	h = R
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = h
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
v:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto l
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e != 0 {
		goto r
	}
	y = m.G1
	Fn4106(m, y+10937, 1602, y+3479)
	a = m.M
	g = 0
	goto b
f:
	if l2 != 1 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto d
g:
	Z = m.G1
	aa = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, p, Z+10955)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto v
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 10955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 124857
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+124398, b+32)
	a = m.M
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
m:
	h = 0
	goto k
y:
	L = m.G1
	Fn4106(m, L+10937, 1603, L+3479)
	a = m.M
	goto m
s:
	C = m.Env.PyFrozenSet_New(m, e)
	a = m.M
	if C == 0 {
		goto y
	}
	d = C
	goto h
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	K = m.G1
	Fn4106(m, K+10937, 1603, K+3479)
	a = m.M
	goto m
i:
	aq = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aq {
		goto c
	}
	goto n
t:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = 0
	n = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483646), F)
	a = m.M
	if n == F {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
}
func Fn4381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, T, b, U, o, p, s, V, W, f, i, X, Y, Z, j, t int32
	var c, u, v, aa, ab, d, w, x, ac, ad, ae, q, af, k, ag, ah int32
	var ai, y, z, aj, ak, al, am, an, ao, e, A, ap, aq, l, B, C int32
	var D, E, F, G, H, I, J, K, h, L, N, O, P, g, Q, R int32
	var S, n int32
	var ar int64
	_, _ = Z, ai
	r = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	U = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	if l3 == r {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52923
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 124857
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124398, b)
	a = m.M
a:
	S = m.G1
	Fn4106(m, S+52905, 1642, S+3479)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		n = g
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = g
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		g = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		g = h
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
j:
	K = m.G1
	Fn4106(m, K+52905, J, K+3479)
	a = m.M
	h = 0
	goto e
p:
	I = m.G1
	Fn4106(m, I+52905, 1644, I+3479)
	a = m.M
	g = 0
	goto b
f:
	if e != 0 {
		goto q
	}
	J = 1645
	goto j
r:
	aj = m.G5
	if q != aj {
		goto s
	}
	ak = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	al = Fn4312(m, d, ak)
	a = m.M
	e = al
	goto f
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
u:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ab, b+64, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = m.G14
	ae = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[107])))
	if ac != ad {
		goto r
	}
	af = Fn4311(m, d, q)
	a = m.M
	e = af
	goto f
g:
	if l2 != 1 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto c
h:
	V = m.G1
	W = Fn4198(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+52923)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W < 0 {
		goto t
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 52923
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 124857
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+124398, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
s:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483646), int32(0))
	a = m.M
	e = ao
	goto f
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+64, int32(-2147483645), int32(0))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto l
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		J = 1646
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto m
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto e
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto e
}
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ab, b, ac, s, t, x, ad, ae, g, o, af, ag, ah, p, y int32
	var k, ai, z, aj, A, ak, q, al, am, an, B, C, ao, c, ap, aq int32
	var D, ar, E, as, at, au, av, d, aw, ax, F, ay, G, az, aA, aB int32
	var aC, e, l, u, v, aD, H, I, J, K, L, N, O, P, h, i int32
	var j, Q, R, S, T, U, V, W, X, f, r, Y, Z, aa, n int32
	var aE int64
	_, _ = ah, an
	w = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	ac = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == w {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 50524
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 124857
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, q+124398, b)
	a = m.M
a:
	aa = m.G1
	Fn4106(m, aa+50506, 1828, aa+3479)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
i:
	if c == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G14
	if ap != aq {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D <= ar>>1 {
		goto s
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as+E<<2)))
	d = at
j:
	if d != 0 {
		goto t
	}
	u = 0
	v = 1830
k:
	L = u
	N = 0
	O = v
u:
	P = m.G1
	Fn4106(m, P+50506, O, P+3479)
	a = m.M
	h = L
	i = N
	j = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if h == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if i == 0 {
		f = j
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		f = j
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = j
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		n = f
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		n = f
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		n = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = f
	goto b
v:
	ao = m.Env.PyObject_GetAttr(m, k, z)
	a = m.M
	c = ao
	goto i
w:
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
f:
	ai = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[110])))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if A == 0 {
		goto v
	}
	ak = m.T0[A].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	c = ak
	goto i
g:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	k = p
	goto f
h:
	ad = m.G1
	ae = Fn4198(m, l3, l1+l2<<2, b+64, b+76, l2, s, ad+50524)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto w
	}
	if l2 != 0 {
		k = g
		goto f
	}
	if g != 0 {
		k = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 50524
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+124398, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto h
q:
	K = m.G1
	Fn4106(m, K+50506, 1829, K+3479)
	a = m.M
	f = 0
	goto c
r:
	av = Fn4319(m, c)
	a = m.M
	d = av
	goto j
s:
	au = Fn4318(m, c)
	a = m.M
	d = au
	goto j
z:
	aD = m.Env.PyObject_SetItem(m, l, e, d)
	a = m.M
	if 0 <= aD {
		goto A
	}
	L = e
	N = l
	O = 1833
	goto u
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G14
	if aw != ax {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F <= ay>>1 {
		goto C
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az+G<<2)))
	e = aA
n:
	if e != 0 {
		goto D
	}
	u = 0
	v = 1831
	goto k
B:
	aC = Fn4319(m, c)
	a = m.M
	e = aC
	goto n
C:
	aB = Fn4318(m, c)
	a = m.M
	e = aB
	goto n
D:
	l = Fn4116(m, c, -1, 1)
	a = m.M
	if l != 0 {
		goto z
	}
	u = e
	v = 1832
	goto k
A:
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		h = e
		i = l
		j = H
		goto l
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	h = e
	i = l
	j = J
	goto l
}
func Fn5268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 67887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn5180(m, aa+67819, 321, aa+3137)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 67887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn5269(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5221(m, l3, D, b+64, b+80, l2, j, ah+67887)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn5221(m, l3, D, b+64, b+80, l2, j, ac+67887)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn5558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, T, b, U, p, q, s, V, W, g, j, X, Y, Z, k, t int32
	var c, u, v, aa, ab, d, w, x, ac, ad, ae, af, l, ag, ah, ai int32
	var y, z, A, B, h, C, D, E, aj, ak, e, F, G, al, am, an int32
	var ao, H, I, J, K, ap, aq, i, L, n, N, O, P, f, Q, R int32
	var S, o int32
	var ar int64
	_, _ = Z, ai
	r = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	U = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 63854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124398, b)
	a = m.M
b:
	S = m.G1
	Fn5391(m, S+63827, 867, S+2478)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		o = f
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto e
c:
	P = m.G1
	Fn5391(m, P+63827, 868, P+2478)
	a = m.M
	f = 0
	goto a
h:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == 0 {
		goto r
	}
	if 1073741823 < h {
		goto j
	}
	C = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
s:
	E = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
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
		goto c
	}
	al = m.G18
	if e == al {
		goto l
	}
	am = m.G17
	if e == am {
		goto l
	}
	an = m.G5
	if e != an {
		goto t
	}
l:
	ao = m.G18
	I = base.B2i32(e == ao)
u:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ap = m.G18
	aq = m.G17
	if I != 0 {
		goto v
	}
	i = ap
w:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	f = i
	goto a
x:
	A = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if A < 0 {
		n = d
		goto h
	}
	B = A
	goto i
y:
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
z:
	v = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ab, b+56, int32(-2147483646), int32(0))
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto n
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		goto c
	}
	ac = m.G18
	if d == ac {
		goto o
	}
	ad = m.G17
	if d == ad {
		goto o
	}
	ae = m.G5
	if d != ae {
		goto x
	}
o:
	af = m.G18
	B = base.B2i32(d == af)
	goto i
f:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	c = k
	goto d
g:
	V = m.G1
	W = Fn5500(m, l3, l1+l2<<2, b+56, b+52, l2, p, V+63854)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto y
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 63854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 124857
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+124398, b+32)
	a = m.M
	goto b
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
t:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if H < 0 {
		n = e
		goto h
	}
	I = H
	goto u
r:
	if 1073741823 < h {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	if h == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto a
v:
	i = aq
	goto w
}
func Fn5887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ab, b, ac, x, y, A, ad, ae, g, r, af, ag, ah, s, B int32
	var k, C, t, D, ai, E, F, l, aj, u, ak, al, am, G, H, an int32
	var I, J, K, L, N, O, d, P, v, c, Q, ao, ap, aq, R, ar int32
	var as, at, S, au, av, aw, n, T, ax, ay, az, aA, e, o, p, U int32
	var V, i, j, W, f, h, X, Y, w, Z, aa, q int32
	var aB int64
	_, _, _ = ah, aj, am
	z = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ac = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == z {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 42357
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 124857
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, u+124398, b)
	a = m.M
a:
	O = m.G1
	Fn5680(m, O+42321, 175, O+3791)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
c:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		q = f
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aa
	if aa != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto d
b:
	W = m.G1
	Fn5680(m, W+42321, j, W+3791)
	a = m.M
	f = 0
	h = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
o:
	v = 178
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = d
		j = v
		goto b
	}
	Q = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	aq = m.Env.PyDict_SetItem(m, c, ao, ap)
	a = m.M
	if aq < 0 {
		goto e
	}
	R = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[122])))
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	at = m.Env.PyDict_SetItem(m, c, ar, as)
	a = m.M
	if at < 0 {
		goto e
	}
	S = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	av = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	aw = m.Env.PyDict_SetItem(m, c, au, av)
	a = m.M
	if aw < 0 {
		goto e
	}
	n = m.G1
	T = 0
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	e = Fn5668(m, n+854124, T, ax, d, ay, az, aA)
	a = m.M
	if e == T {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = d
	goto c
l:
	an = *(*int32)(unsafe.Add(a, uint32(t)+152))
	I = m.T0[an].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if I != 0 {
		d = I
		goto k
	}
	J = 175
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		i = K
		j = J
		goto b
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	i = N
	j = J
	goto b
p:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	C = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[118])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[119])))
	if D < 1 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ai != 12 {
		goto l
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119]))) = F
	l = *(*int32)(unsafe.Add(a, uint32(E+995412+F<<2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aj = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	d = l
	goto k
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto g
i:
	ad = m.G1
	ae = Fn5882(m, l3, l1+l2<<2, b+64, b+76, l2, x, ad+42357)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto p
	}
	if l2 != 0 {
		k = g
		goto g
	}
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 42357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 124857
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, r+124398, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = A + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
e:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		i = d
		j = v
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		i = d
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, x, aa, i, y, q, z, r, A, ab, ac, s, B, t, C int32
	var j, ad, ae, af, ag, ah, D, u, v, E, ai, F, G, w, d, e int32
	var aj, ak, al, am, H, an, c, I, ao, ap, aq, J, K, ar, as, L int32
	var N, O, P, f, k, Q, R, l, S, T, g, n, at, au, av, o int32
	var U, V, p, W, X, Y, h int32
	var aw int64
	_, _, _ = af, aq, av
	Z = m.G0
	b = Z - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 42674
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 27538
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+124398, b+16)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn5680(m, Y+42378, 178, Y+3791)
	a = m.M
	h = 0
d:
	m.G0 = b + 96
	return h
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 42674
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 27538
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+124398, b+48)
	a = m.M
	goto b
p:
	g = d + 2
	goto a
q:
	g = d + 3
	goto a
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if c != 0 {
		goto r
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 85353
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, I+62460, b)
	a = m.M
j:
	P = m.G1
	Fn5680(m, P+42378, 179, P+3791)
	a = m.M
	f = 0
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l == 0 {
		h = f
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		h = f
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto t
	}
	u = l2
	v = b + 88 + l2<<2
	E = D
u:
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if ai == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto u
	}
	w = F
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 88 + w<<2
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj == 0 {
		g = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ak != 0 {
		goto w
	}
	g = d + 1
	goto a
m:
	ag = m.G1
	ah = Fn5882(m, l3, y, b+72, b+88, l2, i, ag+42674)
	a = m.M
	if ah < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	ab = m.G1
	ac = Fn5882(m, l3, y, b+72, b+88, l2, i, ab+42674)
	a = m.M
	if ac < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	goto i
w:
	al = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if al == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if am == 0 {
		goto q
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto v
	}
	goto e
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
B:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	L = m.Env.PyObject_VectorcallMethod(m, as, b+72, int32(-2147483647), K)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if L != 0 {
		f = L
		goto s
	}
	goto j
	goto j
}
func Fn5986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, i, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, j, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, k, e, f, l, O, P, Q, R int32
	var S, T, g, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, h int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, j+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn5680(m, aa+81276, 671, aa+3791)
	a = m.M
	h = 0
e:
	m.G0 = b + 96
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	g = d + 2
	goto a
r:
	g = d + 3
	goto a
s:
	g = l2 + y
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn5987(m, e, f)
	a = m.M
	if k == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		h = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		h = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		h = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		g = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	g = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5882(m, l3, D, b+64, b+80, l2, i, ah+81327)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn5882(m, l3, D, b+64, b+80, l2, i, ac+81327)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn5680(m, aa+76285, 1490, aa+3791)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 76336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn6048(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5882(m, l3, D, b+64, b+80, l2, j, ah+76336)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn5882(m, l3, D, b+64, b+80, l2, j, ac+76336)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn6051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 83231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn5680(m, aa+83180, 1632, aa+3791)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 83231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn6052(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5882(m, l3, D, b+64, b+80, l2, j, ah+83231)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn5882(m, l3, D, b+64, b+80, l2, j, ac+83231)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77158
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn5680(m, aa+77107, 1967, aa+3791)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn6070(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5882(m, l3, D, b+64, b+80, l2, j, ah+77158)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn5882(m, l3, D, b+64, b+80, l2, j, ac+77158)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn6095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 84752
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn5680(m, aa+84701, 2278, aa+3791)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 84752
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn6096(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5882(m, l3, D, b+64, b+80, l2, j, ah+84752)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn5882(m, l3, D, b+64, b+80, l2, j, ac+84752)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn6125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, Y, b, Z, q, r, z, aa, ab, h, k, ac, ad, ae, l, A int32
	var e, s, af, ag, B, n, ah, ai, aj, C, D, ak, t, E, al, am int32
	var F, G, an, ao, c, H, I, ap, aq, ar, as, J, K, at, u, L int32
	var au, av, v, N, aw, ax, ay, O, az, w, P, aA, aB, aC, x, Q int32
	var aD, aE, R, S, i, o, T, f, g, U, V, d, p, W, X, j int32
	var aF int64
	_, _ = ae, aj
	y = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	Z = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == y {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 124857
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+124398, b)
	a = m.M
b:
	R = m.G1
	Fn5680(m, R+39124, 2829, R+3791)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = d
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		j = d
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = d
	goto d
c:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		d = g
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = g
	goto a
e:
	T = m.G1
	Fn5680(m, T+39124, o, T+3791)
	a = m.M
	if i == 0 {
		d = s
		goto a
	}
	f = i
	g = s
	goto c
i:
	i = 0
	o = S
	goto e
n:
	if B != 1 {
		goto o
	}
	ak = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[148])))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[148])))
	d = am
	goto a
p:
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	s = 0
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	B = m.Env.PySequence_Contains(m, e, ag)
	a = m.M
	if s <= B {
		goto n
	}
	S = 2839
	goto i
g:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	e = l
	goto f
h:
	aa = m.G1
	ab = Fn5882(m, l3, l1+l2<<2, b+56, b+52, l2, q, aa+39160)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < 0 {
		goto p
	}
	if l2 != 0 {
		e = h
		goto f
	}
	if h != 0 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 124857
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+124398, b+32)
	a = m.M
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
s:
	G = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ao, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if c == 0 {
		S = 2841
		goto i
	}
	ap = m.G18
	if c == ap {
		goto k
	}
	aq = m.G17
	if c == aq {
		goto k
	}
	ar = m.G5
	if c != ar {
		goto t
	}
k:
	as = m.G18
	K = base.B2i32(c == as)
u:
	if K != 0 {
		goto v
	}
	at = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[149])))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		v = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	v = av
w:
	if c != 0 {
		f = c
		g = v
		goto c
	}
	d = v
	goto a
t:
	J = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= J {
		K = J
		goto u
	}
	i = c
	o = 2842
	goto e
v:
	N = 2844
	aw = m.Env.PyObject_Size(m, c)
	a = m.M
	switch aw + 1 {
	case 0:
		i = c
		o = N
		goto e
	default:
	case 2:
		goto x
	}
y:
	aC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[148])))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		f = c
		g = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[148])))
	f = c
	g = aE
	goto c
x:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[150])))
	O = m.Env.PySequence_Contains(m, c, ay)
	a = m.M
	if O < 0 {
		i = c
		o = N
		goto e
	}
	if O != 1 {
		goto y
	}
	az = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[151])))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		f = c
		g = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[151])))
	f = c
	g = aB
	goto c
}
func Fn6325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, l, ai, aj, ak, n, A int32
	var i, B, o, C, al, D, E, g, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, q, r, h, s, ar, c, as, O, t int32
	var P, Q, j, R, S, T, U, V, W, X, Y, Z, aa, e, u, ab int32
	var ac, k int32
	var at, v, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 74765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+124398, b)
	a = m.M
a:
	L = m.G1
	Fn6224(m, L+74720, 114, L+3705)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto c
i:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if r == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if s == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		e = c
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		e = c
		goto b
	}
	Z = d
	aa = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	R = m.G1
	Fn6224(m, R+74720, 114, R+3705)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = 0
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	U = 0
	if T != 0 {
		e = U
		goto b
	}
	Z = j
	aa = U
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
q:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 3381
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if h == t {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	goto d
m:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if H != 0 {
		d = H
		goto l
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		j = I
		goto e
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	j = K
	goto e
t:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	if C < 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 32 {
		goto m
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154]))) = E
	g = *(*int32)(unsafe.Add(a, uint32(D+1003732+E<<2)+1312))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	am = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	d = g
	goto l
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	i = n
	goto f
h:
	ag = m.G1
	ah = Fn6319(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+74765)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto t
	}
	if l2 != 0 {
		i = f
		goto f
	}
	if f != 0 {
		i = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 74765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
}
func Fn6504(m *base.Module) int32 {
	a := m.M
	var W, b, o, X, p, q, r, s, Y, t, h, Z, aa, u, v, ab int32
	var w, e, ac, ad, ae, x, i, af, ag, y, f, ah, ai, aj, z, j int32
	var ak, al, A, B, am, C, D, an, E, c, ao, ap, aq, ar, as, F int32
	var k, at, au, G, g, av, aw, ax, H, I, ay, J, K, az, L, d int32
	var aA, aB, aC, aD, N, O, P, l, aE, Q, R, aF, S, n, aG, aH int32
	var T, aI, aJ, U, V int32
	var aK, aL, aM, aN int64
	W = m.G0
	b = W - 32
	m.G0 = b
	o = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))) = z
	if z == 0 {
		goto a
	}
	j = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[184]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[186]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	aL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aL
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	F = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[198]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[200]))) = L
	if L == 0 {
		goto a
	}
	d = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	N = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[207]))) = P
	if P == 0 {
		goto a
	}
	l = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[212]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215]))) = T
	if T == 0 {
		goto a
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = m.G1
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[216]))) = U
	if U != 0 {
		V = 0
		goto b
	}
a:
	V = -1
b:
	m.G0 = b + 32
	return V
}
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ah, b, ai, t, u, C, v, aj, ak, d, n, al, am, an, o int32
	var D, c, E, ao, w, ap, i, F, p, aq, ar, as, G, H, I, at int32
	var au, av, J, e, K, aw, ax, x, y, L, N, O, P, f, j, Q int32
	var R, z, A, S, T, U, V, W, q, r, g, h, X, Y, Z, aa int32
	var ab, ac, ad, k, s, ae, af, ag, l int32
	var ay int64
	_, _ = an, as
	B = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ai = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == B {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 105804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+124398, b)
	a = m.M
a:
	ag = m.G1
	Fn6524(m, ag+105704, 776, ag+2958)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto c
b:
	ad = m.G1
	Fn6524(m, ad+105704, 777, ad+2958)
	a = m.M
	k = 0
	goto j
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G12
	if aw == ax {
		goto r
	}
	f = 0
	j = c
	Q = b + 60
	R = -2147483648
s:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	A = Fn6515(m, j, Q, R, z)
	a = m.M
	if f == z {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	W = 0
	if A != 0 {
		goto t
	}
	g = 0
	h = W
l:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
u:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto v
	}
	at = m.G22
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, I, au)
	a = m.M
	if av == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	J = Fn6527(m, w)
	a = m.M
	if J == 0 {
		goto b
	}
	e = J
	goto d
w:
	if d == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[218])))
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[219])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, w, ap)
	a = m.M
	if i == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	e = i
	goto d
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	v = 0
	aj = m.G1
	ak = Fn6625(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, aj+105804, v)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < v {
		goto w
	}
	if l2 != 0 {
		c = d
		goto g
	}
	if d != 0 {
		c = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 105804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 124857
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124398, b+32)
	a = m.M
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
r:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
z:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
A:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	f = y
	j = x
	Q = b + 56
	R = 1
	goto s
t:
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q == 0 {
		g = 0
		h = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r == 0 {
		g = q
		h = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e
	k = r
	goto j
}
func Fn6823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, l, z, r, A, s, B, ac, ad, t, C, u, D int32
	var n, ae, af, ag, ah, ai, E, v, w, F, aj, G, H, x, d, e int32
	var ak, al, am, an, I, ao, J, h, f, ap, K, aq, ar, c, L, N int32
	var O, as, at, i, P, Q, g, R, S, T, U, j, o, au, av, aw int32
	var p, V, W, q, X, Y, Z, k int32
	var ax int64
	_, _ = ag, aw
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ax = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Z = m.G1
	Fn6727(m, Z+95660, 106, Z+2011)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 95715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+124398, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[222])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if K == 0 {
		goto s
	}
	aq = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = aq
t:
	if c == 0 {
		goto i
	}
	L = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if L < 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	as = m.G17
	at = m.G18
	if L == 1 {
		goto u
	}
	i = as
v:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	g = i
k:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		k = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak == 0 {
		j = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if al != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn6809(m, l3, z, b+56, b+72, l2, l, ah+95715)
	a = m.M
	if ai < 0 {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ac = m.G1
	ad = Fn6809(m, l3, z, b+56, b+72, l2, l, ac+95715)
	a = m.M
	if ad < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if an == 0 {
		goto r
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
s:
	ar = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = ar
	goto t
i:
	Fn6709(m, c)
	a = m.M
	Q = m.G1
	Fn6727(m, Q+95660, 107, Q+2011)
	a = m.M
	g = 0
	goto k
u:
	i = at
	goto v
}
func Fn7417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn7328(m, ab+71718, 191, ab+2057)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 71755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124398, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[225])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if O < 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = m.G17
	av = m.G18
	if O == 1 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn7379(m, l3, B, b+56, w, b+72, l2, l, aj+71755, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn7379(m, l3, B, b+56, t, b+72, l2, l, ae+71755, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn7307(m, c)
	a = m.M
	S = m.G1
	Fn7328(m, S+71718, 196, S+2057)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7911(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn8043(m)
	a = m.M
	Fn7895(m, az+35791, 181, az+2740)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[226])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[227])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G12
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn7888(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G25
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn7922(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36494)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117058
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9011, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G14
	if p == aJ {
		goto z
	}
	aK = m.G13
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn7900(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn8062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7911(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn8043(m)
	a = m.M
	Fn7895(m, az+35791, 275, az+2740)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[226])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G12
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn7888(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G25
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn7922(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36494)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117058
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9011, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G14
	if p == aJ {
		goto z
	}
	aK = m.G13
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn7900(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn8063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7911(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn8043(m)
	a = m.M
	Fn7895(m, az+35791, 272, az+2740)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[226])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G12
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn7888(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G25
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn7922(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36494)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117058
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9011, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G14
	if p == aJ {
		goto z
	}
	aK = m.G13
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn7900(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, b int32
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
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag == 0 {
		goto C
	}
	ah = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ag, l2)
	a = m.M
	if ah != 0 {
		b = ah
		goto a
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ai == 0 {
		goto D
	}
	aj = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ai, l2)
	a = m.M
	if aj != 0 {
		b = aj
		goto a
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ak == 0 {
		goto E
	}
	al = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ak, l2)
	a = m.M
	if al != 0 {
		b = al
		goto a
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if am == 0 {
		goto F
	}
	an = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, am, l2)
	a = m.M
	if an != 0 {
		b = an
		goto a
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ao == 0 {
		goto G
	}
	ap = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ao, l2)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aq == 0 {
		goto H
	}
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aq, l2)
	a = m.M
	if ar != 0 {
		b = ar
		goto a
	}
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if as == 0 {
		goto I
	}
	at = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, as, l2)
	a = m.M
	if at != 0 {
		b = at
		goto a
	}
I:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if au == 0 {
		goto J
	}
	av = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, au, l2)
	a = m.M
	if av != 0 {
		b = av
		goto a
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if aw == 0 {
		goto K
	}
	ax = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aw, l2)
	a = m.M
	if ax != 0 {
		b = ax
		goto a
	}
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if ay == 0 {
		goto L
	}
	az = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ay, l2)
	a = m.M
	if az != 0 {
		b = az
		goto a
	}
L:
	b = 0
a:
	return b
}
func Fn8522(m *base.Module) int32 {
	a := m.M
	var W, b, f, X, Y, q, r, Z, s, t, aa, u, g, ab, ac, v int32
	var h, ad, ae, w, i, af, x, j, ag, ah, y, z, ai, A, c, aj int32
	var ak, al, am, B, e, an, ao, ap, C, D, aq, E, k, ar, as, F int32
	var l, at, au, G, n, av, H, o, aw, ax, I, J, K, p, ay, az int32
	var L, N, aA, O, d, aB, aC, aD, aE, P, Q, aF, R, aG, aH, S int32
	var T, aI, U, V int32
	var aJ, aK, aL int64
	W = m.G0
	b = W - 16
	m.G0 = b
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[233]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[235]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(aJ, int64(32))
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[246]))) = A
	if A == 0 {
		goto a
	}
	c = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	C = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[254]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[261]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[263]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[265]))) = K
	if K == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[270]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	P = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[277]))) = R
	if R == 0 {
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = m.G1
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[278]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[279]))) = U
	if U != 0 {
		V = 0
		goto b
	}
a:
	V = -1
b:
	m.G0 = b + 16
	return V
}
func Fn9070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 46844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn8736(m, aa+46823, 2872, aa+3760)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 46844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn9071(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn8873(m, l3, D, b+64, b+80, l2, j, ah+46844)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn8873(m, l3, D, b+64, b+80, l2, j, ac+46844)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 46792
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn8736(m, aa+46771, 2912, aa+3760)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 46792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn9079(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn8873(m, l3, D, b+64, b+80, l2, j, ah+46792)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn8873(m, l3, D, b+64, b+80, l2, j, ac+46792)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn9085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8749(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn8887(m)
	a = m.M
	Fn8736(m, az+35791, 2989, az+3760)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[282])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[283])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G12
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn8729(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G25
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn8760(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36494)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117058
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9011, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G14
	if p == aJ {
		goto z
	}
	aK = m.G13
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn8739(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn9586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, y, aa, l, z, r, A, s, B, ab, ac, t, C, u, D int32
	var n, ad, ae, af, ag, ah, E, v, w, F, ai, G, H, x, f, g int32
	var aj, ak, al, am, I, an, J, d, h, ao, K, ap, aq, c, ar, as int32
	var at, L, au, av, i, N, O, P, e, Q, R, S, T, j, o, aw int32
	var ax, ay, p, U, V, q, W, X, Y, k int32
	var az int64
	_, _ = af, ay
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 97162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Y = m.G1
	Fn9468(m, Y+96928, 104, Y+2696)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 97162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124398, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	an = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[286])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if K == 0 {
		goto s
	}
	ap = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = ap
t:
	if c == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if as&16 == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if L == 0 {
		goto k
	}
	au = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
u:
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = i
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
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
	if d == 0 {
		k = e
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		k = e
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
m:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if ai == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == 0 {
		j = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ak != 0 {
		goto y
	}
	j = f + 1
	goto a
n:
	ag = m.G1
	ah = Fn9572(m, l3, z, b+56, b+72, l2, l, ag+97162)
	a = m.M
	if ah < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ab = m.G1
	ac = Fn9572(m, l3, z, b+56, b+72, l2, l, ab+97162)
	a = m.M
	if ac < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	al = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if al == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if am == 0 {
		goto r
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
s:
	aq = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aq
	goto t
j:
	Fn9448(m, c)
	a = m.M
	P = m.G1
	Fn9468(m, P+96928, 105, P+2696)
	a = m.M
	e = 0
	goto g
k:
	av = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = av
	goto u
}
func Fn9740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, l, ai, aj, ak, n, A int32
	var g, B, o, C, al, D, E, h, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, i, q, r, s, t, ar, c, as, O int32
	var u, P, Q, R, S, T, U, j, V, W, X, Y, Z, aa, e, v int32
	var ab, ac, k int32
	var at, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 100152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 124857
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+124398, b)
	a = m.M
a:
	L = m.G1
	Fn9626(m, L+99901, 736, L+2429)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		k = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	V = m.G1
	Fn9626(m, V+99901, 736, V+2429)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		e = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	Y = 0
	if X != 0 {
		e = Y
		goto b
	}
	Z = j
	aa = Y
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 5282
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		e = c
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		Z = d
		aa = c
		goto h
	}
	e = c
	goto b
n:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if H != 0 {
		d = H
		goto i
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		j = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	j = K
	goto d
s:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[288])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[289])))
	if C < 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 12 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[289]))) = E
	h = *(*int32)(unsafe.Add(a, uint32(D+1039268+E<<2)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	am = m.Env.PyObject_Init(m, h, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	d = h
	goto i
f:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	ag = m.G1
	ah = Fn9730(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+100152)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto s
	}
	if l2 != 0 {
		g = f
		goto e
	}
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 100152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124398, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
}
func Fn10404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10264(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn10401(m)
	a = m.M
	Fn10248(m, az+35791, 141, az+2765)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[296])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[297])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G12
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn10241(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G25
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn10275(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36494)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117058
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9011, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G14
	if p == aJ {
		goto z
	}
	aK = m.G13
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn10251(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn10420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10264(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn10401(m)
	a = m.M
	Fn10248(m, az+35791, 216, az+2765)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[296])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[298])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G12
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn10241(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G25
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn10275(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36494)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117058
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9011, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G14
	if p == aJ {
		goto z
	}
	aK = m.G13
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn10251(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn10421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10264(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn10401(m)
	a = m.M
	Fn10248(m, az+35791, 213, az+2765)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[296])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[298])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G12
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn10241(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G25
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn10275(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36494)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117058
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9011, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G14
	if p == aJ {
		goto z
	}
	aK = m.G13
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn10251(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn10704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, A, ac, l, B, r, C, s, D, t, ad, ae, u, E, v int32
	var F, n, af, ag, ah, w, ai, aj, G, x, y, H, ak, I, J, z int32
	var f, g, al, am, an, ao, K, ap, L, d, h, aq, N, ar, as, c int32
	var at, au, av, O, aw, ax, i, P, Q, R, e, S, T, U, V, j int32
	var o, ay, az, aA, p, W, X, q, Y, Z, aa, k int32
	var aB int64
	_, _ = ah, aA
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aB = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 97162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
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
f:
	aa = m.G1
	Fn10566(m, aa+96699, 262, aa+2275)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 97162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124398, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	ap = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[301])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if N == 0 {
		goto s
	}
	ar = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = ar
t:
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&16 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if O == 0 {
		goto k
	}
	aw = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
u:
	if i == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		e = i
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if d == 0 {
		k = e
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		k = e
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if ak == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al == 0 {
		j = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if am != 0 {
		goto y
	}
	j = f + 1
	goto a
n:
	w = 0
	ai = m.G1
	aj = Fn10684(m, l3, B, b+56, w, b+72, l2, l, ai+97162, w)
	a = m.M
	if aj < w {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ad = m.G1
	ae = Fn10684(m, l3, B, b+56, t, b+72, l2, l, ad+97162, t)
	a = m.M
	if ae < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ao == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
s:
	as = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = as
	goto t
j:
	Fn10537(m, c)
	a = m.M
	R = m.G1
	Fn10566(m, R+96699, 263, R+2275)
	a = m.M
	e = 0
	goto g
k:
	ax = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = ax
	goto u
}
func Fn10706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 104001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn10566(m, ab+103962, 268, ab+2275)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 104001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27538
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124398, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[301])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PyObject_IsInstance(m, h, c)
	a = m.M
	if O == -1 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = m.G17
	av = m.G18
	if O != 0 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn10684(m, l3, B, b+56, w, b+72, l2, l, aj+104001, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn10684(m, l3, B, b+56, t, b+72, l2, l, ae+104001, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn10537(m, c)
	a = m.M
	S = m.G1
	Fn10566(m, S+103962, 269, S+2275)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn10947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, E, j, F, r, G, s, H, t, I, u, ae, af, v int32
	var J, w, K, x, L, k, ag, ah, ai, y, aj, ak, N, O, z, A int32
	var al, B, C, c, d, am, an, ao, ap, P, e, f, g, l, Q, R int32
	var S, T, U, V, h, n, aq, ar, as, o, W, X, p, Y, Z, q int32
	var aa, ab, ac, i int32
	var at, au int64
	_, _ = ai, as
	D = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == D {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn10869(m, ac+91723, 61, ac+2645)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+124398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + A
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn10948(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = l
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto t
	}
	z = b + 80 + l2<<2
	A = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		goto s
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto u
	}
	C = l2 + B
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + C<<2
	d = C
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		h = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	y = 0
	aj = m.G1
	ak = Fn10935(m, l3, F, b+64, y, b+80, l2, j, aj+93776, y)
	a = m.M
	if ak < y {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ae = m.G1
	af = Fn10935(m, l3, F, b+64, u, b+80, l2, j, ae+93776, u)
	a = m.M
	if af < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto v
	}
	goto b
	goto b
}
func Fn11664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ag, b, ah, w, x, B, y, ai, aj, g, q, ak, al, am, r int32
	var C, c, an, D, ao, E, ap, s, aq, ar, as, F, G, at, d, t int32
	var H, I, au, z, av, k, J, K, aw, ax, ay, L, h, N, O, P int32
	var Q, az, R, aA, S, aB, aC, i, T, U, V, aD, u, aE, aF, v int32
	var aG, aH, l, j, W, X, e, f, Y, Z, aa, ab, ac, n, o, ad int32
	var ae, af, p int32
	var aI int64
	_, _ = am, as
	A = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	ah = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == A {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 124857
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, s+124398, b)
	a = m.M
b:
	af = m.G1
	Fn11507(m, af+60377, 216, af+2541)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
h:
	t = 217
	H = 0
	if d != 0 {
		goto p
	}
	e = 0
	f = t
a:
	Fn11476(m, e)
	a = m.M
	Y = m.G1
	Fn11507(m, Y+60377, f, Y+2541)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z != 0 {
		n = Z
		o = H
		goto d
	}
	p = H
	goto c
q:
	at = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = at
	goto h
r:
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	an = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[307])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if E == 0 {
		goto q
	}
	ap = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = ap
	goto h
f:
	if l2 != 1 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto e
g:
	y = 0
	ai = m.G1
	aj = Fn11625(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, ai+60564, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < y {
		goto r
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 60564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 124857
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, q+124398, b+32)
	a = m.M
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto g
d:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		p = o
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto c
i:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		n = c
		o = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	n = c
	o = ac
	goto d
p:
	I = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[308])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[309])))
	av = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, au, z, av)
	a = m.M
	if k == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	h = k
j:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if d == h {
		goto i
	}
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[310])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto v
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	i = aB
w:
	T = 0
	if i == T {
		e = T
		f = t
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aD = m.G5
	if i == aD {
		goto i
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	v = 218
	aG = m.G9
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	l = Fn11494(m, aH, b+60, -2147483647, u)
	a = m.M
	if l == u {
		e = u
		f = v
		goto a
	}
	j = 0
	Fn11542(m, l, j, j, j)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		e = j
		f = v
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		e = j
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = j
	f = v
	goto a
u:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto x
	}
	aw = m.G22
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, K, ax)
	a = m.M
	if ay == 0 {
		e = d
		f = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	L = Fn11510(m, z)
	a = m.M
	if L == 0 {
		e = d
		f = t
		goto a
	}
	h = L
	goto j
v:
	aC = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	i = aC
	goto w
}
