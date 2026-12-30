//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p133"
	"unsafe"
)

func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 21029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+124861, b)
	a = m.M
a:
	L = m.G1
	Fn249(m, L+21022, 121, L+3523)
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
	Fn249(m, R+21022, 121, R+3523)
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
	g = *(*int32)(unsafe.Add(a, uint32(D+944676+E<<2)+uint32(_consts[7])))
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
	ah = Fn346(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+21029)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 21029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125320
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124861, b+32)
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
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 86001
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 27635
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+124861, b+16)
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
	Fn435(m, X+85674, 292, X+2336)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 86001
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 27635
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+124861, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 57040
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, I+62705, b)
	a = m.M
j:
	O = m.G1
	Fn435(m, O+85674, 292, O+2336)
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
	ag = Fn540(m, l3, y, b+80, b+72, l2, k, af+86001)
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
	ab = Fn540(m, l3, y, b+80, b+72, l2, k, aa+86001)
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
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 27897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+124861, b)
	a = m.M
a:
	ah = m.G1
	Fn764(m, ah+27872, 23, ah+3943)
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
	Fn745(m, r)
	a = m.M
	Fn745(m, s)
	a = m.M
	ad = m.G1
	Fn764(m, ad+27872, 24, ad+3943)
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
	al = Fn852(m, l3, l1+l2<<2, b+64, b+76, l2, t, ak+27897)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 27897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+124861, b+32)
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
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124861, b)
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
	Fn764(m, ab+102011, 169, ab+3943)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124861, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[17])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn852(m, l3, z, b+56, b+72, l2, l, aj+102296)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ae = m.G1
	af = Fn852(m, l3, z, b+56, b+72, l2, l, ae+102296)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn745(m, c)
	a = m.M
	S = m.G1
	Fn764(m, S+102011, 170, S+3943)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn772(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn773(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn1272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 101609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, g+124861, b)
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
	Fn1228(m, ab+101445, 11, ab+1388)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 101609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+124861, b+32)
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
	Fn1274(m, aq)
	a = m.M
	O = m.G1
	Fn1228(m, O+101445, 12, O+1388)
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
	aj = Fn1273(m, l3, B, b+64, b+80, l2, f, ai+101609, J)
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
	ae = Fn1273(m, l3, B, b+64, b+80, l2, f, ad+101609, F)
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
func Fn1351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn1305(m, ab+54419, 21, ab+1336)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124861, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn1305(m, S+54419, 28, S+1336)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn1346(m, l3, z, b+56, b+72, l2, k, aj+54540)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn1346(m, l3, z, b+56, b+72, l2, k, ae+54540)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124861, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn1998(m, aa+11700, 20, aa+2914)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 11873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124861, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2049(m, l3, C, b+64, b+80, l2, g, ah+11873)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn2049(m, l3, C, b+64, b+80, l2, g, ac+11873)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 23757
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+124861, b)
	a = m.M
a:
	ag = m.G1
	Fn2093(m, ag+23732, 142, ag+4405)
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
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[27])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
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
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[27])))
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
	ak = Fn2196(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, aj+23757, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 23757
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b+32)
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
	Fn2064(m, r)
	a = m.M
	Fn2064(m, s)
	a = m.M
	ac = m.G1
	Fn2093(m, ac+23732, t, ac+4405)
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
	K = Fn2096(m, y)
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
	z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		f = c
		g = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[31])))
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
func Fn2545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 59678
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124861, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn2451(m, aa+59648, 96, aa+3214)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 59678
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124861, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2537(m, l3, C, b+64, b+80, l2, g, ah+59678)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn2537(m, l3, C, b+64, b+80, l2, g, ac+59678)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn2569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124861, b)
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
	Fn2451(m, ab+102066, 271, ab+3214)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124861, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[36])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn2537(m, l3, z, b+56, b+72, l2, l, aj+102296)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ae = m.G1
	af = Fn2537(m, l3, z, b+56, b+72, l2, l, ae+102296)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn2428(m, c)
	a = m.M
	S = m.G1
	Fn2451(m, S+102066, 272, S+3214)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn2459(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn2460(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn2618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 59678
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124861, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn2451(m, aa+59592, 544, aa+3214)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 59678
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124861, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2537(m, l3, C, b+64, b+80, l2, g, ah+59678)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn2537(m, l3, C, b+64, b+80, l2, g, ac+59678)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn3361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, i, R, d, S, T, U, j, V, W, X, Y, k, l, Z int32
	var n, o, aa, p, ab, q, ac, r, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, e, ao, s, ap, t, u, v, aq, w, x, ar, as, y int32
	var at, z, A, au, av, B, aw, ax, C, D, ay, E, az, F, aA, G int32
	var aB, H, I, J, aC, K, aD, aE, aF, aG, f, aH, aI, L, aJ, b int32
	var aK, aL, N, O, g, aM, h, P float64
	_ = am
	Q = m.G0
	c = Q - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G10
	if i != R {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G10
	if d != S {
		goto l
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	T = m.Env.PyFloat_FromDouble(m, base.F64_mul(aK, aL))
	a = m.M
	b = T
a:
	m.G0 = c + 16
	return b
d:
	P = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(P, float64(0)) != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L <= 1073741823 {
		goto n
	}
	b = l0
	goto a
k:
	an = m.G26
	if i != an {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G26
	if e != ao {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(s) {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = ap * (1 - s&3)
	if t != 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto s
	}
	b = l0
	goto a
l:
	U = m.G26
	if d != U {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = base.F64_convert_i32_s(V * (1 - j&3))
	goto d
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if X&1 == 0 {
		goto e
	}
	Y = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto e
	}
	Z = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
u:
	N = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(N, float64(-1)) != 0 {
		h = N
		goto d
	}
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		h = float64(-1)
		goto d
	}
	b = 0
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto b
	}
	aa = m.G33
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aa != p {
		b = p
		goto a
	}
	ab = m.G33
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < q {
		goto b
	}
	ac = m.G33
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	if r != 0 {
		goto b
	}
	ad = m.G33
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 42
	if l2 == 0 {
		goto v
	}
	ae = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ae)
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+125165, c)
	a = m.M
	b = 0
	goto a
f:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aI = m.Env.PyFloat_FromDouble(m, base.F64_mul(g, aM))
	a = m.M
	b = aI
	goto a
g:
	aH = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	b = aH
	goto a
o:
	if l2 == 0 {
		goto w
	}
	aF = m.Env.PyNumber_InPlaceMultiply(m, l0, l1)
	a = m.M
	b = aF
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		goto c
	}
	ay = m.G33
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ay != E {
		b = E
		goto a
	}
	az = m.G33
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < F {
		goto c
	}
	aA = m.G33
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = G
	if G != 0 {
		goto c
	}
	aB = m.G33
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(J) {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = aC * (1 - J&3)
	goto g
p:
	av = m.G10
	if e != av {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(B) {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(aw * (1 - B&3))
	goto f
j:
	at = m.G26
	z = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto h
	}
	au = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = au
	goto a
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as&1 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y <= 1073741823 {
		goto z
	}
	b = l1
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(v) {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = aq * (1 - v&3)
	if w != 0 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= 1073741823 {
		goto B
	}
	b = l1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
A:
	ar = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(w)*base.I64_extend_i32_s(t))
	a = m.M
	b = ar
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	b = l1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	b = l1
	goto a
y:
	O = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(O, float64(-1)) != 0 {
		g = O
		goto f
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
i:
	aE = m.G1
	Fn3352(m, l0, l1, aE+124816, l2)
	a = m.M
	b = 0
	goto a
x:
	K = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if K != -1 {
		f = K
		goto g
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		f = -1
		goto g
	}
	b = 0
	goto a
w:
	aG = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = aG
	goto a
m:
	aJ = m.Env.PyFloat_FromDouble(m, base.F64_mul(h, P))
	a = m.M
	b = aJ
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	b = l0
	goto a
}
func Fn3611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ak, b, x, y, g, al, s, t, z, A, B, am, C, an, e int32
	var D, E, F, G, H, I, J, K, L, N, l, O, n, ao, ap, aq int32
	var c, ar, P, as, Q, at, au, f, o, u, h, R, d, S, T, av int32
	var U, aw, ax, v, V, ay, az, aA, aB, w, W, X, Y, Z, aa, ab int32
	var i, j, ac, p, ad, ae, af, ag, q, aC, aD, aE, ah, ai, aj, k int32
	var aF int64
	_, _ = aq, aE
	r = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	x = 1
	if x < l2 {
		goto m
	}
	y = x
n:
	g = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if g == 0 {
		k = r
		goto c
	}
	al = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	if l2 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
o:
	A = 1
	if l2 < A {
		goto q
	}
	B = A
r:
	am = m.G1
	C = 0
	an = Fn3584(m, l3, l1+l2<<2, b+64, 0, b+76, B, s, am+53343, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < C {
		goto s
	}
	if 0 < l2 {
		c = e
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto t
	}
	E = l2
	F = D
u:
	if e == 0 {
		goto f
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto u
	}
	I = G
t:
	if uint32(l2+6) < 7 {
		c = e
		goto d
	}
	J = I + -1
v:
	if e == 0 {
		goto f
	}
	K = J + 8
	if K != 0 {
		J = K
		goto v
	}
	c = e
d:
	ar = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[38])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if Q == 0 {
		goto w
	}
	at = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = at
x:
	o = 0
	if f == o {
		i = o
		j = o
		goto b
	}
	u = 0
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == u {
		i = u
		j = u
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	d = m.Env.PyNumber_Add(m, h, g)
	a = m.M
	if d != 0 {
		goto z
	}
	i = 0
	j = h
b:
	Fn3438(m, f)
	a = m.M
	Fn3438(m, j)
	a = m.M
	Fn3438(m, i)
	a = m.M
	ac = m.G1
	Fn3457(m, ac+53289, 173, ac+4472)
	a = m.M
	p = o
A:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = p
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = p
c:
	m.G0 = b + 80
	return k
m:
	y = l2
	goto n
a:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = m.G1
	Fn3457(m, aj+53289, 167, aj+4472)
	a = m.M
	k = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 53343
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125320
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+124861, b+32)
	a = m.M
	goto a
e:
	if l2 < 1 {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	c = l
	goto d
q:
	B = l2
	goto r
s:
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53343
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125320
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124861, b)
	a = m.M
	goto a
w:
	au = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = au
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if U == 0 {
		goto C
	}
	aw = m.G1
	ax = m.Env.Py_EnterRecursiveCall(m, aw+12782)
	a = m.M
	if ax == 0 {
		goto D
	}
	i = d
	j = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	p = X
	goto A
C:
	w = 0
	W = m.Env.PyObject_Call(m, f, d, w)
	a = m.M
	if W == w {
		i = d
		j = w
		goto b
	}
	X = W
	goto j
D:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, f, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay != 0 {
		i = d
		j = v
		goto b
	}
	az = m.G1
	aA = m.G20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+51519)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, e, k, ak, al, am, l int32
	var A, u, B, an, v, ao, h, C, n, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, H, aw, I, ax, ay, d, o, J, az, aA, w int32
	var x, K, L, N, O, i, f, P, Q, R, p, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, g, q, ad, ae, af, j int32
	var aB int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39490
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125320
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124861, b)
	a = m.M
a:
	af = m.G1
	Fn3457(m, af+39477, 1250, af+4472)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		j = g
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
b:
	ac = m.G1
	Fn3457(m, ac+39477, 1254, ac+4472)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[41])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto p
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ax
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < o {
		goto j
	}
	J = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G12
	if az == aA {
		goto s
	}
	i = d
	f = 0
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	R = 0
	p = Fn3468(m, i, P, Q, R)
	a = m.M
	if f == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	goto d
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	as = m.G22
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn3476(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
w:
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
g:
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if h == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ai = m.G1
	aj = Fn3584(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+39490, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < t {
		goto w
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39490
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124861, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = ay
	goto q
r:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	i = w
	f = x
	P = b + 56
	Q = 2
	goto t
}
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 39469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125320
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+124861, b)
	a = m.M
a:
	P = m.G1
	Fn3936(m, P+39442, 72, P+2454)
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
	Fn3936(m, aa+39442, 74, aa+2454)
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
	Fn3936(m, V+33924, 74, V+2454)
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
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	r = Fn4043(m, au, at+2088, av, g, aw, ax, ay)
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[43])))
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	if F < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != 28 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45]))) = H
	f = *(*int32)(unsafe.Add(a, uint32(G+982100+H<<2)+1504))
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
	ah = Fn4020(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ag+39469, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 39469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+124861, b+32)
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
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, w, ae, j, x, p, y, q, z, af, ag, r, A, s, B int32
	var k, ah, ai, aj, ak, al, C, t, u, D, am, E, F, v, d, e int32
	var an, ao, ap, aq, G, ar, H, f, c, as, I, at, au, J, K, av int32
	var L, aw, N, ax, ay, az, aA, O, P, Q, R, S, T, g, U, V int32
	var W, X, h, l, aB, aC, aD, n, Y, Z, o, aa, ab, ac, i int32
	var aE int64
	_, _ = aj, aD
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+124861, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn4121(m, ac+91142, 202, ac+3506)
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
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+124861, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[53])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if I == 0 {
		goto q
	}
	at = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	J = at
r:
	K = 0
	if K <= J {
		goto s
	}
	S = 203
t:
	T = m.G1
	Fn4121(m, T+91142, S, T+3506)
	a = m.M
	g = K
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto u
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
v:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto v
	}
	v = E
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = v
	e = b + 72 + v<<2
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto x
	}
	h = d + 1
	goto a
l:
	ak = m.G1
	al = Fn4214(m, l3, x, b+56, b+72, l2, j, ak+94045)
	a = m.M
	if al < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	af = m.G1
	ag = Fn4214(m, l3, x, b+56, b+72, l2, j, af+94045)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto w
	}
	goto e
q:
	au = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	J = au
	goto r
s:
	av = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[54])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if N == 0 {
		goto C
	}
	ax = m.G5
	ay = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, L, ax)
	a = m.M
	O = ay
D:
	if 0 <= O {
		goto E
	}
	S = 204
	goto t
C:
	az = m.G5
	aA = m.Env.PyObject_SetAttr(m, c, L, az)
	a = m.M
	O = aA
	goto D
E:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto i
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto i
}
func Fn4383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 65160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125320
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124861, b)
	a = m.M
a:
	W = m.G1
	Fn4121(m, W+65142, 1568, W+3506)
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
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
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
	Fn4121(m, y+65142, 1569, y+3506)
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
	aa = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, p, Z+65160)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 65160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+124861, b+32)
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
	Fn4121(m, L+65142, 1570, L+3506)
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
	Fn4121(m, K+65142, 1570, K+3506)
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
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[57])))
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
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125320
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124861, b)
	a = m.M
a:
	W = m.G1
	Fn4121(m, W+10964, 1601, W+3506)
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
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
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
	Fn4121(m, y+10964, 1602, y+3506)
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
	aa = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, p, Z+10982)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 10982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+124861, b+32)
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
	Fn4121(m, L+10964, 1603, L+3506)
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
	Fn4121(m, K+10964, 1603, K+3506)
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
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[57])))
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
func Fn4397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 53150
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125320
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124861, b)
	a = m.M
a:
	S = m.G1
	Fn4121(m, S+53132, 1642, S+3506)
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
	Fn4121(m, K+53132, J, K+3506)
	a = m.M
	h = 0
	goto e
p:
	I = m.G1
	Fn4121(m, I+53132, 1644, I+3506)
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
	al = Fn4328(m, d, ak)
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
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
	q = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	if ac != ad {
		goto r
	}
	af = Fn4327(m, d, q)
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
	W = Fn4214(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+53150)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 53150
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+124861, b+32)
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[59])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[60])))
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
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Z, b, aa, s, t, x, ab, ac, g, l, ad, ae, af, n, y int32
	var j, ag, z, ah, A, ai, o, aj, ak, al, B, C, am, c, an, ao int32
	var D, ap, E, aq, ar, as, at, d, e, au, av, F, p, G, aw, ax int32
	var ay, az, q, H, I, J, K, L, N, O, u, v, P, h, i, Q int32
	var R, S, T, U, V, f, r, W, X, Y, k int32
	var aA int64
	_, _ = af, al
	w = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aa = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+124861, b)
	a = m.M
a:
	Y = m.G1
	Fn4121(m, Y+69422, 1803, Y+3506)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
i:
	if c == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = m.G14
	if an != ao {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D <= ap>>1 {
		goto s
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+E<<2)))
	d = ar
j:
	if d != 0 {
		goto t
	}
	O = 1805
u:
	u = 0
	v = O
k:
	P = m.G1
	Fn4121(m, P+69422, v, P+3506)
	a = m.M
	h = u
	i = 0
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
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if h == 0 {
		f = i
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		f = i
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		k = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		k = f
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = f
	goto b
v:
	am = m.Env.PyObject_GetAttr(m, j, z)
	a = m.M
	c = am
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
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[61])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if A == 0 {
		goto v
	}
	ai = m.T0[A].(func(*base.Module, int32, int32) int32)(m, j, z)
	a = m.M
	c = ai
	goto i
g:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	j = n
	goto f
h:
	ab = m.G1
	ac = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, s, ab+69440)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < 0 {
		goto w
	}
	if l2 != 0 {
		j = g
		goto f
	}
	if g != 0 {
		j = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125320
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+124861, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
q:
	N = m.G1
	Fn4121(m, N+69422, 1804, N+3506)
	a = m.M
	f = 0
	goto c
r:
	at = Fn4335(m, c)
	a = m.M
	d = at
	goto j
s:
	as = Fn4334(m, c)
	a = m.M
	d = as
	goto j
t:
	e = Fn4131(m, c, -1, 1)
	a = m.M
	if e == 0 {
		O = 1806
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = m.G14
	if au != av {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F <= p {
		goto n
	}
	if p <= F>>1 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aw+p<<2))) = d
d:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		h = e
		i = J
		goto l
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	h = e
	i = L
	goto l
z:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	q = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	if q != 0 {
		goto B
	}
	u = e
	v = 1807
	goto k
n:
	ax = m.Env.PyList_Append(m, e, d)
	a = m.M
	if 0 <= ax {
		goto d
	}
	u = e
	v = 1807
	goto k
B:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
}
func Fn4988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, af, b, ag, w, x, A, y, ah, ai, h, n, aj, ak, al, o int32
	var B, j, C, p, D, am, E, F, d, an, q, ao, ap, aq, G, H int32
	var ar, I, J, K, L, N, e, O, r, s, i, t, as, c, at, P int32
	var u, Q, R, k, S, T, U, V, W, X, Y, Z, aa, ab, f, v int32
	var ac, ad, l int32
	var au, g, ae int64
	_, _, _ = al, an, aq
	z = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ag = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == z {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 26515
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125320
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, q+124861, b)
	a = m.M
a:
	N = m.G1
	Fn4890(m, N+26483, 234, N+2233)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		l = f
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		l = f
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = f
	goto c
i:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = ab
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	if s == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if t == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		f = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		f = c
		goto b
	}
	aa = e
	ab = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	S = m.G1
	Fn4890(m, S+26483, 234, S+2233)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		f = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	V = 0
	if U != 0 {
		f = V
		goto b
	}
	aa = k
	ab = V
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
q:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	c = m.Env.X_PyObject_GC_New(m, as)
	a = m.M
	if c == 0 {
		k = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 2597
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if i == u {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	goto d
m:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+152))
	I = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if I != 0 {
		e = I
		goto l
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		k = J
		goto e
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	k = L
	goto e
t:
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	C = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	if D < 1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if am != 64 {
		goto m
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+992500+F<<2)+996))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	an = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto l
g:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	j = o
	goto f
h:
	y = 0
	ah = m.G1
	ai = Fn4968(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+26515, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto t
	}
	if l2 != 0 {
		j = h
		goto f
	}
	if h != 0 {
		j = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 26515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+124861, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
}
func Fn5305(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, n, I, J, K, L, N, s, g, O, P, Q, R int32
	var S, t, h, T, U, V, W, X, Y, u, f, Z, aa, ab, ac, ad int32
	var ae, af, v, i, ag, ah, ai, aj, ak, al, w, j, am, an, ao, ap int32
	var aq, ar, x, k, as, at, au, av, aw, ax, y, l, ay, az, aA, aB int32
	var aC, aD, z, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, A, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C int32
	var D, p, E, q, F, G, o int32
	var a2 int64
	H = m.G0
	b = H - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	n = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	s = Fn5317(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a2
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	t = Fn5317(m, b+40, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	u = Fn5317(m, b+36, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	v = Fn5317(m, b+32, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	w = Fn5317(m, b+28, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	x = Fn5317(m, b+24, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	y = Fn5317(m, b+20, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	z = Fn5317(m, b+16, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	A = Fn5317(m, b+12, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	B = Fn5317(m, b+8, b+48, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 42771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 27635
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+124861, b+16)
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
	Fn5700(m, Y+42475, 178, Y+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 42771
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 27635
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+124861, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 85598
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, I+62705, b)
	a = m.M
j:
	P = m.G1
	Fn5700(m, P+42475, 179, P+3818)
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
	ah = Fn5903(m, l3, y, b+72, b+88, l2, i, ag+42771)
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
	ac = Fn5903(m, l3, y, b+72, b+88, l2, i, ab+42771)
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
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[127])))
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
func Fn6028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80424
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn5700(m, ab+80373, 820, ab+3818)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80424
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124861, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[130])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn5700(m, S+80373, 821, S+3818)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn5903(m, l3, z, b+56, b+72, l2, k, aj+80424)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn5903(m, l3, z, b+56, b+72, l2, k, ae+80424)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 22471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+124861, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn5700(m, aa+22420, 1109, aa+3818)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 22471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+124861, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn5903(m, l3, C, b+64, b+80, l2, g, ah+22471)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn5903(m, l3, C, b+64, b+80, l2, g, ac+22471)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn6146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[134])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39257
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125320
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+124861, b)
	a = m.M
b:
	R = m.G1
	Fn5700(m, R+39221, 2829, R+3818)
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
	Fn5700(m, T+39221, o, T+3818)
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
	t = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[138])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[135])))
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
	ab = Fn5903(m, l3, l1+l2<<2, b+56, b+52, l2, q, aa+39257)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+124861, b+32)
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
	an = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[137])))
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
	u = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[139])))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		v = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[139])))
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
	x = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[138])))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		f = c
		g = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[138])))
	f = c
	g = aE
	goto c
x:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[140])))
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
	w = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[141])))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		f = c
		g = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[141])))
	f = c
	g = aB
	goto c
}
func Fn6150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn5700(m, ab+57373, 2901, ab+3818)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 57422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124861, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[144])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn5700(m, S+57373, 2903, S+3818)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn5903(m, l3, z, b+56, b+72, l2, k, aj+57422)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn5903(m, l3, z, b+56, b+72, l2, k, ae+57422)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn6347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 75010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+124861, b)
	a = m.M
a:
	L = m.G1
	Fn6245(m, L+74965, 114, L+3732)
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
	Fn6245(m, R+74965, 114, R+3732)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 3401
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
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	if C < 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 32 {
		goto m
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147]))) = E
	g = *(*int32)(unsafe.Add(a, uint32(D+1008372+E<<2)+1312))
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
	ah = Fn6341(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+75010)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 75010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125320
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+124861, b+32)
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
func Fn6526(m *base.Module) int32 {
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
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))) = z
	if z == 0 {
		goto a
	}
	j = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[179]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	aL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aL
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	F = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[191]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[193]))) = L
	if L == 0 {
		goto a
	}
	d = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	N = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[200]))) = P
	if P == 0 {
		goto a
	}
	l = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[205]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208]))) = T
	if T == 0 {
		goto a
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = m.G1
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[209]))) = U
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
func Fn6659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G10
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G10
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(p) >> 31)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto l
	}
	Z = k
m:
	p = Z
	goto d
b:
	return 0
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if e != 0 {
		goto n
	}
	return -1
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	aj = m.G26
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G26
	if F != ak {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
u:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	x = al - am
	if uint32(w) < 2 {
		k = x
		goto e
	}
	N = -4
	if x == 0 {
		u = u + N
		v = v + N
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_lt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
y:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto z
	}
	return -1
x:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto y
z:
	ae = m.G18
	if c == ae {
		goto g
	}
	af = m.G17
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G18
	l = base.B2i32(c == ah)
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
A:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto B
q:
	ap = m.G27
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G27
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto D
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
D:
	return int32(uint32(S) >> 31)
r:
	an = m.G10
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto E
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
s:
	G = 3
	s = i & G
	H = r & G
	if !(uint32(s) <= uint32(H)) {
		p = -1
		goto d
	}
	if !(uint32(H) <= uint32(s)) {
		p = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(r)>>(uint(I)%32))) * (1 - s)
	if K != 0 {
		p = K
		goto d
	}
	j = J
	goto t
E:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto F
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto b
	}
	return 1
F:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
G:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
C:
	at = m.G31
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G31
	if T != au {
		goto I
	}
	av = Fn6669(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G32
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G32
	if U != az {
		goto J
	}
	aA = Fn6671(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G32
	if T != aw {
		goto c
	}
	ax = Fn6670(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G31
	if U != aB {
		goto c
	}
	aC = Fn6672(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G18
	if d == aD {
		goto h
	}
	aE = m.G17
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G18
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
n:
	aK = m.G18
	if e == aK {
		goto i
	}
	aL = m.G17
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G18
	o = base.B2i32(e == aN)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return o
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aO
	goto N
l:
	Z = 0 - k
	goto m
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[210])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+124861, b)
	a = m.M
a:
	ag = m.G1
	Fn6546(m, ag+105973, 776, ag+2985)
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
	Fn6546(m, ad+105973, 777, ad+2985)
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
	A = Fn6537(m, j, Q, R, z)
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
	J = Fn6549(m, w)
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
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[212])))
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
	ak = Fn6648(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, aj+106073, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b+32)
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
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124861, b)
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
	Fn6750(m, ab+102114, 103, ab+2011)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124861, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[215])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn6833(m, l3, z, b+56, b+72, l2, l, aj+102296)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ae = m.G1
	af = Fn6833(m, l3, z, b+56, b+72, l2, l, ae+102296)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn6732(m, c)
	a = m.M
	S = m.G1
	Fn6750(m, S+102114, 104, S+2011)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn6753(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn6754(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, w, x, y, an, ao, ap, z, A, aq, ar, l, B, as, h int32
	var C, at, au, av, v, D, E, e, F, f, G, H, n, I, aw, J int32
	var K, i, ax, o, ay, az, aA, L, aB, N, O, P, Q, d, R, S int32
	var j, p, q, r, s, aC, c, aD, T, t, U, V, W, X, Y, Z int32
	var k, aa, ab, ac, ad, ae, af, g, ag, ah, ai, aj, u int32
	var ak, al int64
	_, _, _ = av, ax, aA
	am = m.G0
	b = am - 48
	m.G0 = b
	if l3 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if an&4 == x {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	z = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	h = z
c:
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 54161
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, C+125276, b+32)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a:
	L = m.G1
	Fn6750(m, L+53949, 290, L+2011)
	a = m.M
	u = 0
d:
	m.G0 = b + 48
	return u
b:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		u = g
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		u = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto d
h:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = ae
	goto b
e:
	aa = m.G1
	Fn6750(m, aa+53949, 290, aa+2011)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		g = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	ad = 0
	if ac != 0 {
		g = ad
		goto b
	}
	ae = ad
	af = k
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
q:
	j = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	c = m.Env.X_PyObject_GC_New(m, aC)
	a = m.M
	if c == 0 {
		k = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aD = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD + 3675
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	al = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if q == t {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	if r == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	if p == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	if s == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = X + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		g = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ae = c
		af = d
		goto h
	}
	g = c
	goto b
n:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+152))
	N = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if N != 0 {
		d = N
		goto i
	}
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		k = O
		goto e
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	k = Q
	goto e
f:
	if l2 != 2 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
u:
	H = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[216])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[217])))
	if I < 1 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != 16 {
		goto n
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217]))) = K
	i = *(*int32)(unsafe.Add(a, uint32(J+1013588+K<<2)+724))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(i))) = ak
	ax = m.Env.PyObject_Init(m, i, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
o:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aq = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if aq == A {
		goto a
	}
	ar = m.Env.PyDict_Next(m, l3, b+40, b+44, int32(0))
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar != 1 {
		h = l
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = as
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124861, b)
	a = m.M
	goto a
}
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+124861, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn7353(m, ac+94403, 416, ac+2057)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124861, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn7404(m, l3, E, b+64, x, b+80, l2, g, aj+94621, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn7404(m, l3, E, b+64, t, b+80, l2, g, ae+94621, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn7466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+124861, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn7353(m, ac+94403, 418, ac+2057)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124861, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn7404(m, l3, E, b+64, x, b+80, l2, g, aj+94621, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn7404(m, l3, E, b+64, t, b+80, l2, g, ae+94621, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn8055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124861, b)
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
	Fn7921(m, ab+102241, 47, ab+2740)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124861, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[227])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn8050(m, l3, z, b+56, b+72, l2, l, aj+102296)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ae = m.G1
	af = Fn8050(m, l3, z, b+56, b+72, l2, l, ae+102296)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn7887(m, c)
	a = m.M
	S = m.G1
	Fn7921(m, S+102241, 48, S+2740)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn7924(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn7925(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn8073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7937(m, l0)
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
	Fn8070(m)
	a = m.M
	Fn7921(m, az+35888, 181, az+2740)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[229])))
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
	aq = Fn7914(m, o, ao, ap)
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
	aR = Fn7948(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+36591)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117444
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9038, d)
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
	aj = Fn7926(m, C)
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
func Fn8089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7937(m, l0)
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
	Fn8070(m)
	a = m.M
	Fn7921(m, az+35888, 275, az+2740)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[230])))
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
	aq = Fn7914(m, o, ao, ap)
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
	aR = Fn7948(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+36591)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117444
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9038, d)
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
	aj = Fn7926(m, C)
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
func Fn8090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7937(m, l0)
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
	Fn8070(m)
	a = m.M
	Fn7921(m, az+35888, 272, az+2740)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[230])))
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
	aq = Fn7914(m, o, ao, ap)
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
	aR = Fn7948(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+36591)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117444
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9038, d)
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
	aj = Fn7926(m, C)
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
func Fn9103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G10
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G10
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(p) >> 31)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto l
	}
	Z = k
m:
	p = Z
	goto d
b:
	return 0
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if e != 0 {
		goto n
	}
	return -1
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	aj = m.G26
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G26
	if F != ak {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
u:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	x = al - am
	if uint32(w) < 2 {
		k = x
		goto e
	}
	N = -4
	if x == 0 {
		u = u + N
		v = v + N
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_lt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
y:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto z
	}
	return -1
x:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto y
z:
	ae = m.G18
	if c == ae {
		goto g
	}
	af = m.G17
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G18
	l = base.B2i32(c == ah)
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
A:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto B
q:
	ap = m.G27
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G27
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto D
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
D:
	return int32(uint32(S) >> 31)
r:
	an = m.G10
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto E
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
s:
	G = 3
	s = i & G
	H = r & G
	if !(uint32(s) <= uint32(H)) {
		p = -1
		goto d
	}
	if !(uint32(H) <= uint32(s)) {
		p = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(r)>>(uint(I)%32))) * (1 - s)
	if K != 0 {
		p = K
		goto d
	}
	j = J
	goto t
E:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto F
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto b
	}
	return 1
F:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
G:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
C:
	at = m.G31
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G31
	if T != au {
		goto I
	}
	av = Fn9104(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G32
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G32
	if U != az {
		goto J
	}
	aA = Fn9106(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G32
	if T != aw {
		goto c
	}
	ax = Fn9105(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G31
	if U != aB {
		goto c
	}
	aC = Fn9107(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G18
	if d == aD {
		goto h
	}
	aE = m.G17
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G18
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
n:
	aK = m.G18
	if e == aK {
		goto i
	}
	aL = m.G17
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G18
	o = base.B2i32(e == aN)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return o
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aO
	goto N
l:
	Z = 0 - k
	goto m
}
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8778(m, l0)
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
	Fn8917(m)
	a = m.M
	Fn8765(m, az+35888, 2989, az+3787)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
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
	aq = Fn8758(m, o, ao, ap)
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
	aR = Fn8789(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+36591)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117444
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9038, d)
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
	aj = Fn8768(m, C)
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
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 67157
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn9657(m, ab+67016, 2614, ab+2429)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 67157
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124861, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[235])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn9657(m, S+67016, 2623, S+2429)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn9762(m, l3, z, b+56, b+72, l2, k, aj+67157)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn9762(m, l3, z, b+56, b+72, l2, k, ae+67157)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn10421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[238])))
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+124861, b)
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
	Fn10282(m, ab+102273, 41, ab+2765)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124861, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[239])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn10416(m, l3, z, b+56, b+72, l2, l, aj+102296)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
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
	ae = m.G1
	af = Fn10416(m, l3, z, b+56, b+72, l2, l, ae+102296)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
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
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn10248(m, c)
	a = m.M
	S = m.G1
	Fn10282(m, S+102273, 42, S+2765)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn10286(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn10287(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn10439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10298(m, l0)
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
	Fn10436(m)
	a = m.M
	Fn10282(m, az+35888, 141, az+2765)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[240])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[241])))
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
	aq = Fn10275(m, o, ao, ap)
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
	aR = Fn10309(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+36591)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117444
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9038, d)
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
	aj = Fn10285(m, C)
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
func Fn10455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10298(m, l0)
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
	Fn10436(m)
	a = m.M
	Fn10282(m, az+35888, 216, az+2765)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[240])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[242])))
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
	aq = Fn10275(m, o, ao, ap)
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
	aR = Fn10309(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+36591)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117444
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9038, d)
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
	aj = Fn10285(m, C)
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
func Fn10456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10298(m, l0)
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
	Fn10436(m)
	a = m.M
	Fn10282(m, az+35888, 213, az+2765)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[240])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[242])))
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
	aq = Fn10275(m, o, ao, ap)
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
	aR = Fn10309(m, V, aQ)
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
	m.Env.PyErr_SetString(m, aF, aD+36591)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 117444
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+9038, d)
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
	aj = Fn10285(m, C)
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
func Fn10550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+124861, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn10502(m, ac+103621, 24, ac+3312)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124861, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn10544(m, l3, E, b+64, x, b+80, l2, g, aj+104148, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn10544(m, l3, E, b+64, t, b+80, l2, g, ae+104148, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn10740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aB = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[246])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+124861, b)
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
	Fn10601(m, aa+96968, 262, aa+2275)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124861, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[247])))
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
	aj = Fn10720(m, l3, B, b+56, w, b+72, l2, l, ai+97431, w)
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
	ae = Fn10720(m, l3, B, b+56, t, b+72, l2, l, ad+97431, t)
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
	Fn10572(m, c)
	a = m.M
	R = m.G1
	Fn10601(m, R+96968, 263, R+2275)
	a = m.M
	e = 0
	goto g
k:
	ax = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = ax
	goto u
}
func Fn10859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G10
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G10
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G26
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G26
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G26
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G27
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G27
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G10
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G18
	if c == ak {
		goto g
	}
	al = m.G17
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G18
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G31
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G31
	if T != au {
		goto I
	}
	av = Fn10866(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G32
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G32
	if U != az {
		goto J
	}
	aA = Fn10868(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G32
	if T != aw {
		goto c
	}
	ax = Fn10867(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G31
	if U != aB {
		goto c
	}
	aC = Fn10869(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G18
	if d == aD {
		goto h
	}
	aE = m.G17
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G18
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G18
	if e == aK {
		goto i
	}
	aL = m.G17
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G18
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn11354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, ag, u, v, C, ah, ai, e, o, aj, ak, al, p, D int32
	var d, E, q, F, am, G, H, j, an, r, ao, ap, aq, I, J, ar int32
	var K, L, N, O, P, f, Q, as, k, at, au, av, aw, ax, c, R int32
	var S, ay, az, w, aA, aB, aC, l, T, x, U, V, aD, aE, aF, g int32
	var W, X, aG, aH, s, Y, Z, t, y, z, aa, A, ab, h, i, ac int32
	var ad, n int32
	var aI, ae int64
	_, _, _, _ = al, an, aq, aE
	B = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ag = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == B {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 17806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+124861, b)
	a = m.M
a:
	P = m.G1
	Fn11235(m, P+17779, 82, P+1772)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		n = i
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn11215(m, y)
	a = m.M
	Fn11215(m, z)
	a = m.M
	aa = m.G1
	Fn11235(m, aa+17779, 83, aa+1772)
	a = m.M
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == A {
		n = A
		goto b
	}
	h = ab
	i = A
	goto c
d:
	y = 0
	z = t
	goto e
p:
	aD = m.G5
	aE = Fn11254(m, c, aD, b+64)
	a = m.M
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aF)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	y = c
	z = 0
	goto e
f:
	T = m.G1
	Fn11235(m, T+33077, 83, T+1772)
	a = m.M
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		t = x
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		t = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = x
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
r:
	as = m.G2
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[251])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[252])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	c = Fn11356(m, at, as+6172, au, f, av, aw, ax)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(az)
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if ay == w {
		goto p
	}
	aA = m.G1
	aB = m.G9
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+54900)
	a = m.M
	y = c
	z = w
	goto e
l:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+152))
	K = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if K != 0 {
		f = K
		goto j
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		l = L
		goto f
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	l = O
	goto f
s:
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
g:
	E = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[249])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[250])))
	if F < 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if am != 16 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[250]))) = H
	j = *(*int32)(unsafe.Add(a, uint32(G+1060628+H<<2)+964))
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	an = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	ah = m.G1
	ai = Fn11337(m, l3, l1+l2<<2, b+64, b+76, l2, u, ah+17806)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 17806
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+124861, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[256])))
	s = m.Env.PyUnicode_Join(m, aH, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		h = d
		i = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
