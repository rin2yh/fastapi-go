//go:build !arm64 && !amd64

package p132

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p131"
	"unsafe"
)

func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, t, ar, k, H, u, I, v, J, w, K, x, L, y, as int32
	var at, z, N, A, O, B, P, C, Q, l, au, av, aw, D, ax, ay int32
	var R, S, E, T, F, az, U, V, G, c, d, aA, aB, aC, aD, W int32
	var X, e, f, g, h, n, Y, Z, aa, ab, ac, ad, ae, af, i, o int32
	var aE, aF, aG, p, ag, ah, q, ai, aj, r, ak, al, s, am, an, ao int32
	var j int32
	var ap, aH, aI int64
	_, _ = aw, aG
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	t = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106331, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ao = m.G1
	Fn277(m, ao+37107, 578, ao+2009)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 37123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29040
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+106331, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn481(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		j = n
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	R = 0
	S = (R - l2) & 3
	if S == R {
		G = l2
		goto v
	}
	E = b + 96 + l2<<2
	T = S
	F = l2
w:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if az == 0 {
		i = F
		goto a
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		E = E + 4
		T = V
		F = U
		goto w
	}
	G = U
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + G<<2
	d = G
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		i = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	D = 0
	ax = m.G1
	ay = Fn411(m, l3, H, b+64, D, b+96, l2, k, ax+37123, D)
	a = m.M
	if ay < D {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = 0
	as = m.G1
	at = Fn411(m, l3, H, b+64, y, b+96, l2, k, as+37123, y)
	a = m.M
	if at < y {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	W = 4
	X = d + W
	if X != W {
		c = c + 16
		d = X
		goto x
	}
	goto b
	goto b
}
func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, am, b, an, t, u, B, v, ao, ap, e, l, aq, ar, as, n int32
	var C, c, D, o, E, at, F, G, f, au, p, av, aw, ax, H, I int32
	var ay, J, K, L, N, O, g, P, az, i, aA, aB, aC, aD, aE, d int32
	var j, Q, R, S, T, U, aF, V, aG, W, aH, aI, h, X, Y, q int32
	var w, aJ, aK, aL, Z, aa, aM, aN, x, ab, ac, ad, ae, af, ag, ah int32
	var ai, y, aj, r, s, ak, al, k int32
	var aO, z int64
	_, _, _ = as, au, ax
	A = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	an = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == A {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 18039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106951
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+106331, b)
	a = m.M
a:
	O = m.G1
	Fn780(m, O+17954, 153, O+2244)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
h:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = s
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto c
b:
	ai = m.G1
	Fn780(m, ai+17954, 155, ai+2244)
	a = m.M
	y = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == y {
		k = y
		goto c
	}
	r = aj
	s = y
	goto h
i:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[11])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if W == 0 {
		goto s
	}
	aH = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	h = aH
t:
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	if w != aJ {
		goto v
	}
	Z = 24
w:
	aa = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if aa == 0 {
		goto k
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, X, -2147483646, 0)
	a = m.M
	x = aM
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if x == 0 {
		goto b
	}
	r = c
	s = x
	goto h
d:
	Q = m.G1
	Fn780(m, Q+34004, 155, Q+2244)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S == 0 {
		ah = j
		goto i
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
y:
	az = m.G2
	i = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	d = Fn939(m, aA, az+313, aB, g, aC, aD, aE)
	a = m.M
	if d != 0 {
		goto r
	}
	j = g
	goto d
o:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+152))
	J = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if J != 0 {
		g = J
		goto n
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		j = K
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	j = N
	goto d
z:
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	D = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if E < 1 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if at != 28 {
		goto o
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5]))) = G
	f = *(*int32)(unsafe.Add(a, uint32(F+909812+G<<2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	au = m.Env.PyObject_Init(m, f, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto n
f:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	c = n
	goto e
g:
	v = 0
	ao = m.G1
	ap = Fn927(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ao+18039, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < v {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 18039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+106331, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto g
s:
	aI = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	h = aI
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto b
	}
	ah = d
	goto i
k:
	aN = m.Env.PyObject_VectorcallDict(m, q, X, int32(-2147483646), int32(0))
	a = m.M
	x = aN
	goto x
v:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Z = aL
	goto w
}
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
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9185
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	Y = f + 7696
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
	aa = f + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, f+106331, b)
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
	Fn780(m, ad+9105, 180, ad+2244)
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
	Fn780(m, af+9105, 181, af+2244)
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
	e = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[18])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[19])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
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
	an = Fn927(m, l3, l1+l2<<2, b+56, u, b+72, l2, r, am+9185, u)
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
	j = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 9185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106951
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+106331, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[17])))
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
	Y = f + 8377
	goto t
u:
	Z = 1
	goto v
w:
	aa = f + 106951
	goto x
}
func Fn957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, E, as, w, x, F, y, G, z, at, au, H, av, k, I int32
	var A, aw, l, ax, ay, az, n, J, K, o, L, B, C, N, aA, p int32
	var O, f, P, q, D, Q, aB, R, S, c, aC, g, aD, T, U, V int32
	var aE, aF, aG, r, W, X, Y, aH, Z, aa, ab, ac, d, ad, ae, aI int32
	var h, aJ, aK, aL, aM, aN, s, af, ag, i, ah, ai, aj, ak, al, am int32
	var e, t, an, ao, u, ap, aq, j int32
	var aO, v int64
	_, _, _, _ = az, aC, aD, aG
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46057
	aD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 7696
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 29040
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, g+106331, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn780(m, Y+45980, 186, Y+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		j = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn780(m, ah+45980, 186, ah+2244)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aI = m.G2
	h = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	s = Fn939(m, aJ, aI+314, aK, d, aL, aM, aN)
	a = m.M
	if s == 0 {
		i = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = s
		goto l
	}
	e = s
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	if Q < 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != 36 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+909812+S<<2)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	aC = m.Env.PyObject_Init(m, c, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		B = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	z = 0
	at = m.G1
	au = Fn927(m, l3, l1+l2<<2, b+56, z, b+72, l2, w, at+46057, z)
	a = m.M
	if au < z {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		A = H
		goto A
	}
	av = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[17])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	A = k
A:
	if l2 != 0 {
		f = A
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		f = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106331, b+32)
	a = m.M
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto j
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if B != 0 {
		f = B
		goto d
	}
	aA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[17])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	f = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	B = o
	goto o
r:
	T = g + 8377
	goto s
t:
	U = 1
	goto u
v:
	V = g + 106951
	goto w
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
	Fn780(m, av+37055, f, av+2244)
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
	al = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[27])))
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
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[28])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[29])))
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
	m.Env.PyErr_SetString(m, aB, az+38697)
	a = m.M
	J = O
	K = u
	goto g
D:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = P + 98141
		aC = m.G43
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, P+10539, o)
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
	Fn780(m, av+37055, f, av+2244)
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
	al = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[27])))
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
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[28])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[30])))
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
	m.Env.PyErr_SetString(m, aB, az+38697)
	a = m.M
	J = O
	K = u
	goto g
D:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = P + 98141
		aC = m.G43
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, P+10539, o)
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
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, t, ar, k, H, u, I, v, J, w, K, x, L, y, as int32
	var at, z, N, A, O, B, P, C, Q, l, au, av, aw, D, ax, ay int32
	var R, S, E, T, F, az, U, V, G, c, d, aA, aB, aC, aD, W int32
	var X, e, f, g, h, n, Y, Z, aa, ab, ac, ad, ae, af, i, o int32
	var aE, aF, aG, p, ag, ah, q, ai, aj, r, ak, al, s, am, an, ao int32
	var j int32
	var ap, aH, aI int64
	_, _ = aw, aG
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	t = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 19224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106331, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ao = m.G1
	Fn780(m, ao+19197, 3143, ao+2244)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 19224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29040
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+106331, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn1175(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		j = n
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	R = 0
	S = (R - l2) & 3
	if S == R {
		G = l2
		goto v
	}
	E = b + 96 + l2<<2
	T = S
	F = l2
w:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if az == 0 {
		i = F
		goto a
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		E = E + 4
		T = V
		F = U
		goto w
	}
	G = U
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + G<<2
	d = G
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		i = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	D = 0
	ax = m.G1
	ay = Fn927(m, l3, H, b+64, D, b+96, l2, k, ax+19224, D)
	a = m.M
	if ay < D {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = 0
	as = m.G1
	at = Fn927(m, l3, H, b+64, y, b+96, l2, k, as+19224, y)
	a = m.M
	if at < y {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	W = 4
	X = d + W
	if X != W {
		c = c + 16
		d = X
		goto x
	}
	goto b
	goto b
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
	aR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106951
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+106331, b)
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
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106951
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+106331, b+32)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[37])))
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
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 63877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+106331, b)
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
	Fn1332(m, ag+63850, 329, ag+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 63877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29040
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106331, b+32)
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
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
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
	Fn1332(m, T+63850, 334, T+2799)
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
	ao = Fn1408(m, l3, F, b+64, y, b+80, l2, k, an+63877, y)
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
	aj = Fn1408(m, l3, F, b+64, u, b+80, l2, k, ai+63877, u)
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
func Fn2006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 43311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+106331, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn1914(m, ag+43278, 65, ag+2217)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 43311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+106331, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G11
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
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
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn2001(m, l3, A, b+56, b+72, l2, k, ao+43311)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	aj = m.G1
	ak = Fn2001(m, l3, A, b+56, b+72, l2, k, aj+43311)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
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
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn1893(m, c)
	a = m.M
	S = m.G1
	Fn1914(m, S+43278, 66, S+2217)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, y, ao, q, r, z, s, A, ap, aq, B, ar, C, as, D int32
	var t, at, j, au, av, aw, k, E, F, l, G, u, v, H, ax, I int32
	var ay, J, c, g, K, az, aA, L, d, aB, N, O, P, aC, aD, aE int32
	var n, Q, R, S, aF, T, aG, U, aH, e, V, W, X, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, Y, Z, aa, aQ, ab, aR, aS, ac, ad, ae, af int32
	var w, x, ag, f, h, ah, ai, o, aj, ak, p, al, am, i int32
	var aT int64
	_, _, _, _ = aw, aB, aE, aM
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	y = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	aT = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 12775
	aB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	N = d + 7696
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 1 {
		goto t
	}
	O = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	if l2 < 1 {
		goto v
	}
	P = d + 29040
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, d+106331, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	S = m.G1
	Fn2071(m, S+12749, 572, S+2406)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		i = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		i = f
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto b
h:
	ag = m.G1
	Fn2071(m, ag+12749, w, ag+2406)
	a = m.M
	f = 0
	h = x
	goto f
m:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X != 0 {
		goto y
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = m.G1
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, aJ+10588, b+32)
	a = m.M
z:
	w = 575
	x = e
	goto h
A:
	aF = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < T {
		goto n
	}
	aG = m.G5
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = U
	if U != 0 {
		goto n
	}
	aH = m.G5
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
n:
	e = L
	goto m
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
B:
	az = m.G5
	if c != az {
		e = c
		goto m
	}
	aA = m.G5
	L = m.Env.PyList_New(m, int32(0))
	a = m.M
	if L != 0 {
		goto A
	}
	w = 574
	x = aA
	goto h
i:
	switch l2 + -1 {
	case 0:
		u = 0
		goto o
	case 1:
		goto C
	default:
		goto q
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	ap = m.G1
	aq = Fn2161(m, l3, l1+l2<<2, b+72, b+88, l2, q, ap+12775)
	a = m.M
	if aq < 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B != 0 {
		t = B
		goto D
	}
	ar = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < C {
		goto E
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = C + 1
E:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	t = D
D:
	if l2 != 0 {
		c = t
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at != 0 {
		c = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 12775
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 106951
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, j+106331, b+48)
	a = m.M
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	goto k
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	if u != 0 {
		c = u
		goto c
	}
	ax = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto I
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = I + 1
I:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	c = J
	goto c
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	u = l
	goto o
r:
	N = d + 8377
	goto s
t:
	O = 1
	goto u
v:
	P = d + 106951
	goto w
y:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[47])))
	aP = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, g, aO, e)
	a = m.M
	if aP < 0 {
		goto z
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[48])))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if ab == 0 {
		goto K
	}
	aR = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, g, aa, Z)
	a = m.M
	ac = aR
L:
	if 0 <= ac {
		goto M
	}
	w = 576
	x = e
	goto h
K:
	aS = m.Env.PyObject_SetAttr(m, g, aa, Z)
	a = m.M
	ac = aS
	goto L
M:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		h = e
		goto f
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
	h = e
	goto f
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
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 38388
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 7696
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
	U = g + 29040
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+106331, b)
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
	Fn2454(m, X+38372, 32, X+1298)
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
	Fn2454(m, ah+38372, 32, ah+1298)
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
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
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
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	if P < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aD != 36 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53]))) = R
	c = *(*int32)(unsafe.Add(a, uint32(Q+925924+R<<2)+464))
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
	au = Fn2544(m, l3, l1+l2<<2, b+56, b+72, l2, u, at+38388)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 38388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106951
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, j+106331, b+32)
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
	S = g + 8377
	goto s
t:
	T = 1
	goto u
v:
	U = g + 106951
	goto w
}
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, r, s, y, t, al, am, f, l, an, ao, ap, n int32
	var z, c, A, aq, B, ar, C, as, o, at, au, av, D, E, aw, d int32
	var u, F, ax, ay, g, G, az, aA, j, H, I, J, K, L, N, aB int32
	var h, O, aC, aD, P, Q, R, S, T, U, V, e, i, W, X, Y int32
	var Z, aa, v, ab, ac, ad, ae, w, af, p, q, ag, ah, ai, k int32
	var aE int64
	_, _ = ap, av
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == x {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106951
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+106331, b)
	a = m.M
a:
	ai = m.G1
	Fn2591(m, ai+88730, 1014, ai+2886)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	u = 0
	if d != 0 {
		goto s
	}
	e = 0
	i = u
d:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if e == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto b
	}
	v = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ac = v
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab
t:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	ae = m.G1
	Fn2591(m, ae+88730, 1015, ae+2886)
	a = m.M
	w = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == w {
		k = w
		goto c
	}
	p = w
	q = af
u:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		k = p
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto c
v:
	aw = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = aw
	goto i
w:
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
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
x:
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[59])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if C == 0 {
		goto v
	}
	as = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = as
	goto i
g:
	if l2 != 1 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	c = n
	goto f
h:
	t = 0
	al = m.G1
	am = Fn2694(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, al+89497, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < t {
		goto w
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 89497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+106331, b+32)
	a = m.M
	goto a
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
A:
	ax = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ay = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[60])))
	if g == 0 {
		e = d
		i = u
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
B:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[61])))
	j = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if j == 0 {
		e = 0
		i = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[62])))
	if h == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
D:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[63])))
	P = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), h)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if P == 0 {
		goto b
	}
	p = P
	q = c
	goto u
C:
	e = 0
	i = j
	goto d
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
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 86808
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	W = d + 7696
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
	Y = d + 29040
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+106331, b)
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
	Fn2841(m, ad+84143, 17, ad+2281)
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
	Fn2841(m, an+84143, am, an+2281)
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
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[66])))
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
	aw = Fn2888(m, l3, l1+l2<<2, b+64, x, b+80, l2, u, av+86808, x)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, h+106331, b+32)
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
	W = d + 8377
	goto r
s:
	X = 1
	goto t
u:
	Y = d + 106951
	goto v
w:
	aN = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[67])))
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
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, b, aq, u, v, E, ar, as, h, w, F, x, G, i, at int32
	var H, I, au, av, aw, J, K, y, L, p, z, j, k, N, ax, O int32
	var ay, A, az, l, P, Q, aA, aB, aC, aD, aE, R, e, aF, S, aG int32
	var T, aH, aI, c, q, U, V, W, aJ, aK, r, X, B, Y, Z, aa int32
	var aL, aM, ab, aN, ac, aO, d, ad, ae, aP, aQ, af, ag, ah, C, aR int32
	var ai, aS, aT, f, g, aj, s, n, ak, al, t, am, an, ao, o int32
	var aU int64
	_ = aw
	D = 0
	ap = m.G0
	b = ap - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	aq = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	if l3 == D {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 68555
	at = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if -1 < l2 {
		goto r
	}
	H = i + 8377
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if -1 < l2 {
		goto t
	}
	I = i + 29040
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, i+106331, b)
	a = m.M
b:
	ao = m.G1
	Fn3061(m, ao+68543, 482, ao+1860)
	a = m.M
	o = 0
c:
	m.G0 = b + 32
	return o
j:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
v:
	ax = m.G5
	if k != ax {
		d = k
		goto d
	}
	O = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[70])))
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ay, A, az)
	a = m.M
	if l == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
k:
	aF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[71])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if T == 0 {
		goto x
	}
	aH = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	c = aH
y:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < q {
		goto l
	}
	U = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aK, b+24, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	B = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		Z = B
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	aL = m.G5
	if r != 0 {
		goto C
	}
	f = aL
	g = 492
a:
	aj = m.G1
	Fn3061(m, aj+68543, g, aj+1860)
	a = m.M
	s = f
	n = 0
D:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		o = n
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		o = n
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = j
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	j = p
	goto e
E:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= L {
		j = y
		goto e
	}
	p = y
	z = L
	goto g
F:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto E
	default:
		goto q
	}
i:
	ar = m.G1
	as = Fn3150(m, l3, l1+l2<<2, b+24, b+20, l2, u, ar+68555)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as < 0 {
		goto F
	}
	if h != 0 {
		k = h
		goto j
	}
	w = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if F < 1073741824 {
		p = w
		z = F
		goto g
	}
	j = w
	goto e
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	goto i
G:
	x = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if G < 1073741824 {
		p = x
		z = G
		goto g
	}
	j = x
	goto e
r:
	H = i + 7696
	goto s
t:
	I = i + 106951
	goto u
z:
	C = 492
	aR = m.G5
	if 1073741823 < q {
		f = aR
		g = C
		goto a
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	aS = m.G5
	if ai != 0 {
		f = aS
		g = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aT = m.G5
	f = aT
	g = C
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
I:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	af = m.Env.PyObject_VectorcallMethod(m, aQ, b+24, int32(-2147483647), ae)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if af == 0 {
		goto J
	}
	s = d
	n = af
	goto D
w:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto o
	}
	aA = m.G20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.G5
	aD = m.Env.PyErr_GivenExceptionMatches(m, Q, aB)
	a = m.M
	if aD != 0 {
		goto K
	}
	f = aC
	g = 492
	goto a
o:
	aE = m.G5
	R = Fn3064(m, A)
	a = m.M
	if R != 0 {
		e = R
		goto k
	}
	f = aE
	g = 492
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
x:
	aI = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	c = aI
	goto y
C:
	aM = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ab {
		d = r
		goto d
	}
	aN = m.G5
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac
	if ac != 0 {
		d = r
		goto d
	}
	aO = m.G5
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = r
	goto d
J:
	f = d
	g = 493
	goto a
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
	Fn3396(m, aB+37055, g, aB+2957)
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
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 98141
		aF = m.G43
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+10539, e)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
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
	Fn3396(m, aB+37055, g, aB+2957)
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
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 98141
		aF = m.G43
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+10539, e)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[75])))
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
	Fn3396(m, aB+37055, g, aB+2957)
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
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 98141
		aF = m.G43
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+10539, e)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[76])))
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
func Fn3533(m *base.Module) int32 {
	a := m.M
	var Y, b, n, o, p, Z, q, r, aa, s, g, ab, t, u, ac, v int32
	var w, ad, x, y, ae, z, h, af, ag, A, c, ah, ai, aj, ak, al int32
	var am, an, B, d, ao, ap, aq, ar, as, at, C, D, au, E, i, av int32
	var aw, F, G, ax, H, I, ay, J, e, az, aA, aB, K, L, aC, N int32
	var j, aD, aE, O, k, aF, aG, P, Q, aH, R, f, aI, aJ, aK, S int32
	var l, aL, aM, T, U, V, aN, aO, W, X int32
	var aP, aQ, aR int64
	Y = m.G0
	b = Y - 32
	m.G0 = b
	n = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94]))) = A
	if A == 0 {
		goto a
	}
	c = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	B = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	C = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105]))) = E
	if E == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[112]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))) = S
	if S == 0 {
		goto a
	}
	l = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[131]))) = V
	if V == 0 {
		goto a
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = m.G1
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[132]))) = W
	if W != 0 {
		X = 0
		goto b
	}
a:
	X = -1
b:
	m.G0 = b + 32
	return X
}
func Fn4460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, E, ar, v, w, F, x, G, as, at, H, au, k, I, y int32
	var av, l, aw, ax, ay, n, J, K, o, L, z, A, N, az, p, O int32
	var e, P, q, B, Q, aA, R, S, g, aB, f, aC, T, U, V, aD int32
	var aE, aF, r, W, X, Y, aG, Z, aa, ab, ac, c, ad, ae, aH, h int32
	var aI, aJ, aK, aL, aM, s, af, ag, C, ah, i, ai, D, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 79048
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = f + 7696
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = f + 29040
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+106331, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn4343(m, Y+78980, 86, Y+2051)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
h:
	ai = m.G1
	Fn4343(m, ai+78980, 86, ai+2051)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		d = D
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		d = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = D
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	s = Fn4451(m, aI, aH+2333, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = C
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		d = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto l
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[136])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[137])))
	if Q < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[137]))) = S
	g = *(*int32)(unsafe.Add(a, uint32(R+941412+S<<2)+764))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto l
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn4449(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+79048)
	a = m.M
	if at < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		y = H
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[135])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 79048
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+106331, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[135])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	T = f + 8377
	goto s
t:
	U = 1
	goto u
v:
	V = f + 106951
	goto w
}
func Fn4467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ai, b, D, i, E, s, F, t, G, u, H, aj, ak, v, I int32
	var w, J, x, K, j, al, am, an, ao, ap, L, N, y, z, aq, A int32
	var B, d, e, ar, as, at, au, O, c, P, av, aw, ax, Q, ay, az int32
	var aA, R, aB, aC, aD, S, T, U, f, k, V, W, l, X, Y, n int32
	var Z, aa, g, o, aE, aF, aG, p, ab, ac, q, ad, ae, r, af, ag int32
	var ah, h int32
	var aH, aI int64
	_, _ = an, aG
	C = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == C {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto k
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29040
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+106331, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ah = m.G1
	Fn4343(m, ah+96229, 138, ah+2051)
	a = m.M
	h = 0
e:
	m.G0 = b + 96
	return h
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 96263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29040
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+106331, b+32)
	a = m.M
	goto c
s:
	g = e + 2
	goto a
t:
	g = e + 3
	goto a
u:
	g = l2 + z
	goto a
b:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto h
	}
	P = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	aw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	ax = m.Env.PyDict_SetItem(m, c, av, aw)
	a = m.M
	if ax < 0 {
		goto n
	}
	Q = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	az = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	aA = m.Env.PyDict_SetItem(m, c, ay, az)
	a = m.M
	if aA < 0 {
		goto n
	}
	R = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	aD = m.Env.PyDict_SetItem(m, c, aB, aC)
	a = m.M
	if -1 < aD {
		f = c
		goto v
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	U = m.G1
	Fn4343(m, U+96229, 143, U+2051)
	a = m.M
	f = 0
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		h = f
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		h = f
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = f
	goto e
o:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto w
	}
	y = b + 80 + l2<<2
	z = 0
x:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if aq == 0 {
		goto u
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto x
	}
	B = l2 + A
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + B<<2
	e = B
y:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar == 0 {
		g = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if as != 0 {
		goto z
	}
	g = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn4449(m, l3, E, b+64, b+80, l2, i, ao+96263)
	a = m.M
	if ap < 0 {
		goto c
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	aj = m.G1
	ak = Fn4449(m, l3, E, b+64, b+80, l2, i, aj+96263)
	a = m.M
	if ak < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto o
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto m
z:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if au == 0 {
		goto t
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto y
	}
	goto b
	goto b
}
func Fn5003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, al, b, am, x, y, B, an, ao, f, q, ap, aq, ar, r, C int32
	var h, as, D, at, E, au, s, av, aw, ax, F, G, ay, d, i, az int32
	var H, aA, I, aB, aC, e, J, K, L, t, N, aD, O, P, j, aE int32
	var aF, Q, R, S, T, g, U, aG, k, aH, aI, aJ, aK, aL, c, V int32
	var W, X, Y, aM, aN, z, l, Z, aa, ab, u, aO, aP, ac, ad, ae int32
	var n, o, af, ag, v, w, ah, ai, aj, p int32
	var aQ, ak int64
	_, _, _, _ = ar, ax, aE, aP
	A = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	am = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == A {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 75842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+106331, b)
	a = m.M
a:
	aj = m.G1
	Fn4659(m, aj+75815, 940, aj+1823)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	i = 0
	if d == i {
		n = i
		o = i
		goto c
	}
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[153])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if I == 0 {
		goto q
	}
	aB = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	e = aB
r:
	if e != 0 {
		goto s
	}
	n = d
	o = 0
c:
	Fn4616(m, n)
	a = m.M
	Fn4616(m, o)
	a = m.M
	af = m.G1
	Fn4659(m, af+75815, 941, af+1823)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		p = i
		goto b
	}
	v = ag
	w = i
t:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		p = w
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		p = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = w
	goto b
u:
	ay = m.Env.PyObject_GetAttr(m, h, D)
	a = m.M
	d = ay
	goto h
v:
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
d:
	as = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[152])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if E == 0 {
		goto u
	}
	au = m.T0[E].(func(*base.Module, int32, int32) int32)(m, h, D)
	a = m.M
	d = au
	goto h
f:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	h = r
	goto d
g:
	an = m.G1
	ao = Fn4926(m, l3, l1+l2<<2, b+64, b+76, l2, x, an+75842)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < 0 {
		goto v
	}
	if l2 != 0 {
		h = f
		goto d
	}
	if f != 0 {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 75842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106331, b+32)
	a = m.M
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto g
q:
	aC = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	e = aC
	goto r
s:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	L = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[154])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	if N < 1 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aD != 16 {
		goto j
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[155]))) = P
	j = *(*int32)(unsafe.Add(a, uint32(O+943348+P<<2)+3680))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	aE = m.Env.PyObject_Init(m, j, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	g = j
y:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
z:
	aG = m.G2
	k = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	c = Fn4943(m, aH, aG+2555, aI, g, aJ, aK, aL)
	a = m.M
	if c == 0 {
		l = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aN)
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	if aM != z {
		Fn4676(m, c)
		a = m.M
		n = c
		o = z
		goto c
	}
	u = 0
	aO = m.G5
	aP = Fn4679(m, c, aO, b+64, u)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == u {
		n = c
		o = u
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	v = h
	w = ac
	goto t
e:
	Z = m.G1
	Fn4659(m, Z+36422, 941, Z+1823)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = 0
	o = e
	goto c
j:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+152))
	Q = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if Q != 0 {
		g = Q
		goto y
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		l = R
		goto e
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	l = T
	goto e
}
func Fn5478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aq, b, C, u, v, D, w, E, x, F, ar, as, G, at, h int32
	var H, i, au, y, av, j, I, z, A, J, B, K, aw, k, L, f int32
	var ax, N, O, ay, az, aA, c, aB, P, Q, d, aC, R, aD, aE, S int32
	var T, aF, U, aG, V, aH, aI, W, X, Y, Z, aa, ab, e, l, ac int32
	var ad, n, ae, af, o, ag, ah, ai, p, aJ, aK, aL, q, aj, ak, r int32
	var al, am, s, an, ao, ap, g int32
	var aM, aN int64
	_, _, _ = ax, aA, aL
	t = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == t {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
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
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29040
	ax = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	N = f + 7696
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto t
	}
	O = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, f+106331, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ap = m.G1
	Fn5391(m, ap+86044, 9, ap+2585)
	a = m.M
	g = 0
c:
	m.G0 = b + 96
	return g
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+106331, b+32)
	a = m.M
	goto d
a:
	aB = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[164])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	if R == 0 {
		goto v
	}
	aD = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, d, P, Q)
	a = m.M
	S = aD
w:
	T = 0
	if T <= S {
		goto x
	}
	aa = 12
y:
	ab = m.G1
	Fn5391(m, ab+86044, aa, ab+2585)
	a = m.M
	e = T
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		g = e
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		g = e
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = e
	goto c
i:
	switch l2 + -2 {
	case 0:
		z = t
		goto o
	case 1:
		goto z
	default:
		goto q
	}
j:
	ar = m.G1
	as = Fn5479(m, l3, l1+l2<<2, b+64, b+80, l2, u, ar+86808)
	a = m.M
	if as < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G != 0 {
		i = G
		goto A
	}
	at = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[163])))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	i = h
A:
	if 1 < uint32(l2) {
		c = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if au == 0 {
		ai = l2
		goto m
	}
	y = l2 + 1
	if y == 2 {
		c = i
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if av == 0 {
		ai = y
		goto m
	}
	c = i
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if z != 0 {
		c = z
		goto a
	}
	aw = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[163])))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	c = k
	goto a
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = j
	goto o
r:
	N = f + 8377
	goto s
t:
	O = 2
	goto u
v:
	aE = m.Env.PyObject_SetAttr(m, d, P, Q)
	a = m.M
	S = aE
	goto w
x:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[165])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if V == 0 {
		goto J
	}
	aH = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	W = aH
K:
	if 0 <= W {
		goto L
	}
	aa = 13
	goto y
J:
	aI = m.Env.PyObject_SetAttr(m, d, U, c)
	a = m.M
	W = aI
	goto K
L:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto n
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[167])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[172])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[173])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[174])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[175])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[176])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[177])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[178])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[179])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[180])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[181])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[182])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[183])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[184])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[185])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[186])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[187])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[188])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[189])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[190])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[191])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[192])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[193])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[194])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[195])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[196])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[197])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[198])))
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
	Fn5882(m, n+87348, 1386, n+1538)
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
func Fn5975(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, h, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var d, i, j, k, l, n int32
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
	b = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[199])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[201])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	h = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[205])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[206])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[207])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[208])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[209])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[210])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[211])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[212])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[213])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[214])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[215])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[216])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
	aQ = m.G5
	aR = m.Env.PyDict_SetItem(m, b, aP, aQ)
	a = m.M
	if aR < 0 {
		goto a
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[218])))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	aW = m.Env.PyDict_SetItem(m, b, aT, aV)
	a = m.M
	if aW < 0 {
		goto a
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[219])))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	a1 = m.Env.PyDict_SetItem(m, b, aY, a0)
	a = m.M
	if a1 < 0 {
		goto a
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	a6 = m.Env.PyDict_SetItem(m, b, a3, a5)
	a = m.M
	if a6 < 0 {
		goto a
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[221])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	bb = m.Env.PyDict_SetItem(m, b, a8, ba)
	a = m.M
	if bb < 0 {
		goto a
	}
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[222])))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+56))
	bg = m.Env.PyDict_SetItem(m, b, bd, bf)
	a = m.M
	if bg < 0 {
		goto a
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[223])))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+60))
	bl = m.Env.PyDict_SetItem(m, b, bi, bk)
	a = m.M
	if bl < 0 {
		goto a
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[224])))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	bq = m.Env.PyDict_SetItem(m, b, bn, bp)
	a = m.M
	if bq < 0 {
		goto a
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[225])))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bv = m.Env.PyDict_SetItem(m, b, bs, bu)
	a = m.M
	if bv < 0 {
		goto a
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[226])))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+72))
	bA = m.Env.PyDict_SetItem(m, b, bx, bz)
	a = m.M
	if bA < 0 {
		goto a
	}
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[227])))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	bF = m.Env.PyDict_SetItem(m, b, bC, bE)
	a = m.M
	if bF < 0 {
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[228])))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+80))
	bK = m.Env.PyDict_SetItem(m, b, bH, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[229])))
	bN = m.G5
	bO = m.Env.PyDict_SetItem(m, b, bM, bN)
	a = m.M
	if bO < 0 {
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[230])))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	bT = m.Env.PyDict_SetItem(m, b, bQ, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[231])))
	bW = m.G26
	bX = m.Env.PyDict_SetItem(m, b, bV, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[232])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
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
	Fn5981(m, n+87442, 500, n+1665)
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[199])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[205])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[206])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[207])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[208])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[209])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[210])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[211])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[212])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[213])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[214])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[215])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[216])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[217])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[218])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[219])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[220])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[221])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[222])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[223])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[224])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[225])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[226])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[227])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[228])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[229])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[230])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[231])))
	bS = m.G26
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[232])))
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
	Fn5981(m, n+87442, 616, n+1665)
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
	x = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[234])))
	if 7 < x {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if az != 92 {
		goto x
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[234]))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(aq+958820+x<<2)+uint32(_consts[235]))) = l0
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
	aP = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[236])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106951
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106331, b)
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
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[239])))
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
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[240])))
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
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[237])))
	if at == 0 {
		goto i
	}
	au = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[240])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106951
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+106331, b+32)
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
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, al, b, am, r, s, w, an, ao, h, k, ap, aq, ar, l, x int32
	var i, as, y, at, z, au, n, av, aw, ax, A, B, ay, c, az, C int32
	var aA, D, aB, aC, E, aD, F, G, f, H, I, aE, J, aF, K, aG int32
	var aH, d, o, L, aI, N, aJ, O, aK, aL, P, aM, Q, R, e, S int32
	var T, U, V, aN, aO, W, X, t, Y, Z, aa, ab, ac, aP, aQ, aR int32
	var g, ad, ae, af, ag, u, ah, p, q, ai, aj, ak, j int32
	var aS int64
	_, _ = ar, ax
	v = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	am = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == v {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 25914
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106951
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+106331, b)
	a = m.M
a:
	ak = m.G1
	Fn7625(m, ak+25902, 159, ak+2777)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
i:
	if c == 0 {
		goto b
	}
	az = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[243])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if D == 0 {
		goto q
	}
	aB = m.G1
	aC = m.Env.Py_EnterRecursiveCall(m, aB+14034)
	a = m.M
	if aC != 0 {
		g = c
		goto c
	}
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, C, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if E != 0 {
		f = E
		goto j
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD != 0 {
		g = c
		goto c
	}
	ac = c
r:
	aP = m.G1
	aQ = m.G24
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+53150)
	a = m.M
	g = ac
c:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	af = g
s:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b:
	ag = m.G1
	Fn7625(m, ag+25902, 162, ag+2777)
	a = m.M
	u = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == u {
		j = u
		goto d
	}
	p = ah
	q = u
t:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		j = q
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		j = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto d
u:
	ay = m.Env.PyObject_GetAttr(m, i, y)
	a = m.M
	c = ay
	goto i
v:
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	as = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[242])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if z == 0 {
		goto u
	}
	au = m.T0[z].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	c = au
	goto i
g:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	i = l
	goto e
h:
	an = m.G1
	ao = Fn7665(m, l3, l1+l2<<2, b+56, b+52, l2, r, an+25914)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < 0 {
		goto v
	}
	if l2 != 0 {
		i = h
		goto e
	}
	if h != 0 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 25914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106951
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+106331, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
j:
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
	aE = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[242])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if K == 0 {
		goto y
	}
	aG = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	d = aG
z:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto A
	}
	if 1073741823 < o {
		goto l
	}
	L = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aI = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[244])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if O == 0 {
		goto B
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+14034)
	a = m.M
	if aL != 0 {
		g = d
		goto c
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		e = P
		goto m
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		ac = d
		goto r
	}
	g = d
	goto c
q:
	F = 0
	G = m.Env.PyObject_Call(m, c, C, F)
	a = m.M
	if G == F {
		g = c
		goto c
	}
	f = G
	goto j
y:
	aH = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	d = aH
	goto z
A:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	af = f
	goto s
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
C:
	V = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	W = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	t = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		Z = t
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
D:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if W == 0 {
		goto b
	}
	p = i
	q = W
	goto t
B:
	Q = 0
	R = m.Env.PyObject_Call(m, d, N, Q)
	a = m.M
	if R == Q {
		g = d
		goto c
	}
	e = R
	goto m
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, ap, w, x, E, y, aq, ar, g, o, as, at, au, p int32
	var F, i, G, q, H, av, I, J, j, aw, r, ax, ay, az, K, L int32
	var aA, N, O, P, Q, R, S, d, T, k, aB, aC, aD, aE, c, z int32
	var A, U, aF, V, B, aG, W, aH, aI, e, s, aJ, X, aK, Y, aL int32
	var aM, Z, t, aa, aN, ab, ac, aO, ad, aP, aQ, ae, af, ag, ah, l int32
	var ai, aR, u, C, aj, f, h, ak, al, v, am, an, n int32
	var aS int64
	_, _, _ = au, aw, az
	D = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ap = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == D {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 106951
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, r+106331, b)
	a = m.M
a:
	S = m.G1
	Fn8845(m, S+74658, 453, S+1770)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
b:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		n = f
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = f
	goto c
o:
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[254])))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if W == 0 {
		goto p
	}
	aH = m.T0[W].(func(*base.Module, int32, int32) int32)(m, B, V)
	a = m.M
	e = aH
q:
	s = 468
	if e == 0 {
		l = s
		goto d
	}
	aJ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[254])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if Y == 0 {
		goto r
	}
	aL = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, e)
	a = m.M
	Z = aL
s:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z < 0 {
		goto t
	}
	if 1073741823 < t {
		goto j
	}
	aa = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[255])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ad == 0 {
		goto u
	}
	aP = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, ac)
	a = m.M
	ae = aP
v:
	if 0 <= ae {
		goto w
	}
	l = 469
d:
	ai = m.G1
	Fn8845(m, ai+74658, l, ai+1770)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	C = aR
x:
	if 1073741823 < C {
		f = u
		h = d
		goto b
	}
	aj = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		f = u
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = u
	h = d
	goto b
e:
	U = m.G1
	Fn8845(m, U+74658, z, U+1770)
	a = m.M
	f = 0
	h = A
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	k = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[250])))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[251])))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[252])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	c = Fn8829(m, k+853020, 0, aB, d, aC, aD, aE)
	a = m.M
	if c != 0 {
		goto o
	}
	z = 454
	A = d
	goto e
l:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+152))
	N = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if N != 0 {
		d = N
		goto k
	}
	O = 453
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		z = O
		A = P
		goto e
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	z = O
	A = R
	goto e
z:
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[248])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[249])))
	if H < 1 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if av != 12 {
		goto l
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[249]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+982756+J<<2)+2652))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	aw = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
	goto k
g:
	if l2 != 1 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto f
h:
	y = 0
	aq = m.G1
	ar = Fn9006(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, aq+74682, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar < y {
		goto z
	}
	if l2 != 0 {
		i = g
		goto f
	}
	if g != 0 {
		i = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 74682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106951
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+106331, b+32)
	a = m.M
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
p:
	aI = m.Env.PyObject_GetAttr(m, B, V)
	a = m.M
	e = aI
	goto q
r:
	aM = m.Env.PyObject_SetAttr(m, c, X, e)
	a = m.M
	Z = aM
	goto s
t:
	if 1073741823 < t {
		l = s
		goto d
	}
	ah = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = s
	goto d
u:
	aQ = m.Env.PyObject_SetAttr(m, c, ab, ac)
	a = m.M
	ae = aQ
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(af <= 1073741823) {
		f = c
		h = d
		goto b
	}
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	u = c
	C = ag
	goto x
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, C, at, u, v, D, w, E, au, av, F, aw, G, ax, H int32
	var x, ay, k, az, aA, aB, l, I, J, n, K, y, z, L, aC, N int32
	var aD, O, f, P, o, A, Q, aE, R, S, e, aF, g, aG, T, U int32
	var V, aH, aI, aJ, p, W, X, Y, aK, Z, aa, ab, ac, c, B, ad int32
	var ae, af, aL, h, aM, aN, aO, aP, aQ, q, ag, ah, i, ai, aj, ak int32
	var al, am, an, d, r, ao, ap, s, aq, ar, j int32
	var aR, t int64
	_, _, _, _ = aB, aF, aG, aJ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59941
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 7696
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 29040
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, g+106331, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn9189(m, Y+59904, 486, Y+3054)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		j = d
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	d = an
	goto a
h:
	ai = m.G1
	Fn9189(m, ai+59904, 486, ai+3054)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		d = 0
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	al = 0
	if ak != 0 {
		d = al
		goto a
	}
	am = i
	an = al
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
z:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	q = Fn9352(m, aM, aL+5266, aN, c, aO, aP, aQ)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		d = q
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah == 0 {
		am = c
		an = q
		goto l
	}
	d = q
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[258])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[259])))
	if Q < 1 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aE != 32 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[259]))) = S
	e = *(*int32)(unsafe.Add(a, uint32(R+985844+S<<2)+1880))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	aF = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto A
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	au = m.G1
	av = Fn9340(m, l3, l1+l2<<2, b+56, b+72, l2, u, au+59941)
	a = m.M
	if av < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto B
	}
	aw = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < G {
		goto C
	}
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(ax))) = G + 1
C:
	H = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
B:
	if l2 != 0 {
		f = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 59941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106951
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+106331, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aC = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto G
	}
	aD = m.G14
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
G:
	O = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	T = g + 8377
	goto s
t:
	U = 1
	goto u
v:
	V = g + 106951
	goto w
}
func Fn9514(m *base.Module) int32 {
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
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267]))) = q
		T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
		r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
		U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269]))) = s
			ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
			t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
			ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271]))) = u
				ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
				w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
				aj = m.Env.PyObject_GetOptionalAttr(m, ai, w, b+140)
				a = m.M
				x = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if x != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273]))) = x
					aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
					y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
					ar = m.Env.PyObject_GetOptionalAttr(m, aq, y, b+140)
					a = m.M
					z = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if z != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275]))) = z
						ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
						A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
						az = m.Env.PyObject_GetOptionalAttr(m, ay, A, b+140)
						a = m.M
						B = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if B != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277]))) = B
							aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
							C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
							aH = m.Env.PyObject_GetOptionalAttr(m, aG, C, b+140)
							a = m.M
							D = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if D != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279]))) = D
								aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
								aP = m.Env.PyObject_GetOptionalAttr(m, aO, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[281]))) = F
									aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
									aX = m.Env.PyObject_GetOptionalAttr(m, aW, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										c = m.G1
										a4 = m.G11
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283]))) = a4
										n = m.G9
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287]))) = H
										I = c + 989092
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288]))) = I
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289]))) = c + 989172
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290]))) = I
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[291]))) = c + 989008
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
											a2 = m.Env.PyErr_Format(m, a1, aZ+77365, b+128)
											a = m.M
										}
										a3 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[287]))) = 0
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
										aU = m.Env.PyErr_Format(m, aT, aR+77365, b+112)
										a = m.M
									}
									aV = m.G1
									*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[281]))) = 0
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
									aM = m.Env.PyErr_Format(m, aL, aJ+77365, b+96)
									a = m.M
								}
								aN = m.G1
								*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[279]))) = 0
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
								aE = m.Env.PyErr_Format(m, aD, aB+77365, b+80)
								a = m.M
							}
							aF = m.G1
							*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[277]))) = 0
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
							aw = m.Env.PyErr_Format(m, av, at+77365, b+64)
							a = m.M
						}
						ax = m.G1
						*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[275]))) = 0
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
						ao = m.Env.PyErr_Format(m, an, al+77365, b+48)
						a = m.M
					}
					ap = m.G1
					*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[273]))) = 0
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
					ah = m.Env.PyErr_Format(m, ag, ae+77365, b+32)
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
				Z = m.Env.PyErr_Format(m, Y, W+77365, b+16)
				a = m.M
			}
			aa = m.G1
			*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[269]))) = 0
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
			R = m.Env.PyErr_Format(m, Q, O+77365, b)
			a = m.M
		}
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[267]))) = 0
		d = -1
	}
	m.G0 = b + 144
	return d
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ap, b, aq, A, B, I, ar, as, g, q, at, au, av, r, J int32
	var h, K, s, L, aw, N, O, k, ax, t, ay, az, aA, P, Q, aB int32
	var R, S, T, U, V, W, c, X, i, l, Y, aC, aD, aE, aF, C int32
	var Z, aG, j, n, aH, aI, aJ, D, u, E, aa, ab, ac, ad, aK, v int32
	var aL, F, ae, af, aM, w, aN, G, ag, ah, ai, aj, d, o, x, y int32
	var ak, e, f, al, am, z, an, ao, p int32
	var aO int64
	_, _, _ = av, ax, aA
	H = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	aq = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == H {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 37262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106951
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, t+106331, b)
	a = m.M
b:
	W = m.G1
	Fn9685(m, W+37257, 39, W+3039)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
a:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		p = e
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	if ao != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = e
	goto c
d:
	ak = m.G1
	Fn9685(m, ak+37257, x, ak+3039)
	a = m.M
	e = 0
	f = y
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		Y = h
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l < 1073741824 {
		goto s
	}
	Y = i
r:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	if aD != 0 {
		goto l
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n < 1073741824 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	u = aI
e:
	E = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[295])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[296])))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[297])))
	if u&268435456 == 0 {
		goto v
	}
	ad = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[300])))
	v = Fn9692(m, ad+863704, ac, c, ab, aa, aK)
	a = m.M
	if v != 0 {
		goto w
	}
	x = 43
	y = c
	goto d
m:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+152))
	R = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if R != 0 {
		c = R
		goto k
	}
	S = 39
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		x = S
		y = T
		goto d
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	x = S
	y = V
	goto d
x:
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[293])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[294])))
	if L < 1 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aw != 12 {
		goto m
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[294]))) = O
	k = *(*int32)(unsafe.Add(a, uint32(N+989396+O<<2)+884))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ax = m.Env.PyObject_Init(m, k, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	c = k
	goto k
h:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	h = r
	goto f
i:
	ar = m.G1
	as = Fn9787(m, l3, l1+l2<<2, b+64, b+76, l2, A, ar+37262)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if as < 0 {
		goto x
	}
	if l2 != 0 {
		h = g
		goto f
	}
	if g != 0 {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 37262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+106331, b+32)
	a = m.M
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		e = C
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aG
	f = c
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	if l == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	if l != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if aF == 0 {
		goto t
	}
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if n == 1073741823 {
		u = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	if n != 0 {
		u = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = D
	goto e
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= o {
		e = d
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		e = d
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		e = d
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	f = c
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	d = ah
	goto g
v:
	af = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[298])))
	w = Fn9692(m, af+863720, ac, c, ab, aa, aM)
	a = m.M
	if w != 0 {
		goto A
	}
	x = 47
	y = c
	goto d
w:
	aL = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = F
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if ae < 1073741824 {
		ah = v
		ai = F
		aj = ae
		goto o
	}
	d = v
	goto g
A:
	aN = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		d = w
		goto g
	}
	ah = w
	ai = G
	aj = ag
	goto o
}
func Fn10236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[301])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 19713
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106951
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+106331, b)
	a = m.M
a:
	al = m.G1
	Fn10013(m, al+19686, 1046, al+1036)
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
	Fn10013(m, ai+19686, f, ai+1036)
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
	C = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[302])))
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
	ap = Fn10114(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ao+19713, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 19713
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106951
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+106331, b+32)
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
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[303])))
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[304])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[302])))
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
	Z = Fn9997(m, l, W, X, Y)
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
	L = Fn10016(m, v)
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
func Fn10240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, k, C, s, D, t, E, u, al, am, v, F, w int32
	var G, l, an, ao, ap, x, aq, ar, H, y, z, I, as, J, K, A int32
	var e, f, at, au, av, aw, L, ax, N, d, g, ay, O, az, aA, c int32
	var aB, aC, P, n, Q, aD, aE, aF, R, o, S, T, aG, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, ad, i, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, j int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 7426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+106331, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn10013(m, ai+7399, 1126, ai+1036)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 7426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+106331, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[307])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto u
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = az
v:
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G11
	if aB != aC {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= n {
		goto k
	}
	if n <= P>>1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+n<<2))) = d
f:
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
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		j = h
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
z:
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if as == 0 {
		i = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto z
	}
	A = J
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = A
	f = b + 72 + A<<2
A:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	x = 0
	aq = m.G1
	ar = Fn10114(m, l3, C, b+56, x, b+72, l2, k, aq+7426, x)
	a = m.M
	if ar < x {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	al = m.G1
	am = Fn10114(m, l3, C, b+56, u, b+72, l2, k, al+7426, u)
	a = m.M
	if am < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto A
	}
	goto e
u:
	aA = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aA
	goto v
h:
	Fn9980(m, c)
	a = m.M
	U = m.G1
	Fn10013(m, U+7399, 1131, U+1036)
	a = m.M
	h = 0
	goto m
k:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto f
	}
	goto h
w:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = 0
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), R)
	a = m.M
	if o == R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn10920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, r, s, z, t, al, am, g, n, an, ao, ap, o int32
	var A, i, aq, B, ar, C, as, p, at, au, av, D, E, aw, c, F int32
	var ax, ay, G, az, u, H, I, v, aA, aB, aC, aD, J, aE, aF, aG int32
	var w, K, L, x, j, N, O, d, P, Q, aH, R, h, aI, aJ, S int32
	var T, U, V, W, X, aK, Y, aL, aM, aN, Z, aa, ab, ac, e, k int32
	var ad, ae, af, f, q, ag, ah, ai, l int32
	var aO int64
	_, _, _, _, _ = ap, av, aD, aG, aN
	y = 0
	aj = m.G0
	b = aj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	ak = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 69896
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 106951
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+106331, b+48)
	a = m.M
b:
	ai = m.G1
	Fn10725(m, ai+69767, 65, ai+3421)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
j:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G13
	if F == ax {
		goto t
	}
	ay = m.G11
	if F != ay {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != 1 {
		v = G
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H <= 1073741823 {
		L = H
		x = u
		goto l
	}
	j = u
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = j
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		U = j
		V = c
		goto n
	}
	e = j
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= k {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		f = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		l = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		l = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = f
	goto c
v:
	aw = m.Env.PyObject_GetAttr(m, i, B)
	a = m.M
	c = aw
	goto j
w:
	if g == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[310])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if C == 0 {
		goto v
	}
	as = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, B)
	a = m.M
	c = as
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	i = o
	goto g
i:
	t = 0
	al = m.G1
	am = Fn10914(m, l3, l1+l2<<2, b+112, t, b+124, l2, r, al+69896, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am < t {
		goto w
	}
	if l2 != 0 {
		i = g
		goto g
	}
	if g != 0 {
		i = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 69896
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 106951
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+106331, b+80)
	a = m.M
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	goto i
a:
	af = m.G1
	Fn10725(m, af+69767, 67, af+3421)
	a = m.M
	f = 0
	goto e
f:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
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
A:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aK = Fn10922(m)
	a = m.M
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 29040
	aL = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, Y+55460, b+32)
	a = m.M
	goto a
n:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	e = U
	goto d
u:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto q
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	h = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if h == 0 {
		goto A
	}
	aI = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aJ = Fn10921(m, aI, 1)
	a = m.M
	if aJ < 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		e = h
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		e = h
		goto d
	}
	U = h
	V = d
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
	j = x
	goto m
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= K {
		j = w
		goto m
	}
	L = K
	x = w
	goto l
k:
	if v < 2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	aA = m.G1
	aB = m.G34
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, aA+106415, b)
	a = m.M
	goto f
t:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == 1 {
		goto B
	}
	v = I
	goto k
C:
	if v < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 29040
	aE = m.G34
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, J+55460, b+16)
	a = m.M
	goto f
}
func Fn10928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, C, as, u, v, D, w, E, x, at, au, F, av, G, aw int32
	var H, y, ax, l, ay, az, aA, n, I, J, o, K, z, A, L, aB int32
	var N, aC, O, f, P, p, B, Q, aD, R, S, c, aE, g, aF, T int32
	var U, V, aG, aH, aI, q, W, X, Y, aJ, Z, aa, ab, ac, d, ad int32
	var ae, aK, h, aL, aM, aN, aO, aP, r, af, ag, i, ah, ai, aj, ak int32
	var al, am, e, s, an, ao, t, ap, aq, j int32
	var aQ, k int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 79048
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 7696
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 29040
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+106331, b)
	a = m.M
b:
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
	Fn10725(m, Y+79019, 124, Y+3421)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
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
		j = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		j = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn10725(m, ah+79019, 124, ah+3421)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aK = m.G2
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	r = Fn10925(m, aL, aK+6081, aM, d, aN, aO, aP)
	a = m.M
	if r == 0 {
		i = d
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
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[313])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[314])))
	if Q < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aD != 44 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[314]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+1016148+S<<2)+3436))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	aE = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	x = 0
	at = m.G1
	au = Fn10914(m, l3, l1+l2<<2, b+56, x, b+72, l2, u, at+79048, x)
	a = m.M
	if au < x {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	av = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	y = H
A:
	if l2 != 0 {
		f = y
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 79048
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+106331, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		f = z
		goto d
	}
	aB = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < N {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	T = g + 8377
	goto s
t:
	U = 1
	goto u
v:
	V = g + 106951
	goto w
}
func Fn10998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, s, t, z, u, an, ao, f, n, ap, aq, ar, o int32
	var A, e, B, as, v, at, h, C, p, au, av, aw, D, E, F, ax int32
	var ay, az, G, d, aA, H, aB, I, aC, aD, c, q, J, K, L, aE int32
	var aF, i, N, O, aG, aH, w, x, P, Q, R, S, j, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, k, r, ai int32
	var aj, ak, l int32
	var aI int64
	_, _ = ar, aw
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	am = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == y {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106951
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+106331, b)
	a = m.M
b:
	ak = m.G1
	Fn10725(m, ak+16214, 573, ak+3421)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		l = k
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	ah = m.G1
	Fn10725(m, ah+16214, 581, ah+3421)
	a = m.M
	k = 0
	goto i
d:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[322])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto r
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	c = aC
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
	}
	if 1073741823 < q {
		goto j
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
u:
	L = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aF, b+64, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if i == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G32
	if aG == aH {
		goto w
	}
	j = c
	g = 0
	T = b + 68
	U = -2147483646
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	V = 0
	W = Fn10717(m, j, T, U, V)
	a = m.M
	if g == V {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if W == 0 {
		goto a
	}
	k = W
	goto i
y:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto z
	}
	ax = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, F, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn10732(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto d
A:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[320])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[321])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, v, at)
	a = m.M
	if h == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto f
h:
	u = 0
	an = m.G1
	ao = Fn10914(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, an+16278, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < u {
		goto A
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 16278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 106951
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+106331, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
r:
	aD = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	c = aD
	goto s
n:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto a
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto a
	}
	ag = c
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ag = d
		goto n
	}
	goto a
w:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
E:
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
	j = w
	g = x
	T = b + 64
	U = 3
	goto x
}
func Fn11146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, au, y, z, e, h, p, A, B, q, av, aw, C, D, E int32
	var r, s, t, F, G, u, H, v, ax, I, J, ay, az, w, K, x int32
	var L, N, aA, aB, f, O, P, Q, R, S, T, U, V, i, W, c int32
	var X, Y, aC, aD, d, Z, aa, aE, ab, aF, ac, aG, j, aH, aI, aJ int32
	var aK, ad, k, ae, af, ag, ah, ai, aj, g, ak, al, am, an, l, aL int32
	var aM, aN, n, ao, ap, aq, ar, as, o int32
	var aO int64
	_, _ = aJ, aN
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	y = 1
	if y < l2 {
		goto n
	}
	z = y
o:
	e = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	if l3 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	if l2 == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
p:
	B = 1
	if l2 < B {
		goto r
	}
	q = B
s:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if aw&4 == 0 {
		goto t
	}
	C = 2
	D = l1 + l2<<(uint(C)%32)
	E = q << (uint(C) % 32)
	r = b + 72 + E
	s = 0
u:
	t = s << 2
	F = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == 0 {
		goto v
	}
	u = r + 4
	H = G
	v = b + 64 + E
w:
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if ax == F {
		goto x
	}
	I = 4
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J != 0 {
		u = u + I
		H = J
		v = v + I
		goto w
	}
v:
	ay = m.G1
	az = Fn11140(m, F, b+72, r, b+68, ay+86808)
	a = m.M
	switch az + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto y
	}
g:
	N = s + 1
	if N != h {
		s = N
		goto u
	}
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = f
		goto c
	}
	O = (1 - l2) & 7
	if O == 0 {
		T = l2
		goto A
	}
	P = l2
	Q = O
B:
	if f == 0 {
		goto h
	}
	R = P + 1
	S = Q + -1
	if S != 0 {
		P = R
		Q = S
		goto B
	}
	T = R
A:
	if uint32(l2+6) < 7 {
		c = f
		goto c
	}
	U = T + -1
C:
	if f == 0 {
		goto h
	}
	V = U + 8
	if V != 0 {
		U = V
		goto C
	}
	c = f
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
D:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aD, b+72, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		goto d
	}
	aE = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[327])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if ac == 0 {
		goto E
	}
	aG = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, d)
	a = m.M
	ad = aG
F:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad < 0 {
		goto G
	}
	if 1073741823 < k {
		goto j
	}
	ae = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		g = af
		goto k
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	g = ah
k:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		o = g
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = g
e:
	m.G0 = b + 80
	return o
n:
	z = l2
	goto o
a:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	as = m.G1
	Fn11093(m, as+86329, 83, as+1381)
	a = m.M
	o = 0
	goto e
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, l+106331, b+32)
	a = m.M
	goto b
d:
	aj = m.G1
	Fn11093(m, aj+86329, 84, aj+1381)
	a = m.M
	g = 0
	goto k
E:
	aK = m.Env.PyObject_SetAttr(m, c, ab, d)
	a = m.M
	ad = aK
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, j+106331, b)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	c = i
	goto c
r:
	q = l2
	goto s
t:
	aA = m.G1
	aB = Fn11141(m, l3, b+72, b+64, q, h, aA+86808, 1)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto z
y:
	x = *(*int32)(unsafe.Add(a, uint32(D+t)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
x:
	w = *(*int32)(unsafe.Add(a, uint32(D+t)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto g
G:
	if 1073741823 < k {
		goto d
	}
	ai = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
}
func Fn11535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[329])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 50986
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 7696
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
	U = g + 29040
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+106331, b)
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
	Fn11440(m, X+50956, 5, X+1690)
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
	Fn11440(m, ah+50956, 5, ah+1690)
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
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[332])))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[333])))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[334])))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[335])))
	r = Fn11538(m, aL, aK+6529, aM, d, ae, ae, aN)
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
	o = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[330])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[331])))
	if P < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != 44 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[331]))) = R
	c = *(*int32)(unsafe.Add(a, uint32(Q+1022676+R<<2)+500))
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
	au = Fn11536(m, l3, l1+l2<<2, b+56, b+72, l2, u, at+50986)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106951
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, k+106331, b+32)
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
	S = g + 8377
	goto s
t:
	T = 1
	goto u
v:
	U = g + 106951
	goto w
}
func Fn12047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ak, b, al, v, w, A, am, an, e, n, ao, ap, aq, o, B int32
	var c, C, ar, x, as, h, D, p, at, au, av, E, F, G, aw, ax int32
	var ay, H, I, f, J, K, L, N, O, az, aA, P, Q, R, S, aB int32
	var y, aC, i, T, U, aD, aE, aF, V, g, W, X, Y, Z, aa, aG int32
	var aH, ab, ac, ad, aI, q, ae, r, s, af, ag, d, ah, aJ, t, u int32
	var j, k, ai, aj, l int32
	var aK int64
	_, _ = aq, av
	z = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == z {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106951
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+106331, b)
	a = m.M
b:
	I = m.G1
	Fn11782(m, I+3812, 355, I+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		l = j
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
e:
	if u == 0 {
		l = t
		goto c
	}
	j = t
	k = u
	goto d
a:
	ah = m.G1
	Fn11782(m, ah+3812, d, ah+1278)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = 0
	u = aJ
	goto e
f:
	J = m.Env.PyObject_IsInstance(m, c, f)
	a = m.M
	if J != -1 {
		goto s
	}
	r = f
	s = 373
t:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		d = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		d = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = s
	goto a
u:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto j
	}
	aw = m.G20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, G, ax)
	a = m.M
	if ay != 0 {
		goto v
	}
	d = 373
	goto a
w:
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
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[337])))
	x = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[338])))
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ar, x, as)
	a = m.M
	if h == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		f = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	f = h
	goto f
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	am = m.G1
	an = Fn11968(m, l3, l1+l2<<2, b+56, b+52, l2, v, am+3822)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an < 0 {
		goto w
	}
	if l2 != 0 {
		c = e
		goto g
	}
	if e != 0 {
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 3822
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 106951
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+106331, b+32)
	a = m.M
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
j:
	H = Fn11789(m, x)
	a = m.M
	if H != 0 {
		f = H
		goto f
	}
	d = 373
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if J == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
A:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), O)
	a = m.M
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
	if P != 0 {
		j = P
		k = c
		goto d
	}
	d = 374
	goto a
z:
	S = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[337])))
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[339])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if i == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		g = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	g = i
m:
	W = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if W != -1 {
		goto C
	}
	r = g
	s = 375
	goto t
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto n
	}
	aD = m.G20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, U, aE)
	a = m.M
	if aF != 0 {
		goto D
	}
	d = 375
	goto a
n:
	V = Fn11789(m, y)
	a = m.M
	if V != 0 {
		g = V
		goto m
	}
	d = 375
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
C:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if W == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
F:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483647), aa)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ab != 0 {
		j = ab
		k = c
		goto d
	}
	d = 376
	goto a
E:
	aI = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[340])))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		t = q
		u = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	t = q
	u = c
	goto e
}
func Fn12055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, G, ap, n, H, x, I, y, J, aq, ar, z, K, A, L int32
	var o, as, at, au, av, aw, N, B, C, O, ax, P, Q, D, g, h int32
	var ay, az, aA, aB, R, aC, S, aD, c, aE, T, aF, aG, d, j, aH int32
	var U, aI, V, aJ, aK, e, E, i, W, X, F, Y, Z, aa, ab, ac int32
	var p, q, ad, ae, r, s, af, ag, f, t, ah, ai, k, u, aL, aM int32
	var aN, v, aj, ak, w, al, am, an, l int32
	var aO int64
	_, _ = au, aN
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aO = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+106331, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	an = m.G1
	Fn11782(m, an+4851, 423, an+1278)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 4876
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+106331, b+32)
	a = m.M
	goto b
r:
	k = g + 2
	goto a
s:
	k = g + 3
	goto a
e:
	aC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[345])))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto t
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	d = aF
u:
	j = 0
	if d == j {
		p = j
		q = j
		goto g
	}
	aH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[345])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if V == 0 {
		goto v
	}
	aJ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	e = aJ
w:
	E = 0
	if e == E {
		p = E
		q = E
		goto g
	}
	i = m.Env.PyNumber_Rshift(m, e, aD)
	a = m.M
	if i != 0 {
		goto x
	}
	p = 0
	q = e
g:
	Fn11741(m, d)
	a = m.M
	Fn11741(m, q)
	a = m.M
	Fn11741(m, p)
	a = m.M
	ad = m.G1
	Fn11782(m, ad+4851, 434, ad+1278)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		f = j
		goto h
	}
	r = ae
	s = j
y:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		f = s
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		f = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = s
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = f
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		l = f
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = f
	goto d
k:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
A:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		k = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto A
	}
	D = P
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 72 + D<<2
B:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay == 0 {
		k = g
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if az != 0 {
		goto C
	}
	k = g + 1
	goto a
o:
	av = m.G1
	aw = Fn11968(m, l3, H, b+56, b+72, l2, n, av+4876)
	a = m.M
	if aw < 0 {
		goto b
	}
	goto k
i:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aq = m.G1
	ar = Fn11968(m, l3, H, b+56, b+72, l2, n, aq+4876)
	a = m.M
	if ar < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
C:
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aB == 0 {
		goto s
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto B
	}
	goto e
t:
	aG = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	d = aG
	goto u
v:
	aK = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	e = aK
	goto w
x:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	F = 0
	Y = Fn12056(m, d, i, F)
	a = m.M
	if Y == F {
		p = i
		q = F
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	r = c
	s = Y
	goto y
}
func Fn12163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[346])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106951
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+106331, b)
	a = m.M
b:
	ah = m.G1
	Fn11782(m, ah+77297, 1402, ah+1278)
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
	Fn11782(m, ae+77297, 1410, ae+1278)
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[349])))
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
	H = Fn11789(m, v)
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
	ap = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[337])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[347])))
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
	al = Fn11968(m, l3, l1+l2<<2, b+56, b+52, l2, t, ak+77319)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 77319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106951
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+106331, b+32)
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
	X = Fn11775(m, k, V, W)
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[348])))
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
func Fn12292(m *base.Module, l0 int32, l1 int32) int32 {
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
	m.Env.PyErr_SetString(m, aJ, aH+49159)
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
	Fn12238(m, f)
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
	w = Fn12291(m, l0, o)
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
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[350])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 48648
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+106856, b+16)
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
	aS = Fn12302(m)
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
	aV = Fn12304(m, e, b+36, b+32)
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
	Fn12303(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
