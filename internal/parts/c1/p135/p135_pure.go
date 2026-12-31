//go:build !arm64 && !amd64

package p135

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p134"
	"unsafe"
)

func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, k, B, q, C, r, D, s, ag, ah, t, E, u int32
	var F, l, ai, aj, ak, v, al, am, G, w, x, H, an, I, J, y int32
	var d, e, ao, ap, aq, ar, K, as, L, g, f, at, N, au, av, c int32
	var O, aw, ax, ay, P, Q, z, R, S, T, U, h, V, W, X, Y int32
	var i, n, az, aA, aB, o, Z, aa, p, ab, ac, ad, j int32
	var aC int64
	_, _ = ak, aB
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	aC = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106922, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ad = m.G1
	Fn277(m, ad+12852, 575, ad+2009)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 12868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29282
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+106922, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto q
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = au
r:
	if c == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
t:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	P = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483645), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto g
	}
	z = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		S = z
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R
u:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if P != 0 {
		h = P
		goto v
	}
s:
	U = m.G1
	Fn277(m, U+12852, 576, U+2009)
	a = m.M
	h = 0
v:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		j = h
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 56 + l2<<2
	H = G
x:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto x
	}
	y = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = y
	e = b + 56 + y<<2
y:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao == 0 {
		i = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	v = 0
	al = m.G1
	am = Fn411(m, l3, B, b+64, v, b+56, l2, k, al+12868, v)
	a = m.M
	if am < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = 0
	ag = m.G1
	ah = Fn411(m, l3, B, b+64, s, b+56, l2, k, ag+12868, s)
	a = m.M
	if ah < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ar == 0 {
		goto p
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
q:
	av = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = av
	goto r
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 44943
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107542
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+106922, b)
	a = m.M
a:
	P = m.G1
	Fn619(m, P+44922, 89, P+2155)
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
	Fn598(m, y)
	a = m.M
	Fn598(m, z)
	a = m.M
	aa = m.G1
	Fn619(m, aa+44922, 90, aa+2155)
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
	aE = Fn636(m, c, aD, b+64)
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
	Fn619(m, T+35503, 90, T+2155)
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
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	c = Fn721(m, at, as+217, au, f, av, aw, ax)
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
	aB = m.G34
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+58378)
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
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	if F < 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if am != 16 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))) = H
	j = *(*int32)(unsafe.Add(a, uint32(G+912212+H<<2)+736))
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
	ai = Fn705(m, l3, l1+l2<<2, b+64, b+76, l2, u, ah+44943)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44943
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+106922, b+32)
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12])))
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
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == C {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+106922, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+89276, 142, Q+2244)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn746(m, z)
	a = m.M
	Fn746(m, A)
	a = m.M
	ab = m.G1
	Fn780(m, ab+89276, 143, ab+2244)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn796(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn780(m, U+37050, 143, U+2244)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	c = Fn939(m, au, at+311, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+58378)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+913076+I<<2)+uint32(_consts[22])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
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
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+90088, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106922, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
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
func Fn943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == C {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+106922, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+61285, 149, Q+2244)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn746(m, z)
	a = m.M
	Fn746(m, A)
	a = m.M
	ab = m.G1
	Fn780(m, ab+61285, 151, ab+2244)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn796(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn780(m, U+36014, 151, U+2244)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	c = Fn939(m, au, at+312, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+58378)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[24]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+913076+I<<2)+uint32(_consts[27])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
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
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+61778, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 61778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106922, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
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
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == C {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+106922, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+61598, 280, Q+2244)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn746(m, z)
	a = m.M
	Fn746(m, A)
	a = m.M
	ab = m.G1
	Fn780(m, ab+61598, 282, ab+2244)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn796(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn780(m, U+36065, 282, U+2244)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	c = Fn939(m, au, at+316, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+58378)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+913076+I<<2)+uint32(_consts[32])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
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
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+61778, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 61778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106922, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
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
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == C {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 10435
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+106922, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+10352, 303, Q+2244)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn746(m, z)
	a = m.M
	Fn746(m, A)
	a = m.M
	ab = m.G1
	Fn780(m, ab+10352, 305, ab+2244)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn796(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn780(m, U+34081, 305, U+2244)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	c = Fn939(m, au, at+317, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+58378)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+913076+I<<2)+uint32(_consts[37])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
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
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+10435, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106922, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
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
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, ae, w, x, E, y, af, ag, j, s, ah, ai, aj, t int32
	var F, e, z, u, f, v, ak, al, am, G, H, an, I, ao, J, ap int32
	var aq, c, K, L, ar, o, as, at, A, au, av, aw, d, ax, ay, az int32
	var aA, aB, B, N, O, P, aC, p, Q, R, S, T, C, U, g, aD int32
	var V, aE, W, aF, aG, q, X, Y, k, l, n, Z, aH, h, i, aa int32
	var ab, ac, r int32
	var aI int64
	_, _ = aj, am
	D = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ae = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+106922, b)
	a = m.M
b:
	ac = m.G1
	Fn780(m, ac+24017, 390, ac+2244)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if h == 0 {
		r = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		r = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = i
	goto d
a:
	Fn746(m, l)
	a = m.M
	Fn746(m, k)
	a = m.M
	Z = m.G1
	Fn780(m, Z+24017, n, Z+2244)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aH
	i = 0
	goto c
p:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[38])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if J == 0 {
		goto q
	}
	ap = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	c = ap
r:
	if c != 0 {
		goto s
	}
	k = 0
	l = f
	n = u
	goto a
t:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	u = 392
	f = Fn948(m, e, 2, z)
	a = m.M
	if f != 0 {
		goto p
	}
	k = 0
	l = z
	n = u
	goto a
h:
	if l2 != 1 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	e = t
	goto g
i:
	y = 0
	af = m.G1
	ag = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, af+24050, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < y {
		goto t
	}
	if l2 != 0 {
		e = j
		goto g
	}
	if j != 0 {
		e = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107542
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, s+106922, b+32)
	a = m.M
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
q:
	aq = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	c = aq
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ar = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	as = m.G5
	if o != as {
		goto w
	}
	at = m.G5
	if c != at {
		goto e
	}
	p = 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T != 0 {
		h = e
		i = T
		goto c
	}
	k = S
	l = 0
	n = 393
	goto a
y:
	aC = m.Env.PyUnicode_Equal(m, c, o)
	a = m.M
	p = base.B2i32(aC == 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, o, int32(3))
	a = m.M
	if d == 0 {
		k = c
		l = z
		n = u
		goto a
	}
	ax = m.G26
	if d == ax {
		goto l
	}
	ay = m.G14
	if d == ay {
		goto l
	}
	az = m.G5
	if d != az {
		goto z
	}
l:
	aA = m.G26
	B = base.B2i32(d == aA)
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
	P = 0
	if P <= B {
		p = B
		goto f
	}
	k = c
	l = P
	n = u
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G25
	if A == au {
		goto e
	}
	av = m.G27
	if A != av {
		goto B
	}
	if c != o {
		goto e
	}
	p = 0
	goto f
B:
	aw = m.G33
	if A != aw {
		goto e
	}
	if c != o {
		goto y
	}
	p = 0
	goto f
z:
	aB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	B = aB
	goto A
x:
	C = 0
	U = 394
	g = Fn948(m, e, 2, C)
	a = m.M
	if g == 0 {
		k = 0
		l = C
		n = U
		goto a
	}
	aD = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[40])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if W == 0 {
		goto C
	}
	aF = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	q = aF
D:
	if q == 0 {
		k = g
		l = C
		n = U
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		h = e
		i = q
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		h = e
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = e
	i = q
	goto c
C:
	aG = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	q = aG
	goto D
}
func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, ae, w, x, E, y, af, ag, j, s, ah, ai, aj, t int32
	var F, e, z, u, f, v, ak, al, am, G, H, an, I, ao, J, ap int32
	var aq, c, K, L, ar, o, as, at, A, au, av, aw, d, ax, ay, az int32
	var aA, aB, B, N, O, P, aC, p, Q, R, S, T, C, U, g, aD int32
	var V, aE, W, aF, aG, q, X, Y, k, l, n, Z, aH, h, i, aa int32
	var ab, ac, r int32
	var aI int64
	_, _ = aj, am
	D = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ae = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107542
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+106922, b)
	a = m.M
b:
	ac = m.G1
	Fn780(m, ac+23780, 396, ac+2244)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if h == 0 {
		r = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		r = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = i
	goto d
a:
	Fn746(m, l)
	a = m.M
	Fn746(m, k)
	a = m.M
	Z = m.G1
	Fn780(m, Z+23780, n, Z+2244)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aH
	i = 0
	goto c
p:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[38])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if J == 0 {
		goto q
	}
	ap = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	c = ap
r:
	if c != 0 {
		goto s
	}
	k = 0
	l = f
	n = u
	goto a
t:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	u = 398
	f = Fn948(m, e, 2, z)
	a = m.M
	if f != 0 {
		goto p
	}
	k = 0
	l = z
	n = u
	goto a
h:
	if l2 != 1 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	e = t
	goto g
i:
	y = 0
	af = m.G1
	ag = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, af+23813, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < y {
		goto t
	}
	if l2 != 0 {
		e = j
		goto g
	}
	if j != 0 {
		e = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107542
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, s+106922, b+32)
	a = m.M
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
q:
	aq = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	c = aq
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ar = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	as = m.G5
	if o != as {
		goto w
	}
	at = m.G5
	if c != at {
		goto e
	}
	p = 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T != 0 {
		h = e
		i = T
		goto c
	}
	k = S
	l = 0
	n = 399
	goto a
y:
	aC = m.Env.PyUnicode_Equal(m, c, o)
	a = m.M
	p = base.B2i32(aC == 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, o, int32(3))
	a = m.M
	if d == 0 {
		k = c
		l = z
		n = u
		goto a
	}
	ax = m.G26
	if d == ax {
		goto l
	}
	ay = m.G14
	if d == ay {
		goto l
	}
	az = m.G5
	if d != az {
		goto z
	}
l:
	aA = m.G26
	B = base.B2i32(d == aA)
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
	P = 0
	if P <= B {
		p = B
		goto f
	}
	k = c
	l = P
	n = u
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G25
	if A == au {
		goto e
	}
	av = m.G27
	if A != av {
		goto B
	}
	if c != o {
		goto e
	}
	p = 0
	goto f
B:
	aw = m.G33
	if A != aw {
		goto e
	}
	if c != o {
		goto y
	}
	p = 0
	goto f
z:
	aB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	B = aB
	goto A
x:
	C = 0
	U = 400
	g = Fn948(m, e, 2, C)
	a = m.M
	if g == 0 {
		k = 0
		l = C
		n = U
		goto a
	}
	aD = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if W == 0 {
		goto C
	}
	aF = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	q = aF
D:
	if q == 0 {
		k = g
		l = C
		n = U
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		h = e
		i = q
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		h = e
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = e
	i = q
	goto c
C:
	aG = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	q = aG
	goto D
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, q, r, z, ag, ah, f, k, ai, aj, ak, l, A int32
	var s, B, al, t, am, h, C, n, an, ao, ap, D, E, F, aq, ar int32
	var as, G, d, at, au, u, v, H, I, J, K, g, i, L, N, c int32
	var O, P, Q, R, w, av, S, T, aw, ax, ay, az, aA, U, V, W int32
	var aB, aC, X, Y, Z, aD, x, o, aa, e, p, ab, ac, ad, j int32
	var aE int64
	_, _, _ = ak, ap, aA
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	af = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	if l3 == y {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 64087
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 107542
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+106922, b+16)
	a = m.M
a:
	ad = m.G1
	Fn1193(m, ad+64070, 183, ad+2429)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		j = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		j = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto c
j:
	if 1073741823 < x {
		e = o
		goto b
	}
	aa = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto b
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aD
	o = Z
	goto j
l:
	Y = m.G1
	Fn1193(m, Y+64070, 187, Y+2429)
	a = m.M
	Z = 0
	goto k
q:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[45])))
	X = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	if X != 0 {
		Z = X
		goto k
	}
	goto l
d:
	W = m.G1
	Fn1193(m, W+64070, 185, W+2429)
	a = m.M
	e = 0
	goto b
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = m.G32
	if at == au {
		goto r
	}
	g = 0
	i = d
	L = b + 76
	N = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	c = Fn1200(m, i, L, N)
	a = m.M
	if g == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if av&4 == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if S == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T != 0 {
		goto q
	}
u:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = m.G1
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, ax+71878, b)
	a = m.M
	goto l
v:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto w
	}
	aq = m.G20
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, F, ar)
	a = m.M
	if as == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	G = Fn1199(m, t)
	a = m.M
	if G == 0 {
		goto d
	}
	d = G
	goto e
x:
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
g:
	B = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, t, am)
	a = m.M
	if h == 0 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto e
h:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	s = l
	goto g
i:
	ag = m.G1
	ah = Fn1234(m, l3, l1+l2<<2, b+72, b+68, l2, q, ag+64087)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah < 0 {
		goto x
	}
	if l2 != 0 {
		s = f
		goto g
	}
	if f != 0 {
		s = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 64087
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107542
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, k+106922, b+48)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	goto i
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
A:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto n
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	g = v
	i = u
	L = b + 72
	N = 2
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(U <= 1073741823) {
		e = c
		goto b
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	x = V
	o = c
	goto j
}
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 92805
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+106922, b)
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
	Fn1193(m, ab+92513, 561, ab+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106922, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48])))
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
	ak = Fn1234(m, l3, z, b+56, b+72, l2, l, aj+92805)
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
	af = Fn1234(m, l3, z, b+56, b+72, l2, l, ae+92805)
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
	Fn1179(m, c)
	a = m.M
	S = m.G1
	Fn1193(m, S+92513, 563, S+2429)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn1275(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn1276(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, r, C, s, D, ai, aj, t, E, u, F int32
	var l, ak, al, am, an, ao, G, v, w, H, ap, I, J, x, d, e int32
	var aq, ar, as, at, K, L, au, y, av, z, aw, h, N, O, ax, ay int32
	var az, P, c, aA, Q, R, S, T, U, V, W, aB, f, g, X, Y int32
	var n, Z, aa, i, o, aC, aD, aE, p, ab, ac, q, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	B = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 28874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+106922, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	af = m.G1
	Fn1541(m, af+28860, 167, af+1088)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 28874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+106922, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	L = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[51])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[52])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, z, aw)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
j:
	aA = m.Env.PyObject_SetItem(m, c, y, au)
	a = m.M
	if aA < 0 {
		V = c
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = y
		g = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = y
	g = U
m:
	if f == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		j = g
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = g
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 0 {
		i = v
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
	d = x
	e = b + 72 + x<<2
w:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar != 0 {
		goto x
	}
	i = d + 1
	goto a
o:
	an = m.G1
	ao = Fn1588(m, l3, B, b+56, b+72, l2, k, an+28874)
	a = m.M
	if ao < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ai = m.G1
	aj = Fn1588(m, l3, B, b+56, b+72, l2, k, ai+28874)
	a = m.M
	if aj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	as = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if at == 0 {
		goto s
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto w
	}
	goto e
k:
	Fn1526(m, V)
	a = m.M
	W = m.G1
	Fn1541(m, W+28860, 173, W+1088)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = aB
	g = 0
	goto m
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	ax = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn1543(m, z)
	a = m.M
	if P != 0 {
		c = P
		goto j
	}
D:
	V = 0
	goto k
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, r, C, s, D, ai, aj, t, E, u, F int32
	var l, ak, al, am, an, ao, G, v, w, H, ap, I, J, x, d, e int32
	var aq, ar, as, at, K, L, au, y, av, z, aw, h, N, O, ax, ay int32
	var az, P, c, aA, Q, R, S, T, U, V, W, aB, f, g, X, Y int32
	var n, Z, aa, i, o, aC, aD, aE, p, ab, ac, q, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	B = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80326
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+106922, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	af = m.G1
	Fn1541(m, af+80312, 176, af+1088)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+106922, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	L = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[51])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, z, aw)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
j:
	aA = m.Env.PyObject_SetItem(m, c, y, au)
	a = m.M
	if aA < 0 {
		V = c
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = y
		g = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = y
	g = U
m:
	if f == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		j = g
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = g
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 0 {
		i = v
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
	d = x
	e = b + 72 + x<<2
w:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar != 0 {
		goto x
	}
	i = d + 1
	goto a
o:
	an = m.G1
	ao = Fn1588(m, l3, B, b+56, b+72, l2, k, an+80326)
	a = m.M
	if ao < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ai = m.G1
	aj = Fn1588(m, l3, B, b+56, b+72, l2, k, ai+80326)
	a = m.M
	if aj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	as = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if at == 0 {
		goto s
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto w
	}
	goto e
k:
	Fn1526(m, V)
	a = m.M
	W = m.G1
	Fn1541(m, W+80312, 183, W+1088)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = aB
	g = 0
	goto m
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	ax = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn1543(m, z)
	a = m.M
	if P != 0 {
		c = P
		goto j
	}
D:
	V = 0
	goto k
}
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, h, aB, i, j, e, K, aC, aD, aE, L, N, aF, aG, O, P int32
	var v, r, Q, aH, R, b, s, w, f, aI, aJ, S, aK, x, T, y int32
	var U, V, z, A, W, X, aL, aM, aN, Y, Z, aa, ab, ac, ad, ae int32
	var t, af, ag, aO, ah, c, aP, d, ai, aQ, aR, aS, aT, B, aj, aU int32
	var k, C, ak, D, al, am, an, ao, l, ap, aq, E, F, G, aV, aW int32
	var H, ar, aX, aY, aZ, a0, I, a1, a2, n, as, u, o, at, au, a3 int32
	var av, a4, aw, a5, ax, a6, a7, J, p, q, a8, ay, g, az int32
	_, _ = aE, aS
	aA = m.G0
	h = aA - 32
	m.G0 = h
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aB != 0 {
		az = 0
		goto q
	}
	i = 0
	if l2 == i {
		p = i
		q = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e != 0 {
		goto r
	}
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 98732
	aC = m.G43
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, K+10711, h)
	a = m.M
	L = 0
	p = L
	q = L
b:
	Fn2905(m, q)
	a = m.M
	Fn2905(m, p)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == 0 {
		g = i
		goto a
	}
	ay = m.G1
	Fn3041(m)
	a = m.M
	Fn2925(m, ay+37302, 220, ay+873)
	a = m.M
	g = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2936(m, l0)
	a = m.M
	az = g
q:
	m.G0 = h + 32
	return az
r:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = m.G11
	if N == aF {
		goto s
	}
	aG = m.G13
	if N != aG {
		goto t
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O <= 1073741823 {
		goto u
	}
	b = e
	s = 0
	w = 0
h:
	f = w
v:
	if s != 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI != aJ {
		goto x
	}
	if S <= f {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aK+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T < 1073741824 {
		V = T
		z = x
		goto i
	}
	A = x
j:
	ad = A
	ae = f + 1
y:
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ad
	if t == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ah = m.Env.PyObject_Size(m, aO)
	a = m.M
	if ah == -1 {
		goto f
	}
	c = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if c == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if d != 0 {
		goto z
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ai + 50800
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ai+67918, h+16)
	a = m.M
	J = c
k:
	p = J
	q = b
	goto b
t:
	v = 0
	r = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if r == v {
		p = v
		q = v
		goto b
	}
	Q = 0
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if R == Q {
		p = Q
		q = r
		goto b
	}
	b = r
	s = R
	w = -1
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	P = 0
	b = e
	s = P
	w = P
	goto h
A:
	a3 = m.G26
	av = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < av {
		goto B
	}
	a4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a4))) = av + 1
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G26
	if 1073741823 < aw {
		g = a5
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	a6 = m.G26
	if ax != 0 {
		g = a6
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G26
	g = a7
	goto a
z:
	aT = m.G5
	if c == aT {
		goto l
	}
	B = 0
	if c == d {
		o = B
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aj != aU {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != C {
		goto D
	}
	l = int32(uint32(k) >> 3)
E:
	if l == 0 {
		o = B
		goto d
	}
	if l == 1 {
		goto F
	}
	ap = l << 2
	aq = 8
	E = l
	F = c + ap + aq
	G = d + ap + aq
G:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aV - aW
	if uint32(E) < 2 {
		n = H
		goto m
	}
	ar = -4
	if H == 0 {
		E = E + -1
		F = F + ar
		G = G + ar
		goto G
	}
	n = H
m:
	if n == 0 {
		o = B
		goto d
	}
	if k&2 != 0 {
		goto H
	}
	as = n
I:
	u = as
g:
	o = base.B2i32(0 < u)
d:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		f = ae
		goto v
	}
	goto A
f:
	J = 0
	goto k
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	aa = m.G14
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto a
	}
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto a
w:
	W = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		ae = f
		goto y
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto c
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn2947(m, X, aM)
	a = m.M
	if aN == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
	A = z
	goto j
x:
	if S <= f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		A = y
		goto j
	}
	V = U
	z = y
	goto i
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = a1 - a2
	goto m
p:
	if I < 0 {
		J = c
		goto k
	}
	o = I
	goto d
l:
	aZ = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	a0 = Fn3032(m, aZ)
	a = m.M
	I = a0
	goto p
C:
	aX = m.G25
	if aj != aX {
		goto l
	}
	aY = Fn3040(m, c, d)
	a = m.M
	I = aY
	goto p
D:
	ak = 3
	D = k & ak
	al = C & ak
	if !(uint32(D) <= uint32(al)) {
		u = -1
		goto g
	}
	if !(uint32(al) <= uint32(D)) {
		u = 1
		goto g
	}
	am = 3
	an = int32(uint32(k) >> (uint(am) % 32))
	ao = (an - int32(uint32(C)>>(uint(am)%32))) * (1 - D)
	if ao != 0 {
		u = ao
		goto g
	}
	l = an
	goto E
H:
	as = 0 - n
	goto I
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, au, b, av, u, v, B, aw, ax, g, o, ay, az, aA, p, C int32
	var l, aB, D, aC, E, aD, q, aE, aF, aG, F, G, aH, c, H, I int32
	var aI, J, aJ, K, aK, aL, L, N, w, O, P, Q, aM, R, S, e int32
	var T, U, aN, V, aO, W, aP, aQ, d, x, X, aR, Y, aS, Z, aT int32
	var aU, y, aa, ab, aV, z, ac, ad, ae, af, ag, ah, ai, aj, aW, aX int32
	var aY, ak, al, am, an, h, i, f, j, ao, r, s, ap, aq, k, t int32
	var ar, as, at, n int32
	var aZ int64
	_, _ = aA, aG
	A = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	av = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 59694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107542
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106922, b)
	a = m.M
a:
	at = m.G1
	Fn3061(m, at+59682, 60, at+1860)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	H = 65
	I = 0
	if c != 0 {
		goto q
	}
	L = 0
r:
	N = 0
	h = N
	i = L
	f = N
	j = H
b:
	Fn3045(m, i)
	a = m.M
	Fn3045(m, h)
	a = m.M
	ao = m.G1
	Fn3061(m, ao+59682, j, ao+1860)
	a = m.M
	if f == 0 {
		k = I
		goto d
	}
	r = I
	s = f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		k = r
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		k = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = r
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = k
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		n = k
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto c
t:
	aH = m.Env.PyObject_GetAttr(m, l, D)
	a = m.M
	c = aH
	goto h
u:
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto t
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l, D)
	a = m.M
	c = aD
	goto h
f:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	l = p
	goto e
g:
	aw = m.G1
	ax = Fn3150(m, l3, l1+l2<<2, b+64, b+76, l2, u, aw+59694)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto u
	}
	if l2 != 0 {
		l = g
		goto e
	}
	if g != 0 {
		l = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 59694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107542
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106922, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
i:
	h = al
	i = am
	f = ak
	j = an
	goto b
j:
	aW = m.G1
	aX = m.G24
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+53211)
	a = m.M
	ak = ag
	al = ah
	am = ai
	an = aj
	goto i
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if W == 0 {
		goto x
	}
	aP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = aP
y:
	x = 66
	if d != 0 {
		goto z
	}
	X = 0
	h = X
	i = X
	f = e
	j = x
	goto b
A:
	R = 0
	S = m.Env.PyObject_Call(m, c, J, R)
	a = m.M
	if S != 0 {
		e = S
		goto k
	}
	h = R
	i = c
	f = 0
	j = H
	goto b
B:
	w = 0
	O = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, J, w)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if O != 0 {
		e = O
		goto k
	}
	P = 65
	Q = 0
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		h = w
		i = c
		f = Q
		j = P
		goto b
	}
	ag = Q
	ah = w
	ai = c
	aj = P
	goto j
q:
	aI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[58])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if K == 0 {
		goto A
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+14230)
	a = m.M
	if aL == 0 {
		goto B
	}
	L = c
	goto r
x:
	aQ = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = aQ
	goto y
z:
	aR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[60])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if Z == 0 {
		goto C
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+14230)
	a = m.M
	if aU == 0 {
		goto D
	}
	h = d
	i = 0
	f = e
	j = x
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	r = ad
	s = e
	goto s
C:
	z = 0
	ac = m.Env.PyObject_Call(m, d, Y, z)
	a = m.M
	if ac == z {
		ak = e
		al = d
		am = z
		an = x
		goto i
	}
	ad = ac
	goto m
D:
	y = 0
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, Y, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aa != 0 {
		ad = aa
		goto m
	}
	ab = 66
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		ag = e
		ah = d
		ai = y
		aj = ab
		goto j
	}
	h = d
	i = y
	f = e
	j = ab
	goto b
}
func Fn3369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, ag, c, l, ah, ai, x, aj, ak, al, q, y, am, an, z, ao int32
	var ap, aq, b, n, ar, h, as, at, r, au, av, aw, ax, e, ay, az int32
	var aA, aB, aC, s, A, B, i, C, D, E, o, F, aD, aE, aF, G int32
	var aG, aH, f, aI, aJ, t, u, H, I, J, K, g, j, L, N, aK int32
	var k, O, P, Q, R, S, T, U, V, v, W, X, p, Y, Z, aa int32
	var ab, d, aL, ac, ad, ae, aM, aN, af int32
	_ = aF
	w = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ah {
	case 0:
		goto p
	case 1:
		goto q
	default:
		af = w
	}
r:
	m.G0 = c + 16
	return af
h:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = aN
	goto r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3243(m, l0)
	a = m.M
	goto h
c:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		goto b
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = ae + 1
	goto b
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == 0 {
		goto b
	}
	ac = m.G1
	Fn3340(m)
	a = m.M
	Fn3230(m, ac+66025, d, ac+1058)
	a = m.M
	goto b
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		d = n
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
q:
	if l2 != 0 {
		goto c
	}
	d = 92
	goto a
p:
	ai = m.G5
	if l2 == ai {
		goto s
	}
	x = 88
	if l2 == 0 {
		d = x
		goto a
	}
	aj = m.G1
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.Env.PyErr_SetString(m, al, aj+68508)
	a = m.M
	d = x
	goto a
s:
	q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = m.G9
	an = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[61])))
	if y == am {
		goto t
	}
	ao = m.G10
	if y != ao {
		goto u
	}
t:
	ap = Fn3361(m, q, z)
	a = m.M
	b = ap
v:
	n = 90
	if b == 0 {
		d = n
		goto a
	}
	ar = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[62])))
	as = m.G5
	if h != as {
		goto w
	}
	at = m.G5
	if b != at {
		goto d
	}
	i = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = 1
x:
	o = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if o != 0 {
		goto y
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 75771
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, F+67918, c)
	a = m.M
	d = 92
	goto a
u:
	aq = m.Env.PyObject_GetItem(m, q, z)
	a = m.M
	b = aq
	goto v
d:
	e = m.Env.PyObject_RichCompare(m, b, h, int32(2))
	a = m.M
	if e == 0 {
		goto i
	}
	ay = m.G26
	if e == ay {
		goto k
	}
	az = m.G14
	if e == az {
		goto k
	}
	aA = m.G5
	if e != aA {
		goto z
	}
k:
	aB = m.G26
	s = base.B2i32(e == aB)
A:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if s < 0 {
		goto i
	}
	i = s
	goto e
w:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = m.G25
	if r == au {
		goto d
	}
	av = m.G27
	if r != av {
		goto B
	}
	if b != h {
		goto d
	}
	i = 1
	goto e
B:
	aw = m.G33
	if r != aw {
		goto d
	}
	if b == h {
		i = 1
		goto e
	}
	ax = m.Env.PyUnicode_Equal(m, b, h)
	a = m.M
	i = base.B2i32(ax != 0)
	goto e
z:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	s = aC
	goto A
y:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		f = o
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	f = aH
C:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G32
	if aI == aJ {
		goto D
	}
	g = 0
	j = f
	L = -2147483647
	N = c + 8
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	k = Fn3260(m, j, N, L)
	a = m.M
	if g == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	S = 92
	if k == 0 {
		d = S
		goto a
	}
	T = Fn3360(m, l0, k, c+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if T == 1 {
		goto F
	}
	if T != 0 {
		d = S
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
D:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
G:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
H:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	g = u
	j = t
	L = 2
	N = c + 4
	goto E
F:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ae, b, af, r, s, x, ag, ah, f, l, ai, aj, ak, n, y int32
	var o, al, am, z, A, B, p, an, ao, ap, C, D, E, aq, t, ar int32
	var h, F, G, as, at, au, H, d, av, aw, u, v, I, J, K, L int32
	var g, i, N, O, c, P, Q, R, S, ax, ay, az, aA, T, U, V int32
	var W, aB, aC, j, X, Y, Z, aa, e, q, ab, ac, ad, k int32
	var aD int64
	_, _ = ak, ap
	w = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	af = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == w {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 44783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+106922, b)
	a = m.M
a:
	ad = m.G1
	Fn3396(m, ad+44760, 108, ad+2957)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = e
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		k = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = e
	goto d
p:
	E = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, t, ar)
	a = m.M
	if h == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	d = h
i:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = m.G32
	if av == aw {
		goto r
	}
	g = 0
	i = d
	N = b + 60
	O = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = Fn3393(m, i, N, O)
	a = m.M
	if g == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if c == 0 {
		goto b
	}
	ax = m.G26
	if c == ax {
		goto k
	}
	ay = m.G14
	if c == ay {
		goto k
	}
	az = m.G5
	if c != az {
		goto t
	}
k:
	aA = m.G26
	U = base.B2i32(c == aA)
u:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aB = m.G26
	aC = m.G14
	if U != 0 {
		goto v
	}
	j = aB
w:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	e = j
	goto c
x:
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
f:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[64])))
	if o != am {
		goto p
	}
	z = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		e = z
		goto c
	}
	B = m.G26
	*(*int32)(unsafe.Add(a, uint32(B))) = A + 1
	e = B
	goto c
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	o = n
	goto f
h:
	ag = m.G1
	ah = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, r, ag+44783)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < 0 {
		goto x
	}
	if l2 != 0 {
		o = f
		goto f
	}
	if f != 0 {
		o = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 44783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107542
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106922, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
b:
	aa = m.G1
	Fn3396(m, aa+44760, 110, aa+2957)
	a = m.M
	e = 0
	goto c
q:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto A
	}
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, G, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	H = Fn3399(m, t)
	a = m.M
	if H == 0 {
		goto b
	}
	d = H
	goto i
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	g = v
	i = u
	N = b + 56
	O = 2
	goto s
D:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
t:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto D
	}
	U = T
	goto u
v:
	j = aC
	goto w
}
func Fn4015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, q, r, v, s, Y, Z, e, j, aa, ab, ac, k int32
	var w, c, l, d, x, ad, ae, af, n, ag, ah, ai, y, z, A, B int32
	var C, aj, ak, al, D, E, am, an, ao, F, G, ap, aq, ar, as, f int32
	var H, at, au, o, I, J, K, L, N, O, P, Q, g, R, S, i int32
	var T, av, t, p, U, V, h int32
	var aw int64
	_, _, _, _, _, _ = ac, af, ai, al, ao, ar
	u = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	X = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	if l3 == u {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 107542
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+106922, b+64)
	a = m.M
a:
	V = m.G1
	Fn3811(m, V+38064, 1582, V+1634)
	a = m.M
	h = 0
b:
	m.G0 = b + 160
	return h
h:
	if 1073741823 < t {
		h = p
		goto b
	}
	U = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
c:
	T = m.G1
	Fn3811(m, T+38064, i, T+1634)
	a = m.M
	if c != 0 {
		goto n
	}
	h = 0
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if B != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 57257
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, C+67918, b+16)
	a = m.M
	g = 1584
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		i = g
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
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
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59616
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, x+67918, b)
	a = m.M
	i = 1583
	goto c
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = k
	goto d
g:
	s = 0
	Y = m.G1
	Z = Fn3972(m, l3, l1+l2<<2, b+128, s, b+124, l2, q, Y+38454, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z < s {
		goto r
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 107542
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+106922, b+96)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 70416
		am = m.G17
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, E+67918, b+32)
		a = m.M
		g = 1586
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 27150
		ap = m.G17
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		ar = m.Env.PyErr_Format(m, aq, G+67918, b+48)
		a = m.M
		g = 1587
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	as = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[68])))
	if f == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
u:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[69])))
	o = m.Env.PyObject_VectorcallMethod(m, au, b+128, int32(-2147483645), f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if o != 0 {
		goto v
	}
	i = 1583
	goto c
t:
	g = 1583
	goto e
v:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(P <= 1073741823) {
		h = c
		goto b
	}
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	t = Q
	p = c
	goto h
n:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	t = av
	p = 0
	goto h
}
func Fn4027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, k, B, q, C, r, D, s, ag, ah, t, E, u int32
	var F, l, ai, aj, ak, v, al, am, G, w, x, H, an, I, J, y int32
	var d, e, ao, ap, aq, ar, K, as, L, g, f, at, N, au, av, c int32
	var O, aw, ax, P, Q, z, R, S, T, U, h, V, W, X, Y, i int32
	var n, ay, az, aA, o, Z, aa, p, ab, ac, ad, j int32
	var aB int64
	_, _ = ak, aA
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	aB = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106922, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ad = m.G1
	Fn3811(m, ad+9705, 5040, ad+1634)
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
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 9734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106922, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto q
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = au
r:
	if c == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto g
	}
	z = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		S = z
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R
u:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if P != 0 {
		h = P
		goto v
	}
s:
	U = m.G1
	Fn3811(m, U+9705, 5067, U+1634)
	a = m.M
	h = 0
v:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		j = h
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
x:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto x
	}
	y = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = y
	e = b + 72 + y<<2
y:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao == 0 {
		i = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	v = 0
	al = m.G1
	am = Fn3972(m, l3, B, b+56, v, b+72, l2, k, al+9734, v)
	a = m.M
	if am < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	ag = m.G1
	ah = Fn3972(m, l3, B, b+56, s, b+72, l2, k, ag+9734, s)
	a = m.M
	if ah < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ar == 0 {
		goto p
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
q:
	av = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = av
	goto r
}
func Fn5705(m *base.Module) int32 {
	a := m.M
	var T, b, l, U, V, q, r, W, s, n, X, Y, t, u, Z, v int32
	var c, aa, ab, ac, ad, ae, w, e, af, ag, ah, ai, x, h, aj, ak int32
	var al, y, i, am, an, ao, z, o, ap, aq, A, p, ar, as, B, C int32
	var at, D, j, au, av, aw, E, F, ax, G, f, ay, az, aA, aB, H int32
	var g, aC, aD, aE, aF, I, d, aG, aH, aI, aJ, aK, J, aL, K, aM int32
	var L, N, aN, O, k, aO, aP, aQ, P, Q, aR, R, S int32
	T = m.G0
	b = T - 32
	m.G0 = b
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77]))) = s
	if s == 0 {
		goto a
	}
	n = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82]))) = v
	if v == 0 {
		goto a
	}
	c = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	w = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100]))) = A
	if A == 0 {
		goto a
	}
	p = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103]))) = D
	if D == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	E = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[107]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	H = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	I = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112]))) = J
	if J == 0 {
		goto a
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[116]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120]))) = R
	if R != 0 {
		S = 0
		goto b
	}
a:
	S = -1
b:
	m.G0 = b + 32
	return S
}
func Fn5971(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, c, bP, d, e, bQ, bR, f, g, h, i int32
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.Env.PyDict_SetItem(m, b, k, n)
	a = m.M
	if o < 0 {
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	r = m.G5
	s = m.Env.PyDict_SetItem(m, b, q, r)
	a = m.M
	if s < 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.Env.PyDict_SetItem(m, b, u, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = m.Env.PyDict_SetItem(m, b, z, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[125])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[127])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[128])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+32))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[130])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[131])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[132])))
	am = m.G5
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[133])))
	aq = m.G5
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[134])))
	au = m.G5
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[135])))
	ay = m.G5
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[136])))
	aC = m.G5
	aD = m.Env.PyDict_SetItem(m, b, aB, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[137])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[138])))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	aN = m.Env.PyDict_SetItem(m, b, aK, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[139])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+44))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[140])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[141])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[142])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[143])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+60))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[144])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+64))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[145])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[146])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[147])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[148])))
	bz = m.G5
	bA = m.Env.PyDict_SetItem(m, b, by, bz)
	a = m.M
	if bA < 0 {
		goto a
	}
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[149])))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	bF = m.Env.PyDict_SetItem(m, b, bC, bE)
	a = m.M
	if bF < 0 {
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[150])))
	bI = m.G26
	bJ = m.Env.PyDict_SetItem(m, b, bH, bI)
	a = m.M
	if bJ < 0 {
		goto a
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[151])))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	bO = m.Env.PyDict_SetItem(m, b, bL, bN)
	a = m.M
	if bO < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	bP = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[152])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[152])))
	f = bR
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	return c
b:
	i = m.G1
	Fn5981(m, i+88033, 146, i+1665)
	a = m.M
	return 0
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6163(m *base.Module) int32 {
	a := m.M
	var F, b, n, G, o, H, p, I, J, K, L, N, O, f, P, q int32
	var Q, r, R, S, T, U, V, W, g, X, s, Y, t, Z, aa, ab int32
	var ac, ad, ae, h, af, u, ag, v, ah, ai, aj, ak, al, am, i, an int32
	var w, ao, x, ap, aq, ar, as, at, au, j, av, y, aw, z, ax, ay int32
	var az, aA, aB, aC, k, aD, A, aE, B, C, aF, aG, aH, aI, aJ, l int32
	var aK, D, aL, E, aM, aN, aO, aP, aQ, aR, c, e, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, N, Q, V, Y, ad, ag, al, ao, at, aw, aB, aE, aJ, aL, aQ
	F = m.G0
	b = F - 128
	m.G0 = b
	n = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = p
		P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
		q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
		Q = m.Env.PyObject_GetOptionalAttr(m, P, q, b+124)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)+124))
		if r != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157]))) = r
			X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
			s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
			Y = m.Env.PyObject_GetOptionalAttr(m, X, s, b+124)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(b)+124))
			if t != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159]))) = t
				af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
				u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
				ag = m.Env.PyObject_GetOptionalAttr(m, af, u, b+124)
				a = m.M
				v = *(*int32)(unsafe.Add(a, uint32(b)+124))
				if v != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = v
					an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
					w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
					ao = m.Env.PyObject_GetOptionalAttr(m, an, w, b+124)
					a = m.M
					x = *(*int32)(unsafe.Add(a, uint32(b)+124))
					if x != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))) = x
						av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
						y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
						aw = m.Env.PyObject_GetOptionalAttr(m, av, y, b+124)
						a = m.M
						z = *(*int32)(unsafe.Add(a, uint32(b)+124))
						if z != 0 {
							k = m.G1
							*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165]))) = z
							aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
							A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
							aE = m.Env.PyObject_GetOptionalAttr(m, aD, A, b+124)
							a = m.M
							B = *(*int32)(unsafe.Add(a, uint32(b)+124))
							if B != 0 {
								l = m.G1
								*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167]))) = B
								aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
								D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
								aL = m.Env.PyObject_GetOptionalAttr(m, aK, D, b+124)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+124))
								if E != 0 {
									c = m.G1
									e = m.G9
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = E
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = c + 968048
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))) = c + 968084
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))) = c + 967404
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))) = c + 967100
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = c + 967056
									d = 0
								} else {
									aM = m.Env.PyErr_Occurred(m)
									a = m.M
									if aM != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
										aN = m.G1
										aO = m.G17
										aP = *(*int32)(unsafe.Add(a, uint32(aO)))
										aQ = m.Env.PyErr_Format(m, aP, aN+77923, b+112)
										a = m.M
									}
									aR = m.G1
									*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[174]))) = 0
									d = -1
								}
							} else {
								C = -1
								aF = m.Env.PyErr_Occurred(m)
								a = m.M
								if aF != 0 {
									d = C
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
									aG = m.G1
									aH = m.G17
									aI = *(*int32)(unsafe.Add(a, uint32(aH)))
									aJ = m.Env.PyErr_Format(m, aI, aG+77923, b+96)
									a = m.M
									d = C
								}
							}
						} else {
							ax = m.Env.PyErr_Occurred(m)
							a = m.M
							if ax != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
								ay = m.G1
								az = m.G17
								aA = *(*int32)(unsafe.Add(a, uint32(az)))
								aB = m.Env.PyErr_Format(m, aA, ay+77923, b+80)
								a = m.M
							}
							aC = m.G1
							*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[165]))) = 0
							d = -1
						}
					} else {
						ap = m.Env.PyErr_Occurred(m)
						a = m.M
						if ap != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
							aq = m.G1
							ar = m.G17
							as = *(*int32)(unsafe.Add(a, uint32(ar)))
							at = m.Env.PyErr_Format(m, as, aq+77923, b+64)
							a = m.M
						}
						au = m.G1
						*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[163]))) = 0
						d = -1
					}
				} else {
					ah = m.Env.PyErr_Occurred(m)
					a = m.M
					if ah != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
						ai = m.G1
						aj = m.G17
						ak = *(*int32)(unsafe.Add(a, uint32(aj)))
						al = m.Env.PyErr_Format(m, ak, ai+77923, b+48)
						a = m.M
					}
					am = m.G1
					*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[161]))) = 0
					d = -1
				}
			} else {
				Z = m.Env.PyErr_Occurred(m)
				a = m.M
				if Z != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
					aa = m.G1
					ab = m.G17
					ac = *(*int32)(unsafe.Add(a, uint32(ab)))
					ad = m.Env.PyErr_Format(m, ac, aa+77923, b+32)
					a = m.M
				}
				ae = m.G1
				*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[159]))) = 0
				d = -1
			}
		} else {
			R = m.Env.PyErr_Occurred(m)
			a = m.M
			if R != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
				S = m.G1
				T = m.G17
				U = *(*int32)(unsafe.Add(a, uint32(T)))
				V = m.Env.PyErr_Format(m, U, S+77923, b+16)
				a = m.M
			}
			W = m.G1
			*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[157]))) = 0
			d = -1
		}
	} else {
		I = m.Env.PyErr_Occurred(m)
		a = m.M
		if I != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			J = m.G1
			K = m.G17
			L = *(*int32)(unsafe.Add(a, uint32(K)))
			N = m.Env.PyErr_Format(m, L, J+77923, b)
			a = m.M
		}
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[155]))) = 0
		d = -1
	}
	m.G0 = b + 128
	return d
}
func Fn6376(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+3400 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[180])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 88 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[180]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+962084+v<<2)+uint32(_consts[181]))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn6645(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3504 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+962084+d<<2)+uint32(_consts[183]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ac, b, ad, x, y, B, z, ae, af, g, r, ag, ah, ai, s int32
	var C, k, D, t, E, aj, F, G, l, ak, u, al, am, an, H, I int32
	var ao, J, K, L, N, O, P, d, Q, v, c, R, ap, aq, ar, S int32
	var as, at, au, T, av, aw, ax, U, ay, az, aA, n, aB, aC, aD, aE int32
	var e, o, p, V, W, i, j, X, f, h, Y, Z, w, aa, ab, q int32
	var aF int64
	_, _, _ = ai, ak, an
	A = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ad = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == A {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 49613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107542
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, u+106922, b)
	a = m.M
a:
	P = m.G1
	Fn6255(m, P+49597, 208, P+2714)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		q = f
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		q = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto e
b:
	X = m.G1
	Fn6255(m, X+49597, j, X+2714)
	a = m.M
	f = 0
	h = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
o:
	v = 216
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = d
		j = v
		goto b
	}
	R = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[187])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[188])))
	ar = m.Env.PyDict_SetItem(m, c, ap, aq)
	a = m.M
	if ar < 0 {
		goto d
	}
	S = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	au = m.Env.PyDict_SetItem(m, c, as, at)
	a = m.M
	if au < 0 {
		goto d
	}
	T = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[191])))
	aw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[192])))
	ax = m.Env.PyDict_SetItem(m, c, av, aw)
	a = m.M
	if ax < 0 {
		goto d
	}
	U = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
	az = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[194])))
	aA = m.Env.PyDict_SetItem(m, c, ay, az)
	a = m.M
	if aA < 0 {
		goto d
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	e = Fn6233(m, n+818104, 8, aB, d, aC, aD, aE)
	a = m.M
	if e == 0 {
		goto d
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
	ao = *(*int32)(unsafe.Add(a, uint32(t)+152))
	J = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if J != 0 {
		d = J
		goto k
	}
	K = 208
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		i = L
		j = K
		goto b
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	i = O
	j = K
	goto b
p:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	D = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	if E < 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aj != 12 {
		goto l
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[186]))) = G
	l = *(*int32)(unsafe.Add(a, uint32(F+962084+G<<2)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ak = m.Env.PyObject_Init(m, l, t)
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
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto g
i:
	z = 0
	ae = m.G1
	af = Fn6687(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ae+49613, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < z {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 49613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107542
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, r+106922, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		i = d
		j = v
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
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
func Fn6744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ak, b, A, w, i, al, am, d, j, k, B, l, C, an, D int32
	var E, e, ao, x, ap, aq, ar, as, at, F, G, H, I, n, au, av int32
	var aw, c, J, K, L, ax, o, ay, az, N, aA, p, O, P, g, Q int32
	var R, S, T, U, V, f, q, W, X, r, Y, Z, s, aa, ab, y int32
	var ac, aB, aC, aD, aE, aF, ad, ae, t, af, ag, u, ah, ai, aj, h int32
	var aG, aH, v int64
	_, _, _, _ = ao, as, aw, aF
	z = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == z {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	i = 0
	al = m.G1
	am = Fn6687(m, l3, l1+l2<<2, b+64, i, b+80, i, w, al+48530, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am < i {
		goto o
	}
	if d != 0 {
		goto p
	}
	y = b + 64
k:
	ac = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 48530
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, ac+97034, b+48)
	a = m.M
o:
	if d == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	aj = m.G1
	Fn6255(m, aj+48514, 401, aj+2714)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		h = f
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		h = f
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = f
	goto c
l:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = V
	goto b
h:
	Q = m.G1
	Fn6255(m, Q+48514, 401, Q+2714)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = 0
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	T = 0
	if S != 0 {
		f = T
		goto b
	}
	U = g
	V = T
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
s:
	ax = m.G2
	o = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	p = Fn6695(m, ay, ax+3518, az, c, N, N, aA)
	a = m.M
	if p == 0 {
		g = c
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		f = p
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		U = c
		V = p
		goto l
	}
	f = p
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 48530
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+106922, b+16)
	a = m.M
	goto a
n:
	at = *(*int32)(unsafe.Add(a, uint32(l)+152))
	F = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if F != 0 {
		c = F
		goto m
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		g = G
		goto h
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	g = I
	goto h
i:
	if l2 != 0 {
		goto j
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48530
	ap = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, x+97034, b)
	a = m.M
	goto a
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		y = b + 64 | 4
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		y = b + 64 | 8
		goto k
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[206])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	if C < 1 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != 36 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207]))) = E
	e = *(*int32)(unsafe.Add(a, uint32(D+962084+E<<2)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	ao = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ad, b, ae, s, t, y, u, af, ag, g, n, ah, ai, aj, o int32
	var z, c, A, B, ak, v, al, i, C, p, am, an, ao, D, E, F int32
	var ap, aq, ar, G, H, h, j, as, at, d, I, J, K, L, N, O int32
	var P, k, Q, R, S, T, U, V, W, au, av, aw, ax, X, Y, q int32
	var ay, az, Z, aA, r, w, aa, e, f, ab, ac, l int32
	var aB int64
	_, _ = aj, ao
	x = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ae = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+106922, b)
	a = m.M
a:
	H = m.G1
	Fn6255(m, H+67805, 977, H+2714)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		l = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	goto c
q:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[212])))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ax&32 == 0 {
		goto s
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto t
	}
	e = d
	f = c
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	U = m.G1
	Fn6255(m, U+67805, 978, U+2714)
	a = m.M
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W != 0 {
		e = V
		f = W
		goto b
	}
	l = V
	goto c
e:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		k = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, at, b+64, int32(-2147483645), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d != 0 {
		goto q
	}
	P = m.G1
	Fn6255(m, P+67805, 978, P+2714)
	a = m.M
	e = 0
	f = c
	goto b
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	ap = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, F, aq)
	a = m.M
	if ar == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn6258(m, v)
	a = m.M
	if G != 0 {
		h = G
		goto e
	}
w:
	k = 0
	goto i
x:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
y:
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[210])))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, v, al)
	a = m.M
	if i == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		h = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	h = i
	goto e
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto f
h:
	u = 0
	af = m.G1
	ag = Fn6687(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, af+67821, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag < u {
		goto x
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 67821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+106922, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
n:
	if 1073741823 < w {
		e = r
		f = c
		goto b
	}
	aa = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		e = r
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	f = c
	goto b
s:
	q = 0
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	Fn6291(m, az, q, q, q)
	a = m.M
	Z = m.G1
	Fn6255(m, Z+67805, 979, Z+2714)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q
	w = aA
	goto n
t:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	r = d
	w = Y
	goto n
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, q, r, v, s, Y, Z, e, j, aa, ab, ac, k int32
	var w, c, l, d, x, ad, ae, af, n, ag, ah, ai, y, z, A, B int32
	var C, aj, ak, al, D, E, am, an, ao, F, G, ap, aq, ar, as, f int32
	var H, at, au, o, I, J, K, L, N, O, P, Q, g, R, S, i int32
	var T, av, t, p, U, V, h int32
	var aw int64
	_, _, _, _, _, _ = ac, af, ai, al, ao, ar
	u = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	X = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	if l3 == u {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 107542
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+106922, b+64)
	a = m.M
a:
	V = m.G1
	Fn6255(m, V+38018, 3684, V+2714)
	a = m.M
	h = 0
b:
	m.G0 = b + 160
	return h
h:
	if 1073741823 < t {
		h = p
		goto b
	}
	U = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
c:
	T = m.G1
	Fn6255(m, T+38018, i, T+2714)
	a = m.M
	if c != 0 {
		goto n
	}
	h = 0
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if B != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 57257
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, C+67918, b+16)
	a = m.M
	g = 3686
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		i = g
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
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
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59616
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, x+67918, b)
	a = m.M
	i = 3685
	goto c
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = k
	goto d
g:
	s = 0
	Y = m.G1
	Z = Fn6687(m, l3, l1+l2<<2, b+128, s, b+124, l2, q, Y+38454, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z < s {
		goto r
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 107542
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+106922, b+96)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 70416
		am = m.G17
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, E+67918, b+32)
		a = m.M
		g = 3686
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 27150
		ap = m.G17
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		ar = m.Env.PyErr_Format(m, aq, G+67918, b+48)
		a = m.M
		g = 3686
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	as = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[213])))
	if f == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
u:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[214])))
	o = m.Env.PyObject_VectorcallMethod(m, au, b+128, int32(-2147483645), f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if o != 0 {
		goto v
	}
	i = 3685
	goto c
t:
	g = 3685
	goto e
v:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(P <= 1073741823) {
		h = c
		goto b
	}
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	t = Q
	p = c
	goto h
n:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	t = av
	p = 0
	goto h
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ad, b, ae, s, t, y, af, ag, e, n, ah, ai, aj, o, z int32
	var d, A, ak, u, al, k, B, p, am, an, ao, C, D, E, ap, aq int32
	var ar, F, G, f, H, I, J, K, L, N, v, as, O, at, P, au int32
	var av, c, aw, Q, R, ax, ay, az, aA, aB, S, q, aC, T, U, aD int32
	var aE, aF, aG, aH, V, g, W, X, aI, aJ, l, Y, r, Z, w, aa int32
	var h, i, ab, ac, j int32
	var aK int64
	var aL, aM float64
	_, _ = aj, ao
	x = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ae = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == x {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+106922, b)
	a = m.M
a:
	G = m.G1
	Fn7703(m, G+13862, 193, G+2629)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		j = i
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = i
	goto c
e:
	Fn7687(m, r)
	a = m.M
	Z = m.G1
	Fn7703(m, Z+13862, 194, Z+2629)
	a = m.M
	w = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == w {
		j = w
		goto c
	}
	h = aa
	i = w
	goto d
f:
	r = 0
	goto e
g:
	H = m.Env.PyObject_IsInstance(m, d, f)
	a = m.M
	if H == -1 {
		r = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if H != 0 {
		goto p
	}
	K = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		v = K
		goto q
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	v = N
q:
	if d != 0 {
		h = d
		i = v
		goto d
	}
	j = v
	goto c
r:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto s
	}
	ap = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, E, aq)
	a = m.M
	if ar == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	F = Fn7705(m, u)
	a = m.M
	if F != 0 {
		f = F
		goto g
	}
	goto f
t:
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
h:
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[217])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ak, u, al)
	a = m.M
	if k == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		f = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
	f = k
	goto g
i:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto h
j:
	af = m.G1
	ag = Fn7780(m, l3, l1+l2<<2, b+64, b+76, l2, s, af+13885)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto t
	}
	if l2 != 0 {
		d = e
		goto h
	}
	if e != 0 {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 13885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+106922, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
p:
	as = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[218])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if P == 0 {
		goto w
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = au
x:
	if c == 0 {
		goto f
	}
	aw = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[219])))
	if c == Q {
		g = 1
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G27
	if R != ax {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay&-6 != 8 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = base.B2i32(az == 1000)
l:
	if q != 0 {
		g = q
		goto b
	}
z:
	aC = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[220])))
	if c == T {
		g = 1
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = m.G27
	if U != aD {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE&-6 != 8 {
		g = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = base.B2i32(aF == 1001)
b:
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
	aI = m.G14
	aJ = m.G26
	if g != 0 {
		goto B
	}
	l = aI
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		h = d
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	h = d
	i = l
	goto d
w:
	av = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = av
	goto x
y:
	aA = m.G25
	if R == aA {
		aL = *(*float64)(unsafe.Add(a, uint32(c)+8))
		q = base.F64_eq(aL, float64(1000))
		goto l
	}
	aB = m.Env.PyObject_RichCompare(m, c, Q, int32(2))
	a = m.M
	S = Fn7789(m, aB)
	a = m.M
	if S < 0 {
		r = c
		goto e
	}
	q = S
	goto l
A:
	aG = m.G25
	if U == aG {
		aM = *(*float64)(unsafe.Add(a, uint32(c)+8))
		g = base.F64_eq(aM, float64(1001))
		goto b
	}
	aH = m.Env.PyObject_RichCompare(m, c, T, int32(2))
	a = m.M
	V = Fn7789(m, aH)
	a = m.M
	if V < 0 {
		r = c
		goto e
	}
	g = V
	goto b
B:
	l = aJ
	goto C
}
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, d, c, at, au, av, aw, ax, h, E, ay, az, aA, F, aB, aC int32
	var G, H, o, aD, I, J, u, aE, aF, v, b, k, f, aG, aH, K int32
	var aI, w, L, x, N, y, O, z, P, Q, aJ, aK, aL, R, S, T int32
	var U, V, A, W, p, X, Y, i, Z, aa, aM, aN, e, ab, ac, aO int32
	var aP, aQ, aR, ad, ae, af, ag, j, ah, B, aS, aT, ai, aj, ak, q int32
	var al, am, l, n, r, s, an, ao, g, ap, aq, C, aU, ar, t, D int32
	_ = aA
	as = m.G0
	d = as - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch at {
	case 0:
		goto s
	case 1:
		goto t
	default:
		D = 0
	}
i:
	m.G0 = d + 16
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7843(m, l0)
	a = m.M
	D = t
	goto i
a:
	C = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == C {
		t = C
		goto b
	}
	ar = m.G1
	Fn7976(m)
	a = m.M
	Fn7830(m, ar+37302, 176, ar+2662)
	a = m.M
	t = C
	goto b
c:
	if g == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		g = r
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		g = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = r
	goto c
d:
	if n == 0 {
		g = l
		goto c
	}
	r = l
	s = n
	goto j
f:
	f = v
u:
	if k != 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG != aH {
		goto w
	}
	if K <= f {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(aI+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L < 1073741824 {
		y = w
		O = L
		goto k
	}
	z = w
l:
	A = f + 1
	W = z
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	if p == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
y:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	e = m.Env.PyObject_VectorcallMethod(m, aN, d+8, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	aO = m.G26
	if e == aO {
		goto o
	}
	aP = m.G14
	if e == aP {
		goto o
	}
	aQ = m.G5
	if e != aQ {
		goto z
	}
o:
	aR = m.G26
	ae = base.B2i32(e == aR)
A:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if ae == 0 {
		f = A
		goto u
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
B:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	ai = m.Env.PyObject_VectorcallMethod(m, aT, d+8, int32(-2147483647), B)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if ai == 0 {
		l = B
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = ai
	goto i
t:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	if l2 == u {
		l = u
		n = J
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = aF
	b = J
	k = aE
	goto f
s:
	au = m.G5
	if l2 == au {
		goto C
	}
	if l2 == 0 {
		goto a
	}
	av = m.G1
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+38944)
	a = m.M
	goto a
C:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = E + 98732
		ay = m.G43
		az = *(*int32)(unsafe.Add(a, uint32(ay)))
		aA = m.Env.PyErr_Format(m, az, E+10711, d)
		a = m.M
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = m.G11
	if F == aB {
		goto D
	}
	aC = m.G13
	if F != aC {
		goto E
	}
D:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		H = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	H = 0
F:
	v = 0
	b = h
	k = H
	goto f
E:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if I != 0 {
		v = -1
		b = o
		k = I
		goto f
	}
	r = 0
	s = o
	goto j
z:
	ad = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ad < 0 {
		l = e
		n = b
		goto d
	}
	ae = ad
	goto A
n:
	l = 0
	n = b
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto r
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		t = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	t = V
	goto b
v:
	P = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		A = f
		W = P
		goto x
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto e
	}
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = Fn7866(m, Q, aK)
	a = m.M
	if aL == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
	z = y
	goto l
w:
	if K <= f {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		z = x
		goto l
	}
	y = x
	O = N
	goto k
}
func Fn8011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, af, b, g, ag, ah, x, ai, aj, ak, al, o, y, am, an, ao int32
	var z, ap, aq, f, ar, as, r, s, A, B, C, D, j, h, E, F int32
	var G, k, H, I, J, K, L, N, O, P, at, p, Q, R, S, i int32
	var T, au, av, U, aw, ax, ay, c, q, az, l, aA, aB, t, aC, aD int32
	var aE, aF, e, aG, aH, aI, aJ, aK, u, V, W, n, X, Y, aL, v int32
	var Z, aM, aa, ab, ac, d, aN, ad, aO, ae int32
	_ = ao
	w = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto p
	case 1:
		goto q
	default:
		ae = w
	}
r:
	m.G0 = b + 16
	return ae
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = aO
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7843(m, l0)
	a = m.M
	goto h
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aN == 0 {
		goto d
	}
	ad = m.G1
	Fn7976(m)
	a = m.M
	Fn7830(m, ad+60587, d, ad+2662)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = m.G9
	av = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[222])))
	if T == au {
		goto s
	}
	aw = m.G10
	if T != aw {
		goto t
	}
s:
	ax = Fn7973(m, i, U)
	a = m.M
	c = ax
u:
	q = 424
	if c == 0 {
		d = q
		goto a
	}
	az = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[223])))
	aA = m.G5
	if l != aA {
		goto v
	}
	aB = m.G5
	if c != aB {
		goto b
	}
	n = 1
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if n == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+32)) = 1
w:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		aa = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = aM
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	goto d
q:
	if l2 != 0 {
		goto y
	}
	d = 423
	goto a
p:
	ah = m.G5
	if l2 == ah {
		goto z
	}
	x = 421
	if l2 == 0 {
		d = x
		goto a
	}
	ai = m.G1
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+68508)
	a = m.M
	d = x
	goto a
z:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if o == 0 {
		y = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = y + 60678
		am = m.G17
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, y+67918, b)
		a = m.M
		d = 423
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		f = o
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	f = aq
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = m.G32
	if ar == as {
		goto B
	}
	j = f
	h = 0
	E = -2147483648
	F = b + 8
C:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	k = Fn7829(m, j, F, E)
	a = m.M
	if h == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	L = 423
	if k == 0 {
		d = L
		goto a
	}
	N = Fn7989(m, l0, k, b+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if N == 1 {
		goto D
	}
	if N != 0 {
		d = L
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = at
	goto e
B:
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
E:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
F:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto l
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	j = r
	h = s
	E = 1
	F = b + 4
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
y:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < S {
		i = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = S + 1
	i = l2
	goto e
t:
	ay = m.Env.PyObject_GetItem(m, i, U)
	a = m.M
	c = ay
	goto u
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = q
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = q
	goto a
b:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e == 0 {
		goto m
	}
	aG = m.G26
	if e == aG {
		goto n
	}
	aH = m.G14
	if e == aH {
		goto n
	}
	aI = m.G5
	if e != aI {
		goto G
	}
n:
	aJ = m.G26
	u = base.B2i32(e == aJ)
H:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if u < 0 {
		goto m
	}
	n = u
	goto c
v:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G25
	if t == aC {
		goto b
	}
	aD = m.G27
	if t != aD {
		goto I
	}
	if c != l {
		goto b
	}
	n = 1
	goto c
I:
	aE = m.G33
	if t != aE {
		goto b
	}
	if c == l {
		n = 1
		goto c
	}
	aF = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(aF != 0)
	goto c
G:
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	u = aK
	goto H
}
func Fn8098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ae, b, af, t, u, A, ag, ah, e, l, ai, aj, ak, n, B int32
	var v, C, al, w, am, i, D, o, an, ao, ap, E, F, G, aq, ar int32
	var as, H, c, at, I, au, J, av, aw, d, p, K, ax, ay, x, y int32
	var L, N, O, P, h, j, Q, R, az, aA, f, S, T, U, V, q int32
	var r, W, X, Y, Z, aa, g, s, ab, ac, ad, k int32
	var aB int64
	_, _ = ak, ap
	z = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	af = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == z {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 26265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107542
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+106922, b)
	a = m.M
b:
	ad = m.G1
	Fn8042(m, ad+26251, 43, ad+1882)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		k = g
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		k = g
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = g
	goto c
a:
	aa = m.G1
	Fn8042(m, aa+26251, 44, aa+1882)
	a = m.M
	g = 0
	goto d
e:
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[227])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if J == 0 {
		goto p
	}
	av = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	d = av
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < p {
		goto j
	}
	K = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = m.G32
	if ax == ay {
		goto s
	}
	h = 0
	j = d
	Q = b + 68
	R = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	f = Fn8069(m, j, Q, R)
	a = m.M
	if h == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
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
	if f == 0 {
		goto a
	}
	q = m.Env.PySet_New(m, f)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto u
	}
	if 1073741823 < r {
		g = q
		goto d
	}
	W = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		g = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto d
v:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto w
	}
	aq = m.G20
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, G, ar)
	a = m.M
	if as == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	H = Fn8044(m, w)
	a = m.M
	if H == 0 {
		goto a
	}
	c = H
	goto e
x:
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	C = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[225])))
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[226])))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, al, w, am)
	a = m.M
	if i == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	v = n
	goto g
i:
	ag = m.G1
	ah = Fn8089(m, l3, l1+l2<<2, b+64, b+60, l2, t, ag+26265)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah < 0 {
		goto x
	}
	if l2 != 0 {
		v = e
		goto g
	}
	if e != 0 {
		v = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 26265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107542
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106922, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto i
p:
	aw = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	d = aw
	goto q
l:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto a
r:
	if 1073741823 < p {
		goto a
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	Z = c
	goto l
s:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = y
	j = x
	Q = b + 64
	R = 3
	goto t
u:
	if 1073741823 < r {
		goto a
	}
	X = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X == 0 {
		Z = f
		goto l
	}
	goto a
	goto a
}
func Fn8758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, t, ai, e, u, f, v, g, w, x, aj, p, ak, j, y int32
	var k, al, am, an, z, A, ao, ap, aq, B, i, C, D, l, q, ar int32
	var as, at, E, F, au, av, d, G, H, I, aw, ax, c, J, r, K int32
	var L, N, ay, O, az, P, aA, aB, Q, R, aC, S, aD, T, aE, aF int32
	var U, V, W, X, Y, Z, aG, n, s, aa, h, ab, ac, ad, ae, af int32
	var ag, o int32
	_ = an
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto g
	}
	if t == 0 {
		goto f
	}
	ai = m.G1
	Fn8759(m, ai+16526, l3)
	a = m.M
g:
	z = m.G1
	Fn8618(m, z+16507, 361, z+1614)
	a = m.M
	o = 0
c:
	m.G0 = b + 32
	return o
a:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		o = h
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		o = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = h
	goto c
j:
	if 1073741823 < s {
		h = n
		goto a
	}
	aa = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = n
	goto a
k:
	Z = m.G1
	Fn8618(m, Z+16507, Y, Z+1614)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	n = R
	s = aG
	goto j
b:
	X = m.G1
	Fn8618(m, X+16507, 368, X+1614)
	a = m.M
	h = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	C = b + 24
	D = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[232])))
	if q != ar {
		goto n
	}
	E = 24
o:
	F = *(*int32)(unsafe.Add(a, uint32(l+E)))
	if F == 0 {
		goto l
	}
	au = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, C, -2147483646, 0)
	a = m.M
	d = au
p:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto m
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ax, b+20, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto e
	}
	r = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		L = r
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto e
	}
	L = K
r:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if c == 0 {
		goto b
	}
	ay = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[234])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if P == 0 {
		goto s
	}
	aA = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, f)
	a = m.M
	Q = aA
t:
	R = 0
	if R <= Q {
		goto u
	}
	Y = 369
	goto k
v:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto w
	}
	ao = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, A, ap)
	a = m.M
	if aq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	B = Fn8614(m, p)
	a = m.M
	if B == 0 {
		goto b
	}
	i = B
	goto d
f:
	if l2 != 3 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
y:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
z:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
A:
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[229])))
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[230])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aj, p, ak)
	a = m.M
	if j == 0 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		i = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	i = j
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+106922, b)
	a = m.M
	goto g
l:
	av = m.Env.PyObject_VectorcallDict(m, l, C, int32(-2147483646), int32(0))
	a = m.M
	d = av
	goto p
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+85)))
	if as&8 == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+28))
	E = at
	goto o
s:
	aB = m.Env.PyObject_SetAttr(m, c, O, f)
	a = m.M
	Q = aB
	goto t
u:
	aC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[235])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if T == 0 {
		goto B
	}
	aE = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, g)
	a = m.M
	U = aE
C:
	if 0 <= U {
		goto D
	}
	Y = 370
	goto k
B:
	aF = m.Env.PyObject_SetAttr(m, c, S, g)
	a = m.M
	U = aF
	goto C
D:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(V <= 1073741823) {
		h = c
		goto a
	}
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	n = c
	s = W
	goto j
}
func Fn8763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, n, F, ak, i, s, G, t, H, I, J, K, j int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, d, ap int32
	var aq, ar, as, at, o, R, S, au, av, aw, T, U, ax, ay, V, az int32
	var aA, aB, aC, aD, W, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, p int32
	var X, Y, b, aN, aO, k, Z, q int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G25
	if h != aa {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G25
	if z != ab {
		goto j
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aP, aQ) == 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(q < 1)
e:
	if k != 0 {
		goto k
	}
	return 1
b:
	return 0
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aN - aO
	goto e
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if e != 0 {
		goto m
	}
	return -1
i:
	aj = m.G27
	if h != aj {
		goto n
	}
	n = 1
	if l0 == l1 {
		b = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G27
	if F != ak {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto p
	}
	j = int32(uint32(i) >> 3)
q:
	if j == 0 {
		b = n
		goto a
	}
	if j == 1 {
		goto l
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
r:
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
		goto r
	}
	k = x
	goto e
j:
	ac = m.G27
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto s
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
s:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto t
	}
	if base.F64_le(f, float64(0)) == 0 {
		goto b
	}
	return 1
t:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
v:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto w
	}
	return -1
u:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
w:
	ae = m.G26
	if c == ae {
		goto f
	}
	af = m.G14
	if c == af {
		goto f
	}
	ag = m.G5
	if c != ag {
		goto x
	}
f:
	ah = m.G26
	l = base.B2i32(c == ah)
y:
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
x:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto y
n:
	au = m.G33
	if h != au {
		goto z
	}
	if l0 != l1 {
		goto A
	}
	return 1
o:
	an = m.G25
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto B
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ge(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
p:
	G = 3
	t = i & G
	H = s & G
	if !(uint32(t) <= uint32(H)) {
		q = -1
		goto d
	}
	if !(uint32(H) <= uint32(t)) {
		q = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(s)>>(uint(I)%32))) * (1 - t)
	if K != 0 {
		q = K
		goto d
	}
	j = J
	goto q
B:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto C
	}
	if base.F64_ge(g, float64(0)) == 0 {
		goto b
	}
	b = n
	goto a
C:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto D
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
E:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto F
	}
	return -1
D:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = n
		goto a
	}
	goto E
F:
	ap = m.G26
	if d == ap {
		goto g
	}
	aq = m.G14
	if d == aq {
		goto g
	}
	ar = m.G5
	if d != ar {
		goto G
	}
g:
	as = m.G26
	o = base.B2i32(d == as)
H:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		b = o
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return o
G:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = at
	goto H
z:
	ay = m.G42
	if h != ay {
		goto I
	}
	if l0 != l1 {
		goto J
	}
	return 1
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G33
	if av != aw {
		goto c
	}
	T = -1
	U = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if U != T {
		goto K
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		b = T
		goto a
	}
K:
	return base.B2i32(U < 1)
I:
	aD = m.G38
	if h != aD {
		goto c
	}
	if l0 != l1 {
		goto L
	}
	return 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G42
	if V == az {
		aA = Fn8765(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn8766(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn8767(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G42
	if W != aG {
		goto c
	}
	aH = Fn8768(m, l0, l1)
	a = m.M
	return aH
m:
	aI = m.G26
	if e == aI {
		goto h
	}
	aJ = m.G14
	if e == aJ {
		goto h
	}
	aK = m.G5
	if e != aK {
		goto M
	}
h:
	aL = m.G26
	p = base.B2i32(e == aL)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = p
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = p
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aM
	goto N
k:
	if i&2 != 0 {
		goto O
	}
	Z = k
P:
	q = Z
	goto d
O:
	Z = 0 - k
	goto P
}
func Fn9299(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+5277 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[236])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 92 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[236]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+989572+v<<2+1628))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn10271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, e, ao, o, h, A, ap, aq, ar, B, as, at, C, D, p, au int32
	var E, b, r, F, f, av, aw, G, ax, s, H, t, I, u, J, v int32
	var K, L, ay, az, aA, N, O, P, Q, R, S, T, q, U, V, i int32
	var W, X, aB, aC, c, Y, Z, aD, k, aE, aF, w, aG, aH, aI, d int32
	var aJ, aK, aL, aM, aN, x, aa, ab, aO, l, ac, ad, aP, ae, aQ, af int32
	var aR, ag, aS, aT, y, j, n, ah, ai, aj, ak, z, aU, al, g, am int32
	_ = ar
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ao != 0 {
		am = 0
		goto q
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h != 0 {
		goto r
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 98732
	ap = m.G43
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, A+10711, e)
	a = m.M
a:
	z = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == z {
		g = z
		goto b
	}
	al = m.G1
	Fn10275(m)
	a = m.M
	Fn10062(m, al+37302, 972, al+1036)
	a = m.M
	g = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10079(m, l0)
	a = m.M
	am = g
q:
	m.G0 = e + 16
	return am
r:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = m.G11
	if B == as {
		goto s
	}
	at = m.G13
	if B != at {
		goto t
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		D = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = 0
u:
	b = h
	r = D
	F = 0
v:
	f = F
w:
	if r != 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != aw {
		goto y
	}
	if G <= f {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ax+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H < 1073741824 {
		u = s
		J = H
		goto i
	}
	v = s
j:
	S = v
	T = f + 1
z:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	if q == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
A:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	c = m.Env.PyObject_VectorcallMethod(m, aC, e+8, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if c == 0 {
		y = b
		goto g
	}
	aD = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[238])))
	aE = m.G5
	if k != aE {
		goto B
	}
	aF = m.G5
	if c != aF {
		goto d
	}
	l = 1
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		f = T
		goto w
	}
	aP = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ae {
		goto C
	}
	aQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae + 1
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = m.G26
	if 1073741823 < af {
		g = aR
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	aS = m.G26
	if ag != 0 {
		g = aS
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aT = m.G26
	g = aT
	goto b
h:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if j == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	j = 0
	n = y
	goto h
t:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if E == 0 {
		y = p
		goto g
	}
	b = p
	r = E
	F = -1
	goto v
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	P = m.G14
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto b
	}
	R = m.G14
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto b
x:
	K = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		S = K
		T = f
		goto z
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto c
	}
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = Fn10090(m, L, az)
	a = m.M
	if aA == 0 {
		y = b
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	v = u
	goto j
y:
	if G <= f {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		v = t
		goto j
	}
	u = t
	J = I
	goto i
D:
	aO = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aO != 0)
	goto e
d:
	d = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if d == 0 {
		j = c
		n = b
		goto h
	}
	aJ = m.G26
	if d == aJ {
		goto o
	}
	aK = m.G14
	if d == aK {
		goto o
	}
	aL = m.G5
	if d != aL {
		goto E
	}
o:
	aM = m.G26
	x = base.B2i32(d == aM)
F:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if x < 0 {
		j = c
		n = b
		goto h
	}
	l = x
	goto e
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G25
	if w == aG {
		goto d
	}
	aH = m.G27
	if w != aH {
		goto G
	}
	if c != k {
		goto d
	}
	l = 1
	goto e
G:
	aI = m.G33
	if w != aI {
		goto d
	}
	if c != k {
		goto D
	}
	l = 1
	goto e
E:
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	x = aN
	goto F
}
func Fn10457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aa, b, ab, n, o, s, ac, ad, d, h, ae, af, ag, i, t int32
	var c, ah, u, ai, v, aj, ak, j, al, am, an, w, x, ao, ap, y int32
	var z, p, aq, A, ar, B, as, at, au, av, C, aw, D, ax, E, ay int32
	var az, aA, aB, F, aC, G, aD, aE, H, aF, I, aG, aH, f, aI, aJ int32
	var J, k, K, aK, L, aL, N, O, P, Q, R, S, T, q, aM, U int32
	var aN, V, aO, e, W, g, X, Y, Z, l int32
	var aP int64
	_, _ = ag, an
	r = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	ab = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == r {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107542
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+106922, b)
	a = m.M
a:
	Z = m.G1
	Fn10343(m, Z+85933, 284, Z+2132)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
g:
	z = 0
	p = 286
	if y < z {
		e = p
		goto b
	}
	aq = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[241])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	if B == 0 {
		goto n
	}
	as = m.G5
	at = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, A, as)
	a = m.M
	C = at
o:
	if C < 0 {
		e = p
		goto b
	}
	aw = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[242])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if E == 0 {
		goto p
	}
	ay = m.G5
	az = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, c, D, ay)
	a = m.M
	F = az
q:
	if F < 0 {
		e = p
		goto b
	}
	aC = m.G9
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < G {
		goto r
	}
	aD = m.G9
	*(*int32)(unsafe.Add(a, uint32(aD))) = G + 1
r:
	aE = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[243])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if I == 0 {
		goto s
	}
	aG = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	f = aG
t:
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[244])))
	J = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	k = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		goto h
	}
	aK = m.G9
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = L
	if L != 0 {
		goto h
	}
	aL = m.G9
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if k != 0 {
		goto v
	}
	e = 289
b:
	W = m.G1
	Fn10343(m, W+85933, e, W+2132)
	a = m.M
	g = z
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		l = g
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = g
	goto d
w:
	ao = m.G5
	ap = m.Env.PyObject_SetAttr(m, c, u, ao)
	a = m.M
	y = ap
	goto g
x:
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
	ah = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[240])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if v == 0 {
		goto w
	}
	aj = m.G5
	ak = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, u, aj)
	a = m.M
	y = ak
	goto g
e:
	if l2 != 1 {
		goto m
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
	ac = m.G1
	ad = Fn10435(m, l3, l1+l2<<2, b+64, b+60, l2, n, ac+87399)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < 0 {
		goto x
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107542
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106922, b+32)
	a = m.M
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto f
n:
	au = m.G5
	av = m.Env.PyObject_SetAttr(m, c, A, au)
	a = m.M
	C = av
	goto o
p:
	aA = m.G5
	aB = m.Env.PyObject_SetAttr(m, c, D, aA)
	a = m.M
	F = aB
	goto q
s:
	aH = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	f = aH
	goto t
u:
	q = 289
	aM = m.G9
	U = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < U {
		e = q
		goto b
	}
	aN = m.G9
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	if V != 0 {
		e = q
		goto b
	}
	aO = m.G9
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	e = q
	goto b
v:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		g = R
		goto j
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	g = T
	goto j
}
func Fn10487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, z, aj, s, t, A, u, B, ak, al, C, am, D, an, E int32
	var v, ao, j, ap, aq, ar, k, F, G, l, H, w, x, I, as, J int32
	var at, K, au, e, av, L, N, O, aw, ax, ay, n, P, Q, R, c int32
	var S, o, y, az, aA, T, g, d, h, U, aB, aC, p, V, W, X int32
	var Y, Z, aa, ab, ac, ad, f, q, ae, af, r, ag, ah, i int32
	var aD int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 87399
	av = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	L = e + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 1 {
		goto t
	}
	N = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	if l2 < 1 {
		goto v
	}
	O = e + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, e+106922, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	R = m.G1
	Fn10343(m, R+86856, 513, R+2132)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto c
d:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		f = ab
		goto g
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	f = ad
	goto g
x:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
m:
	Y = m.G1
	Fn10343(m, Y+86856, X, Y+2132)
	a = m.M
	f = 0
	goto g
a:
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p != 0 {
		goto x
	}
	X = 515
	goto m
i:
	S = m.G26
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = base.B2i32(c == S)
	if c == S {
		g = y
		d = o
		h = c
		goto a
	}
	az = m.G14
	if c == az {
		g = y
		d = o
		h = c
		goto a
	}
	aA = m.G5
	if c == aA {
		g = y
		d = o
		h = c
		goto a
	}
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= T {
		g = T
		d = o
		h = c
		goto a
	}
	X = 514
	goto m
j:
	switch l2 + -1 {
	case 0:
		w = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
k:
	ak = m.G1
	al = Fn10435(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+87399)
	a = m.M
	if al < 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C != 0 {
		v = C
		goto A
	}
	am = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < D {
		goto B
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = D + 1
B:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	v = E
A:
	if l2 != 0 {
		c = v
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		c = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+106922, b+32)
	a = m.M
	goto e
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto k
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		c = w
		goto i
	}
	as = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < J {
		goto F
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = J + 1
F:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = 0
	d = au
	h = K
	goto a
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = l
	goto o
r:
	L = e + 8549
	goto s
t:
	N = 1
	goto u
v:
	O = e + 107542
	goto w
}
func Fn10728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[249])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106922, b)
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
	Fn10652(m, aa+81052, 241, aa+3015)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106922, b+32)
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
	ai = Fn10708(m, l3, C, b+64, b+80, l2, g, ah+81079)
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
	ad = Fn10708(m, l3, C, b+64, b+80, l2, g, ac+81079)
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
func Fn11031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, b, aF, aG, aH, aI, aJ, f, K, aK, aL, aM, n, aN, aO int32
	var L, N, o, aP, O, p, y, P, Q, aQ, g, z, e, aR, R, aS int32
	var A, S, B, T, U, C, D, V, i, E, W, X, aT, aU, aV, j int32
	var Y, Z, aa, ab, ac, ad, q, ae, af, r, ag, ah, F, ai, aW, d int32
	var aX, aY, aj, aZ, a0, a1, a2, a3, G, H, ak, al, am, an, ao, l int32
	var k, ap, a4, a5, aq, ar, as, at, au, av, s, aw, ax, ay, t, u int32
	var v, w, az, aA, h, aB, aC, I, a6, aD, x, J int32
	_, _ = aM, a1
	aE = m.G0
	c = aE - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto t
	case 1:
		goto u
	default:
		J = 0
	}
j:
	m.G0 = c + 32
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10785(m, l0)
	a = m.M
	J = x
	goto j
a:
	I = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a6 == I {
		x = I
		goto b
	}
	aD = m.G1
	Fn10975(m)
	a = m.M
	Fn10774(m, aD+37302, 486, aD+3421)
	a = m.M
	x = I
	goto b
c:
	if h == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		h = w
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		h = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = w
	goto c
e:
	if t == 0 {
		h = u
		goto c
	}
	v = t
	w = u
	goto k
l:
	t = ay
	u = 0
	goto e
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	if r == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		d = F
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aW
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if aY != 0 {
		goto w
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj + 6617
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, aj+67918, c+16)
	a = m.M
	t = q
	u = d
	goto e
d:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		x = aa
		goto b
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	x = ac
	goto b
o:
	W = m.T0[E].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if W != 0 {
		ad = V
		q = i
		ae = W
		af = E
		goto m
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		j = i
		goto d
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = Fn10797(m, X, aU)
	a = m.M
	if aV == 0 {
		ay = i
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
g:
	aR = m.G11
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z != aR {
		goto x
	}
	if R <= g {
		j = e
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aS+g<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if S < 1073741824 {
		U = S
		C = A
		goto p
	}
	D = A
q:
	ad = g + 1
	q = e
	ae = D
	af = 0
	goto m
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if l2 == y {
		t = p
		u = y
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != 0 {
		V = P
		i = p
		E = Q
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = P
	z = aQ
	e = p
	goto g
t:
	aG = m.G5
	if l2 == aG {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aH = m.G1
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+38944)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = K + 98732
		aK = m.G43
		aL = *(*int32)(unsafe.Add(a, uint32(aK)))
		aM = m.Env.PyErr_Format(m, aL, K+10711, c)
		a = m.M
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = m.G11
	if n == aN {
		goto z
	}
	aO = m.G13
	if n != aO {
		goto A
	}
z:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		g = L
		z = n
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	g = L
	z = n
	e = f
	goto g
A:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	if O != 0 {
		V = -1
		i = o
		E = O
		goto o
	}
	v = o
	w = 0
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
	D = C
	goto q
x:
	if R <= g {
		j = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		D = B
		goto q
	}
	U = T
	C = B
	goto p
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G32
	if a2 == a3 {
		goto B
	}
	ao = c + 28
	l = d
	k = 0
	ap = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a5
	aq = 0
	ar = Fn10766(m, l, ao, ap, aq)
	a = m.M
	if k == aq {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ar == 0 {
		ay = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = ar
	goto j
B:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
D:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
E:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ao = c + 24
	l = G
	k = H
	ap = 2
	goto C
}
func Fn11072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, s, t, x, u, af, ag, i, o, ah, ai, aj, p int32
	var y, e, z, ak, v, al, l, A, q, am, an, ao, B, C, D, ap int32
	var aq, ar, E, f, as, F, at, G, au, av, c, H, I, aw, ax, ay int32
	var az, aA, J, K, aB, L, d, aC, N, aD, O, aE, aF, P, aG, aH int32
	var aI, Q, r, R, S, T, U, V, W, X, aJ, Y, g, h, Z, aK int32
	var j, k, aa, ab, ac, n int32
	var aL int64
	_, _ = aj, ao
	w = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ae = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == w {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 97341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107542
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+106922, b)
	a = m.M
b:
	ac = m.G1
	Fn10774(m, ac+97298, 738, ac+3421)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	if j == 0 {
		n = k
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		n = k
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = k
	goto c
a:
	Fn10731(m, h)
	a = m.M
	Fn10731(m, g)
	a = m.M
	Z = m.G1
	Fn10774(m, Z+97298, 738, Z+3421)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = aK
	k = 0
	goto d
i:
	Y = 0
	g = Y
	h = Y
	goto a
e:
	as = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[253])))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if G == 0 {
		goto p
	}
	au = m.T0[G].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	c = au
q:
	if c != 0 {
		goto r
	}
	g = 0
	h = f
	goto a
s:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto t
	}
	ap = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, D, aq)
	a = m.M
	if ar == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = Fn10781(m, v)
	a = m.M
	if E == 0 {
		goto i
	}
	f = E
	goto e
u:
	if i == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[251])))
	v = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[252])))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ak, v, al)
	a = m.M
	if l == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		f = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
	f = l
	goto e
g:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	e = p
	goto f
h:
	u = 0
	af = m.G1
	ag = Fn10963(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, af+97341, u)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < u {
		goto u
	}
	if l2 != 0 {
		e = i
		goto f
	}
	if i != 0 {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 97341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107542
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, o+106922, b+32)
	a = m.M
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
p:
	av = m.Env.PyObject_GetAttr(m, f, F)
	a = m.M
	c = av
	goto q
r:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aw = m.G1
	ax = m.G5
	ay = m.G16
	if e != ax {
		goto x
	}
	V = aw + 67634
	W = 0
	X = ay
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, aJ, V)
	a = m.M
	g = c
	h = W
	goto a
x:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G9
	if az != aA {
		goto z
	}
	J = m.Env.PyDict_Copy(m, e)
	a = m.M
	if J != 0 {
		d = J
		goto k
	}
	g = c
	h = 0
	goto a
k:
	aC = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[254])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	if O == 0 {
		goto A
	}
	aE = m.G1
	aF = m.Env.Py_EnterRecursiveCall(m, aE+14230)
	a = m.M
	if aF != 0 {
		g = c
		h = d
		goto a
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		r = P
		goto l
	}
	aG = m.G1
	aH = m.G24
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI != 0 {
		g = c
		h = d
		goto a
	}
	V = aG + 53211
	W = d
	X = aH
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	aB = m.G9
	L = Fn10766(m, aB, b+60, -2147483647, K)
	a = m.M
	if L != 0 {
		d = L
		goto k
	}
	g = c
	h = 0
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		j = e
		k = r
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		j = e
		k = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
	k = r
	goto d
A:
	Q = m.Env.PyObject_Call(m, c, N, d)
	a = m.M
	if Q == 0 {
		g = c
		h = d
		goto a
	}
	r = Q
	goto l
}
func Fn11074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, q, r, x, s, af, ag, e, l, ah, ai, aj, n int32
	var y, o, t, ak, al, c, z, A, am, u, an, g, B, p, ao, ap int32
	var aq, C, D, E, ar, as, at, F, d, au, G, av, H, aw, ax, f int32
	var I, J, K, ay, az, L, N, O, P, Q, R, S, h, T, v, U int32
	var V, W, X, Y, Z, aA, i, j, aa, ab, ac, k int32
	var aB int64
	_, _ = aj, aq
	w = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ae = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == w {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 57257
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+106922, b)
	a = m.M
a:
	ac = m.G1
	Fn10774(m, ac+57230, 782, ac+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
i:
	if j == 0 {
		k = i
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		k = i
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
	goto c
b:
	Z = m.G1
	Fn10774(m, Z+57230, 791, Z+3421)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = 0
	j = aA
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto d
	}
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		V = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto d
	}
	V = U
r:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if h == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	h = 0
	goto j
e:
	au = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[258])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if H == 0 {
		goto s
	}
	aw = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	f = aw
t:
	if f == 0 {
		h = d
		goto j
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	K = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483645), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if L != 0 {
		i = L
		j = o
		goto i
	}
	goto b
u:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto v
	}
	ar = m.G20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_GivenExceptionMatches(m, E, as)
	a = m.M
	if at == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	F = Fn10781(m, u)
	a = m.M
	if F == 0 {
		goto k
	}
	d = F
	goto e
w:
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[256])))
	c = Fn10766(m, al, b+68, -2147483647, t)
	a = m.M
	if c == t {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
x:
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[251])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, am, u, an)
	a = m.M
	if g == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	o = n
	goto f
h:
	s = 0
	af = m.G1
	ag = Fn10963(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, af+57257, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag < s {
		goto w
	}
	if l2 != 0 {
		o = e
		goto f
	}
	if e != 0 {
		o = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 57257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107542
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+106922, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
s:
	ax = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	f = ax
	goto t
}
func Fn11680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[261])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106922, b)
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
	Fn11631(m, aa+13509, 29, aa+3087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106922, b+32)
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
	ai = Fn11671(m, l3, C, b+64, b+80, l2, g, ah+13583)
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
	ad = Fn11671(m, l3, C, b+64, b+80, l2, g, ac+13583)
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
func Fn11682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[261])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106922, b)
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
	Fn11631(m, aa+53162, 38, aa+3087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 53203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106922, b+32)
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
	ai = Fn11671(m, l3, C, b+64, b+80, l2, g, ah+53203)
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
	ad = Fn11671(m, l3, C, b+64, b+80, l2, g, ac+53203)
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
func Fn12182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77163
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106922, b)
	a = m.M
b:
	ae = m.G1
	Fn11831(m, ae+77140, 1047, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1056
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[264])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11790(m, x)
	a = m.M
	Fn11790(m, y)
	a = m.M
	aa = m.G1
	Fn11831(m, aa+77140, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[263])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+77163)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106922, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[265])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1057
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[264])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 54376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106922, b)
	a = m.M
b:
	ae = m.G1
	Fn11831(m, ae+54353, 1059, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1067
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[266])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11790(m, x)
	a = m.M
	Fn11790(m, y)
	a = m.M
	aa = m.G1
	Fn11831(m, aa+54353, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[263])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+54376)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106922, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[265])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1068
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[266])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 78765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106922, b)
	a = m.M
b:
	ae = m.G1
	Fn11831(m, ae+78664, 1098, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1107
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[267])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11790(m, x)
	a = m.M
	Fn11790(m, y)
	a = m.M
	aa = m.G1
	Fn11831(m, aa+78664, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[263])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+78765)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 78765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106922, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[265])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1108
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[267])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 55947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106922, b)
	a = m.M
b:
	ae = m.G1
	Fn11831(m, ae+55888, 1110, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1119
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[268])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11790(m, x)
	a = m.M
	Fn11790(m, y)
	a = m.M
	aa = m.G1
	Fn11831(m, aa+55888, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[263])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+55947)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 55947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106922, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[265])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1120
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[268])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ak, b, al, s, t, G, am, an, f, j, ao, ap, aq, k, H int32
	var d, ar, as, I, l, at, au, av, J, K, u, L, h, v, aw, ax int32
	var c, N, O, w, P, ay, Q, az, aA, aB, aC, R, S, aD, x, T int32
	var U, V, W, aE, aF, aG, aH, e, X, Y, aI, aJ, Z, aa, ab, aK int32
	var aL, ac, n, ad, ae, y, z, A, B, o, C, D, af, E, p, q int32
	var ag, ah, g, r, ai, aj, i int32
	var aM int64
	_, _, _ = aq, av, aC
	F = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	al = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	if l3 == F {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 41169
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 107542
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+106922, b+16)
	a = m.M
a:
	L = m.G1
	Fn11831(m, L+41151, 1254, L+1278)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		i = g
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		i = g
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = g
	goto b
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		g = q
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		g = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = q
	goto c
d:
	Fn11790(m, C)
	a = m.M
	Fn11790(m, B)
	a = m.M
	af = m.G1
	Fn11831(m, af+41151, D, af+1278)
	a = m.M
	E = 0
	if o == E {
		g = E
		goto c
	}
	p = o
	q = E
	goto i
e:
	B = y
	o = 0
	C = z
	D = A
	goto d
s:
	aD = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[270])))
	T = m.G11
	U = *(*int32)(unsafe.Add(a, uint32(T)+52))
	V = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if V == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if W == 0 {
		goto j
	}
	aE = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = aE
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	if e == 0 {
		y = c
		z = w
		A = v
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[269])))
	Z = m.Env.PyUnicode_Join(m, aJ, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = 1261
	ab = 0
	if Z != 0 {
		goto t
	}
	B = ab
	o = e
	C = 0
	D = aa
	goto d
m:
	y = 0
	z = R
	A = S
	goto e
n:
	v = 1260
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[269])))
	c = m.Env.PyUnicode_Split(m, h, ax, int32(-1))
	a = m.M
	if c == 0 {
		R = h
		S = v
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G11
	if P == ay {
		goto s
	}
	Q = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 8167
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, Q+29047, b)
	a = m.M
	y = c
	z = w
	A = v
	goto e
u:
	u = m.Env.PyObject_Str(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	if u != 0 {
		h = u
		goto n
	}
	R = 0
	S = 1260
	goto m
v:
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = m.G33
	if ar != as {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = d
	goto n
g:
	if l2 != 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	d = k
	goto f
h:
	am = m.G1
	an = Fn12017(m, l3, l1+l2<<2, b+80, b+92, l2, s, am+41169)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an < 0 {
		goto v
	}
	if l2 != 0 {
		d = f
		goto f
	}
	if f != 0 {
		d = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 41169
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 107542
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+106922, b+48)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto h
j:
	if U == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aF != 0 {
		aG = Fn12192(m, c, x)
		a = m.M
		e = aG
		goto k
	}
z:
	aH = Fn12193(m, c, x)
	a = m.M
	e = aH
	goto k
t:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[271])))
	ac = Fn12019(m, b+80, aL)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		B = ab
		o = e
		C = n
		D = aa
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	p = e
	q = ac
	goto i
}
func Fn12283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 54448
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107542
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106922, b)
	a = m.M
b:
	ae = m.G1
	Fn11831(m, ae+54426, 2358, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 2370
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[272])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11790(m, x)
	a = m.M
	Fn11790(m, y)
	a = m.M
	aa = m.G1
	Fn11831(m, aa+54426, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[263])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12017(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+54448)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54448
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107542
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106922, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[265])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 2371
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[272])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12521(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, p, q, aq, r, s, c, t, u, ar, v, w, d, x, y, as int32
	var z, A, e, B, C, at, D, E, f, F, G, au, H, I, g, J int32
	var K, av, L, N, h, O, P, aw, Q, R, i, S, T, ax, U, V int32
	var j, W, X, ay, Y, Z, k, aa, ab, az, ac, ad, l, ae, af, aA int32
	var ag, ah, n, ai, aj, aB, ak, al, o, am, an, aC, ao, ap int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
	} else {
		aq = m.G5
		*(*int32)(unsafe.Add(a, uint32(aq))) = q + 1
	}
	if b == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
	} else {
		ar = m.G5
		*(*int32)(unsafe.Add(a, uint32(ar))) = u + 1
	}
	if c == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		as = m.G5
		*(*int32)(unsafe.Add(a, uint32(as))) = y + 1
	}
	if d == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
	} else {
		at = m.G5
		*(*int32)(unsafe.Add(a, uint32(at))) = C + 1
	}
	if e == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
	} else {
		au = m.G5
		*(*int32)(unsafe.Add(a, uint32(au))) = G + 1
	}
	if f == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = I
			if I != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		av = m.G5
		*(*int32)(unsafe.Add(a, uint32(av))) = K + 1
	}
	if g == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		aw = m.G5
		*(*int32)(unsafe.Add(a, uint32(aw))) = P + 1
	}
	if h == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		ax = m.G5
		*(*int32)(unsafe.Add(a, uint32(ax))) = T + 1
	}
	if i == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		ay = m.G5
		*(*int32)(unsafe.Add(a, uint32(ay))) = X + 1
	}
	if j == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		az = m.G5
		*(*int32)(unsafe.Add(a, uint32(az))) = ab + 1
	}
	if k == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		aA = m.G5
		*(*int32)(unsafe.Add(a, uint32(aA))) = af + 1
	}
	if l == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		aB = m.G5
		*(*int32)(unsafe.Add(a, uint32(aB))) = aj + 1
	}
	if n == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		aC = m.G5
		*(*int32)(unsafe.Add(a, uint32(aC))) = an + 1
	}
	if o == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	return 0
}
