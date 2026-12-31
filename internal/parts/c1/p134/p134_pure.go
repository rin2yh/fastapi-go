//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p133"
	"unsafe"
)

func Fn955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, A, al, r, s, B, t, C, u, am, an, D, ao, j, E int32
	var v, ap, k, aq, ar, as, l, F, G, n, H, w, x, I, at, o int32
	var J, d, c, y, K, z, au, e, L, av, aw, h, N, O, P, Q int32
	var ax, ay, p, R, S, T, U, V, W, X, f, az, Y, Z, aa, aA int32
	var aB, aC, q, ab, ac, ad, ae, af, g, ag, ah, ai, aj, i int32
	var aD int64
	_, _, _ = as, az, aC
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9357
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	Y = f + 7868
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto u
	}
	Z = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto w
	}
	aa = f + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, f+107279, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ad = m.G1
	Fn780(m, ad+9277, 180, ad+2244)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		i = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		i = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
a:
	af = m.G1
	Fn780(m, af+9277, 181, af+2244)
	a = m.M
	g = 0
	goto g
y:
	if 1073741823 < z {
		goto a
	}
	ae = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto z
	}
	K = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	z = K
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	au = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	if e == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
A:
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	h = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483647), e)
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
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	p = Fn772(m, ay, b+60, -2147483647)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto g
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto g
h:
	switch l2 + -1 {
	case 0:
		w = 0
		goto p
	case 1:
		goto B
	default:
		goto r
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	u = 0
	am = m.G1
	an = Fn927(m, l3, l1+l2<<2, b+56, u, b+72, l2, r, am+9357, u)
	a = m.M
	if an < u {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		v = D
		goto C
	}
	ao = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	v = j
C:
	if l2 != 0 {
		d = v
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		d = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 9357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+107279, b+32)
	a = m.M
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto i
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		d = w
		goto d
	}
	at = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	w = n
	goto p
s:
	Y = f + 8549
	goto t
u:
	Z = 1
	goto v
w:
	aa = f + 107899
	goto x
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aq, b, ar, u, v, C, w, as, at, d, n, au, av, aw, o int32
	var D, g, E, p, F, ax, G, H, e, ay, q, az, aA, aB, I, J int32
	var aC, K, L, N, O, P, f, Q, aD, i, aE, aF, aG, aH, aI, c int32
	var j, R, S, T, U, V, W, X, Y, k, Z, aa, r, x, aJ, aK int32
	var aL, ab, ac, aM, aN, y, ad, ae, af, ag, ah, ai, aj, ak, al, h int32
	var am, z, an, s, t, ao, ap, l int32
	var aO, A int64
	_, _, _ = aw, ay, aB
	B = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ar = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == B {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+107279, b)
	a = m.M
a:
	P = m.G1
	Fn780(m, P+23876, 319, P+2244)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		l = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
b:
	am = m.G1
	Fn780(m, am+23876, h, am+2244)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == z {
		l = z
		goto c
	}
	s = an
	t = z
	goto h
i:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	h = al
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	Y = 0
	k = m.Env.PyList_New(m, Y)
	a = m.M
	if k == Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	if x != aJ {
		goto t
	}
	ab = 24
u:
	ac = *(*int32)(unsafe.Add(a, uint32(r+ab)))
	if ac == 0 {
		goto k
	}
	aM = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Z, -2147483646, 0)
	a = m.M
	y = aM
v:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if y != 0 {
		s = g
		t = y
		goto h
	}
	h = 321
	goto b
d:
	R = 321
	S = m.G1
	Fn780(m, S+34798, R, S+2244)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		h = R
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	V = 321
	if U == 0 {
		ak = j
		al = V
		goto i
	}
	h = V
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
w:
	aD = m.G2
	i = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	c = Fn939(m, aE, aD+318, aF, f, aG, aH, aI)
	a = m.M
	if c != 0 {
		goto r
	}
	j = f
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		f = K
		goto n
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		j = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	j = O
	goto d
x:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	if F < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 28 {
		goto o
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8]))) = H
	e = *(*int32)(unsafe.Add(a, uint32(G+916916+H<<2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	ay = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto n
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	g = o
	goto e
g:
	w = 0
	as = m.G1
	at = Fn927(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, as+24050, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < w {
		goto x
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+107279, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	h = 322
	goto b
k:
	aN = m.Env.PyObject_VectorcallDict(m, r, Z, int32(-2147483646), int32(0))
	a = m.M
	y = aN
	goto v
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ab = aL
	goto u
A:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = 322
	if ai != 0 {
		h = aj
		goto b
	}
	ak = c
	al = aj
	goto i
}
func Fn978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, o, d, ax, ay, O, u, az, aA, aB, i, P, aC, aD, aE, Q int32
	var R, aF, aG, S, T, U, v, p, aH, V, W, w, aI, aJ, q, b int32
	var k, j, aK, aL, X, aM, x, Y, y, Z, aa, z, A, ab, ac, aN int32
	var aO, aP, ad, ae, af, ag, ah, B, ai, r, aj, ak, aQ, al, C, aR int32
	var am, aS, aT, c, D, E, aU, l, aV, aW, F, aX, aY, aZ, e, a0 int32
	var a1, a2, a3, a4, G, an, ao, a5, n, ap, aq, a6, ar, H, a7, as int32
	var a8, a9, I, s, at, au, J, K, f, g, h, L, ba, av, t, N int32
	_ = aE
	aw = m.G0
	o = aw - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ax {
	case 0:
		goto q
	case 1:
		goto r
	default:
		N = 0
	}
j:
	m.G0 = o + 16
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn791(m, l0)
	a = m.M
	N = t
	goto j
a:
	Fn746(m, h)
	a = m.M
	Fn746(m, g)
	a = m.M
	L = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == L {
		t = L
		goto b
	}
	av = m.G1
	Fn940(m)
	a = m.M
	Fn780(m, av+37302, f, av+2244)
	a = m.M
	t = L
	goto b
g:
	f = J
	g = K
	h = 0
	goto a
c:
	j = q
s:
	if k != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G11
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != aL {
		goto u
	}
	if X <= j {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aM+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y < 1073741824 {
		aa = Y
		z = x
		goto k
	}
	A = x
l:
	B = j + 1
	ai = A
v:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	if r == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aQ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if am == 0 {
		goto w
	}
	aS = m.T0[am].(func(*base.Module, int32, int32) int32)(m, C, al)
	a = m.M
	c = aS
x:
	D = 322
	E = 0
	if c == E {
		f = D
		g = E
		h = b
		goto a
	}
	aU = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[18])))
	aV = m.G5
	if l != aV {
		goto y
	}
	aW = m.G5
	if c != aW {
		goto e
	}
	n = 1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		j = B
		goto s
	}
	a6 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	as = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if as == 0 {
		goto z
	}
	a8 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, H, ar)
	a = m.M
	I = a8
A:
	if I != 0 {
		goto B
	}
	f = 321
	g = E
	h = b
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	if l2 == w {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aJ
	b = W
	k = aI
	goto c
q:
	ay = m.G5
	if l2 == ay {
		goto D
	}
	O = 321
	u = 0
	if l2 == u {
		J = O
		K = u
		goto g
	}
	az = m.G1
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+38944)
	a = m.M
	J = O
	K = u
	goto g
D:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = P + 99089
		aC = m.G43
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, P+10711, o)
		a = m.M
		Q = 0
		f = 322
		g = Q
		h = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = m.G11
	if R == aF {
		goto E
	}
	aG = m.G13
	if R != aG {
		goto F
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S <= 1073741823 {
		goto G
	}
	q = 0
	b = i
	k = 0
	goto c
F:
	U = 322
	v = 0
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == v {
		J = U
		K = v
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if V == 0 {
		f = U
		g = v
		h = p
		goto a
	}
	q = -1
	b = p
	k = V
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
	q = T
	b = i
	k = T
	goto c
C:
	f = 321
	g = w
	h = W
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		t = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	t = ah
	goto b
t:
	ab = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		B = j
		ai = ab
		goto v
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto d
	}
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn804(m, ac, aO)
	a = m.M
	if aP != 0 {
		goto H
	}
	f = 322
	g = 0
	h = b
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	A = z
	goto l
u:
	if X <= j {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		A = y
		goto l
	}
	aa = Z
	z = y
	goto k
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
w:
	aT = m.Env.PyObject_GetAttr(m, C, al)
	a = m.M
	c = aT
	goto x
I:
	a5 = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(a5 != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e != 0 {
		goto J
	}
	f = D
	g = c
	h = b
	goto a
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G25
	if F == aX {
		goto e
	}
	aY = m.G27
	if F != aY {
		goto K
	}
	if c != l {
		goto e
	}
	n = 1
	goto f
K:
	aZ = m.G33
	if F != aZ {
		goto e
	}
	if c != l {
		goto I
	}
	n = 1
	goto f
J:
	a0 = m.G26
	if e == a0 {
		goto o
	}
	a1 = m.G14
	if e == a1 {
		goto o
	}
	a2 = m.G5
	if e != a2 {
		goto L
	}
o:
	a3 = m.G26
	G = base.B2i32(e == a3)
M:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if 0 <= G {
		n = G
		goto f
	}
	f = D
	g = c
	h = b
	goto a
L:
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a4
	goto M
z:
	a9 = m.Env.PyObject_GetAttr(m, H, ar)
	a = m.M
	I = a9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = I
	goto j
}
func Fn979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aq, b, ar, u, v, C, w, as, at, d, n, au, av, aw, o int32
	var D, g, E, p, F, ax, G, H, e, ay, q, az, aA, aB, I, J int32
	var aC, K, L, N, O, P, f, Q, aD, i, aE, aF, aG, aH, aI, c int32
	var j, R, S, T, U, V, W, X, Y, k, Z, aa, r, x, aJ, aK int32
	var aL, ab, ac, aM, aN, y, ad, ae, af, ag, ah, ai, aj, ak, al, h int32
	var am, z, an, s, t, ao, ap, l int32
	var aO, A int64
	_, _, _ = aw, ay, aB
	B = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ar = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == B {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+107279, b)
	a = m.M
a:
	P = m.G1
	Fn780(m, P+23627, 324, P+2244)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		l = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
b:
	am = m.G1
	Fn780(m, am+23627, h, am+2244)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == z {
		l = z
		goto c
	}
	s = an
	t = z
	goto h
i:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	h = al
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	Y = 0
	k = m.Env.PyList_New(m, Y)
	a = m.M
	if k == Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	if x != aJ {
		goto t
	}
	ab = 24
u:
	ac = *(*int32)(unsafe.Add(a, uint32(r+ab)))
	if ac == 0 {
		goto k
	}
	aM = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Z, -2147483646, 0)
	a = m.M
	y = aM
v:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if y != 0 {
		s = g
		t = y
		goto h
	}
	h = 326
	goto b
d:
	R = 326
	S = m.G1
	Fn780(m, S+34737, R, S+2244)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		h = R
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	V = 326
	if U == 0 {
		ak = j
		al = V
		goto i
	}
	h = V
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
w:
	aD = m.G2
	i = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	c = Fn939(m, aE, aD+319, aF, f, aG, aH, aI)
	a = m.M
	if c != 0 {
		goto r
	}
	j = f
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		f = K
		goto n
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		j = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	j = O
	goto d
x:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	if F < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 28 {
		goto o
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21]))) = H
	e = *(*int32)(unsafe.Add(a, uint32(G+916916+H<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	ay = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto n
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	g = o
	goto e
g:
	w = 0
	as = m.G1
	at = Fn927(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, as+23813, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < w {
		goto x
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+107279, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	h = 327
	goto b
k:
	aN = m.Env.PyObject_VectorcallDict(m, r, Z, int32(-2147483646), int32(0))
	a = m.M
	y = aN
	goto v
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ab = aL
	goto u
A:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = 327
	if ai != 0 {
		h = aj
		goto b
	}
	ak = c
	al = aj
	goto i
}
func Fn980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, o, d, ax, ay, O, u, az, aA, aB, i, P, aC, aD, aE, Q int32
	var R, aF, aG, S, T, U, v, p, aH, V, W, w, aI, aJ, q, b int32
	var k, j, aK, aL, X, aM, x, Y, y, Z, aa, z, A, ab, ac, aN int32
	var aO, aP, ad, ae, af, ag, ah, B, ai, r, aj, ak, aQ, al, C, aR int32
	var am, aS, aT, c, D, E, aU, l, aV, aW, F, aX, aY, aZ, e, a0 int32
	var a1, a2, a3, a4, G, an, ao, a5, n, ap, aq, a6, ar, H, a7, as int32
	var a8, a9, I, s, at, au, J, K, f, g, h, L, ba, av, t, N int32
	_ = aE
	aw = m.G0
	o = aw - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ax {
	case 0:
		goto q
	case 1:
		goto r
	default:
		N = 0
	}
j:
	m.G0 = o + 16
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn791(m, l0)
	a = m.M
	N = t
	goto j
a:
	Fn746(m, h)
	a = m.M
	Fn746(m, g)
	a = m.M
	L = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == L {
		t = L
		goto b
	}
	av = m.G1
	Fn940(m)
	a = m.M
	Fn780(m, av+37302, f, av+2244)
	a = m.M
	t = L
	goto b
g:
	f = J
	g = K
	h = 0
	goto a
c:
	j = q
s:
	if k != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G11
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != aL {
		goto u
	}
	if X <= j {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aM+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y < 1073741824 {
		aa = Y
		z = x
		goto k
	}
	A = x
l:
	B = j + 1
	ai = A
v:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	if r == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aQ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if am == 0 {
		goto w
	}
	aS = m.T0[am].(func(*base.Module, int32, int32) int32)(m, C, al)
	a = m.M
	c = aS
x:
	D = 327
	E = 0
	if c == E {
		f = D
		g = E
		h = b
		goto a
	}
	aU = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[18])))
	aV = m.G5
	if l != aV {
		goto y
	}
	aW = m.G5
	if c != aW {
		goto e
	}
	n = 1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		j = B
		goto s
	}
	a6 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	as = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if as == 0 {
		goto z
	}
	a8 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, H, ar)
	a = m.M
	I = a8
A:
	if I != 0 {
		goto B
	}
	f = 326
	g = E
	h = b
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	if l2 == w {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aJ
	b = W
	k = aI
	goto c
q:
	ay = m.G5
	if l2 == ay {
		goto D
	}
	O = 326
	u = 0
	if l2 == u {
		J = O
		K = u
		goto g
	}
	az = m.G1
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+38944)
	a = m.M
	J = O
	K = u
	goto g
D:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = P + 99089
		aC = m.G43
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, P+10711, o)
		a = m.M
		Q = 0
		f = 327
		g = Q
		h = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = m.G11
	if R == aF {
		goto E
	}
	aG = m.G13
	if R != aG {
		goto F
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S <= 1073741823 {
		goto G
	}
	q = 0
	b = i
	k = 0
	goto c
F:
	U = 327
	v = 0
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == v {
		J = U
		K = v
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if V == 0 {
		f = U
		g = v
		h = p
		goto a
	}
	q = -1
	b = p
	k = V
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
	q = T
	b = i
	k = T
	goto c
C:
	f = 326
	g = w
	h = W
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		t = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	t = ah
	goto b
t:
	ab = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		B = j
		ai = ab
		goto v
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto d
	}
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn804(m, ac, aO)
	a = m.M
	if aP != 0 {
		goto H
	}
	f = 327
	g = 0
	h = b
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	A = z
	goto l
u:
	if X <= j {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		A = y
		goto l
	}
	aa = Z
	z = y
	goto k
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
w:
	aT = m.Env.PyObject_GetAttr(m, C, al)
	a = m.M
	c = aT
	goto x
I:
	a5 = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(a5 != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e != 0 {
		goto J
	}
	f = D
	g = c
	h = b
	goto a
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G25
	if F == aX {
		goto e
	}
	aY = m.G27
	if F != aY {
		goto K
	}
	if c != l {
		goto e
	}
	n = 1
	goto f
K:
	aZ = m.G33
	if F != aZ {
		goto e
	}
	if c != l {
		goto I
	}
	n = 1
	goto f
J:
	a0 = m.G26
	if e == a0 {
		goto o
	}
	a1 = m.G14
	if e == a1 {
		goto o
	}
	a2 = m.G5
	if e != a2 {
		goto L
	}
o:
	a3 = m.G26
	G = base.B2i32(e == a3)
M:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if 0 <= G {
		n = G
		goto f
	}
	f = D
	g = c
	h = b
	goto a
L:
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a4
	goto M
z:
	a9 = m.Env.PyObject_GetAttr(m, H, ar)
	a = m.M
	I = a9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = I
	goto j
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ai, b, aj, y, z, G, A, ak, al, j, t, am, an, ao, u int32
	var H, c, ap, aq, ar, as, v, at, au, av, I, J, K, L, N, O int32
	var w, x, f, aw, P, ax, Q, ay, az, d, R, S, aA, o, aB, aC int32
	var B, aD, aE, aF, e, aG, aH, aI, aJ, aK, C, T, U, V, aL, p int32
	var W, X, Y, Z, aa, q, g, aM, ab, aN, ac, aO, aP, r, ad, ae int32
	var D, E, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, av
	F = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+107279, b)
	a = m.M
a:
	N = m.G1
	Fn780(m, N+23925, 373, N+2244)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if i == 0 {
		s = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		s = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = h
	goto d
b:
	Fn746(m, k)
	a = m.M
	Fn746(m, l)
	a = m.M
	af = m.G1
	Fn780(m, af+23925, n, af+2244)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = 0
	i = aQ
	goto c
g:
	k = D
	l = 0
	n = E
	goto b
k:
	if O == 0 {
		goto l
	}
	w = 375
	x = 0
	f = Fn948(m, c, x, x)
	a = m.M
	if f != 0 {
		goto t
	}
	k = 0
	l = x
	n = w
	goto b
u:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	D = K
	E = 375
	goto g
v:
	if j == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	ap = m.G26
	if c == ap {
		goto m
	}
	aq = m.G14
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto u
	}
m:
	as = m.G26
	O = base.B2i32(c == as)
	goto k
i:
	if l2 != 1 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto h
j:
	A = 0
	ak = m.G1
	al = Fn927(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ak+24050, A)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < A {
		goto v
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+107279, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto j
y:
	aa = 377
	q = 0
	g = Fn948(m, c, q, q)
	a = m.M
	if g == q {
		D = q
		E = aa
		goto g
	}
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[19])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ac == 0 {
		goto z
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	r = aO
A:
	if r == 0 {
		k = q
		l = g
		n = aa
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		h = r
		i = c
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		h = r
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = r
	i = c
	goto c
l:
	Y = 0
	Z = m.Env.PyList_New(m, Y)
	a = m.M
	if Z != 0 {
		h = Z
		i = c
		goto c
	}
	D = Y
	E = 376
	goto g
t:
	aw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if Q == 0 {
		goto B
	}
	ay = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = ay
C:
	if d == 0 {
		k = f
		l = x
		n = w
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aA = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	aB = m.G5
	if o != aB {
		goto D
	}
	aC = m.G5
	if d != aC {
		goto e
	}
	p = 0
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if p == 0 {
		goto y
	}
	goto l
B:
	az = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = az
	goto C
E:
	aL = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(aL == 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, o, int32(3))
	a = m.M
	if e != 0 {
		goto F
	}
	k = 0
	l = d
	n = w
	goto b
D:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G25
	if B == aD {
		goto e
	}
	aE = m.G27
	if B != aE {
		goto G
	}
	if d != o {
		goto e
	}
	p = 0
	goto f
G:
	aF = m.G33
	if B != aF {
		goto e
	}
	if d != o {
		goto E
	}
	p = 0
	goto f
F:
	aG = m.G26
	if e == aG {
		goto p
	}
	aH = m.G14
	if e == aH {
		goto p
	}
	aI = m.G5
	if e != aI {
		goto H
	}
p:
	aJ = m.G26
	C = base.B2i32(e == aJ)
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	V = 0
	if V <= C {
		p = C
		goto f
	}
	k = V
	l = d
	n = w
	goto b
H:
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aK
	goto I
z:
	aP = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	r = aP
	goto A
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ai, b, aj, y, z, G, A, ak, al, j, t, am, an, ao, u int32
	var H, c, ap, aq, ar, as, v, at, au, av, I, J, K, L, N, O int32
	var w, x, f, aw, P, ax, Q, ay, az, d, R, S, aA, o, aB, aC int32
	var B, aD, aE, aF, e, aG, aH, aI, aJ, aK, C, T, U, V, aL, p int32
	var W, X, Y, Z, aa, q, g, aM, ab, aN, ac, aO, aP, r, ad, ae int32
	var D, E, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, av
	F = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+107279, b)
	a = m.M
a:
	N = m.G1
	Fn780(m, N+23680, 379, N+2244)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if i == 0 {
		s = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		s = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = h
	goto d
b:
	Fn746(m, k)
	a = m.M
	Fn746(m, l)
	a = m.M
	af = m.G1
	Fn780(m, af+23680, n, af+2244)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = 0
	i = aQ
	goto c
g:
	k = D
	l = 0
	n = E
	goto b
k:
	if O == 0 {
		goto l
	}
	w = 381
	x = 0
	f = Fn948(m, c, x, x)
	a = m.M
	if f != 0 {
		goto t
	}
	k = 0
	l = x
	n = w
	goto b
u:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	D = K
	E = 381
	goto g
v:
	if j == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	ap = m.G26
	if c == ap {
		goto m
	}
	aq = m.G14
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto u
	}
m:
	as = m.G26
	O = base.B2i32(c == as)
	goto k
i:
	if l2 != 1 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto h
j:
	A = 0
	ak = m.G1
	al = Fn927(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ak+23813, A)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < A {
		goto v
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+107279, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto j
y:
	aa = 383
	q = 0
	g = Fn948(m, c, q, q)
	a = m.M
	if g == q {
		D = q
		E = aa
		goto g
	}
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[25])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ac == 0 {
		goto z
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	r = aO
A:
	if r == 0 {
		k = q
		l = g
		n = aa
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		h = r
		i = c
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		h = r
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = r
	i = c
	goto c
l:
	Y = 0
	Z = m.Env.PyList_New(m, Y)
	a = m.M
	if Z != 0 {
		h = Z
		i = c
		goto c
	}
	D = Y
	E = 382
	goto g
t:
	aw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if Q == 0 {
		goto B
	}
	ay = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = ay
C:
	if d == 0 {
		k = f
		l = x
		n = w
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aA = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	aB = m.G5
	if o != aB {
		goto D
	}
	aC = m.G5
	if d != aC {
		goto e
	}
	p = 0
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if p == 0 {
		goto y
	}
	goto l
B:
	az = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = az
	goto C
E:
	aL = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(aL == 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, o, int32(3))
	a = m.M
	if e != 0 {
		goto F
	}
	k = 0
	l = d
	n = w
	goto b
D:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G25
	if B == aD {
		goto e
	}
	aE = m.G27
	if B != aE {
		goto G
	}
	if d != o {
		goto e
	}
	p = 0
	goto f
G:
	aF = m.G33
	if B != aF {
		goto e
	}
	if d != o {
		goto E
	}
	p = 0
	goto f
F:
	aG = m.G26
	if e == aG {
		goto p
	}
	aH = m.G14
	if e == aH {
		goto p
	}
	aI = m.G5
	if e != aI {
		goto H
	}
p:
	aJ = m.G26
	C = base.B2i32(e == aJ)
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	V = 0
	if V <= C {
		p = C
		goto f
	}
	k = V
	l = d
	n = w
	goto b
H:
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aK
	goto I
z:
	aP = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	r = aP
	goto A
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ap, b, aq, v, w, F, ar, as, f, G, o, at, au, av, p int32
	var H, x, I, aw, y, ax, h, J, q, ay, az, aA, K, L, N, aB int32
	var aC, aD, O, d, aE, aF, z, A, P, Q, R, S, g, i, T, U int32
	var c, V, W, X, Y, aG, aH, aI, aJ, Z, aa, ab, ac, ad, j, ae int32
	var af, aK, aL, aM, aN, aO, aP, ag, ah, ai, k, l, aj, r, s, ak int32
	var B, aQ, C, t, D, al, e, u, am, an, ao, n int32
	var aR int64
	_, _ = av, aA
	E = 0
	ap = m.G0
	b = ap - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aq = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == E {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 48
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+107279, b)
	a = m.M
a:
	ao = m.G1
	Fn1193(m, ao+31, 45, ao+2429)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		n = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		n = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = e
	goto d
l:
	if 1073741823 < C {
		e = t
		goto b
	}
	al = C + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	if al != 0 {
		e = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = t
	goto b
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aQ
	t = ak
	D = B
	goto l
e:
	if s == 0 {
		e = r
		goto b
	}
	ak = r
	B = s
	goto m
c:
	aj = m.G1
	Fn1193(m, aj+31, k, aj+2429)
	a = m.M
	r = 0
	s = l
	goto e
f:
	k = 50
	l = 0
	goto c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G32
	if aE == aF {
		goto t
	}
	g = 0
	i = d
	T = b + 60
	U = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = Fn1200(m, i, T, U)
	a = m.M
	if g == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if c == 0 {
		goto f
	}
	aG = m.G26
	if c == aG {
		goto o
	}
	aH = m.G14
	if c == aH {
		goto o
	}
	aI = m.G5
	if c != aI {
		goto v
	}
o:
	aJ = m.G26
	aa = base.B2i32(c == aJ)
w:
	if aa != 0 {
		goto x
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		r = ab
		s = c
		goto e
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	r = ad
	s = c
	goto e
y:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto z
	}
	aB = m.G20
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, N, aC)
	a = m.M
	if aD == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	O = Fn1199(m, y)
	a = m.M
	if O == 0 {
		goto f
	}
	d = O
	goto g
A:
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aw, y, ax)
	a = m.M
	if h == 0 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	d = h
	goto g
j:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	x = p
	goto i
k:
	ar = m.G1
	as = Fn1234(m, l3, l1+l2<<2, b+56, b+52, l2, v, ar+48)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as < 0 {
		goto A
	}
	if l2 != 0 {
		x = f
		goto i
	}
	if f != 0 {
		x = f
		goto i
	}
	G = 48
	*(*int32)(unsafe.Add(a, uint32(b+G))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+107279, b+32)
	a = m.M
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto k
t:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	g = A
	i = z
	T = b + 56
	U = 2
	goto u
v:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Z {
		aa = Z
		goto w
	}
	k = 51
	l = c
	goto c
x:
	j = Fn1235(m, c, 9, 0)
	a = m.M
	if j == 0 {
		k = 53
		l = c
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aK = m.G5
	if j != aK {
		goto F
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[30])))
	aN = Fn1236(m, c, 9, aM)
	a = m.M
	if !(0 <= aN) {
		k = 54
		l = c
		goto c
	}
F:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G13
	if aO != aP {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto H
	}
	e = c
	goto b
G:
	ai = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ai != 0 {
		ak = ai
		B = c
		goto m
	}
	k = 55
	l = c
	goto c
H:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	C = ah
	t = c
	D = c
	goto l
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn1332(m, S+9198, 218, S+2799)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 9223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+107279, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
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
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn1408(m, l3, y, b+56, t, b+72, l2, g, aa+9223, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn1408(m, l3, y, b+56, q, b+72, l2, g, V+9223, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn1444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ah, b, E, k, F, r, G, s, H, t, I, u, ai, aj, v int32
	var J, w, K, x, L, l, ak, al, am, y, an, ao, N, O, z, A int32
	var ap, B, C, d, e, aq, ar, as, at, P, f, g, c, Q, au, av int32
	var h, R, S, T, U, V, W, X, Y, Z, i, n, aw, ax, ay, o int32
	var aa, ab, p, ac, ad, q, ae, af, ag, j int32
	var az, aA int64
	_, _ = am, ay
	D = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == D {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 64675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+107279, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn1332(m, ag+64648, 329, ag+2799)
	a = m.M
	j = 0
e:
	m.G0 = b + 96
	return j
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 64675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29282
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+107279, b+32)
	a = m.M
	goto c
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + A
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h != 0 {
		goto v
	}
	T = m.G1
	Fn1332(m, T+64648, 334, T+2799)
	a = m.M
v:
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
	if g == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		j = h
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto e
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto w
	}
	z = b + 80 + l2<<2
	A = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto x
	}
	C = l2 + B
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + C<<2
	e = C
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		i = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ar != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	y = 0
	an = m.G1
	ao = Fn1408(m, l3, F, b+64, y, b+80, l2, k, an+64675, y)
	a = m.M
	if ao < y {
		goto c
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ai = m.G1
	aj = Fn1408(m, l3, F, b+64, u, b+80, l2, k, ai+64675, u)
	a = m.M
	if aj < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto y
	}
	goto b
	goto b
}
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	A = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+107279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = m.G1
	Fn1914(m, ag+26069, 123, ag+2217)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 26102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29282
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+107279, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[38])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	ao = m.G1
	ap = Fn2001(m, l3, A, b+56, b+72, l2, k, ao+26102)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn2001(m, l3, A, b+56, b+72, l2, k, aj+26102)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn1914(m, X+26069, 124, X+2217)
	a = m.M
	g = 0
	goto l
}
func Fn2555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, B, as, u, v, C, w, D, at, au, E, av, F, aw, G int32
	var x, ax, j, ay, az, aA, k, H, I, l, J, y, z, K, aB, L int32
	var aC, N, f, O, n, A, P, aD, Q, R, c, aE, g, aF, S, T int32
	var U, aG, aH, aI, o, V, W, X, aJ, Y, Z, aa, ab, d, ac, ad int32
	var aK, p, aL, aM, ae, aN, q, af, ag, h, ah, ai, aj, ak, al, am int32
	var e, r, an, ao, s, ap, aq, i int32
	var aO, t int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 38635
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+107279, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn2454(m, X+38619, 32, X+1298)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		i = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn2454(m, ah+38619, 32, ah+1298)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = h
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
y:
	aK = m.G2
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	q = Fn2546(m, aL, aK+1230, aM, d, ae, ae, aN)
	a = m.M
	if q == 0 {
		h = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = q
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = q
		goto l
	}
	e = q
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Y = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Y != 0 {
		d = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto h
d:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	if P < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aD != 36 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[43]))) = R
	c = *(*int32)(unsafe.Add(a, uint32(Q+933028+R<<2)+464))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	aE = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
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
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	at = m.G1
	au = Fn2544(m, l3, l1+l2<<2, b+56, b+72, l2, u, at+38635)
	a = m.M
	if au < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto A
	}
	av = m.G14
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < F {
		goto B
	}
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(aw))) = F + 1
B:
	G = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 38635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, j+107279, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aB = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < L {
		goto F
	}
	aC = m.G14
	*(*int32)(unsafe.Add(a, uint32(aC))) = L + 1
F:
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	f = N
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
	goto o
r:
	S = g + 8549
	goto s
t:
	T = 1
	goto u
v:
	U = g + 107899
	goto w
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, au, b, C, D, u, v, E, w, F, x, av, aw, G, ax, H int32
	var ay, I, y, J, g, K, z, az, h, aA, aB, aC, i, L, N, j int32
	var O, A, B, P, aD, Q, aE, R, S, k, T, l, n, aF, U, c int32
	var aG, V, aH, d, aI, W, X, Y, aJ, aK, aL, o, Z, aa, p, ab int32
	var ac, ad, aM, ae, af, aN, ag, aO, ah, aP, aQ, ai, aj, ak, al, am int32
	var an, e, q, ao, ap, r, aq, ar, s, as, at, f int32
	var aR, aS int64
	_, _, _ = aC, aI, aL
	t = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 87756
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	W = d + 7868
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto s
	}
	X = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto u
	}
	Y = d + 29282
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+107279, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	ad = m.G1
	Fn2841(m, ad+85091, 17, ad+2281)
	a = m.M
	f = 0
b:
	m.G0 = b + 96
	return f
l:
	af = 0
	if af <= ae {
		goto w
	}
	am = 38
x:
	an = m.G1
	Fn2841(m, an+85091, am, an+2281)
	a = m.M
	e = af
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		f = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		f = e
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = e
	goto b
y:
	aM = m.Env.PyObject_SetAttr(m, c, U, n)
	a = m.M
	ae = aM
	goto l
h:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[50])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if V == 0 {
		goto y
	}
	aH = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, n)
	a = m.M
	ae = aH
	goto l
i:
	switch l2 + -1 {
	case 0:
		A = t
		goto n
	case 1:
		goto z
	default:
		goto p
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	x = 0
	av = m.G1
	aw = Fn2888(m, l3, l1+l2<<2, b+64, x, b+80, l2, u, av+87756, x)
	a = m.M
	if aw < x {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G != 0 {
		y = G
		goto A
	}
	ax = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < H {
		goto B
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	y = I
A:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J != 0 {
		z = J
		goto C
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	z = g
C:
	if l2 != 0 {
		l = z
		n = y
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az != 0 {
		l = z
		n = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107899
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, h+107279, b+32)
	a = m.M
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto j
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto k
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if A != 0 {
		S = A
		goto H
	}
	aD = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Q {
		goto I
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q + 1
I:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = R
H:
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = k
	n = S
	goto h
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	A = j
	goto n
q:
	W = d + 8549
	goto r
s:
	X = 1
	goto t
u:
	Y = d + 107899
	goto v
w:
	aN = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[51])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ah == 0 {
		goto L
	}
	aP = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, l)
	a = m.M
	ai = aP
M:
	if 0 <= ai {
		goto N
	}
	am = 39
	goto x
L:
	aQ = m.Env.PyObject_SetAttr(m, c, ag, l)
	a = m.M
	ai = aQ
	goto M
N:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		e = aj
		goto m
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	e = al
	goto m
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, e, az, o, h, B, aA, aB, aC, C, aD, aE, D, E, p, aF int32
	var F, b, s, G, f, aG, aH, H, aI, t, I, u, J, v, K, w int32
	var L, N, aJ, aK, aL, O, P, Q, R, S, T, U, q, V, W, X int32
	var aM, x, aN, j, Y, Z, aO, aP, aQ, aa, d, aR, aS, y, z, ab int32
	var ac, ad, ae, k, af, i, ag, aT, c, ah, ai, aj, ak, aU, aV, aW int32
	var aX, al, am, an, ao, aY, ap, aZ, aq, a0, ar, a1, a2, l, n, r int32
	var as, at, au, av, A, a3, aw, g, ax int32
	_ = aC
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if az != 0 {
		ax = 0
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 99089
	aA = m.G43
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, B+10711, e)
	a = m.M
a:
	A = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a3 == A {
		g = A
		goto b
	}
	aw = m.G1
	Fn3495(m)
	a = m.M
	Fn3396(m, aw+37302, 95, aw+2957)
	a = m.M
	g = A
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3409(m, l0)
	a = m.M
	ax = g
q:
	m.G0 = e + 16
	return ax
r:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = m.G11
	if C == aD {
		goto s
	}
	aE = m.G13
	if C != aE {
		goto t
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
u:
	b = h
	s = E
	G = 0
v:
	f = G
w:
	if s != 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = m.G11
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG != aH {
		goto y
	}
	if H <= f {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aI+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I < 1073741824 {
		v = t
		K = I
		goto g
	}
	w = t
h:
	T = w
	U = f + 1
z:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	if q == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	X = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[52])))
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[53])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if j == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	d = j
i:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G32
	if aR == aS {
		goto B
	}
	k = d
	af = -2147483647
	i = 0
	ag = e + 12
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	c = Fn3393(m, k, ag, af)
	a = m.M
	if i == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if c == 0 {
		l = b
		goto c
	}
	aU = m.G26
	if c == aU {
		goto k
	}
	aV = m.G14
	if c == aV {
		goto k
	}
	aW = m.G5
	if c != aW {
		goto D
	}
k:
	aX = m.G26
	am = base.B2i32(c == aX)
E:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if am == 0 {
		f = U
		goto w
	}
	aY = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ap {
		goto F
	}
	aZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ap + 1
F:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = m.G26
	if 1073741823 < aq {
		g = a0
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a1 = m.G26
	if ar != 0 {
		g = a1
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a2 = m.G26
	g = a2
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if n == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
c:
	n = 0
	r = l
	goto m
t:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	if F == 0 {
		l = p
		goto c
	}
	b = p
	s = F
	G = -1
	goto v
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		g = Q
		goto b
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	g = S
	goto b
x:
	L = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		T = L
		U = f
		goto z
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto d
	}
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = Fn3420(m, N, aK)
	a = m.M
	if aL == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
	w = v
	goto h
y:
	if H <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		w = u
		goto h
	}
	v = u
	K = J
	goto g
A:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, Z, aP)
	a = m.M
	if aQ == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn3399(m, x)
	a = m.M
	if aa == 0 {
		l = b
		goto c
	}
	d = aa
	goto i
B:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	af = 2
	i = z
	ag = e + 8
	goto C
D:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		n = c
		r = b
		goto m
	}
	am = al
	goto E
}
func Fn3517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, e, aE, p, i, E, aF, aG, aH, F, aI, aJ, G, H, q, aK int32
	var I, b, t, J, f, aL, aM, K, aN, u, L, v, N, w, O, x int32
	var P, Q, aO, aP, aQ, R, S, T, U, V, W, X, r, Y, Z, aa int32
	var aR, y, aS, k, ab, ac, aT, aU, aV, ad, d, aW, aX, z, A, ae int32
	var af, ag, ah, l, ai, j, aj, aY, c, ak, al, am, an, ao, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, a3, at, a4, au, a5, av, a6, a7, aw, B int32
	var C, n, o, s, ax, ay, az, aA, g, D, a8, aB, h, aC int32
	_ = aH
	aD = m.G0
	e = aD - 16
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto s
	}
	if l2 != 0 {
		goto t
	}
	g = 129
a:
	D = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == D {
		h = D
		goto b
	}
	aB = m.G1
	Fn3495(m)
	a = m.M
	Fn3396(m, aB+37302, g, aB+2957)
	a = m.M
	h = D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3409(m, l0)
	a = m.M
	aC = h
s:
	m.G0 = e + 16
	return aC
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 99089
		aF = m.G43
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+10711, e)
		a = m.M
		g = 130
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = m.G11
	if F == aI {
		goto u
	}
	aJ = m.G13
	if F != aJ {
		goto v
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		H = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	H = 0
w:
	b = i
	t = H
	J = 0
x:
	f = J
y:
	if t != 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto A
	}
	if K <= f {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		w = u
		O = L
		goto g
	}
	x = u
h:
	W = x
	X = f + 1
B:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	if r == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	aa = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[52])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54])))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, y, aS)
	a = m.M
	if k == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
i:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G32
	if aW == aX {
		goto D
	}
	l = d
	ai = -2147483647
	j = 0
	aj = e + 12
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	c = Fn3393(m, l, aj, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	ao = 129
	if c == 0 {
		B = ao
		C = b
		goto f
	}
	aZ = m.G26
	if c == aZ {
		goto k
	}
	a0 = m.G14
	if c == a0 {
		goto k
	}
	a1 = m.G5
	if c != a1 {
		goto F
	}
k:
	a2 = m.G26
	aq = base.B2i32(c == a2)
G:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if aq != 0 {
		f = X
		goto y
	}
	a3 = m.G14
	at = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < at {
		goto H
	}
	a4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a4))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G14
	if 1073741823 < au {
		h = a5
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	a6 = m.G14
	if av != 0 {
		h = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G14
	h = a7
	goto b
m:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if n == 0 {
		g = o
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		g = o
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	goto a
f:
	n = 0
	o = B
	s = C
	goto m
o:
	B = 130
	C = aw
	goto f
v:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		g = 130
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	if I == 0 {
		aw = q
		goto o
	}
	b = q
	t = I
	J = -1
	goto x
p:
	B = 129
	C = b
	goto f
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto b
	}
	V = m.G26
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto b
z:
	P = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = P
		X = f
		goto B
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn3420(m, Q, aP)
	a = m.M
	if aQ == 0 {
		aw = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto h
A:
	if K <= f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto h
	}
	w = v
	O = N
	goto g
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ac, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn3399(m, y)
	a = m.M
	if ad == 0 {
		goto p
	}
	d = ad
	goto i
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
J:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = z
	ai = 2
	j = A
	aj = e + 8
	goto E
F:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ap < 0 {
		n = c
		o = ao
		s = b
		goto m
	}
	aq = ap
	goto G
}
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, e, aE, p, i, E, aF, aG, aH, F, aI, aJ, G, H, q, aK int32
	var I, b, t, J, f, aL, aM, K, aN, u, L, v, N, w, O, x int32
	var P, Q, aO, aP, aQ, R, S, T, U, V, W, X, r, Y, Z, aa int32
	var aR, y, aS, k, ab, ac, aT, aU, aV, ad, d, aW, aX, z, A, ae int32
	var af, ag, ah, l, ai, j, aj, aY, c, ak, al, am, an, ao, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, a3, at, a4, au, a5, av, a6, a7, aw, B int32
	var C, n, o, s, ax, ay, az, aA, g, D, a8, aB, h, aC int32
	_ = aH
	aD = m.G0
	e = aD - 16
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto s
	}
	if l2 != 0 {
		goto t
	}
	g = 166
a:
	D = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == D {
		h = D
		goto b
	}
	aB = m.G1
	Fn3495(m)
	a = m.M
	Fn3396(m, aB+37302, g, aB+2957)
	a = m.M
	h = D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3409(m, l0)
	a = m.M
	aC = h
s:
	m.G0 = e + 16
	return aC
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 99089
		aF = m.G43
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+10711, e)
		a = m.M
		g = 167
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = m.G11
	if F == aI {
		goto u
	}
	aJ = m.G13
	if F != aJ {
		goto v
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		H = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	H = 0
w:
	b = i
	t = H
	J = 0
x:
	f = J
y:
	if t != 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto A
	}
	if K <= f {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		w = u
		O = L
		goto g
	}
	x = u
h:
	W = x
	X = f + 1
B:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	if r == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	aa = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[52])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55])))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, y, aS)
	a = m.M
	if k == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
i:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G32
	if aW == aX {
		goto D
	}
	l = d
	ai = -2147483647
	j = 0
	aj = e + 12
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	c = Fn3393(m, l, aj, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	ao = 166
	if c == 0 {
		B = ao
		C = b
		goto f
	}
	aZ = m.G26
	if c == aZ {
		goto k
	}
	a0 = m.G14
	if c == a0 {
		goto k
	}
	a1 = m.G5
	if c != a1 {
		goto F
	}
k:
	a2 = m.G26
	aq = base.B2i32(c == a2)
G:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if aq != 0 {
		f = X
		goto y
	}
	a3 = m.G14
	at = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < at {
		goto H
	}
	a4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a4))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G14
	if 1073741823 < au {
		h = a5
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	a6 = m.G14
	if av != 0 {
		h = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G14
	h = a7
	goto b
m:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if n == 0 {
		g = o
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		g = o
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	goto a
f:
	n = 0
	o = B
	s = C
	goto m
o:
	B = 167
	C = aw
	goto f
v:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		g = 167
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	if I == 0 {
		aw = q
		goto o
	}
	b = q
	t = I
	J = -1
	goto x
p:
	B = 166
	C = b
	goto f
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto b
	}
	V = m.G26
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto b
z:
	P = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = P
		X = f
		goto B
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn3420(m, Q, aP)
	a = m.M
	if aQ == 0 {
		aw = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto h
A:
	if K <= f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto h
	}
	w = v
	O = N
	goto g
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ac, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn3399(m, y)
	a = m.M
	if ad == 0 {
		goto p
	}
	d = ad
	goto i
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
J:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = z
	ai = 2
	j = A
	aj = e + 8
	goto E
F:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ap < 0 {
		n = c
		o = ao
		s = b
		goto m
	}
	aq = ap
	goto G
}
func Fn3523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, e, aE, p, i, E, aF, aG, aH, F, aI, aJ, G, H, q, aK int32
	var I, b, t, J, f, aL, aM, K, aN, u, L, v, N, w, O, x int32
	var P, Q, aO, aP, aQ, R, S, T, U, V, W, X, r, Y, Z, aa int32
	var aR, y, aS, k, ab, ac, aT, aU, aV, ad, d, aW, aX, z, A, ae int32
	var af, ag, ah, l, ai, j, aj, aY, c, ak, al, am, an, ao, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, a3, at, a4, au, a5, av, a6, a7, aw, B int32
	var C, n, o, s, ax, ay, az, aA, g, D, a8, aB, h, aC int32
	_ = aH
	aD = m.G0
	e = aD - 16
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto s
	}
	if l2 != 0 {
		goto t
	}
	g = 181
a:
	D = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == D {
		h = D
		goto b
	}
	aB = m.G1
	Fn3495(m)
	a = m.M
	Fn3396(m, aB+37302, g, aB+2957)
	a = m.M
	h = D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3409(m, l0)
	a = m.M
	aC = h
s:
	m.G0 = e + 16
	return aC
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 99089
		aF = m.G43
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+10711, e)
		a = m.M
		g = 182
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = m.G11
	if F == aI {
		goto u
	}
	aJ = m.G13
	if F != aJ {
		goto v
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		H = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	H = 0
w:
	b = i
	t = H
	J = 0
x:
	f = J
y:
	if t != 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto A
	}
	if K <= f {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		w = u
		O = L
		goto g
	}
	x = u
h:
	W = x
	X = f + 1
B:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	if r == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	aa = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[52])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, y, aS)
	a = m.M
	if k == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
i:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G32
	if aW == aX {
		goto D
	}
	l = d
	ai = -2147483647
	j = 0
	aj = e + 12
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	c = Fn3393(m, l, aj, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	ao = 181
	if c == 0 {
		B = ao
		C = b
		goto f
	}
	aZ = m.G26
	if c == aZ {
		goto k
	}
	a0 = m.G14
	if c == a0 {
		goto k
	}
	a1 = m.G5
	if c != a1 {
		goto F
	}
k:
	a2 = m.G26
	aq = base.B2i32(c == a2)
G:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if aq != 0 {
		f = X
		goto y
	}
	a3 = m.G14
	at = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < at {
		goto H
	}
	a4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a4))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G14
	if 1073741823 < au {
		h = a5
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	a6 = m.G14
	if av != 0 {
		h = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G14
	h = a7
	goto b
m:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if n == 0 {
		g = o
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		g = o
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	goto a
f:
	n = 0
	o = B
	s = C
	goto m
o:
	B = 182
	C = aw
	goto f
v:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		g = 182
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	if I == 0 {
		aw = q
		goto o
	}
	b = q
	t = I
	J = -1
	goto x
p:
	B = 181
	C = b
	goto f
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto b
	}
	V = m.G26
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto b
z:
	P = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = P
		X = f
		goto B
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn3420(m, Q, aP)
	a = m.M
	if aQ == 0 {
		aw = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto h
A:
	if K <= f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto h
	}
	w = v
	O = N
	goto g
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ac, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn3399(m, y)
	a = m.M
	if ad == 0 {
		goto p
	}
	d = ad
	goto i
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
J:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = z
	ai = 2
	j = A
	aj = e + 8
	goto E
F:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ap < 0 {
		n = c
		o = ao
		s = b
		goto m
	}
	aq = ap
	goto G
}
func Fn5049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, e, aA, o, h, A, aB, aC, aD, B, aE, aF, C, D, p, aG int32
	var E, b, s, F, f, aH, aI, G, aJ, t, H, u, I, v, J, w int32
	var K, L, aK, aL, aM, N, O, P, Q, R, S, T, q, U, V, W int32
	var aN, x, aO, j, X, Y, aP, aQ, aR, Z, d, aS, aT, y, z, aa int32
	var ab, ac, ad, k, ae, i, af, aU, ag, c, ah, ai, aj, ak, aV, aW int32
	var aX, aY, al, am, an, ao, aZ, ap, a0, aq, a1, ar, a2, a3, l, n int32
	var r, as, at, au, av, a4, aw, ax, g, ay int32
	_ = aD
	az = m.G0
	e = az - 16
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aA != 0 {
		ay = 0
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
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 99089
	aB = m.G43
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, A+10711, e)
	a = m.M
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a4 != 0 {
		goto s
	}
	g = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	ay = g
q:
	m.G0 = e + 16
	return ay
r:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = m.G11
	if B == aE {
		goto t
	}
	aF = m.G13
	if B != aF {
		goto u
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		D = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = 0
v:
	b = h
	s = D
	F = 0
w:
	f = F
x:
	if s != 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH != aI {
		goto z
	}
	if G <= f {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aJ+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		v = t
		J = H
		goto g
	}
	w = t
h:
	S = w
	T = f + 1
A:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	if q == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[57])))
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[58])))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aN, x, aO)
	a = m.M
	if j == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	d = j
i:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G32
	if aS == aT {
		goto C
	}
	k = d
	ae = -2147483647
	i = 0
	af = e + 12
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	ag = 0
	c = Fn4655(m, k, af, ae, ag)
	a = m.M
	if i == ag {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if c == 0 {
		l = b
		goto c
	}
	aV = m.G26
	if c == aV {
		goto k
	}
	aW = m.G14
	if c == aW {
		goto k
	}
	aX = m.G5
	if c != aX {
		goto E
	}
k:
	aY = m.G26
	am = base.B2i32(c == aY)
F:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if am == 0 {
		f = T
		goto x
	}
	aZ = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ap {
		goto G
	}
	a0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a0))) = ap + 1
G:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = m.G26
	if 1073741823 < aq {
		g = a1
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a2 = m.G26
	if ar != 0 {
		g = a2
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a3 = m.G26
	g = a3
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if n == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
c:
	n = 0
	r = l
	goto m
u:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	if E == 0 {
		l = p
		goto c
	}
	b = p
	s = E
	F = -1
	goto w
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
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
y:
	K = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		S = K
		T = f
		goto A
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto d
	}
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = Fn4694(m, L, aL)
	a = m.M
	if aM == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto h
z:
	if G <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto h
	}
	v = u
	J = I
	goto g
B:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto H
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, Y, aQ)
	a = m.M
	if aR == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	Z = Fn4666(m, x)
	a = m.M
	if Z == 0 {
		l = b
		goto c
	}
	d = Z
	goto i
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
I:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	ae = 2
	i = z
	af = e + 8
	goto D
E:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		n = c
		r = b
		goto m
	}
	am = al
	goto F
s:
	aw = 0
	Fn4949(m, aw)
	a = m.M
	ax = m.G1
	Fn4659(m, ax+37302, 1505, ax+1823)
	a = m.M
	g = aw
	goto b
}
func Fn5877(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[63])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[64])))
	S = m.G26
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[66])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[67])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[69])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[71])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[72])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[74])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[75])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[76])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[77])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[79])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[80])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[83])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[84])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[86])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[87])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[88])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn5882(m, l+88296, 734, l+1538)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5879(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[90])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[62])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[63])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[65])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[66])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[68])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[69])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[70])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[71])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[72])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[73])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[74])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[75])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[76])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[77])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[79])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[80])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[81])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[82])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[83])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[84])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[85])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[86])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[87])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[88])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[89])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5882(m, n+88296, 1386, n+1538)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5880(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, h, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	h = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[62])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[63])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[66])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[67])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[69])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[71])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[72])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[74])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[75])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[76])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[77])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[79])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[80])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[83])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[84])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[86])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[87])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[88])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5882(m, n+88296, 1731, n+1538)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5881(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, h, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	h = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[62])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[63])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	Y = m.Env.PyDict_SetItem(m, b, V, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[66])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[67])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[69])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[71])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[72])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[74])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[75])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[76])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[77])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[79])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[80])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[83])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[84])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[86])))
	bF = m.G5
	bG = m.Env.PyDict_SetItem(m, b, bE, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[87])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[88])))
	bO = m.G26
	bP = m.Env.PyDict_SetItem(m, b, bN, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89])))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	bU = m.Env.PyDict_SetItem(m, b, bR, bT)
	a = m.M
	if bU < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5882(m, n+88296, 2061, n+1538)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5973(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, h, i, j int32
	var k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[101])))
	W = m.G26
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[106])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[107])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[109])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[110])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[111])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[112])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[113])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[114])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[115])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[116])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[117])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[118])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[119])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[121])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[122])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[123])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[124])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[125])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[126])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn5981(m, l+88390, 324, l+1665)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5976(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[100])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[106])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[107])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[109])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[110])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[111])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[112])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[113])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[114])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[115])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[116])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[117])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[118])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[119])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[121])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[122])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[123])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[124])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[125])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[126])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5981(m, n+88390, 616, n+1665)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5977(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[100])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[106])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[107])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[109])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[110])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[111])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[112])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[113])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[114])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[115])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[116])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[117])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[118])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[119])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[121])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[122])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[123])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[124])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[125])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[126])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn5981(m, n+88390, 704, n+1665)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6444(m *base.Module, l0 int32) {
	a := m.M
	var ar, as, at, au, av, aw, ax, b, y, z, c, A, B, d, C, D int32
	var e, E, F, f, G, H, g, I, J, h, K, L, i, N, O, j int32
	var P, Q, k, R, S, l, T, U, n, V, W, o, X, Y, p, Z int32
	var aa, q, ab, ac, r, ad, ae, s, af, ag, t, ah, ai, u, aj, ak int32
	var v, al, am, w, an, ao, ay, ap, x, az, aq, aA int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+196))
	if as == 0 {
		goto a
	}
	at = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if at != 0 {
		goto a
	}
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if aw != au+3426 {
		goto a
	}
	ax = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ax != 0 {
		goto w
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	ay = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[130])))
	if 7 < x {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if az != 92 {
		goto x
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[130]))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(aq+965924+x<<2)+uint32(_consts[131]))) = l0
	return
w:
	return
x:
	aA = *(*int32)(unsafe.Add(a, uint32(ap)+160))
	m.T0[aA].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto w
}
func Fn6451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, b int32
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
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if aA == 0 {
		goto M
	}
	aB = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aA, l2)
	a = m.M
	if aB != 0 {
		b = aB
		goto a
	}
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aC == 0 {
		goto N
	}
	aD = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aC, l2)
	a = m.M
	if aD != 0 {
		b = aD
		goto a
	}
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aE == 0 {
		goto O
	}
	aF = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aE, l2)
	a = m.M
	if aF != 0 {
		b = aF
		goto a
	}
O:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aG == 0 {
		goto P
	}
	aH = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aG, l2)
	a = m.M
	if aH != 0 {
		b = aH
		goto a
	}
P:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aI == 0 {
		goto Q
	}
	aJ = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aI, l2)
	a = m.M
	if aJ != 0 {
		b = aJ
		goto a
	}
Q:
	b = 0
a:
	return b
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, t, u, A, v, ak, al, g, n, am, an, ao, o int32
	var B, c, ap, C, aq, D, ar, p, as, at, au, E, F, av, h, G int32
	var H, aw, ax, q, ay, I, az, aA, d, J, aB, K, aC, L, aD, aE int32
	var i, N, O, P, Q, aF, aG, r, aH, s, aI, aJ, e, R, aK, S int32
	var aL, T, aM, aN, k, U, V, aO, aP, w, aQ, W, aR, aS, x, l int32
	var X, Y, Z, aa, ab, ac, ad, ae, j, f, af, ag, ah, y int32
	var aT int64
	_, _ = ao, au
	z = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aj = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == z {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 62942
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+107279, b)
	a = m.M
a:
	ah = m.G1
	Fn6255(m, ah+62913, 1758, ah+2714)
	a = m.M
	y = 0
g:
	m.G0 = b + 80
	return y
h:
	if h != 0 {
		goto o
	}
	l = 1760
c:
	X = 0
	Y = l
p:
	Z = 0
	aa = X
	ab = Y
q:
	Fn6160(m, Z)
	a = m.M
	Fn6160(m, aa)
	a = m.M
	ac = m.G1
	Fn6255(m, ac+62913, ab, ac+2714)
	a = m.M
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == ad {
		y = 0
		goto g
	}
	j = ad
	f = ae
b:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	y = j
	goto g
r:
	av = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	h = av
	goto h
s:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	ap = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[133])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if D == 0 {
		goto r
	}
	ar = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	h = ar
	goto h
e:
	if l2 != 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto d
f:
	v = 0
	ak = m.G1
	al = Fn6687(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, ak+62942, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < v {
		goto s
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 62942
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+107279, b+32)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if h == aw {
		goto v
	}
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[133])))
	if q == 0 {
		goto w
	}
	az = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	d = az
x:
	J = 1761
	if d == 0 {
		l = J
		goto c
	}
	aB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[135])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if L == 0 {
		goto y
	}
	aD = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	i = aD
z:
	if i != 0 {
		goto A
	}
	Z = d
	aa = 0
	ab = J
	goto q
v:
	aQ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[134])))
	if q == 0 {
		goto B
	}
	aR = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	x = aR
C:
	if x != 0 {
		j = x
		f = c
		goto b
	}
	l = 1764
	goto c
w:
	aA = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	d = aA
	goto x
y:
	aE = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	i = aE
	goto z
A:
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
	aF = m.G5
	aG = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if i == aF {
		goto D
	}
	if s == 0 {
		goto E
	}
	aI = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = aI
F:
	R = 1762
	if e == 0 {
		l = R
		goto c
	}
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[135])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto G
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	k = aM
H:
	if k == 0 {
		X = e
		Y = R
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		j = k
		f = c
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		j = k
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = k
	f = c
	goto b
D:
	if s == 0 {
		goto I
	}
	aO = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	w = aO
J:
	if w != 0 {
		j = w
		f = c
		goto b
	}
	l = 1763
	goto c
E:
	aJ = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = aJ
	goto F
G:
	aN = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	k = aN
	goto H
I:
	aP = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	w = aP
	goto J
B:
	aS = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	x = aS
	goto C
}
func Fn6890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, al, b, am, s, t, B, u, an, ao, f, o, ap, aq, ar, p int32
	var C, d, as, at, au, D, av, E, aw, q, ax, ay, az, F, G, aA int32
	var g, H, I, J, aB, aC, aD, v, K, aE, w, aF, j, L, N, aG int32
	var aH, aI, O, c, aJ, P, aK, Q, aL, aM, h, aN, aO, x, y, R int32
	var S, T, U, i, k, V, W, X, Y, Z, aa, ab, ac, ad, ae, z int32
	var af, ag, e, ah, l, r, ai, aj, ak, n int32
	var aP int64
	_, _ = ar, az
	A = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	am = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == A {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+107279, b)
	a = m.M
b:
	ak = m.G1
	Fn6255(m, ak+371, 2304, ak+2714)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		n = l
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		n = l
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = l
	goto c
a:
	ah = m.G1
	Fn6255(m, ah+371, e, ah+2714)
	a = m.M
	l = 0
	goto h
i:
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aE, w, aF)
	a = m.M
	if j == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	c = j
j:
	aJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[139])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if Q == 0 {
		goto t
	}
	aL = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	h = aL
u:
	if h == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G32
	if aN == aO {
		goto w
	}
	i = 0
	k = c
	V = b + 60
	W = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	X = 0
	Y = Fn6235(m, k, V, W, X)
	a = m.M
	if i == X {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if Y != 0 {
		l = Y
		goto h
	}
	e = 2306
	goto a
m:
	H = 2305
	if g == 0 {
		e = H
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto n
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aB = m.G5
	if g != aB {
		goto i
	}
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	v = 0
	Fn6291(m, aD, v, v, v)
	a = m.M
	e = H
	goto a
y:
	aA = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	g = aA
	goto m
z:
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[136])))
	if at == 0 {
		goto i
	}
	au = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[139])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if E == 0 {
		goto y
	}
	aw = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	g = aw
	goto m
f:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto e
g:
	u = 0
	an = m.G1
	ao = Fn6687(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, an+408, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < u {
		goto z
	}
	if l2 != 0 {
		d = f
		goto e
	}
	if f != 0 {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+107279, b+32)
	a = m.M
	goto b
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto g
s:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto o
	}
	aG = m.G20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, N, aH)
	a = m.M
	if aI != 0 {
		goto C
	}
	e = 2306
	goto a
o:
	O = Fn6258(m, w)
	a = m.M
	if O != 0 {
		c = O
		goto j
	}
	e = 2306
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
t:
	aM = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	h = aM
	goto u
v:
	z = 2306
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		e = z
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = z
	goto a
w:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	i = y
	k = x
	V = b + 56
	W = 2
	goto x
}
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Y, b, Z, q, r, v, s, aa, ab, e, k, ac, ad, ae, l int32
	var w, c, i, d, x, af, ag, ah, n, ai, aj, ak, y, z, A, B int32
	var C, al, am, an, D, E, ao, ap, aq, F, G, ar, as, at, H, I int32
	var au, av, aw, ax, f, J, ay, az, o, K, L, N, O, P, Q, R int32
	var S, g, T, U, j, V, aA, t, p, W, X, h int32
	var aB int64
	_, _, _, _, _, _, _ = ae, ah, ak, an, aq, at, aw
	u = 0
	Y = m.G0
	b = Y - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	Z = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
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
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 107899
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+107279, b+80)
	a = m.M
a:
	X = m.G1
	Fn6255(m, X+38372, 3389, X+2714)
	a = m.M
	h = 0
b:
	m.G0 = b + 176
	return h
h:
	if 1073741823 < t {
		h = p
		goto b
	}
	W = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
c:
	V = m.G1
	Fn6255(m, V+38372, j, V+2714)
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
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if B != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 57578
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, C+68239, b+16)
	a = m.M
	g = 3391
d:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		j = g
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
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
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if d != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59937
	af = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, x+68239, b)
	a = m.M
	j = 3390
	goto c
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto e
g:
	s = 0
	aa = m.G1
	ab = Fn6687(m, l3, l1+l2<<2, b+144, s, b+140, l2, q, aa+38454, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ab < s {
		goto r
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k + 107899
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+107279, b+112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 27853
		ao = m.G17
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, E+68239, b+32)
		a = m.M
		g = 3393
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 70737
		ar = m.G17
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, G+68239, b+48)
		a = m.M
		g = 3394
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if H == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 81655
		au = m.G17
		av = *(*int32)(unsafe.Add(a, uint32(au)))
		aw = m.Env.PyErr_Format(m, av, I+68239, b+64)
		a = m.M
		g = 3395
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	ax = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[141])))
	if f == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
u:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[142])))
	o = m.Env.PyObject_VectorcallMethod(m, az, b+144, int32(-2147483645), f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if o != 0 {
		goto v
	}
	j = 3390
	goto c
t:
	g = 3390
	goto d
v:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(R <= 1073741823) {
		h = c
		goto b
	}
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	t = S
	p = c
	goto h
n:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aA
	p = 0
	goto h
}
func Fn8850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ar, b, d, as, at, D, au, av, aw, E, F, ax, ay, az, o int32
	var aA, G, H, I, aB, c, w, k, J, aC, aD, aE, K, aF, aG, aH int32
	var aI, x, p, L, N, aJ, aK, O, aL, aM, aN, e, P, aO, aP, h int32
	var y, Q, R, S, aQ, aR, aS, aT, aU, aV, aW, aX, T, U, aY, g int32
	var V, W, X, Y, Z, l, aZ, aa, ab, z, a0, ac, a1, a2, n, a3 int32
	var ad, ae, af, ag, ah, q, ai, aj, a4, a5, a6, a7, a8, r, i, j int32
	var s, t, ak, al, f, u, am, an, A, a9, ao, v, B int32
	var ba, bb, ap, aq int64
	var bc float64
	_, _, _ = az, aN, a8
	C = 0
	ar = m.G0
	b = ar - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto s
	case 1:
		goto t
	default:
		B = C
	}
j:
	m.G0 = b + 48
	return B
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8688(m, l0)
	a = m.M
	B = v
	goto j
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	A = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == A {
		v = A
		goto d
	}
	ao = m.G1
	Fn8855(m)
	a = m.M
	Fn8677(m, ao+37302, f, ao+1614)
	a = m.M
	v = A
	goto d
k:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		f = s
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = s
	goto a
b:
	if j == 0 {
		f = i
		goto a
	}
	s = i
	t = j
	goto k
e:
	i = 564
	j = r
	goto b
l:
	k = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 0 {
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto m
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn8684(m, J, aD)
	a = m.M
	if aE != 0 {
		goto v
	}
	i = 565
	j = c
	goto b
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	if l2 == I {
		r = H
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = H
	w = aB
	goto l
s:
	at = m.G5
	if l2 == at {
		goto w
	}
	D = 564
	if l2 == 0 {
		f = D
		goto a
	}
	au = m.G1
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+38944)
	a = m.M
	f = D
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = F + 99089
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+10711, b)
		a = m.M
		f = 565
		goto a
	}
	o = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if o == 0 {
		f = 565
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if G != 0 {
		c = o
		w = G
		goto l
	}
	s = 565
	t = o
	goto k
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if z == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a0 == 0 {
		goto o
	}
	ac = 564
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = m.G5
	n = m.Env.PySlice_New(m, a1, l, a2)
	a = m.M
	if n == 0 {
		i = ac
		j = c
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, aa, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if ad == 0 {
		i = ac
		j = c
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ad
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		v = X
		goto d
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	v = Z
	goto d
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
u:
	K = m.G5
	if k == K {
		x = K
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = m.G27
	if aF == aG {
		x = k
		goto h
	}
	aH = Fn8845(m, b+44)
	a = m.M
	if 0 <= aH {
		goto x
	}
	i = 565
	j = c
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if p == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK != 0 {
		goto y
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 9141
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, O+68239, b+16)
	a = m.M
	r = c
	goto e
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = aI
	goto h
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G27
	aP = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[143])))
	if P != aO {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&1 == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	l = h
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g != 0 {
		l = g
		goto n
	}
	r = c
	goto e
C:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != 0 {
		goto D
	}
	U = T
E:
	aY = m.Env.PyLong_FromLong(m, U+3)
	a = m.M
	g = aY
	goto c
z:
	aV = m.G25
	if P != aV {
		goto F
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(bc, float64(3)))
	a = m.M
	g = aW
	goto c
A:
	R = y & 2
	S = int32(uint32(y) >> 3)
	if S == 1 {
		goto C
	}
	if S != 2 {
		goto G
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ap = ba<<30 | bb
	if R != 0 {
		goto H
	}
	aq = ap
I:
	aQ = m.Env.PyLong_FromLongLong(m, aq+3)
	a = m.M
	g = aQ
	goto c
G:
	aR = m.G27
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	g = aU
	goto c
H:
	aq = 0 - ap
	goto I
F:
	aX = m.Env.PyNumber_Add(m, e, h)
	a = m.M
	g = aX
	goto c
D:
	U = 0 - T
	goto E
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = m.G1
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+72199, b+32)
	a = m.M
	r = c
	goto e
}
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ah, b, ai, r, s, x, aj, ak, f, n, al, am, an, o, y int32
	var e, z, ao, t, ap, i, A, p, aq, ar, as, B, C, D, at, au int32
	var av, E, c, aw, F, ax, G, ay, az, d, aA, H, aB, I, aC, aD int32
	var g, aE, aF, u, v, J, K, L, N, j, h, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, k, q, ae, af, ag int32
	var l int32
	var aG int64
	_, _ = an, as
	w = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ai = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == w {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+107279, b)
	a = m.M
b:
	ag = m.G1
	Fn8677(m, ag+95638, 996, ag+1614)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	ad = m.G1
	Fn8677(m, ad+95638, 998, ad+1614)
	a = m.M
	k = 0
	goto i
d:
	aw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[147])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if G == 0 {
		goto r
	}
	ay = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	d = ay
s:
	if d == 0 {
		goto j
	}
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[148])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	g = aC
u:
	if g == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G32
	if aE == aF {
		goto v
	}
	j = c
	h = 0
	O = b + 68
	P = -2147483646
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	Q = Fn8663(m, j, O, P)
	a = m.M
	if h == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if Q == 0 {
		goto a
	}
	k = Q
	goto i
x:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto y
	}
	at = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, D, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	E = Fn8673(m, t)
	a = m.M
	if E == 0 {
		goto a
	}
	c = E
	goto d
z:
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	z = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, t, ap)
	a = m.M
	if i == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	c = i
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto f
h:
	aj = m.G1
	ak = Fn8778(m, l3, l1+l2<<2, b+64, b+60, l2, r, aj+95839)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak < 0 {
		goto z
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 95839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+107279, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
r:
	az = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	d = az
	goto s
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
t:
	aD = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	g = aD
	goto u
v:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = u
	h = v
	O = b + 64
	P = 3
	goto w
}
func Fn9039(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, r, av, s, t, c, u, v, aw, w, x, d, y, z, ax int32
	var A, B, e, C, D, ay, E, F, f, G, H, az, I, J, g, K int32
	var L, aA, N, O, h, P, Q, aB, R, S, i, T, U, aC, V, W int32
	var j, X, Y, aD, Z, aa, k, ab, ac, aE, ad, ae, l, af, ag, aF int32
	var ah, ai, n, aj, ak, aG, al, am, o, an, ao, aH, ap, aq, p, ar int32
	var as, aI, at, au int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
	} else {
		av = m.G5
		*(*int32)(unsafe.Add(a, uint32(av))) = r + 1
	}
	if b == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
	} else {
		aw = m.G5
		*(*int32)(unsafe.Add(a, uint32(aw))) = v + 1
	}
	if c == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
	} else {
		ax = m.G5
		*(*int32)(unsafe.Add(a, uint32(ax))) = z + 1
	}
	if d == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		ay = m.G5
		*(*int32)(unsafe.Add(a, uint32(ay))) = D + 1
	}
	if e == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
	} else {
		az = m.G5
		*(*int32)(unsafe.Add(a, uint32(az))) = H + 1
	}
	if f == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		aA = m.G5
		*(*int32)(unsafe.Add(a, uint32(aA))) = L + 1
	}
	if g == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		aB = m.G5
		*(*int32)(unsafe.Add(a, uint32(aB))) = Q + 1
	}
	if h == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		aC = m.G5
		*(*int32)(unsafe.Add(a, uint32(aC))) = U + 1
	}
	if i == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		aD = m.G5
		*(*int32)(unsafe.Add(a, uint32(aD))) = Y + 1
	}
	if j == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
	} else {
		aE = m.G5
		*(*int32)(unsafe.Add(a, uint32(aE))) = ac + 1
	}
	if k == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ae
			if ae != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
	} else {
		aF = m.G5
		*(*int32)(unsafe.Add(a, uint32(aF))) = ag + 1
	}
	if l == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ai
			if ai != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
	} else {
		aG = m.G5
		*(*int32)(unsafe.Add(a, uint32(aG))) = ak + 1
	}
	if n == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = am
			if am != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
	} else {
		aH = m.G5
		*(*int32)(unsafe.Add(a, uint32(aH))) = ao + 1
	}
	if o == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aq
			if aq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
	} else {
		aI = m.G5
		*(*int32)(unsafe.Add(a, uint32(aI))) = as + 1
	}
	if p == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = au
			if au != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9622(m *base.Module) int32 {
	a := m.M
	var J, b, o, K, p, L, q, N, O, P, Q, R, S, e, T, r int32
	var U, s, V, W, X, Y, Z, aa, f, ab, t, ac, u, v, ad, ae int32
	var af, ag, ah, g, ai, w, aj, x, ak, al, am, an, ao, ap, h, aq int32
	var y, ar, z, as, at, au, av, aw, ax, i, ay, A, az, B, aA, aB int32
	var aC, aD, aE, aF, j, aG, C, aH, D, aI, aJ, aK, aL, aM, aN, k int32
	var aO, E, aP, F, aQ, aR, aS, aT, aU, aV, l, aW, G, aX, H, aY int32
	var aZ, a0, a1, a2, a3, c, a4, n, I, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, R, U, Z, ac, ah, aj, ao, ar, aw, az, aE, aH, aM, aP, aU
	_, _ = aX, a2
	J = m.G0
	b = J - 144
	m.G0 = b
	o = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = q
		T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
		r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
		U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = s
			ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
			t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
			ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155]))) = u
				ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
				w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
				aj = m.Env.PyObject_GetOptionalAttr(m, ai, w, b+140)
				a = m.M
				x = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if x != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))) = x
					aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
					y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
					ar = m.Env.PyObject_GetOptionalAttr(m, aq, y, b+140)
					a = m.M
					z = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if z != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))) = z
						ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
						A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
						az = m.Env.PyObject_GetOptionalAttr(m, ay, A, b+140)
						a = m.M
						B = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if B != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))) = B
							aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
							C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
							aH = m.Env.PyObject_GetOptionalAttr(m, aG, C, b+140)
							a = m.M
							D = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if D != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163]))) = D
								aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
								aP = m.Env.PyObject_GetOptionalAttr(m, aO, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = F
									aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
									aX = m.Env.PyObject_GetOptionalAttr(m, aW, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										c = m.G1
										a4 = m.G11
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = a4
										n = m.G9
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = H
										I = c + 997652
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = I
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = c + 997732
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = I
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = c + 997568
										d = 0
									} else {
										aY = m.Env.PyErr_Occurred(m)
										a = m.M
										if aY != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
											aZ = m.G1
											a0 = m.G17
											a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
											a2 = m.Env.PyErr_Format(m, a1, aZ+78280, b+128)
											a = m.M
										}
										a3 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[171]))) = 0
										d = -1
									}
								} else {
									aQ = m.Env.PyErr_Occurred(m)
									a = m.M
									if aQ != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
										aR = m.G1
										aS = m.G17
										aT = *(*int32)(unsafe.Add(a, uint32(aS)))
										aU = m.Env.PyErr_Format(m, aT, aR+78280, b+112)
										a = m.M
									}
									aV = m.G1
									*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[165]))) = 0
									d = -1
								}
							} else {
								aI = m.Env.PyErr_Occurred(m)
								a = m.M
								if aI != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
									aJ = m.G1
									aK = m.G17
									aL = *(*int32)(unsafe.Add(a, uint32(aK)))
									aM = m.Env.PyErr_Format(m, aL, aJ+78280, b+96)
									a = m.M
								}
								aN = m.G1
								*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[163]))) = 0
								d = -1
							}
						} else {
							aA = m.Env.PyErr_Occurred(m)
							a = m.M
							if aA != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
								aB = m.G1
								aC = m.G17
								aD = *(*int32)(unsafe.Add(a, uint32(aC)))
								aE = m.Env.PyErr_Format(m, aD, aB+78280, b+80)
								a = m.M
							}
							aF = m.G1
							*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[161]))) = 0
							d = -1
						}
					} else {
						as = m.Env.PyErr_Occurred(m)
						a = m.M
						if as != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
							at = m.G1
							au = m.G17
							av = *(*int32)(unsafe.Add(a, uint32(au)))
							aw = m.Env.PyErr_Format(m, av, at+78280, b+64)
							a = m.M
						}
						ax = m.G1
						*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[159]))) = 0
						d = -1
					}
				} else {
					ak = m.Env.PyErr_Occurred(m)
					a = m.M
					if ak != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
						al = m.G1
						am = m.G17
						an = *(*int32)(unsafe.Add(a, uint32(am)))
						ao = m.Env.PyErr_Format(m, an, al+78280, b+48)
						a = m.M
					}
					ap = m.G1
					*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[157]))) = 0
					d = -1
				}
			} else {
				v = -1
				ad = m.Env.PyErr_Occurred(m)
				a = m.M
				if ad != 0 {
					d = v
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
					ae = m.G1
					af = m.G17
					ag = *(*int32)(unsafe.Add(a, uint32(af)))
					ah = m.Env.PyErr_Format(m, ag, ae+78280, b+32)
					a = m.M
					d = v
				}
			}
		} else {
			V = m.Env.PyErr_Occurred(m)
			a = m.M
			if V != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				W = m.G1
				X = m.G17
				Y = *(*int32)(unsafe.Add(a, uint32(X)))
				Z = m.Env.PyErr_Format(m, Y, W+78280, b+16)
				a = m.M
			}
			aa = m.G1
			*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[153]))) = 0
			d = -1
		}
	} else {
		N = m.Env.PyErr_Occurred(m)
		a = m.M
		if N != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			O = m.G1
			P = m.G17
			Q = *(*int32)(unsafe.Add(a, uint32(P)))
			R = m.Env.PyErr_Format(m, Q, O+78280, b)
			a = m.M
		}
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151]))) = 0
		d = -1
	}
	m.G0 = b + 144
	return d
}
func Fn10344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, am, b, an, s, t, A, u, ao, ap, e, o, aq, ar, as, p int32
	var B, d, at, C, au, D, av, q, aw, ax, ay, E, F, az, h, G int32
	var H, aA, I, aB, v, aC, k, J, K, aD, aE, aF, L, N, O, P int32
	var c, aG, Q, aH, R, aI, aJ, i, aK, aL, w, x, S, T, U, V int32
	var l, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, y, ag, ah, f int32
	var ai, g, r, aj, ak, al, n int32
	var aM int64
	_, _ = as, ay
	z = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	an = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == z {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 19929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+107279, b)
	a = m.M
a:
	al = m.G1
	Fn10121(m, al+19902, 1046, al+1036)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
i:
	if h != 0 {
		goto r
	}
	f = 1056
b:
	ai = m.G1
	Fn10121(m, ai+19902, f, ai+1036)
	a = m.M
	g = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		n = g
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		n = g
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		n = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = g
	goto c
s:
	az = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	h = az
	goto i
t:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	at = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[177])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if D == 0 {
		goto s
	}
	av = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	h = av
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto e
h:
	u = 0
	ao = m.G1
	ap = Fn10222(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ao+19929, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < u {
		goto t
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 19929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+107279, b+32)
	a = m.M
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aA = m.G5
	if h == aA {
		goto w
	}
	I = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[178])))
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[179])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aB, v, aC)
	a = m.M
	if k == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	c = k
k:
	aG = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[177])))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if R == 0 {
		goto y
	}
	aI = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	i = aI
z:
	if i == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G32
	if aK == aL {
		goto B
	}
	l = c
	W = b + 60
	j = 0
	X = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Y = 0
	Z = Fn10105(m, l, W, X, Y)
	a = m.M
	if j == Y {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if Z != 0 {
		g = Z
		goto d
	}
	f = 1055
	goto b
w:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		g = N
		goto d
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	g = P
	goto d
x:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, K, aE)
	a = m.M
	if aF != 0 {
		goto D
	}
	f = 1055
	goto b
n:
	L = Fn10124(m, v)
	a = m.M
	if L != 0 {
		c = L
		goto k
	}
	f = 1055
	goto b
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
y:
	aJ = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	i = aJ
	goto z
A:
	y = 1055
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		f = y
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		f = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = y
	goto b
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	l = w
	W = b + 56
	j = x
	X = 2
	goto C
}
func Fn10693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, g, o, F, p, G, al, am, q, H, r, s, t int32
	var u, I, v, J, w, an, K, L, N, x, O, ao, y, P, Q, ap int32
	var R, z, A, S, aq, T, U, B, c, d, ar, as, at, au, V, C int32
	var W, D, X, h, av, aw, ax, ay, Y, az, i, Z, aa, aA, j, ab int32
	var aB, ac, aC, aD, e, k, aE, aF, aG, ad, aH, aI, aJ, l, ae, af int32
	var n, ag, ah, ai, f int32
	var aK int64
	_, _, _ = ax, aG, aJ
	aj = m.G0
	b = aj - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 70877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, h+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ai = m.G1
	Fn10654(m, ai+70855, 10, ai+2990)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 70877
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, ad+107855, b+64)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, k+107279, b+32)
	a = m.M
	goto a
n:
	e = c + 2
	goto b
o:
	e = c + 3
	goto b
c:
	ay = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Y {
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = Y + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aA = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		f = aA
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = m.G5
	if 1073741823 < ab {
		f = aB
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	aC = m.G5
	if ac != 0 {
		f = aC
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aD = m.G5
	f = aD
	goto e
q:
	if N != -1 {
		goto m
	}
	goto a
h:
	if l2 != 2 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto c
i:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if am&4 == 0 {
		goto t
	}
	q = l2 << 2
	H = l1 + q
	r = b + 80 + q
	s = 0
u:
	t = s << 2
	u = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto v
	}
	v = r + 4
	J = I
	w = b + 96 + q
w:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an == u {
		goto x
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 0 {
		v = v + K
		J = L
		w = w + K
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = Fn10694(m, u, b+80, r, b+108)
	a = m.M
	if N != 1 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(H+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b+96+ao<<2))) = x
z:
	Q = s + 1
	if Q != g {
		s = Q
		goto u
	}
A:
	if 1 < l2 {
		goto c
	}
	R = (2 - l2) & 3
	if R == 0 {
		B = l2
		goto B
	}
	z = l2
	A = b + 96 + l2<<2
	S = R
C:
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if aq == 0 {
		e = z
		goto b
	}
	T = z + 1
	U = S + -1
	if U != 0 {
		z = T
		A = A + 4
		S = U
		goto C
	}
	B = T
B:
	if uint32(l2+1) < 3 {
		goto c
	}
	c = B
	d = b + 96 + B<<2
D:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar == 0 {
		e = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if as != 0 {
		goto E
	}
	e = c + 1
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	goto i
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	goto j
t:
	ap = Fn10695(m, l3, b+80, b+96, l2, g)
	a = m.M
	if ap < 0 {
		goto a
	}
	goto A
x:
	y = *(*int32)(unsafe.Add(a, uint32(H+t)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	goto z
E:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if au == 0 {
		goto o
	}
	V = c + 4
	if V != 2 {
		c = V
		d = d + 16
		goto D
	}
	goto c
	goto c
}
func Fn11063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ah, b, F, g, G, q, H, r, I, s, J, t, ai, aj, u int32
	var K, v, L, w, N, h, ak, al, am, x, an, ao, O, P, y, z int32
	var ap, A, B, c, d, aq, ar, as, at, Q, C, au, av, aw, ax, e int32
	var D, R, S, T, i, U, V, j, W, X, k, Y, Z, f, l, ay int32
	var az, aA, n, aa, ab, o, ac, ad, p, ae, af, ag int32
	var aB, aC int64
	_, _ = am, aA
	E = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	if l3 == E {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 89493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, h+107279, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ag = m.G1
	Fn10833(m, ag+89421, 304, ag+3421)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 89493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29282
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+107279, b+32)
	a = m.M
	goto c
r:
	f = d + 2
	goto a
s:
	f = d + 3
	goto a
t:
	f = l2 + z
	goto a
b:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	aw = m.G4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	e = Fn10825(m, ax, b+68, -2147483647, C)
	a = m.M
	if e == C {
		goto h
	}
	D = 0
	Fn10867(m, e, D, D, D)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	T = m.G1
	Fn10833(m, T+89421, 305, T+3421)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
n:
	O = 3
	P = l2 & O
	if P == O {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap == 0 {
		goto t
	}
	A = z + 1
	if P^A != 3 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		f = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ar != 0 {
		goto x
	}
	f = d + 1
	goto a
o:
	x = 0
	an = m.G1
	ao = Fn11022(m, l3, G, b+64, x, b+80, l2, g, an+89493, x)
	a = m.M
	if ao < x {
		goto c
	}
	goto n
k:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ai = m.G1
	aj = Fn11022(m, l3, G, b+64, t, b+80, l2, g, ai+89493, t)
	a = m.M
	if aj < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto l
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto m
x:
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at == 0 {
		goto s
	}
	Q = d + 4
	if Q != 3 {
		c = c + 16
		d = Q
		goto w
	}
	goto b
	goto b
}
func Fn11072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, am, b, an, w, x, B, y, ao, ap, g, q, aq, ar, as, r int32
	var C, c, at, D, au, E, av, s, aw, ax, ay, F, G, az, d, j int32
	var aA, H, aB, I, aC, aD, h, J, K, L, aE, t, aF, aG, aH, N int32
	var e, O, P, aI, aJ, Q, R, i, aK, u, aL, aM, aN, S, f, T int32
	var U, V, aO, aP, W, aQ, aR, z, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, k, l, n, ai, o, v, aj, ak, al, p int32
	var aS int64
	_, _ = as, ay
	A = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	an = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == A {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, s+107279, b)
	a = m.M
a:
	al = m.G1
	Fn10833(m, al+90643, 333, al+3421)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[187])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto r
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	h = aC
s:
	if h != 0 {
		goto t
	}
	J = 0
	k = J
	l = d
	n = J
c:
	Fn10790(m, l)
	a = m.M
	Fn10790(m, n)
	a = m.M
	Fn10790(m, k)
	a = m.M
	ai = m.G1
	Fn10833(m, ai+90643, 338, ai+3421)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		p = o
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	az = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = az
	goto g
w:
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
d:
	at = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[186])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if E == 0 {
		goto v
	}
	av = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = av
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	y = 0
	ao = m.G1
	ap = Fn11022(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, ao+91234, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < y {
		goto w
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, q+107279, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aD = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	h = aD
	goto s
t:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aE = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[188])))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = m.G33
	if aG == aH {
		e = t
		goto z
	}
	N = Fn11065(m, t, aF)
	a = m.M
	if N == 0 {
		goto i
	}
	e = N
z:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G13
	if aI != aJ {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	i = c
k:
	aK = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[188])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aN = m.G33
	if aM == aN {
		f = u
		goto B
	}
	S = Fn11065(m, u, aL)
	a = m.M
	if S == 0 {
		goto l
	}
	f = S
B:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = 2
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = 25
	Z = 31
	aa = 7
	ab = Fn11066(m, b+64, 4, aQ+aR+z, X<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(z)%32))&aa|(W<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(W)>>(uint(z)%32))&aa))
	a = m.M
	if ab != 0 {
		goto C
	}
	ac = f
D:
	k = ac
	l = e
	n = 0
	goto c
i:
	ah = 0
	k = ah
	l = ah
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = ab
	goto u
A:
	R = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if R != 0 {
		i = R
		goto k
	}
	ac = 0
	goto D
}
func Fn11162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, F, am, k, G, u, H, v, I, w, an, ao, x, J, y int32
	var K, l, ap, aq, ar, z, as, at, L, A, B, N, au, O, P, C int32
	var f, g, av, aw, ax, ay, Q, az, R, aA, n, aB, S, aC, aD, c int32
	var h, aE, T, aF, U, aG, aH, d, V, W, X, D, E, Y, Z, aa int32
	var ab, o, p, ac, ad, e, q, ae, af, i, r, aI, aJ, aK, s, ag int32
	var ah, t, ai, aj, ak, j int32
	var aL int64
	_, _ = ar, aK
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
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
	G = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 71200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29282
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+107279, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ak = m.G1
	Fn10833(m, ak+71120, 1034, ak+3421)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 71200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29282
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+107279, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[193])))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if S == 0 {
		goto t
	}
	aC = m.T0[S].(func(*base.Module, int32, int32) int32)(m, n, R)
	a = m.M
	c = aC
u:
	h = 0
	if c == h {
		D = h
		E = h
		goto j
	}
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[194])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if U == 0 {
		goto v
	}
	aG = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aG
w:
	if d != 0 {
		goto x
	}
	D = 0
	E = c
j:
	Fn10790(m, E)
	a = m.M
	Fn10790(m, D)
	a = m.M
	Y = m.G1
	Fn10833(m, Y+71120, 1035, Y+3421)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		o = h
		p = Z
		goto k
	}
	e = h
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = e
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		j = e
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = e
	goto d
l:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
z:
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if au == 0 {
		i = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto z
	}
	C = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
A:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		i = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto B
	}
	i = f + 1
	goto a
o:
	z = 0
	as = m.G1
	at = Fn11022(m, l3, G, b+56, z, b+72, l2, k, as+71200, z)
	a = m.M
	if at < z {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	an = m.G1
	ao = Fn11022(m, l3, G, b+56, w, b+72, l2, k, an+71200, w)
	a = m.M
	if ao < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
B:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto A
	}
	goto e
t:
	aD = m.Env.PyObject_GetAttr(m, n, R)
	a = m.M
	c = aD
	goto u
k:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		e = o
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		e = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto g
G:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	o = X
	p = n
	goto k
v:
	aH = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aH
	goto w
x:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	X = m.Env.PyNumber_TrueDivide(m, d, aA)
	a = m.M
	if X != 0 {
		goto G
	}
	D = d
	E = 0
	goto j
}
func Fn11643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, B, as, u, v, C, w, D, at, au, E, av, F, aw, G int32
	var x, ax, k, ay, az, aA, l, H, I, n, J, y, z, K, aB, L int32
	var aC, N, f, O, o, A, P, aD, Q, R, c, aE, g, aF, S, T int32
	var U, aG, aH, aI, p, V, W, X, aJ, Y, Z, aa, ab, d, ac, ad int32
	var aK, q, aL, aM, ae, aN, r, af, ag, h, ah, ai, aj, ak, al, am int32
	var e, s, an, ao, t, ap, aq, i int32
	var aO, j int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 51368
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+107279, b)
	a = m.M
b:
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
	Fn11548(m, X+51338, 5, X+1690)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		i = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		i = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn11548(m, ah+51338, 5, ah+1690)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = h
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
y:
	aK = m.G2
	q = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	r = Fn11646(m, aL, aK+6617, aM, d, ae, ae, aN)
	a = m.M
	if r == 0 {
		h = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = r
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = r
		goto l
	}
	e = r
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Y = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Y != 0 {
		d = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto h
d:
	O = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[197])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[198])))
	if P < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != 44 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[198]))) = R
	c = *(*int32)(unsafe.Add(a, uint32(Q+1031236+R<<2)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	aE = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	at = m.G1
	au = Fn11644(m, l3, l1+l2<<2, b+56, b+72, l2, u, at+51368)
	a = m.M
	if au < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto A
	}
	av = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < F {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = F + 1
B:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 51368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, k+107279, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aB = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < L {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = L + 1
F:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	f = N
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	S = g + 8549
	goto s
t:
	T = 1
	goto u
v:
	U = g + 107899
	goto w
}
func Fn12193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, w, x, A, an, ao, g, q, ap, aq, ar, r, B int32
	var c, as, C, at, D, au, s, av, aw, ax, E, F, ay, d, j, az int32
	var G, aA, H, aB, aC, h, I, J, K, aD, t, aE, aF, aG, L, e int32
	var N, O, aH, aI, P, Q, i, aJ, u, aK, aL, aM, R, f, S, T int32
	var U, aN, aO, V, aP, aQ, y, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, k, l, n, ah, o, v, ai, aj, ak, p int32
	var aR int64
	_, _ = ar, ax
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+107279, b)
	a = m.M
a:
	ak = m.G1
	Fn11890(m, ak+90683, 598, ak+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[205])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto r
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	I = 0
	k = I
	l = d
	n = I
c:
	Fn11849(m, l)
	a = m.M
	Fn11849(m, n)
	a = m.M
	Fn11849(m, k)
	a = m.M
	ah = m.G1
	Fn11890(m, ah+90683, 599, ah+1278)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		p = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	ay = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ay
	goto g
w:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[204])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if D == 0 {
		goto v
	}
	au = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = au
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	an = m.G1
	ao = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+91234)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto w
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+107279, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aC = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	h = aC
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aD = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[206])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G33
	if aF == aG {
		e = t
		goto z
	}
	L = Fn12077(m, t, aE)
	a = m.M
	if L == 0 {
		goto i
	}
	e = L
z:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G33
	if aH != aI {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
k:
	aJ = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[206])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G33
	if aL == aM {
		f = u
		goto B
	}
	R = Fn12077(m, u, aK)
	a = m.M
	if R == 0 {
		goto l
	}
	f = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn12120(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
D:
	k = ab
	l = e
	n = 0
	goto c
i:
	ag = 0
	k = ag
	l = ag
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = aa
	goto u
A:
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	ab = 0
	goto D
}
func Fn12200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, w, x, A, an, ao, g, q, ap, aq, ar, r, B int32
	var c, as, C, at, D, au, s, av, aw, ax, E, F, ay, d, j, az int32
	var G, aA, H, aB, aC, h, I, J, K, aD, t, aE, aF, aG, L, e int32
	var N, O, aH, aI, P, Q, i, aJ, u, aK, aL, aM, R, f, S, T int32
	var U, aN, aO, V, aP, aQ, y, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, k, l, n, ah, o, v, ai, aj, ak, p int32
	var aR int64
	_, _ = ar, ax
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+107279, b)
	a = m.M
a:
	ak = m.G1
	Fn11890(m, ak+90943, 671, ak+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[205])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto r
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	I = 0
	k = I
	l = d
	n = I
c:
	Fn11849(m, l)
	a = m.M
	Fn11849(m, n)
	a = m.M
	Fn11849(m, k)
	a = m.M
	ah = m.G1
	Fn11890(m, ah+90943, 672, ah+1278)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		p = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	ay = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ay
	goto g
w:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[204])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if D == 0 {
		goto v
	}
	au = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = au
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	an = m.G1
	ao = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+91234)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto w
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 91234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+107279, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aC = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	h = aC
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aD = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[206])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G33
	if aF == aG {
		e = t
		goto z
	}
	L = Fn12077(m, t, aE)
	a = m.M
	if L == 0 {
		goto i
	}
	e = L
z:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G33
	if aH != aI {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
k:
	aJ = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[206])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G33
	if aL == aM {
		f = u
		goto B
	}
	R = Fn12077(m, u, aK)
	a = m.M
	if R == 0 {
		goto l
	}
	f = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn12120(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
D:
	k = ab
	l = e
	n = 0
	goto c
i:
	ag = 0
	k = ag
	l = ag
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = aa
	goto u
A:
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	ab = 0
	goto D
}
func Fn12271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, t, u, A, ak, al, e, o, am, an, ao, p, B int32
	var d, C, ap, v, aq, h, D, q, ar, as, at, E, F, G, au, av int32
	var aw, H, c, w, ax, I, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, r, J, f, aJ, aK, i, j, K, L, N, O, P, Q, aL, aM int32
	var x, y, R, S, T, U, V, k, g, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, l, s, af, ag, ah, n int32
	var aN int64
	_, _ = ao, at
	z = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aj = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == z {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 78234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+107279, b)
	a = m.M
b:
	ah = m.G1
	Fn11890(m, ah+78212, 1402, ah+1278)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		n = l
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		n = l
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
a:
	ae = m.G1
	Fn11890(m, ae+78212, 1410, ae+1278)
	a = m.M
	l = 0
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G33
	if w != ax {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		f = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	f = d
j:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[211])))
	i = m.Env.PyUnicode_Concat(m, aK, f)
	a = m.M
	if i != 0 {
		goto t
	}
	j = f
u:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
v:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto w
	}
	au = m.G20
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, G, av)
	a = m.M
	if aw == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	H = Fn11897(m, v)
	a = m.M
	if H == 0 {
		goto a
	}
	c = H
	goto d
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
e:
	C = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[209])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ap, v, aq)
	a = m.M
	if h == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto e
h:
	ak = m.G1
	al = Fn12076(m, l3, l1+l2<<2, b+56, b+52, l2, t, ak+78234)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto x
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 78234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+107279, b+32)
	a = m.M
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
t:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G32
	if aL == aM {
		goto A
	}
	V = b + 60
	k = c
	g = 0
	W = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	X = Fn11883(m, k, V, W)
	a = m.M
	if g == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if X != 0 {
		l = X
		goto i
	}
	goto a
s:
	ay = m.G27
	if w != ay {
		goto C
	}
	az = m.G27
	aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aB
o:
	J = 0
	if r == J {
		j = J
		goto u
	}
	f = r
	goto j
C:
	aC = m.G25
	if w == aC {
		aD = m.G25
		aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
		aF = m.T0[aE].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aF
		goto o
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[206])))
	aI = m.Env.PyObject_Format(m, d, aH)
	a = m.M
	r = aI
	goto o
A:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	V = b + 56
	k = x
	g = y
	W = 2
	goto B
}
func Fn12282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, v, w, z, af, ag, h, q, ah, ai, aj, r, A int32
	var e, ak, B, al, C, am, s, an, ao, ap, D, E, aq, d, k, ar int32
	var F, as, G, at, au, av, aw, H, ax, ay, az, I, J, c, K, L int32
	var aA, aB, aC, aD, N, O, P, i, Q, aE, R, aF, S, aG, aH, f int32
	var T, aI, U, aJ, V, aK, aL, g, W, X, l, x, j, n, o, Y int32
	var Z, t, u, aa, ab, ac, p int32
	var aM int64
	var aN float64
	_, _ = aj, ap
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 79122
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, s+107279, b)
	a = m.M
b:
	ac = m.G1
	Fn11890(m, ac+79098, 1479, ac+1278)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	k = 0
	if d == k {
		n = k
		o = k
		goto d
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[213])))
	as = m.G26
	if d == F {
		c = as
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G27
	if G != at {
		goto q
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	av = m.G14
	aw = m.G26
	if au&1 != 0 {
		goto r
	}
	H = av
s:
	c = H
e:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G26
	if c == aA {
		goto k
	}
	aB = m.G14
	if c == aB {
		goto k
	}
	aC = m.G5
	if c != aC {
		goto t
	}
k:
	aD = m.G26
	P = base.B2i32(c == aD)
u:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == 0 {
		goto v
	}
	if 1073741823 < i {
		goto l
	}
	Q = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[214])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto w
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	f = aG
x:
	T = 0
	if f != 0 {
		goto y
	}
	n = T
	o = T
d:
	Fn11849(m, o)
	a = m.M
	Fn11849(m, n)
	a = m.M
	Y = m.G1
	Fn11890(m, Y+79098, 1481, Y+1278)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		p = k
		goto c
	}
	t = Z
	u = k
z:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		p = u
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		p = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = u
	goto c
A:
	aq = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	d = aq
	goto i
B:
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[212])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto A
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto f
h:
	af = m.G1
	ag = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+79122)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto B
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 79122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+107279, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
q:
	ax = m.G25
	if G != ax {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ay = m.G14
	az = m.G26
	if base.F64_eq(aN, float64(0)) != 0 {
		goto F
	}
	I = ay
G:
	c = I
	goto e
r:
	H = aw
	goto s
E:
	J = m.Env.PyObject_RichCompare(m, d, F, int32(2))
	a = m.M
	if J != 0 {
		c = J
		goto e
	}
	n = 0
	o = d
	goto d
F:
	I = az
	goto G
t:
	N = 0
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < N {
		n = c
		o = N
		goto d
	}
	P = O
	goto u
a:
	t = e
	u = j
	goto z
m:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = x
	goto a
y:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[215])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto H
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	g = aK
I:
	if g != 0 {
		goto J
	}
	n = f
	o = 0
	goto d
v:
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
		x = c
		goto m
	}
	j = c
	goto a
w:
	aH = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	f = aH
	goto x
H:
	aL = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	g = aL
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		j = g
		goto a
	}
	x = g
	goto m
}
func Fn12336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, v, w, z, af, ag, h, q, ah, ai, aj, r, A int32
	var e, ak, B, al, C, am, s, an, ao, ap, D, E, aq, d, k, ar int32
	var F, as, G, at, au, av, aw, H, ax, ay, az, I, J, c, K, L int32
	var aA, aB, aC, aD, N, O, P, i, Q, aE, R, aF, S, aG, aH, f int32
	var T, aI, U, aJ, V, aK, aL, g, W, X, l, x, j, n, o, Y int32
	var Z, t, u, aa, ab, ac, p int32
	var aM int64
	var aN float64
	_, _ = aj, ap
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 79122
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, s+107279, b)
	a = m.M
b:
	ac = m.G1
	Fn11890(m, ac+79059, 2273, ac+1278)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	k = 0
	if d == k {
		n = k
		o = k
		goto d
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[213])))
	as = m.G26
	if d == F {
		c = as
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G27
	if G != at {
		goto q
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	av = m.G14
	aw = m.G26
	if au&1 != 0 {
		goto r
	}
	H = av
s:
	c = H
e:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G26
	if c == aA {
		goto k
	}
	aB = m.G14
	if c == aB {
		goto k
	}
	aC = m.G5
	if c != aC {
		goto t
	}
k:
	aD = m.G26
	P = base.B2i32(c == aD)
u:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == 0 {
		goto v
	}
	if 1073741823 < i {
		goto l
	}
	Q = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[214])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto w
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	f = aG
x:
	T = 0
	if f != 0 {
		goto y
	}
	n = T
	o = T
d:
	Fn11849(m, o)
	a = m.M
	Fn11849(m, n)
	a = m.M
	Y = m.G1
	Fn11890(m, Y+79059, 2275, Y+1278)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		p = k
		goto c
	}
	t = Z
	u = k
z:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		p = u
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		p = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = u
	goto c
A:
	aq = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	d = aq
	goto i
B:
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[212])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto A
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto f
h:
	af = m.G1
	ag = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+79122)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto B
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 79122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+107279, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
q:
	ax = m.G25
	if G != ax {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ay = m.G14
	az = m.G26
	if base.F64_eq(aN, float64(0)) != 0 {
		goto F
	}
	I = ay
G:
	c = I
	goto e
r:
	H = aw
	goto s
E:
	J = m.Env.PyObject_RichCompare(m, d, F, int32(2))
	a = m.M
	if J != 0 {
		c = J
		goto e
	}
	n = 0
	o = d
	goto d
F:
	I = az
	goto G
t:
	N = 0
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < N {
		n = c
		o = N
		goto d
	}
	P = O
	goto u
a:
	t = e
	u = j
	goto z
m:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = x
	goto a
y:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[215])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto H
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	g = aK
I:
	if g != 0 {
		goto J
	}
	n = f
	o = 0
	goto d
v:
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
		x = c
		goto m
	}
	j = c
	goto a
w:
	aH = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	f = aH
	goto x
H:
	aL = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	g = aL
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		j = g
		goto a
	}
	x = g
	goto m
}
func Fn12400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G10
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+49510)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn12346(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn12399(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[216])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G13
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G11
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 48999
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+107804, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G13
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn12410(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G11
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn12412(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn12411(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
