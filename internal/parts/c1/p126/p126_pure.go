//go:build !arm64 && !amd64

package p126

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p125"
	"unsafe"
)

func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906420+g<<2)+3052))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, B, ax, s, t, C, u, ay, az, D, aA, E, aB, F, v int32
	var aC, k, aD, aE, aF, l, G, H, w, I, aG, J, aH, K, x, L int32
	var aI, aJ, y, aK, h, N, n, aL, aM, aN, o, O, P, Q, R, aO int32
	var aP, aQ, S, c, aR, aS, z, A, T, U, V, W, f, i, X, Y int32
	var Z, d, aa, ab, ac, ad, ae, aT, e, af, aU, aV, p, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, g, q, as, at, r, au, av int32
	var j int32
	var aW int64
	_, _ = aF, aN
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aW = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 73392
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107136
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+106516, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn277(m, Q+73388, 278, Q+2009)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		j = g
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		j = g
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = g
	goto c
a:
	ar = m.G1
	Fn277(m, ar+73388, 283, ar+2009)
	a = m.M
	g = 0
	goto f
h:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G32
	if aR == aS {
		goto t
	}
	f = 0
	i = c
	X = b + 68
	Y = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Z = 0
	d = Fn261(m, i, X, Y, Z)
	a = m.M
	if f == Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aT = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	if e == ae {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
w:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6])))
	p = m.Env.PyObject_Vectorcall(m, aV, b+68, int32(-2147483647), e)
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
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if p == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		g = am
		goto f
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	g = ao
	goto f
x:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto y
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	S = Fn278(m, y)
	a = m.M
	if S == 0 {
		goto a
	}
	c = S
	goto h
j:
	L = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, y, aK)
	a = m.M
	if h == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
	goto h
k:
	if l2 != 1 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aG = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < J {
		goto A
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = J + 1
A:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	x = K
	goto j
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	u = 0
	ay = m.G1
	az = Fn411(m, l3, l1+l2<<2, b+64, u, b+56, l2, s, ay+73392, u)
	a = m.M
	if az < u {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D != 0 {
		v = D
		goto B
	}
	aA = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < E {
		goto C
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = E + 1
C:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	v = F
B:
	if l2 != 0 {
		x = v
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		x = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73392
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, k+106516, b+32)
	a = m.M
	goto d
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	goto l
t:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	f = A
	i = z
	X = b + 64
	Y = 2
	goto u
v:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, at, b, H, k, I, u, J, v, K, w, L, x, au, av, y int32
	var N, z, O, A, P, l, aw, ax, ay, B, az, aA, Q, R, C, D int32
	var aB, E, F, e, f, aC, aD, aE, aF, S, aG, T, d, g, aH, U int32
	var aI, aJ, c, aK, aL, V, n, W, aM, aN, aO, X, o, Y, Z, aP int32
	var aa, ab, ac, ad, ae, af, h, p, ag, ah, ai, aj, ak, al, i, q int32
	var aQ, aR, aS, r, am, an, s, ao, ap, t, aq, ar, as, j int32
	var aT, aU int64
	_, _ = ay, aS
	G = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == G {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 14318
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+106516, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	as = m.G1
	Fn1332(m, as+14293, 205, as+2799)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 14318
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29060
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+106516, b+32)
	a = m.M
	goto b
v:
	i = f + 2
	goto a
w:
	i = f + 3
	goto a
x:
	i = l2 + D
	goto a
e:
	aG = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[9])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if U == 0 {
		goto y
	}
	aI = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	c = aI
z:
	if c == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G11
	if aK != aL {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V <= n {
		goto n
	}
	if n <= V>>1 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aM+n<<2))) = d
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		h = ad
		goto p
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	h = af
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if d == 0 {
		j = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		j = h
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
r:
	Q = 3
	R = l2 & Q
	if R == Q {
		F = l2
		goto C
	}
	C = b + 80 + l2<<2
	D = 0
D:
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if aB == 0 {
		goto x
	}
	E = D + 1
	if R^E != 3 {
		C = C + 4
		D = E
		goto D
	}
	F = l2 + E
C:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + F<<2
	f = F
E:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		i = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aD != 0 {
		goto F
	}
	i = f + 1
	goto a
s:
	B = 0
	az = m.G1
	aA = Fn1408(m, l3, I, b+64, B, b+80, l2, k, az+14318, B)
	a = m.M
	if aA < B {
		goto b
	}
	goto r
k:
	if l2 != 3 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = 0
	au = m.G1
	av = Fn1408(m, l3, I, b+64, x, b+80, l2, k, au+14318, x)
	a = m.M
	if av < x {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
F:
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aF == 0 {
		goto w
	}
	S = f + 4
	if S != 3 {
		e = e + 16
		f = S
		goto E
	}
	goto e
y:
	aJ = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	c = aJ
	goto z
i:
	Fn1314(m, c)
	a = m.M
	aa = m.G1
	Fn1332(m, aa+14293, 216, aa+2799)
	a = m.M
	h = 0
	goto p
n:
	aP = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aP {
		goto f
	}
	goto i
A:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = 0
	o = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483646), X)
	a = m.M
	if o == X {
		goto i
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
	goto f
}
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, E, az, v, w, F, x, G, y, aA, aB, H, aC, I, aD int32
	var J, z, aE, l, aF, aG, aH, n, K, L, o, N, A, B, O, aI int32
	var P, aJ, Q, aK, g, aL, R, S, T, aM, aN, aO, p, U, V, W int32
	var d, X, j, e, aP, aQ, aR, Y, Z, aa, q, C, aS, aT, aU, ab int32
	var ac, aV, aW, c, ad, ae, af, ag, aX, aY, r, ah, D, ai, aj, ak int32
	var al, am, f, h, aZ, an, a0, ao, a1, a2, ap, aq, ar, as, s, at int32
	var i, t, au, av, u, aw, ax, k int32
	var a3 int64
	_, _, _ = aH, aL, aO
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86993
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	R = g + 7696
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto u
	}
	S = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto w
	}
	T = g + 29060
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+106516, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	W = m.G1
	Fn1841(m, W+83559, 40, W+1324)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		k = i
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		k = i
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = i
	goto c
d:
	at = m.G1
	Fn1841(m, at+83559, s, at+1324)
	a = m.M
	i = 0
	goto g
a:
	aZ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[15])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ao == 0 {
		goto y
	}
	a1 = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, f, an, h)
	a = m.M
	ap = a1
z:
	if 0 <= ap {
		goto A
	}
	s = 43
	goto d
i:
	X = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d != X {
		goto B
	}
	f = j
	h = X
	goto a
k:
	switch l2 + -1 {
	case 0:
		A = 0
		goto n
	case 1:
		goto C
	default:
		goto r
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
l:
	y = 0
	aA = m.G1
	aB = Fn1882(m, l3, l1+l2<<2, b+64, y, b+56, l2, v, aA+86993, y)
	a = m.M
	if aB < y {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H != 0 {
		z = H
		goto D
	}
	aC = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < I {
		goto E
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = I + 1
E:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	z = J
D:
	if l2 != 0 {
		d = z
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE != 0 {
		d = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, l+106516, b+32)
	a = m.M
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	goto l
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if A != 0 {
		d = A
		goto i
	}
	aI = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < P {
		goto I
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = aK
	h = Q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	A = o
	goto n
s:
	R = g + 8377
	goto t
u:
	S = 1
	goto v
w:
	T = g + 107136
	goto x
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		aP = m.G1
		aQ = m.G6
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		m.Env.PyErr_SetString(m, aR, aP+52915)
		a = m.M
		s = 42
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[13])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	if C != aS {
		goto L
	}
	ab = 24
M:
	ac = *(*int32)(unsafe.Add(a, uint32(q+ab)))
	if ac == 0 {
		goto o
	}
	aV = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Z, -2147483646, 0)
	a = m.M
	c = aV
N:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	af = 42
	if c == 0 {
		s = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	D = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		aj = D
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai
P:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if r == 0 {
		s = af
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		f = j
		h = d
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		f = j
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = j
	h = d
	goto a
o:
	aW = m.Env.PyObject_VectorcallDict(m, q, Z, int32(-2147483646), int32(0))
	a = m.M
	c = aW
	goto N
L:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aT&8 == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ab = aU
	goto M
y:
	a2 = m.Env.PyObject_SetAttr(m, f, an, h)
	a = m.M
	ap = a2
	goto z
A:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto g
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
	goto g
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, D, ax, v, w, E, x, F, ay, az, G, aA, i, H, y int32
	var aB, j, aC, aD, aE, k, I, J, l, K, z, A, L, aF, n, N int32
	var g, aG, O, o, aH, P, aI, e, aJ, Q, R, S, aK, aL, aM, p int32
	var T, U, V, aN, W, X, d, aO, aP, aQ, Y, Z, aa, q, B, aR int32
	var aS, aT, ab, ac, aU, aV, c, ad, ae, af, ag, ah, aW, aX, r, ai int32
	var C, aj, ak, al, am, an, ao, ap, aq, s, ar, f, t, as, at, u int32
	var au, av, h int32
	var aY int64
	_, _, _ = aE, aJ, aM
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 86993
	aJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	Q = e + 7696
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto v
	}
	R = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto x
	}
	S = e + 29060
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+106516, b)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	V = m.G1
	Fn2071(m, V+83868, 547, V+2406)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
l:
	X = 0
	if X <= W {
		goto z
	}
	s = 548
f:
	ar = m.G1
	Fn2071(m, ar+83868, s, ar+2406)
	a = m.M
	f = X
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		h = f
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		h = f
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = f
	goto b
A:
	aN = m.Env.PyObject_SetAttr(m, o, O, g)
	a = m.M
	W = aN
	goto l
c:
	aG = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[20])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if P == 0 {
		goto A
	}
	aI = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, o, O, g)
	a = m.M
	W = aI
	goto l
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto n
	case 1:
		goto B
	default:
		goto s
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	ay = m.G1
	az = Fn2161(m, l3, l1+l2<<2, b+64, b+56, l2, v, ay+86993)
	a = m.M
	if az < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G != 0 {
		y = G
		goto C
	}
	aA = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	y = i
C:
	if l2 != 0 {
		g = y
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aB != 0 {
		g = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107136
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, j+106516, b+32)
	a = m.M
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	goto j
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if z != 0 {
		g = z
		goto c
	}
	aF = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto c
B:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	z = l
	goto n
t:
	Q = e + 8377
	goto u
v:
	R = 1
	goto w
x:
	S = e + 107136
	goto y
z:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		aO = m.G1
		aP = m.G6
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
		m.Env.PyErr_SetString(m, aQ, aO+52915)
		a = m.M
		s = 549
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	if B != aR {
		goto K
	}
	ab = 24
L:
	ac = *(*int32)(unsafe.Add(a, uint32(q+ab)))
	if ac == 0 {
		goto o
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Z, -2147483646, 0)
	a = m.M
	c = aU
M:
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
	af = 549
	if c == 0 {
		s = af
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
N:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto h
	}
	C = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		ak = C
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj
O:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if r == 0 {
		s = af
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		f = ao
		goto m
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	f = aq
	goto m
o:
	aV = m.Env.PyObject_VectorcallDict(m, q, Z, int32(-2147483646), int32(0))
	a = m.M
	c = aV
	goto M
K:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aS&8 == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ab = aT
	goto L
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, at, b, H, n, I, v, J, w, K, x, L, au, av, y, N int32
	var z, O, A, P, o, aw, ax, ay, az, aA, Q, R, B, C, aB, D int32
	var E, h, i, aC, aD, aE, aF, S, e, f, d, c, T, U, aG, aH int32
	var V, p, W, aI, aJ, aK, X, q, Y, Z, aL, aa, F, ab, ac, ad int32
	var ae, af, j, ag, ah, g, ai, aj, ak, al, k, r, aM, aN, aO, s int32
	var am, an, t, ao, ap, u, aq, ar, as, l int32
	var aP, aQ int64
	_, _ = ay, aO
	G = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == G {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57227
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+106516, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	as = m.G1
	Fn2071(m, as+57163, 551, as+2406)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 57227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29060
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+106516, b+32)
	a = m.M
	goto b
v:
	k = i + 2
	goto a
w:
	k = i + 3
	goto a
x:
	k = l2 + C
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G11
	if aG != aH {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V <= p {
		goto o
	}
	if p <= V>>1 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p + 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aI+p<<2))) = c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
q:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		g = j
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		g = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = j
j:
	if f == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if e == 0 {
		l = g
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		l = g
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = g
	goto d
r:
	Q = 3
	R = l2 & Q
	if R == Q {
		E = l2
		goto C
	}
	B = b + 80 + l2<<2
	C = 0
D:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto x
	}
	D = C + 1
	if R^D != 3 {
		B = B + 4
		C = D
		goto D
	}
	E = l2 + D
C:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + E<<2
	i = E
E:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		k = i
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto F
	}
	k = i + 1
	goto a
s:
	az = m.G1
	aA = Fn2161(m, l3, I, b+64, b+80, l2, n, az+57227)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	au = m.G1
	av = Fn2161(m, l3, I, b+64, b+80, l2, n, au+57227)
	a = m.M
	if av < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
F:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto w
	}
	S = i + 4
	if S != 3 {
		h = h + 16
		i = S
		goto E
	}
	goto e
i:
	Fn2049(m, c)
	a = m.M
	aa = m.G1
	Fn2071(m, aa+57163, 552, aa+2406)
	a = m.M
	F = 0
	if d == F {
		g = F
		goto j
	}
	j = F
	goto q
o:
	aL = m.Env.PyList_Append(m, d, c)
	a = m.M
	if 0 <= aL {
		goto f
	}
	goto i
A:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	X = 0
	q = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), X)
	a = m.M
	if q == X {
		goto i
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
	goto f
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, an, b, ao, t, u, z, ap, aq, i, n, ar, as, at, o, A int32
	var d, au, B, av, C, aw, p, ax, ay, az, D, E, aA, f, aB, F int32
	var aC, G, aD, aE, aF, aG, H, aH, aI, aJ, I, J, c, K, L, aK int32
	var aL, aM, aN, N, O, j, P, aO, aP, aQ, aR, Q, R, S, T, U int32
	var aS, aT, V, W, v, aU, q, w, h, X, aV, aW, g, Y, x, Z int32
	var aa, ab, ac, aX, aY, k, ad, ae, af, aZ, a0, a1, a2, r, ag, ah int32
	var ai, aj, e, s, ak, al, am, l int32
	var a3 int64
	var a4 float64
	_, _, _ = at, az, a2
	y = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	ao = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	if l3 == y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 14735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 107136
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+106516, b+16)
	a = m.M
c:
	am = m.G1
	Fn2071(m, am+14709, 578, am+2406)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
j:
	if f == 0 {
		goto b
	}
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[19])))
	aC = m.G26
	if f == F {
		c = aC
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = m.G27
	if G != aD {
		goto t
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aF = m.G14
	aG = m.G26
	if aE&1 != 0 {
		goto u
	}
	H = aF
v:
	c = H
e:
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
	aK = m.G26
	if c == aK {
		goto l
	}
	aL = m.G14
	if c == aL {
		goto l
	}
	aM = m.G5
	if c != aM {
		goto w
	}
l:
	aN = m.G26
	O = base.B2i32(c == aN)
x:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto y
	}
	if 1073741823 < j {
		goto m
	}
	P = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aO = m.G26
	if d == aO {
		goto n
	}
	aP = m.G14
	if d == aP {
		goto n
	}
	aQ = m.G5
	if d != aQ {
		goto z
	}
n:
	aR = m.G26
	R = base.B2i32(d == aR)
A:
	if R != 0 {
		goto B
	}
	S = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		e = S
		goto a
	}
	U = m.G26
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	e = U
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		l = e
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		l = e
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto d
C:
	aA = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	f = aA
	goto j
D:
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	au = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[20])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if C == 0 {
		goto C
	}
	aw = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	f = aw
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	d = o
	goto f
i:
	ap = m.G1
	aq = Fn2161(m, l3, l1+l2<<2, b+72, b+68, l2, t, ap+14735)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq < 0 {
		goto D
	}
	if l2 != 0 {
		d = i
		goto f
	}
	if i != 0 {
		d = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 14735
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 107136
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+106516, b+48)
	a = m.M
	goto c
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto i
b:
	aj = m.G1
	Fn2071(m, aj+14709, 579, aj+2406)
	a = m.M
	e = 0
	goto a
o:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto b
p:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto b
	}
	ai = r
	goto o
G:
	af = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 52319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, af+28825, b)
	a = m.M
	r = g
	goto p
H:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae == 0 {
		ai = f
		goto o
	}
	goto b
t:
	aH = m.G25
	if G != aH {
		goto I
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aI = m.G14
	aJ = m.G26
	if base.F64_eq(a4, float64(0)) != 0 {
		goto J
	}
	I = aI
K:
	c = I
	goto e
u:
	H = aG
	goto v
I:
	J = m.Env.PyObject_RichCompare(m, f, F, int32(2))
	a = m.M
	if J == 0 {
		goto H
	}
	c = J
	goto e
J:
	I = aJ
	goto K
w:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < 0 {
		r = c
		goto p
	}
	O = N
	goto x
z:
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Q < 0 {
		goto b
	}
	R = Q
	goto A
y:
	if 1073741823 < j {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
B:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G33
	if aS != aT {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		h = d
		goto q
	}
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	q = d
	w = W
M:
	if 1073741823 < w {
		h = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
	h = q
q:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	g = m.Env.PyObject_VectorcallMethod(m, aW, b+72, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto g
	}
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		aa = x
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z
N:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if g == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = m.G58
	if ac == aX {
		goto O
	}
	aY = m.G5
	if g != aY {
		goto G
	}
O:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	goto a
L:
	v = m.Env.PyObject_Str(m, d)
	a = m.M
	if v == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	q = v
	w = aU
	goto M
}
func Fn2410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, bd, r, b, be, bf, H, ad, bg, bh, bi, n, ae, bj, bk, bl int32
	var af, bm, bn, ag, ah, s, ai, t, aj, bo, ak, I, J, K, L, al int32
	var u, am, bp, bq, br, bs, an, ao, c, v, ap, aq, ar, N, f, e int32
	var w, p, bt, bu, as, bv, O, at, P, au, av, Q, R, aw, ax, S int32
	var x, ay, az, bw, aA, T, bx, aB, by, aC, bz, bA, bB, aD, bC, d int32
	var U, aE, bD, bE, aF, aG, aH, y, bF, aI, bG, V, aJ, aK, aL, aM int32
	var g, z, h, bH, bI, aN, bJ, W, aO, X, aP, Y, aQ, Z, aR, aS int32
	var bK, bL, bM, o, A, B, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, C, a5, a6, aa, a7, bN, a8, D, a9, ba, E, F, bb, i int32
	var j, k, l, ab, bO, bc, G, ac int32
	_ = bl
	q = 0
	bd = m.G0
	r = bd - 16
	m.G0 = r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch be {
	case 0:
		goto u
	case 1:
		goto v
	default:
		ac = q
	}
j:
	m.G0 = r + 16
	return ac
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2277(m, l0)
	a = m.M
	ac = G
	goto j
a:
	Fn2243(m, l)
	a = m.M
	Fn2243(m, i)
	a = m.M
	Fn2243(m, j)
	a = m.M
	ab = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bO == ab {
		G = ab
		goto b
	}
	bc = m.G1
	Fn2388(m)
	a = m.M
	Fn2266(m, bc+37159, k, bc+777)
	a = m.M
	G = ab
	goto b
c:
	bb = 0
	i = bb
	j = E
	k = F
	l = bb
	goto a
k:
	N = an
	f = ao
	e = ap
	w = aq
	p = ar
l:
	switch N {
	case 0:
		goto w
	default:
	}
	if w != 0 {
		goto x
	}
	g = f
	z = e
	h = p
y:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bH != bI {
		goto z
	}
	if h < aN {
		goto A
	}
	o = g
	A = z
	B = h
e:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	N = 0
	f = o
	e = A
	p = B
	goto l
v:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if l2 == u {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = 1
	ao = am
	c = al
	v = br
	ap = bs
	aq = bp
	ar = bq
	goto k
u:
	bf = m.G5
	if l2 == bf {
		goto C
	}
	H = 0
	ad = 375
	if l2 == H {
		E = H
		F = ad
		goto c
	}
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+38801)
	a = m.M
	E = H
	F = ad
	goto c
C:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		ae = m.G1
		*(*int32)(unsafe.Add(a, uint32(r))) = ae + 98326
		bj = m.G43
		bk = *(*int32)(unsafe.Add(a, uint32(bj)))
		bl = m.Env.PyErr_Format(m, bk, ae+10539, r)
		a = m.M
		E = 0
		F = 375
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = m.G11
	if af == bm {
		goto D
	}
	bn = m.G13
	if af != bn {
		goto E
	}
D:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag <= 1073741823 {
		goto F
	}
	I = q
	J = n
	K = 0
	L = 0
n:
	an = 0
	ao = I
	c = J
	v = K
	ap = L
	aq = q
	ar = q
	goto k
E:
	s = 0
	ai = 375
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t == s {
		E = s
		F = ai
		goto c
	}
	aj = 0
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if ak == aj {
		i = aj
		j = s
		k = ai
		l = t
		goto a
	}
	I = s
	J = t
	K = ak
	L = -1
	goto n
F:
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	ah = 0
	I = q
	J = n
	K = ah
	L = ah
	goto n
B:
	i = u
	j = am
	k = 375
	l = al
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	if C == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		a8 = aa
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = bN
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ac = a8
	goto j
d:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		G = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	G = aZ
	goto b
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
x:
	aR = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aR == 0 {
		goto I
	}
	a0 = f
	a1 = aR
	a2 = e
	a3 = w
	a4 = p
	goto o
w:
	if v != 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != bu {
		goto K
	}
	if as <= e {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bv+e<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at < 1073741824 {
		av = at
		Q = O
		goto q
	}
	R = O
r:
	ax = R
	S = e + 1
L:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	if x == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[29])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aB == 0 {
		goto M
	}
	by = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, T, aA)
	a = m.M
	d = by
N:
	U = 376
	if d != 0 {
		goto O
	}
	i = 0
	j = 0
	k = U
	l = c
	goto a
M:
	bC = m.Env.PyObject_GetAttr(m, T, aA)
	a = m.M
	d = bC
	goto N
P:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto d
	}
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn2288(m, aC, bA)
	a = m.M
	if bB != 0 {
		goto H
	}
	aD = 0
	i = aD
	j = aD
	k = 375
	l = c
	goto a
J:
	aw = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aw == 0 {
		goto P
	}
	ax = aw
	S = e
	goto L
q:
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
	R = Q
	goto r
K:
	if as <= e {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		R = P
		goto r
	}
	av = au
	Q = P
	goto q
O:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = m.G11
	if aE == bD {
		goto Q
	}
	bE = m.G13
	if aE != bE {
		goto R
	}
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		g = d
		z = S
		h = 0
		goto y
	}
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 0
	V = aG
	aJ = d
	aK = aH
	aL = aH
S:
	if 1073741823 < V {
		goto s
	}
	aM = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	N = 1
	f = aJ
	e = S
	w = aK
	p = aL
	goto l
R:
	y = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if y == 0 {
		i = d
		j = 0
		k = U
		l = c
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	if aI == 0 {
		i = d
		j = y
		k = U
		l = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	V = bG
	aJ = y
	aK = aI
	aL = -1
	goto S
i:
	a0 = g
	a1 = Z
	a2 = z
	a3 = 0
	a4 = h + 1
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ + 1
	Z = Y
	goto i
z:
	if h < aN {
		goto T
	}
	o = g
	A = z
	B = h
	goto e
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bJ+h<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if aO < 1073741824 {
		Y = W
		aQ = aO
		goto t
	}
	Z = W
	goto i
T:
	X = *(*int32)(unsafe.Add(a, uint32(g+h<<2+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		Z = X
		goto i
	}
	Y = X
	aQ = aP
	goto t
I:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		o = f
		A = e
		B = p
		goto e
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn2288(m, aS, bL)
	a = m.M
	if bM == 0 {
		i = 0
		j = f
		k = 376
		l = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	o = f
	A = e
	B = p
	goto e
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, c, P, aT, d, aU, aV, aW, aX, Q int32
	var aY, R, z, S, A, B, T, U, C, V, aZ, h, W, D, E, X int32
	var a0, Y, F, f, a1, a2, a3, q, G, Z, H, aa, a4, ab, I, ac int32
	var a5, ad, i, J, a6, K, a7, ae, af, ag, r, ah, ai, a8, a9, ba int32
	var aj, bb, bc, bd, j, ak, al, be, am, an, s, ao, ap, k, aq, ar int32
	var bf, L, t, as, at, bg, bh, l, au, av, aw, ax, ay, bi, az, bj int32
	var bk, bl, bm, bn, u, bo, N, aA, aB, bp, bq, br, bs, v, aC, aD int32
	var bt, bu, bv, bw, aE, aF, bx, O, g, n, aG, aH, aI, by, bz, bA int32
	var bB, bC, bD, bE, bF, o, p, w, bG, x, aJ, aK, y, aL, aM, e int32
	_, _, _, _ = bd, bh, bC, bG
	aN = m.G0
	b = aN - 64
	m.G0 = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aP)
	if aO == 0 {
		goto y
	}
	aQ = m.G1
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+58079)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
z:
	aT = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	if l1 == d {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aW&64 == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if -1 < Q {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aY&64 == 0 {
		goto o
	}
	R = 1
	if l1 == d {
		h = R
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= S {
		goto C
	}
	W = 0
D:
	K = W
p:
	if K == 0 {
		goto E
	}
A:
	a7 = Fn2488(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if 0 <= a7 {
		goto f
	}
a:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	aL = Fn2469(m, l0, y, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aL != 1 {
		goto F
	}
	e = aM
	goto b
f:
	bi = m.G5
	if l3 == bi {
		u = 0
		goto i
	}
	az = 0
	if l3 == az {
		u = az
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bk = m.G28
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+67928)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[30])))
	if a9 != ba {
		goto G
	}
	aj = Fn2485(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	k = aj
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto H
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	e = k
	goto b
g:
	a6 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = a6
	goto p
o:
	if Q&67108864 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto I
	}
	J = 0
s:
	K = J
	goto p
c:
	W = h
	goto D
B:
	C = l1
J:
	if C == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if V != d {
		C = V
		goto J
	}
	h = R
	goto c
C:
	A = z + 16
	B = S + -1
L:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(T == d)
	if T == d {
		h = U
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto L
	}
	h = U
	goto c
K:
	aZ = m.G23
	h = base.B2i32(d == aZ)
	goto c
I:
	E = d + 16
	X = D
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a0 {
		goto N
	}
	Y = X + -1
	if Y != 0 {
		E = E + 4
		X = Y
		goto M
	}
	F = 0
O:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a3&64 == 0 {
		goto d
	}
	q = 1
	if l1 == f {
		i = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Z < 1 {
		goto d
	}
	H = G + 16
	aa = Z
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == f {
		i = q
		goto e
	}
	ab = aa + -1
	if ab == 0 {
		goto d
	}
	H = H + 4
	aa = ab
	goto Q
N:
	J = 1
	goto s
e:
	J = i
	goto s
R:
	i = 0
	goto e
d:
	ad = F + 1
	if ad != D {
		F = ad
		goto O
	}
	goto R
P:
	I = l1
S:
	if I == 0 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ac != f {
		I = ac
		goto S
	}
	i = q
	goto e
T:
	a5 = m.G23
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn2474(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[31])))
	bd = m.Env.PyObject_GetOptionalAttr(m, c, bc, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto U
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	e = am
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto W
	}
	an = 1
X:
	s = Fn2476(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		k = s
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		k = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = s
	goto j
W:
	an = 2
	goto X
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = Fn2475(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn2469(m, l0, l, b+60)
	a = m.M
	if l == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 1 {
		e = ay
		goto b
	}
	Fn2470(m, au, ay, 0)
	a = m.M
	e = ax
	goto b
i:
	bo = m.G5
	if l2 == bo {
		goto Y
	}
	N = l2
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if aB&1073741824 == 0 {
		goto aa
	}
	if N != 0 {
		goto ab
	}
	o = l1
	p = 0
	w = aA
m:
	m.Env.PyErr_SetObject(m, w, o)
	a = m.M
	if u == 0 {
		goto ac
	}
	bG = m.Env.PyException_SetTraceback(m, o, u)
	a = m.M
ac:
	if p == 0 {
		goto a
	}
	x = p
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
Y:
	N = 0
	goto Z
aa:
	if -1 < aB {
		goto u
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bs&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if aC&1073741824 == 0 {
		aE = aC
		goto v
	}
	aD = 0
	if v != l1 {
		goto af
	}
	o = l2
	p = aD
	w = l1
	goto m
ab:
	bp = m.G1
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+61436)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+47931)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if by&64 == 0 {
		goto ag
	}
	o = n
	p = n
	w = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	g = O
	goto n
v:
	if aE&67108864 == 0 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		g = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
	g = l2
	goto n
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	aE = bw
	goto v
ae:
	bu = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bu
	goto x
af:
	bt = m.Env.PyObject_IsSubclass(m, v, l1)
	a = m.M
	switch bt + 1 {
	case 0:
		goto a
	case 1:
		goto ai
	default:
		o = l2
		p = aD
		w = v
		goto m
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bx = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bx
	goto x
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+96686, b)
	a = m.M
	x = n
	goto ad
F:
	Fn2470(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aE, b, d, z, A, g, B, C, aF, v, w, D, E, F, aG int32
	var aH, h, G, H, I, J, K, L, N, O, P, Q, r, R, s, aI int32
	var aJ, aK, c, S, aL, x, aM, q, T, U, aN, aO, aP, V, e, f int32
	var aQ, W, aR, aS, X, aT, aU, aV, aW, Y, i, Z, aa, ab, ac, aX int32
	var ad, aY, ae, aZ, a0, af, t, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, a1, k, ar, y, n, o, as, at, p, au, av, aw, ax, ay int32
	var u, a2, a3, a4, az, aA, aB, aC, aD, l int32
	var a5 int64
	_, _ = aK, a4
	j = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == j {
		l = j
		goto b
	}
	z = 1
	if z < l2 {
		goto t
	}
	A = z
u:
	g = m.Env.PyTuple_FromArray(m, l1+4, A+-1)
	a = m.M
	if g != 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		l = j
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C == 0 {
		ay = j
		goto h
	}
	l = j
b:
	m.G0 = b + 80
	return l
a:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aD = m.G1
	Fn2841(m, aD+84257, 77, aD+2281)
	a = m.M
	l = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107136
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+106516, b+32)
	a = m.M
	goto a
h:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = ay
	goto b
v:
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	if l2 == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
w:
	E = 1
	if l2 < E {
		goto y
	}
	F = E
z:
	aG = m.G1
	aH = Fn2888(m, l3, l1+l2<<2, b+64, d, b+76, F, v, aG+86993, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH < 0 {
		goto A
	}
	if 0 < l2 {
		c = h
		goto e
	}
	G = (1 - l2) & 7
	if G == 0 {
		L = l2
		goto B
	}
	H = l2
	I = G
C:
	if h == 0 {
		goto k
	}
	J = H + 1
	K = I + -1
	if K != 0 {
		H = J
		I = K
		goto C
	}
	L = J
B:
	if uint32(l2+6) < 7 {
		c = h
		goto e
	}
	N = L + -1
D:
	if h == 0 {
		goto k
	}
	O = N + 8
	if O != 0 {
		N = O
		goto D
	}
	c = h
e:
	S = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aL, x, aM)
	a = m.M
	if q == 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		e = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	e = q
m:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	if W == 0 {
		goto F
	}
	aR = m.G1
	aS = m.Env.Py_EnterRecursiveCall(m, aR+14034)
	a = m.M
	if aS != 0 {
		goto d
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		i = X
		goto n
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT != 0 {
		goto d
	}
	aU = m.G1
	aV = m.G24
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+53068)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		k = c
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		k = c
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		k = c
		goto c
	}
	aq = f
G:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = a1
c:
	ar = m.G1
	Fn2841(m, ar+84257, 93, ar+2281)
	a = m.M
	y = 0
	if k == y {
		p = y
		goto f
	}
	n = k
	o = y
g:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		p = o
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		p = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
f:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		l = p
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		l = p
		goto b
	}
	ay = p
	goto h
t:
	A = l2
	goto u
l:
	if l2 < 1 {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto e
y:
	F = l2
	goto z
A:
	if h == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107136
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106516, b)
	a = m.M
	goto a
E:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto J
	}
	aN = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, U, aO)
	a = m.M
	if aP == 0 {
		k = c
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	V = Fn2847(m, x)
	a = m.M
	if V == 0 {
		k = c
		goto c
	}
	e = V
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ae == 0 {
		goto K
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, i)
	a = m.M
	af = aZ
L:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if af < 0 {
		goto M
	}
	if 1073741823 < t {
		goto s
	}
	ag = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		n = c
		o = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	n = c
	o = aj
	goto g
F:
	Y = m.Env.PyObject_Call(m, e, g, f)
	a = m.M
	if Y == 0 {
		goto d
	}
	i = Y
	goto n
K:
	a0 = m.Env.PyObject_SetAttr(m, c, ad, i)
	a = m.M
	af = a0
	goto L
M:
	if 1073741823 < t {
		goto N
	}
	ak = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak == 0 {
		aq = i
		goto G
	}
N:
	al = m.G1
	Fn2841(m, al+84257, 93, al+2281)
	a = m.M
	n = c
	o = 0
	goto g
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ax, b, ay, s, t, C, az, aA, j, o, aB, aC, aD, p, D int32
	var d, aE, E, aF, F, aG, q, aH, aI, aJ, G, H, aK, f, u, I int32
	var J, aL, aM, e, K, v, L, N, O, aN, aO, aP, aQ, P, Q, R int32
	var S, T, aR, w, aS, l, U, V, aT, aU, aV, W, aW, X, aX, Y int32
	var aY, aZ, c, r, x, Z, y, a0, a1, k, aa, a2, a3, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, z, al, am, an, ao, g, ap, aq, ar int32
	var as, at, A, h, i, au, av, aw, n int32
	var a4 int64
	_, _ = aD, aJ
	B = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ay = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == B {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107136
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+106516, b)
	a = m.M
b:
	aw = m.G1
	Fn3552(m, aw+11031, 168, aw+3459)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	u = 169
	if f == 0 {
		g = u
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
s:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto e
	}
	v = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		N = v
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto e
	}
	N = L
t:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if e == 0 {
		g = u
		goto a
	}
	aN = m.G26
	if e == aN {
		goto j
	}
	aO = m.G14
	if e == aO {
		goto j
	}
	aP = m.G5
	if e != aP {
		goto u
	}
j:
	aQ = m.G26
	Q = base.B2i32(e == aQ)
v:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if Q == 0 {
		goto w
	}
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aR, w, aS)
	a = m.M
	if l == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		h = d
		i = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	h = d
	i = l
c:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		n = i
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto d
y:
	aK = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	f = aK
	goto i
z:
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
f:
	aE = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[37])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if F == 0 {
		goto y
	}
	aG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	f = aG
	goto i
g:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto f
h:
	az = m.G1
	aA = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, s, az+11061)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < 0 {
		goto z
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 11061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107136
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+106516, b+32)
	a = m.M
	goto b
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
l:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3552(m, as+11031, ar, as+3459)
	a = m.M
	A = 0
	if at == A {
		n = A
		goto d
	}
	h = at
	i = A
	goto c
a:
	ap = m.G1
	Fn3552(m, ap+11031, g, ap+3459)
	a = m.M
	h = d
	i = 0
	goto c
C:
	if 1073741823 < y {
		g = r
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		am = z
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = r
		goto a
	}
	am = al
D:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ao = 171
	if an == 0 {
		aq = c
		ar = ao
		goto l
	}
	g = ao
	goto a
E:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		g = u
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	ak = 169
	if aj != 0 {
		g = ak
		goto a
	}
	aq = e
	ar = ak
	goto l
u:
	P = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if P < 0 {
		goto E
	}
	Q = P
	goto v
w:
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Y == 0 {
		goto F
	}
	aY = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = aY
G:
	r = 171
	if c == 0 {
		g = r
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		y = x
		goto H
	}
	Z = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	y = Z
H:
	a0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a1 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	if k == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
I:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[42])))
	ab = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), k)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ab == 0 {
		g = r
		goto a
	}
	h = d
	i = ab
	goto c
x:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto p
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, V, aU)
	a = m.M
	if aV != 0 {
		goto J
	}
	g = 170
	goto a
p:
	W = Fn3555(m, w)
	a = m.M
	if W != 0 {
		h = d
		i = W
		goto c
	}
	g = 170
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
F:
	aZ = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = aZ
	goto G
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aD, b, aE, l, t, H, aF, aG, u, I, v, w, x, y, J int32
	var z, K, A, aH, L, N, O, B, P, C, Q, R, aI, g, S, T int32
	var U, V, W, X, Y, Z, n, aa, o, aJ, aK, aL, h, aM, ab, ac int32
	var aN, D, aO, i, ad, ae, aP, aQ, aR, af, c, aS, ag, aT, ah, aU int32
	var aV, d, p, ai, aW, aX, E, F, aj, ak, al, am, e, j, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, f, q, ax, ay, r, aY, aZ, a0 int32
	var az, a1, a2, a3, s, aA, aB, aC, k int32
	var a4 int64
	_, _, _ = aL, a0, a3
	G = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	aE = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	if l3 == G {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 17719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+106516, b)
	a = m.M
c:
	aC = m.G1
	Fn3724(m, aC+17698, 26, aC+1218)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az + 17719
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, az+107092, b+64)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 17719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107136
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+106516, b+32)
	a = m.M
	goto b
e:
	aM = m.G5
	if h != aM {
		goto r
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto a
	}
	f = ab
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		k = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		k = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto d
g:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	h = n
	goto e
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto t
	}
	u = l2 << 2
	I = l1 + u
	v = b + 88 + u
	w = 0
u:
	x = w << 2
	y = *(*int32)(unsafe.Add(a, uint32(l3+16+x)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J == 0 {
		goto v
	}
	z = v + 4
	K = J
	A = b + 80 + u
w:
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if aH == y {
		goto x
	}
	L = 4
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N != 0 {
		z = z + L
		K = N
		A = A + L
		goto w
	}
v:
	O = Fn3763(m, y, b+88, v, b+84)
	a = m.M
	if O != 1 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(I+x)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
A:
	R = w + 1
	if R != l {
		w = R
		goto u
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if 0 < l2 {
		h = g
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto C
	}
	T = l2
	U = S
D:
	if g == 0 {
		goto i
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto D
	}
	X = V
C:
	if uint32(l2+6) < 7 {
		h = g
		goto e
	}
	Y = X + -1
E:
	if g == 0 {
		goto i
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto E
	}
	h = g
	goto e
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto h
y:
	if O != -1 {
		goto q
	}
	goto b
t:
	aI = Fn3764(m, l3, b+88, b+80, l2, l)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto B
x:
	C = *(*int32)(unsafe.Add(a, uint32(I+x)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto A
a:
	aw = m.G1
	Fn3724(m, aw+17698, 27, aw+1218)
	a = m.M
	f = 0
	goto j
r:
	ac = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aN, D, aO)
	a = m.M
	if i == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		c = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	c = i
k:
	aS = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[46])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ah == 0 {
		goto I
	}
	aU = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = aU
J:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto K
	}
	if 1073741823 < p {
		goto l
	}
	ai = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G32
	if aW == aX {
		goto L
	}
	e = 0
	j = d
	an = b + 92
	ao = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	ap = 0
	aq = Fn3722(m, j, an, ao, ap)
	a = m.M
	if e == ap {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if aq == 0 {
		goto a
	}
	f = aq
	goto j
H:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto N
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, ae, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	af = Fn3725(m, D)
	a = m.M
	if af == 0 {
		goto a
	}
	c = af
	goto k
I:
	aV = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = aV
	goto J
K:
	if 1073741823 < p {
		goto a
	}
	av = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
O:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
P:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	e = F
	j = E
	an = b + 88
	ao = 2
	goto M
}
func Fn4028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, L, az, s, N, B, O, C, P, D, aA, aB, E, Q, F int32
	var R, t, aC, aD, aE, G, aF, aG, S, H, I, T, aH, U, V, J int32
	var h, i, aI, aJ, aK, aL, W, X, u, K, Y, aM, Z, aa, l, aN int32
	var aO, ab, ac, ad, ae, af, c, ag, v, d, ah, aP, aQ, aR, ai, aS int32
	var aT, aU, n, aj, aV, aW, aX, aY, e, o, p, ak, al, j, k, am int32
	var g, f, an, ao, w, ap, aq, x, ar, as, q, y, aZ, a0, a1, z int32
	var at, au, A, av, aw, ax, r int32
	var a2 int64
	_, _, _ = aE, aN, a1
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 66198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+106516, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	ax = m.G1
	Fn3811(m, ax+66169, 5069, ax+1634)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 66198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+106516, b+32)
	a = m.M
	goto c
t:
	q = h + 2
	goto b
u:
	q = h + 3
	goto b
f:
	X = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[50])))
	if Y < 1 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aM != 12 {
		goto n
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50]))) = aa
	l = *(*int32)(unsafe.Add(a, uint32(Z+938036+aa<<2)+2636))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aN = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
w:
	v = 5109
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = v
		k = c
		goto a
	}
	ah = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[52])))
	aR = m.Env.PyDict_SetItem(m, d, aP, aQ)
	a = m.M
	if aR < 0 {
		goto i
	}
	ai = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[53])))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[52])))
	aU = m.Env.PyDict_SetItem(m, d, aS, aT)
	a = m.M
	if aU < 0 {
		goto i
	}
	n = m.G1
	aj = 0
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	e = Fn3795(m, n+763864, aj, aV, c, aW, aX, aY)
	a = m.M
	if e == aj {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		g = c
		f = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	f = e
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		r = f
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
p:
	S = (2 - l2) & 3
	if S == 0 {
		J = l2
		goto x
	}
	H = l2
	I = b + 72 + l2<<2
	T = S
y:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		q = H
		goto b
	}
	U = H + 1
	V = T + -1
	if V != 0 {
		H = U
		I = I + 4
		T = V
		goto y
	}
	J = U
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = J
	i = b + 72 + J<<2
z:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == 0 {
		q = h
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aJ != 0 {
		goto A
	}
	q = h + 1
	goto b
q:
	G = 0
	aF = m.G1
	aG = Fn3972(m, l3, N, b+56, G, b+72, l2, s, aF+66198, G)
	a = m.M
	if aG < G {
		goto c
	}
	goto p
l:
	if l2 != 2 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aA = m.G1
	aB = Fn3972(m, l3, N, b+56, D, b+72, l2, s, aA+66198, D)
	a = m.M
	if aB < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
A:
	aK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aL == 0 {
		goto u
	}
	W = h + 4
	if W != 2 {
		h = W
		i = i + 16
		goto z
	}
	goto f
a:
	am = m.G1
	Fn3811(m, am+66169, j, am+1634)
	a = m.M
	g = k
	f = 0
	goto g
n:
	aO = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ab = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto v
	}
	ac = 5069
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ac
		k = ad
		goto a
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = ac
	k = af
	goto a
i:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		j = v
		k = c
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		j = v
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = v
	k = c
	goto a
}
func Fn4597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, I, az, q, J, x, K, y, L, aA, aB, z, N, A, O int32
	var r, aC, aD, aE, aF, aG, P, B, C, Q, aH, R, S, D, g, h int32
	var aI, aJ, aK, aL, T, U, s, d, aM, E, aN, l, V, W, aO, aP int32
	var aQ, X, e, Y, Z, aa, ab, ac, ad, F, aR, ae, aS, af, aT, aU int32
	var f, aV, ag, aW, ah, aX, aY, i, ai, aj, ak, al, aZ, a0, n, am int32
	var G, an, H, ao, j, k, ap, aq, c, t, ar, as, o, u, a1, a2 int32
	var a3, v, at, au, w, av, aw, ax, p int32
	var a4 int64
	_, _ = aE, a3
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 91780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29060
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+106516, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	ax = m.G1
	Fn4497(m, ax+91249, 72, ax+1938)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 91780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+106516, b+32)
	a = m.M
	goto b
u:
	o = g + 2
	goto a
v:
	o = g + 3
	goto a
e:
	U = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aM, E, aN)
	a = m.M
	if l == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		e = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
	e = l
m:
	Y = m.Env.PyObject_IsInstance(m, s, e)
	a = m.M
	if Y == -1 {
		G = e
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if Y != 0 {
		goto x
	}
	ab = m.G14
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		F = ab
		goto y
	}
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	F = ad
y:
	if d != 0 {
		j = d
		k = F
		goto f
	}
	c = F
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = c
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		p = c
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		p = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = c
	goto d
o:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
A:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if aH == 0 {
		o = B
		goto a
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto A
	}
	D = R
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 72 + D<<2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI == 0 {
		o = g
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aJ != 0 {
		goto C
	}
	o = g + 1
	goto a
r:
	aF = m.G1
	aG = Fn4584(m, l3, J, b+56, b+72, l2, q, aF+91780)
	a = m.M
	if aG < 0 {
		goto b
	}
	goto o
k:
	if l2 != 2 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aA = m.G1
	aB = Fn4584(m, l3, J, b+56, b+72, l2, q, aA+91780)
	a = m.M
	if aB < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
C:
	aK = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aL == 0 {
		goto v
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto B
	}
	goto e
f:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		c = k
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		c = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = k
	goto g
i:
	Fn4479(m, G)
	a = m.M
	an = m.G1
	Fn4497(m, an+91249, 73, an+1938)
	a = m.M
	H = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == H {
		c = H
		goto g
	}
	j = ao
	k = H
	goto f
j:
	G = 0
	goto i
w:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto H
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, W, aP)
	a = m.M
	if aQ == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn4500(m, E)
	a = m.M
	if X == 0 {
		goto j
	}
	e = X
	goto m
x:
	aR = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if af == 0 {
		goto I
	}
	aT = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = aT
J:
	if f == 0 {
		goto j
	}
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[62])))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ah == 0 {
		goto K
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, s, ag)
	a = m.M
	i = aX
L:
	if i == 0 {
		G = f
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aZ = m.G14
	a0 = m.G26
	if f == i {
		goto M
	}
	n = aZ
N:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		j = d
		k = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	j = d
	k = n
	goto f
I:
	aU = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = aU
	goto J
K:
	aY = m.Env.PyObject_GetAttr(m, s, ag)
	a = m.M
	i = aY
	goto L
M:
	n = a0
	goto N
}
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aw, b, ax, u, v, D, ay, az, e, p, aA, aB, aC, q, E int32
	var r, aD, F, G, H, s, aE, aF, aG, I, J, K, aH, w, aI, i int32
	var L, N, aJ, aK, aL, O, c, P, aM, x, aN, j, Q, R, aO, aP int32
	var aQ, S, d, aR, aS, y, z, T, U, V, W, k, g, X, Y, l int32
	var Z, aa, ab, ac, aT, aU, A, B, ad, ae, af, ag, n, h, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, f, t, at, au, av, o int32
	var aV int64
	_, _ = aC, aG
	C = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ax = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == C {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 71460
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107136
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+106516, b)
	a = m.M
a:
	av = m.G1
	Fn4497(m, av+71432, 166, av+1938)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = f
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto c
t:
	K = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[64])))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aH, w, aI)
	a = m.M
	if i == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	c = i
k:
	P = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[60])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[61])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if j == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	d = j
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G32
	if aR == aS {
		goto w
	}
	k = d
	g = 0
	X = b + 60
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn4495(m, k, X, Y)
	a = m.M
	if g == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if l == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G32
	if aT == aU {
		goto y
	}
	n = c
	h = 0
	ah = b + 60
	ai = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn4495(m, n, ah, ai)
	a = m.M
	if h == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	f = aj
	goto d
A:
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
h:
	aD = m.G5
	if r != aD {
		goto t
	}
	F = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		f = F
		goto d
	}
	H = m.G14
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	f = H
	goto d
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = q
	goto h
j:
	ay = m.G1
	az = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, u, ay+71460)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto A
	}
	if l2 != 0 {
		r = e
		goto h
	}
	if e != 0 {
		r = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107136
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+106516, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
b:
	as = m.G1
	Fn4497(m, as+71432, 169, as+1938)
	a = m.M
	f = 0
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto D
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, N, aK)
	a = m.M
	if aL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	O = Fn4500(m, w)
	a = m.M
	if O == 0 {
		goto b
	}
	c = O
	goto k
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
v:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto E
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn4500(m, x)
	a = m.M
	if S == 0 {
		goto f
	}
	d = S
	goto l
w:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
G:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	g = z
	X = b + 56
	Y = 2
	goto x
y:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
H:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = A
	h = B
	ah = b + 56
	ai = 2
	goto z
}
func Fn4610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aw, b, ax, u, v, D, ay, az, e, p, aA, aB, aC, q, E int32
	var r, aD, F, G, H, s, aE, aF, aG, I, J, K, aH, w, aI, i int32
	var L, N, aJ, aK, aL, O, c, P, aM, x, aN, j, Q, R, aO, aP int32
	var aQ, S, d, aR, aS, y, z, T, U, V, W, k, g, X, Y, l int32
	var Z, aa, ab, ac, aT, aU, A, B, ad, ae, af, ag, n, h, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, f, t, at, au, av, o int32
	var aV int64
	_, _ = aC, aG
	C = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ax = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == C {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 71505
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107136
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+106516, b)
	a = m.M
a:
	av = m.G1
	Fn4497(m, av+71477, 196, av+1938)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = f
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto c
t:
	K = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[65])))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aH, w, aI)
	a = m.M
	if i == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	c = i
k:
	P = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[60])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[61])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if j == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	d = j
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G32
	if aR == aS {
		goto w
	}
	k = d
	g = 0
	X = b + 60
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn4495(m, k, X, Y)
	a = m.M
	if g == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if l == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G32
	if aT == aU {
		goto y
	}
	n = c
	h = 0
	ah = b + 60
	ai = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn4495(m, n, ah, ai)
	a = m.M
	if h == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	f = aj
	goto d
A:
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
h:
	aD = m.G5
	if r != aD {
		goto t
	}
	F = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		f = F
		goto d
	}
	H = m.G14
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	f = H
	goto d
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = q
	goto h
j:
	ay = m.G1
	az = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, u, ay+71505)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto A
	}
	if l2 != 0 {
		r = e
		goto h
	}
	if e != 0 {
		r = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107136
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+106516, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
b:
	as = m.G1
	Fn4497(m, as+71477, 199, as+1938)
	a = m.M
	f = 0
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto D
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, N, aK)
	a = m.M
	if aL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	O = Fn4500(m, w)
	a = m.M
	if O == 0 {
		goto b
	}
	c = O
	goto k
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
v:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto E
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn4500(m, x)
	a = m.M
	if S == 0 {
		goto f
	}
	d = S
	goto l
w:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
G:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	g = z
	X = b + 56
	Y = 2
	goto x
y:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
H:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = A
	h = B
	ah = b + 56
	ai = 2
	goto z
}
func Fn5866(m *base.Module) int32 {
	a := m.M
	var s, b, t, u, i, f, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, j int32
	var d, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, k, c, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, l, e, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, n, g, bm, bn, bo, bp, o, h, bq, br, bs, p int32
	var bt, bu, q, r int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	s = m.G0
	b = s - 144
	m.G0 = b
	t = m.G62
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = m.G1
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66]))) = i
	if i == 0 {
		goto a
	}
	f = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bx
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	j = m.Env.PyTuple_FromArray(m, b, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	bA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	k = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	bD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bD
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	l = m.Env.PyTuple_FromArray(m, b, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bF
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	n = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = n
	if n == 0 {
		goto a
	}
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	o = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	p = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))) = p
	if p == 0 {
		goto a
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = m.G1
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[109]))) = q
	if q != 0 {
		r = 0
		goto b
	}
a:
	r = -1
b:
	m.G0 = b + 144
	return r
}
func Fn6060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, y, z, G, at, au, i, q, av, aw, ax, r, H int32
	var h, ay, I, az, J, aA, s, aB, aC, aD, K, L, aE, g, j, aF int32
	var N, aG, O, aH, aI, c, P, Q, R, A, aJ, S, T, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, t, U, aV, u, B, V, e, aW int32
	var W, aX, X, aY, aZ, d, C, a0, Y, Z, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, v, bc, D, w, aa, f, ab, bd, be, ac, bf int32
	var bg, E, ad, ae, af, ag, ah, ai, k, l, n, aj, ak, al, am, an int32
	var o, x, ao, ap, aq, p int32
	var bh int64
	_, _ = ax, aD
	F = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	as = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == F {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107136
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+106516, b)
	a = m.M
a:
	aq = m.G1
	Fn5981(m, aq+90076, 139, aq+1665)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if g == j {
		k = j
		l = j
		n = j
		goto c
	}
	aF = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[112])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if O == 0 {
		goto s
	}
	aH = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = aH
t:
	if c != 0 {
		goto u
	}
	P = 0
	k = g
	l = P
	n = P
c:
	Fn5952(m, k)
	a = m.M
	Fn5952(m, l)
	a = m.M
	Fn5952(m, n)
	a = m.M
	aj = m.G1
	Fn5981(m, aj+90076, 140, aj+1665)
	a = m.M
	o = j
v:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		p = o
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	goto b
w:
	aE = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	g = aE
	goto i
x:
	if i == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[111])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if J == 0 {
		goto w
	}
	aA = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	g = aA
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	h = r
	goto d
h:
	at = m.G1
	au = Fn6038(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+90471)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		h = i
		goto d
	}
	if i != 0 {
		h = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 90471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107136
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+106516, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
A:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	o = ah
	goto v
s:
	aI = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aI
	goto t
u:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G33
	if A != aJ {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto C
	}
	e = c
e:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[114])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto D
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	d = aY
E:
	if d != 0 {
		goto F
	}
	ai = 0
G:
	k = e
	l = 0
	n = ai
	goto c
m:
	if 1073741823 < B {
		e = u
		goto e
	}
	V = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		e = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto e
B:
	aK = m.G27
	if A != aK {
		goto H
	}
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aN
n:
	if t != 0 {
		goto I
	}
	U = 0
	k = U
	l = c
	n = U
	goto c
C:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	u = c
	B = T
	goto m
H:
	aO = m.G25
	if A == aO {
		aP = m.G25
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aR
		goto n
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[113])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	t = aU
	goto n
I:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	B = aV
	goto m
D:
	aZ = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	d = aZ
	goto E
F:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G33
	if C != a0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto K
	}
	f = d
f:
	ab = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 2
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = 25
	af = 31
	ag = 7
	ah = Fn6061(m, b+64, bf+bg+E, ad<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ad)>>(uint(E)%32))&ag|(ac<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ac)>>(uint(E)%32))&ag))
	a = m.M
	if ah != 0 {
		goto A
	}
	ai = f
	goto G
o:
	if 1073741823 < D {
		f = w
		goto f
	}
	aa = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		f = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto f
J:
	a1 = m.G27
	if C != a1 {
		goto L
	}
	a2 = m.G27
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = a4
p:
	if v != 0 {
		goto M
	}
	k = e
	l = d
	n = 0
	goto c
K:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	D = Z
	w = d
	goto o
L:
	a5 = m.G25
	if C == a5 {
		a6 = m.G25
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[113])))
	bb = m.Env.PyObject_Format(m, d, ba)
	a = m.M
	v = bb
	goto p
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bc
	w = v
	goto o
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, y, z, G, at, au, i, q, av, aw, ax, r, H int32
	var h, ay, I, az, J, aA, s, aB, aC, aD, K, L, aE, g, j, aF int32
	var N, aG, O, aH, aI, c, P, Q, R, A, aJ, S, T, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, t, U, aV, u, B, V, e, aW int32
	var W, aX, X, aY, aZ, d, C, a0, Y, Z, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, v, bc, D, w, aa, f, ab, bd, be, ac, bf int32
	var bg, E, ad, ae, af, ag, ah, ai, k, l, n, aj, ak, al, am, an int32
	var o, x, ao, ap, aq, p int32
	var bh int64
	_, _ = ax, aD
	F = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	as = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == F {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107136
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+106516, b)
	a = m.M
a:
	aq = m.G1
	Fn5981(m, aq+89690, 611, aq+1665)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if g == j {
		k = j
		l = j
		n = j
		goto c
	}
	aF = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[112])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if O == 0 {
		goto s
	}
	aH = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = aH
t:
	if c != 0 {
		goto u
	}
	P = 0
	k = g
	l = P
	n = P
c:
	Fn5952(m, k)
	a = m.M
	Fn5952(m, l)
	a = m.M
	Fn5952(m, n)
	a = m.M
	aj = m.G1
	Fn5981(m, aj+89690, 612, aj+1665)
	a = m.M
	o = j
v:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		p = o
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	goto b
w:
	aE = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	g = aE
	goto i
x:
	if i == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[111])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if J == 0 {
		goto w
	}
	aA = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	g = aA
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	h = r
	goto d
h:
	at = m.G1
	au = Fn6038(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+90471)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		h = i
		goto d
	}
	if i != 0 {
		h = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 90471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107136
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+106516, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
A:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	o = ah
	goto v
s:
	aI = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aI
	goto t
u:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G33
	if A != aJ {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto C
	}
	e = c
e:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[114])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto D
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	d = aY
E:
	if d != 0 {
		goto F
	}
	ai = 0
G:
	k = e
	l = 0
	n = ai
	goto c
m:
	if 1073741823 < B {
		e = u
		goto e
	}
	V = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		e = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto e
B:
	aK = m.G27
	if A != aK {
		goto H
	}
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aN
n:
	if t != 0 {
		goto I
	}
	U = 0
	k = U
	l = c
	n = U
	goto c
C:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	u = c
	B = T
	goto m
H:
	aO = m.G25
	if A == aO {
		aP = m.G25
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aR
		goto n
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[113])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	t = aU
	goto n
I:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	B = aV
	goto m
D:
	aZ = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	d = aZ
	goto E
F:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G33
	if C != a0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto K
	}
	f = d
f:
	ab = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 2
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = 25
	af = 31
	ag = 7
	ah = Fn6061(m, b+64, bf+bg+E, ad<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ad)>>(uint(E)%32))&ag|(ac<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ac)>>(uint(E)%32))&ag))
	a = m.M
	if ah != 0 {
		goto A
	}
	ai = f
	goto G
o:
	if 1073741823 < D {
		f = w
		goto f
	}
	aa = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		f = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto f
J:
	a1 = m.G27
	if C != a1 {
		goto L
	}
	a2 = m.G27
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = a4
p:
	if v != 0 {
		goto M
	}
	k = e
	l = d
	n = 0
	goto c
K:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	D = Z
	w = d
	goto o
L:
	a5 = m.G25
	if C == a5 {
		a6 = m.G25
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[113])))
	bb = m.Env.PyObject_Format(m, d, ba)
	a = m.M
	v = bb
	goto p
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bc
	w = v
	goto o
}
func Fn6581(m *base.Module, l0 int32) {
	a := m.M
	var aD, aE, aF, aG, aH, aI, aJ, b, C, D, c, E, F, d, G, H int32
	var e, I, J, f, K, L, g, N, O, h, P, Q, i, R, S, j int32
	var T, U, k, V, W, l, X, Y, n, Z, aa, o, ab, ac, p, ad int32
	var ae, q, af, ag, r, ah, ai, s, aj, ak, t, al, am, u, an, ao int32
	var v, ap, aq, w, ar, as, x, at, au, y, av, aw, z, ax, ay, A int32
	var az, aA, aK, aB, B, aL, aC, aM int32
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+196))
	if aE == 0 {
		goto a
	}
	aF = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aF != 0 {
		goto a
	}
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if aI != aG+3480 {
		goto a
	}
	aJ = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aJ != 0 {
		goto A
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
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
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[117])))
	if 7 < B {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if aL != 108 {
		goto B
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[117]))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(aC+960100+B<<2)+uint32(_consts[118]))) = l0
	return
A:
	return
B:
	aM = *(*int32)(unsafe.Add(a, uint32(aB)+160))
	m.T0[aM].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto A
}
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, av, b, aw, u, v, C, w, ax, ay, e, r, az, aA, aB, s int32
	var D, d, E, F, aC, x, aD, h, G, t, aE, aF, aG, H, I, J int32
	var aH, aI, aJ, K, L, f, i, j, N, O, P, Q, aK, aL, c, R int32
	var S, T, U, V, W, X, Y, aM, y, aN, k, Z, aa, aO, aP, aQ int32
	var ab, g, aR, aS, l, ac, ad, ae, af, ag, ah, ai, aj, ak, aT, n int32
	var al, am, z, an, ao, ap, aq, ar, A, as, o, p, at, au, q int32
	var aU int64
	_, _ = aB, aG
	B = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	aw = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == B {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55862
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107136
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+106516, b)
	a = m.M
b:
	L = m.G1
	Fn6255(m, L+55846, 1015, L+2714)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
d:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		q = o
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto c
a:
	ar = m.G1
	Fn6255(m, ar+55846, 1016, ar+2714)
	a = m.M
	A = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == A {
		q = A
		goto c
	}
	o = A
	p = as
	goto d
i:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aL, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
x:
	Y = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[120])))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, y, aN)
	a = m.M
	if k == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		g = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	g = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if l == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ak = m.G26
	aT = m.G14
	if l == ak {
		goto z
	}
	n = aT
A:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		o = n
		p = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	o = n
	p = d
	goto d
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto s
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if j == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q == 0 {
		aq = j
		goto i
	}
	goto a
e:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto w
	}
	j = f
	goto r
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto C
	}
	aH = m.G20
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, J, aI)
	a = m.M
	if aJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	K = Fn6258(m, x)
	a = m.M
	if K != 0 {
		f = K
		goto e
	}
D:
	j = 0
	goto r
E:
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
F:
	F = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aC, x, aD)
	a = m.M
	if h == 0 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		f = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	f = h
	goto e
g:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto f
h:
	w = 0
	ax = m.G1
	ay = Fn6687(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, ax+55862, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay < w {
		goto E
	}
	if l2 != 0 {
		d = e
		goto f
	}
	if e != 0 {
		d = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 55862
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107136
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106516, b+32)
	a = m.M
	goto b
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto h
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto a
	}
	z = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		ao = z
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	ao = an
I:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	aq = c
	goto i
y:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto J
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, aa, aP)
	a = m.M
	if aQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ab = Fn6258(m, y)
	a = m.M
	if ab == 0 {
		goto t
	}
	g = ab
	goto m
z:
	n = ak
	goto A
}
func Fn6835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aq, b, ar, u, v, A, w, as, at, g, p, au, av, aw, q int32
	var B, e, C, D, ax, ay, f, E, F, G, az, x, aA, l, H, r int32
	var aB, aC, aD, I, J, K, aE, aF, aG, L, h, N, O, P, Q, R int32
	var S, aH, T, aI, U, aJ, aK, c, aL, aM, aN, aO, V, W, i, X int32
	var aP, y, Y, aQ, aR, d, aS, aT, Z, aa, ab, aU, aV, n, ac, s int32
	var ad, ae, af, ag, ah, ai, aj, ak, j, al, am, k, t, an, ao, ap int32
	var o int32
	var aW int64
	_, _ = aw, aD
	z = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ar = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == z {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61849
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107136
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+106516, b)
	a = m.M
a:
	ap = m.G1
	Fn6255(m, ap+61833, 1733, ap+2714)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = k
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		o = k
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = k
	goto e
c:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		k = j
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		k = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = j
	goto f
l:
	j = 0
	goto c
g:
	ak = m.G1
	Fn6255(m, ak+61833, 1735, ak+2714)
	a = m.M
	goto l
v:
	aj = m.G1
	Fn6255(m, aj+61833, 1734, aj+2714)
	a = m.M
	k = 0
	goto f
h:
	N = m.Env.PyObject_IsInstance(m, f, h)
	a = m.M
	if N == -1 {
		s = h
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if N != 0 {
		goto w
	}
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		j = Q
		goto c
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	j = S
	goto c
x:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto y
	}
	aE = m.G20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, K, aF)
	a = m.M
	if aG == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	L = Fn6258(m, x)
	a = m.M
	if L == 0 {
		goto g
	}
	h = L
	goto h
z:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
A:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto o
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto v
	}
	G = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[126])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, az, x, aA)
	a = m.M
	if l == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	h = l
	goto h
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto i
k:
	w = 0
	as = m.G1
	at = Fn6687(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, as+61849, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at < w {
		goto z
	}
	if l2 != 0 {
		e = g
		goto i
	}
	if g != 0 {
		e = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 61849
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107136
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+106516, b+32)
	a = m.M
	goto a
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto k
b:
	ai = m.G1
	Fn6255(m, ai+61833, 1735, ai+2714)
	a = m.M
	goto l
p:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
D:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto b
	}
	ah = c
	goto p
m:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae == 0 {
		ah = s
		goto p
	}
	goto b
w:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[127])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if U == 0 {
		goto E
	}
	aJ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	c = aJ
F:
	if c == 0 {
		goto g
	}
	aL = m.G26
	if c == aL {
		goto q
	}
	aM = m.G14
	if c == aM {
		goto q
	}
	aN = m.G5
	if c != aN {
		goto G
	}
q:
	aO = m.G26
	W = base.B2i32(c == aO)
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 0 {
		goto I
	}
	if 1073741823 < i {
		goto r
	}
	X = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aP = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128])))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		d = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[128])))
	d = aR
d:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[129])))
	Z = m.Env.PySequence_Contains(m, d, aT)
	a = m.M
	if Z < 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aU = m.G14
	aV = m.G26
	if Z == 1 {
		goto K
	}
	n = aU
L:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
	j = n
	goto c
E:
	aK = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	c = aK
	goto F
G:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if V < 0 {
		goto D
	}
	W = V
	goto H
I:
	if 1073741823 < i {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		d = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto d
J:
	if d == 0 {
		goto b
	}
	s = d
	goto m
K:
	n = aV
	goto L
}
func Fn6845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, az, v, w, D, x, aA, aB, g, s, aC, aD, aE, t int32
	var E, d, F, G, aF, y, aG, l, H, u, aH, aI, aJ, I, J, K int32
	var aK, aL, aM, L, N, h, n, o, O, P, Q, R, S, T, aN, aO int32
	var c, U, V, W, X, Y, Z, aa, ab, ac, aP, z, aQ, p, ad, ae int32
	var aR, aS, aT, af, k, aU, aV, aW, e, ag, ah, ai, aj, ak, al, q int32
	var am, an, A, ao, ap, aq, ar, as, at, f, au, B, av, i, j, aw int32
	var ax, r int32
	var aX int64
	_, _ = aE, aJ
	C = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	az = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == C {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 57742
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107136
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+106516, b)
	a = m.M
b:
	N = m.G1
	Fn6255(m, N+57726, 1793, N+2714)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		r = i
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = i
	goto d
a:
	au = m.G1
	Fn6255(m, au+57726, f, au+2714)
	a = m.M
	B = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == B {
		r = B
		goto d
	}
	i = B
	j = av
	goto c
i:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = at
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483645), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aa = 1794
	if c == 0 {
		f = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
w:
	ac = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[120])))
	z = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[130])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aP, z, aQ)
	a = m.M
	if p == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		k = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	k = p
m:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if e == 0 {
		f = aa
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= q {
		i = e
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		i = e
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		i = e
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = e
	j = d
	goto c
q:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	Q = 1794
	if o == 0 {
		f = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		f = Q
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	T = 1794
	if S == 0 {
		as = o
		at = T
		goto i
	}
	f = T
	goto a
e:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto v
	}
	o = h
	goto q
y:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto z
	}
	aK = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, K, aL)
	a = m.M
	if aM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	L = Fn6258(m, y)
	a = m.M
	if L != 0 {
		h = L
		goto e
	}
A:
	o = 0
	goto q
B:
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
C:
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aF, y, aG)
	a = m.M
	if l == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		h = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	h = l
	goto e
g:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	d = t
	goto f
h:
	x = 0
	aA = m.G1
	aB = Fn6687(m, l3, l1+l2<<2, b+64, x, b+60, l2, v, aA+57742, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < x {
		goto B
	}
	if l2 != 0 {
		d = g
		goto f
	}
	if g != 0 {
		d = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 57742
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107136
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+106516, b+32)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto h
s:
	am = 1795
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		f = am
		goto a
	}
	A = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		ap = A
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		f = am
		goto a
	}
	ap = ao
F:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	ar = 1795
	if aq != 0 {
		f = ar
		goto a
	}
	as = c
	at = ar
	goto i
x:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto G
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, ae, aS)
	a = m.M
	if aT == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	af = Fn6258(m, z)
	a = m.M
	if af == 0 {
		goto s
	}
	k = af
	goto m
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, I, ay, r, J, A, K, B, L, az, aA, C, N, D, O int32
	var s, aB, aC, aD, aE, aF, P, E, F, Q, aG, R, S, G, i, j int32
	var aH, aI, aJ, aK, T, aL, c, e, aM, aN, aO, U, V, W, aP, X int32
	var aQ, Y, aR, aS, d, Z, aT, aU, aV, aW, aa, ab, ac, ad, ae, H int32
	var aX, aY, k, af, ag, t, l, ah, ai, f, g, aj, aZ, ak, al, am int32
	var an, u, v, n, o, ao, ap, h, w, aq, ar, p, x, a0, a1, a2 int32
	var y, as, at, z, au, av, aw, q int32
	var a3 int64
	_, _ = aD, a2
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto i
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto j
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 3768
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+106516, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aw = m.G1
	Fn7008(m, aw+3732, 47, aw+808)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 3768
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29060
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+106516, b+32)
	a = m.M
	goto c
u:
	p = i + 2
	goto b
v:
	p = i + 3
	goto b
f:
	aL = m.G26
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL == e {
		goto k
	}
	aM = m.G14
	if e == aM {
		goto k
	}
	aN = m.G5
	if e != aN {
		goto w
	}
k:
	aO = m.G26
	W = base.B2i32(e == aO)
x:
	if W != 0 {
		goto y
	}
	aP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Y == 0 {
		goto z
	}
	aR = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = aR
A:
	Z = 49
	if d != 0 {
		goto B
	}
	f = Z
	g = 0
a:
	Fn6989(m, g)
	a = m.M
	aj = m.G1
	Fn7008(m, aj+3732, f, aj+808)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = aZ
	v = 0
l:
	if u == 0 {
		h = v
		goto h
	}
	n = u
	o = v
m:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		h = o
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		h = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = h
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		q = h
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = h
	goto e
n:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
D:
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if aG == 0 {
		p = E
		goto b
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto D
	}
	G = R
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
E:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH == 0 {
		p = i
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aI != 0 {
		goto F
	}
	p = i + 1
	goto b
r:
	aE = m.G1
	aF = Fn7109(m, l3, J, b+56, b+72, l2, r, aE+3768)
	a = m.M
	if aF < 0 {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	az = m.G1
	aA = Fn7109(m, l3, J, b+56, b+72, l2, r, az+3768)
	a = m.M
	if aA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto j
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aJ == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aK == 0 {
		goto v
	}
	T = i + 4
	if T != 2 {
		i = T
		j = j + 16
		goto E
	}
	goto f
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		u = c
		v = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
	u = c
	v = e
	goto l
K:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		n = c
		o = ak
		goto m
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	n = c
	o = am
	goto m
w:
	U = 0
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if U <= V {
		W = V
		goto x
	}
	f = 48
	g = U
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = aS
	goto A
B:
	aT = m.G26
	if d == aT {
		goto o
	}
	aU = m.G14
	if d == aU {
		goto o
	}
	aV = m.G5
	if d != aV {
		goto L
	}
o:
	aW = m.G26
	ab = base.B2i32(d == aW)
M:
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
	if ab == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
N:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), H)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	t = 50
	if k == 0 {
		f = t
		g = H
		goto a
	}
	l = 0
	Fn7040(m, k, l, l)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		f = t
		g = l
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		f = t
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = t
	g = l
	goto a
L:
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aa < 0 {
		f = Z
		g = d
		goto a
	}
	ab = aa
	goto M
}
func Fn7810(m *base.Module) int32 {
	a := m.M
	var ac, b, d, ad, ae, af, ag, ah, r, s, ai, t, i, aj, ak, u int32
	var v, w, j, al, am, x, k, an, ao, y, z, ap, A, f, aq, ar int32
	var as, B, l, at, au, C, av, D, aw, E, ax, F, ay, G, az, H int32
	var aA, I, aB, J, aC, K, n, aD, aE, L, N, aF, O, P, aG, Q int32
	var R, aH, S, g, aI, aJ, aK, T, o, aL, aM, U, p, aN, aO, V int32
	var e, aP, aQ, aR, aS, aT, W, aU, aV, X, h, aW, aX, aY, Y, q int32
	var aZ, Z, c, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, aa, ab int32
	var ba, bb, bc, bd, be int64
	ac = m.G0
	b = ac - 64
	m.G0 = b
	d = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ba
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	r = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161]))) = C
	if C == 0 {
		goto a
	}
	av = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	D = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163]))) = E
	if E == 0 {
		goto a
	}
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	F = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[165]))) = G
	if G == 0 {
		goto a
	}
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	H = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[167]))) = I
	if I == 0 {
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	J = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[169]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[173]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[175]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[177]))) = S
	if S == 0 {
		goto a
	}
	g = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182]))) = U
	if U == 0 {
		goto a
	}
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	W = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))) = W
	if W == 0 {
		goto a
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = m.G1
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[191]))) = X
	if X == 0 {
		goto a
	}
	h = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))) = Y
	if Y == 0 {
		goto a
	}
	q = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	bc = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	Z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198]))) = Z
	if Z == 0 {
		goto a
	}
	c = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	bd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = be
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	aa = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211]))) = aa
	if aa != 0 {
		ab = 0
		goto b
	}
a:
	ab = -1
b:
	m.G0 = b + 64
	return ab
}
func Fn8786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, at, b, au, v, w, B, av, aw, f, q, ax, ay, az, r, C int32
	var e, D, aA, x, aB, k, E, s, aC, aD, aE, F, G, H, aF, aG int32
	var aH, I, d, aI, J, aJ, K, aK, aL, c, L, N, aM, O, aN, P int32
	var aO, aP, g, h, Q, R, aQ, S, aR, T, aS, aT, i, aU, aV, y int32
	var z, U, V, W, X, j, l, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, t, aj, ak, n, al, am, an, ao, ap, o, u, aq, ar, as int32
	var p int32
	var aW int64
	_, _ = az, aE
	A = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	au = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == A {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 95222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107136
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+106516, b)
	a = m.M
b:
	as = m.G1
	Fn8586(m, as+95203, 939, as+1614)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		p = o
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		p = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto c
a:
	ap = m.G1
	Fn8586(m, ap+95203, 941, ap+1614)
	a = m.M
	o = 0
	goto i
d:
	aI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[215])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if K == 0 {
		goto w
	}
	aK = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = aK
x:
	if c == 0 {
		t = d
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aM = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[216])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if P == 0 {
		goto y
	}
	aO = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	g = aO
z:
	if g == 0 {
		goto l
	}
	h = m.Env.PyNumber_Negative(m, g)
	a = m.M
	if h == 0 {
		t = g
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aQ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[217])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if T == 0 {
		goto A
	}
	aS = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	i = aS
B:
	if i == 0 {
		n = h
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G32
	if aU == aV {
		goto C
	}
	j = 0
	l = c
	Y = b + 68
	Z = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aa = Fn8572(m, l, Y, Z)
	a = m.M
	if j == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if aa == 0 {
		goto a
	}
	o = aa
	goto i
E:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto F
	}
	aF = m.G20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, H, aG)
	a = m.M
	if aH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	I = Fn8582(m, x)
	a = m.M
	if I == 0 {
		goto a
	}
	d = I
	goto d
G:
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
f:
	D = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[213])))
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[214])))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aA, x, aB)
	a = m.M
	if k == 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	d = k
	goto d
g:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	e = r
	goto f
h:
	av = m.G1
	aw = Fn8687(m, l3, l1+l2<<2, b+64, b+60, l2, v, av+95222)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw < 0 {
		goto G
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 95222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107136
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106516, b+32)
	a = m.M
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto h
w:
	aL = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = aL
	goto x
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if n == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
l:
	n = 0
	goto n
j:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	goto l
y:
	aP = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	g = aP
	goto z
A:
	aT = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	i = aT
	goto B
C:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = z
	l = y
	Y = b + 64
	Z = 3
	goto D
}
func Fn9157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aw, b, E, s, t, F, u, G, v, H, w, ax, ay, I, az int32
	var J, aA, K, i, aB, x, aC, j, L, y, z, N, A, O, aD, P int32
	var aE, Q, g, aF, R, S, aG, aH, aI, d, aJ, T, h, f, aK, U int32
	var aL, aM, c, B, V, C, aN, e, W, aO, aP, X, Y, Z, aa, ab int32
	var ac, ad, D, ae, af, ag, ah, k, ai, aj, ak, al, am, an, ao, l int32
	var aQ, aR, aS, n, ap, aq, o, ar, as, p, at, au, av, q int32
	var aT, aU int64
	_, _, _ = aF, aI, aS
	r = 0
	aw = m.G0
	b = aw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == r {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40782
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29060
	aF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	R = g + 7696
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto w
	}
	S = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+106516, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	av = m.G1
	Fn8862(m, av+40751, 1030, av+1770)
	a = m.M
	q = 0
g:
	m.G0 = b + 96
	return q
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 40782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29060
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, l+106516, b+32)
	a = m.M
	goto d
b:
	aJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[220])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if U == 0 {
		goto y
	}
	aL = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	c = aL
z:
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		C = B
		goto A
	}
	V = B + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	C = V
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aN = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[221])))
	if e == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
C:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[222])))
	X = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483646), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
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
	if X == 0 {
		goto a
	}
	k = X
D:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		q = k
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		q = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = k
	goto g
i:
	switch l2 + -2 {
	case 0:
		y = r
		goto r
	case 1:
		goto E
	default:
		goto t
	}
j:
	w = 0
	ax = m.G1
	ay = Fn9023(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, ax+40782, w)
	a = m.M
	if ay < w {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		i = I
		goto F
	}
	az = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < J {
		goto G
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = J + 1
G:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	i = K
F:
	if 1 < uint32(l2) {
		d = i
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aB == 0 {
		ao = l2
		goto m
	}
	x = l2 + 1
	if x == 2 {
		d = i
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if aC == 0 {
		ao = x
		goto m
	}
	d = i
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if y != 0 {
		d = y
		goto b
	}
	aD = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < P {
		goto M
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = P + 1
M:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	d = Q
	goto b
E:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	y = j
	goto r
u:
	R = g + 8377
	goto v
w:
	S = 2
	goto x
y:
	aM = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	c = aM
	goto z
a:
	ah = m.G1
	Fn8862(m, ah+40751, 1035, ah+1770)
	a = m.M
	k = 0
	goto D
B:
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		af = D
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae
O:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn9158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aA, b, H, v, w, I, x, J, y, K, z, aB, aC, L, aD int32
	var N, aE, O, k, aF, A, aG, l, P, B, C, Q, D, R, aH, S int32
	var aI, T, e, aJ, U, V, aK, aL, aM, f, W, aN, aO, aP, E, aQ int32
	var g, X, Y, aR, aS, aT, Z, c, aU, aV, F, G, aa, ab, ac, ad int32
	var d, h, ae, af, ag, ah, ai, aj, ak, al, i, n, am, an, o, ao int32
	var ap, p, aq, ar, as, q, aW, aX, aY, r, at, au, s, av, aw, t int32
	var ax, ay, az, j int32
	var aZ, a0 int64
	_, _, _ = aJ, aM, aY
	u = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	H = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	if l3 == u {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 87310
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 29060
	aJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	U = e + 7696
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto x
	}
	V = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+106516, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	az = m.G1
	Fn8862(m, az+87243, 1037, az+1770)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29060
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+106516, b+32)
	a = m.M
	goto d
a:
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[225])))
	E = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[226])))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aP, E, aQ)
	a = m.M
	if g == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		c = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	c = g
o:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G32
	if aU == aV {
		goto A
	}
	d = 0
	h = c
	ae = b + 80 | 4
	af = -2147483645
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ag = Fn8850(m, h, ae, af)
	a = m.M
	if d == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ag != 0 {
		i = ag
		goto C
	}
q:
	al = m.G1
	Fn8862(m, al+87243, 1038, al+1770)
	a = m.M
	i = 0
C:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		j = i
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		j = i
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
j:
	switch l2 + -2 {
	case 0:
		B = u
		goto r
	case 1:
		goto D
	default:
		goto u
	}
k:
	z = 0
	aB = m.G1
	aC = Fn9023(m, l3, l1+l2<<2, b+80, z, b+64, l2, v, aB+87310, z)
	a = m.M
	if aC < z {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L != 0 {
		k = L
		goto E
	}
	aD = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < N {
		goto F
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	k = O
E:
	if 1 < uint32(l2) {
		f = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aF == 0 {
		as = l2
		goto n
	}
	A = l2 + 1
	if A == 2 {
		f = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+64+A<<2)))
	if aG == 0 {
		as = A
		goto n
	}
	f = k
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	goto k
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto l
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto m
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	if B != 0 {
		f = B
		goto a
	}
	aH = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < S {
		goto L
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	f = T
	goto a
D:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	B = l
	goto r
v:
	U = e + 8377
	goto w
x:
	V = 2
	goto y
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Y, aS)
	a = m.M
	if aT == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn8860(m, E)
	a = m.M
	if Z == 0 {
		goto q
	}
	c = Z
	goto o
A:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	d = G
	h = F
	ae = b + 80
	af = 4
	goto B
}
func Fn9436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aE, b, H, x, y, I, z, J, A, K, aF, aG, L, aH, N int32
	var aI, O, k, aJ, B, aK, l, P, C, D, Q, E, R, aL, S, aM int32
	var T, g, aN, U, V, aO, aP, aQ, e, W, n, F, G, X, aR, Y int32
	var Z, f, aS, aT, aa, ab, ac, ad, c, ae, af, ag, aU, h, aV, aW int32
	var aX, aY, aZ, o, ah, ai, i, aj, ak, al, am, an, ao, d, p, ap int32
	var aq, q, ar, as, r, at, au, av, s, a0, a1, a2, t, aw, ax, u int32
	var ay, az, v, aA, aB, aC, j int32
	var a3, a4, aD int64
	_, _, _, _ = aN, aQ, aS, a2
	w = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 15520
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29060
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	U = g + 7696
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto w
	}
	V = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+106516, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aC = m.G1
	Fn9206(m, aC+15502, 526, aC+3054)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 15520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+106516, b+32)
	a = m.M
	goto e
a:
	W = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[229])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[230])))
	if X < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 20 {
		goto p
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[230]))) = Z
	f = *(*int32)(unsafe.Add(a, uint32(Y+987284+Z<<2)+1952))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(f))) = aD
	aS = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
B:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	o = Fn9369(m, aV, aU+5281, aW, c, aX, aY, aZ)
	a = m.M
	if o == 0 {
		i = c
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = o
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = c
		ao = o
		goto q
	}
	d = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = d
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		j = d
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		C = w
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn9357(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+15520)
	a = m.M
	if aG < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto D
	}
	aH = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto E
	}
	aI = m.G14
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
E:
	O = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	k = O
D:
	if 1 < uint32(l2) {
		e = k
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		av = l2
		goto o
	}
	B = l2 + 1
	if B == 2 {
		e = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aK == 0 {
		av = B
		goto o
	}
	e = k
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		e = C
		goto a
	}
	aL = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < S {
		goto K
	}
	aM = m.G14
	*(*int32)(unsafe.Add(a, uint32(aM))) = S + 1
K:
	T = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	e = T
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto r
u:
	U = g + 8377
	goto v
w:
	V = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	d = ao
	goto d
h:
	aj = m.G1
	Fn9206(m, aj+15502, 526, aj+3054)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		d = 0
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	am = 0
	if al != 0 {
		d = am
		goto d
	}
	an = i
	ao = am
	goto q
p:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aa = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aa != 0 {
		c = aa
		goto y
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		i = ab
		goto h
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	i = ad
	goto h
}
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, c, P, aT, d, aU, aV, aW, aX, Q int32
	var aY, R, z, S, A, B, T, U, C, V, aZ, h, W, D, E, X int32
	var a0, Y, F, f, a1, a2, a3, q, G, Z, H, aa, a4, ab, I, ac int32
	var a5, ad, i, J, a6, K, a7, ae, af, ag, r, ah, ai, a8, a9, ba int32
	var aj, bb, bc, bd, j, ak, al, be, am, an, s, ao, ap, k, aq, ar int32
	var bf, L, t, as, at, bg, bh, l, au, av, aw, ax, ay, bi, az, bj int32
	var bk, bl, bm, bn, u, bo, N, aA, aB, bp, bq, br, bs, v, aC, aD int32
	var bt, bu, bv, bw, aE, aF, bx, O, g, n, aG, aH, aI, by, bz, bA int32
	var bB, bC, bD, bE, bF, o, p, w, bG, x, aJ, aK, y, aL, aM, e int32
	_, _, _, _ = bd, bh, bC, bG
	aN = m.G0
	b = aN - 64
	m.G0 = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aP)
	if aO == 0 {
		goto y
	}
	aQ = m.G1
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+58079)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
z:
	aT = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	if l1 == d {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aW&64 == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if -1 < Q {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aY&64 == 0 {
		goto o
	}
	R = 1
	if l1 == d {
		h = R
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= S {
		goto C
	}
	W = 0
D:
	K = W
p:
	if K == 0 {
		goto E
	}
A:
	a7 = Fn9580(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if 0 <= a7 {
		goto f
	}
a:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	aL = Fn9564(m, l0, y, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aL != 1 {
		goto F
	}
	e = aM
	goto b
f:
	bi = m.G5
	if l3 == bi {
		u = 0
		goto i
	}
	az = 0
	if l3 == az {
		u = az
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bk = m.G28
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+67928)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[236])))
	if a9 != ba {
		goto G
	}
	aj = Fn9577(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	k = aj
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto H
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	e = k
	goto b
g:
	a6 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = a6
	goto p
o:
	if Q&67108864 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto I
	}
	J = 0
s:
	K = J
	goto p
c:
	W = h
	goto D
B:
	C = l1
J:
	if C == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if V != d {
		C = V
		goto J
	}
	h = R
	goto c
C:
	A = z + 16
	B = S + -1
L:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(T == d)
	if T == d {
		h = U
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto L
	}
	h = U
	goto c
K:
	aZ = m.G23
	h = base.B2i32(d == aZ)
	goto c
I:
	E = d + 16
	X = D
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a0 {
		goto N
	}
	Y = X + -1
	if Y != 0 {
		E = E + 4
		X = Y
		goto M
	}
	F = 0
O:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a3&64 == 0 {
		goto d
	}
	q = 1
	if l1 == f {
		i = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Z < 1 {
		goto d
	}
	H = G + 16
	aa = Z
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == f {
		i = q
		goto e
	}
	ab = aa + -1
	if ab == 0 {
		goto d
	}
	H = H + 4
	aa = ab
	goto Q
N:
	J = 1
	goto s
e:
	J = i
	goto s
R:
	i = 0
	goto e
d:
	ad = F + 1
	if ad != D {
		F = ad
		goto O
	}
	goto R
P:
	I = l1
S:
	if I == 0 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ac != f {
		I = ac
		goto S
	}
	i = q
	goto e
T:
	a5 = m.G23
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn9569(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[237])))
	bd = m.Env.PyObject_GetOptionalAttr(m, c, bc, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto U
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	e = am
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto W
	}
	an = 1
X:
	s = Fn9545(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		k = s
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		k = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = s
	goto j
W:
	an = 2
	goto X
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = Fn9571(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn9564(m, l0, l, b+60)
	a = m.M
	if l == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 1 {
		e = ay
		goto b
	}
	Fn9565(m, au, ay, 0)
	a = m.M
	e = ax
	goto b
i:
	bo = m.G5
	if l2 == bo {
		goto Y
	}
	N = l2
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if aB&1073741824 == 0 {
		goto aa
	}
	if N != 0 {
		goto ab
	}
	o = l1
	p = 0
	w = aA
m:
	m.Env.PyErr_SetObject(m, w, o)
	a = m.M
	if u == 0 {
		goto ac
	}
	bG = m.Env.PyException_SetTraceback(m, o, u)
	a = m.M
ac:
	if p == 0 {
		goto a
	}
	x = p
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
Y:
	N = 0
	goto Z
aa:
	if -1 < aB {
		goto u
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bs&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if aC&1073741824 == 0 {
		aE = aC
		goto v
	}
	aD = 0
	if v != l1 {
		goto af
	}
	o = l2
	p = aD
	w = l1
	goto m
ab:
	bp = m.G1
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+61436)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+47931)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if by&64 == 0 {
		goto ag
	}
	o = n
	p = n
	w = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	g = O
	goto n
v:
	if aE&67108864 == 0 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		g = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
	g = l2
	goto n
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	aE = bw
	goto v
ae:
	bu = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bu
	goto x
af:
	bt = m.Env.PyObject_IsSubclass(m, v, l1)
	a = m.M
	switch bt + 1 {
	case 0:
		goto a
	case 1:
		goto ai
	default:
		o = l2
		p = aD
		w = v
		goto m
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bx = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bx
	goto x
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+96686, b)
	a = m.M
	x = n
	goto ad
F:
	Fn9565(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, az, b, G, x, y, H, z, I, A, J, B, aA, aB, K, aC int32
	var L, aD, N, k, aE, C, aF, l, O, D, E, P, F, Q, aG, R int32
	var aH, S, h, aI, T, U, aJ, aK, aL, e, i, c, n, d, V, aM int32
	var W, aN, X, aO, aP, Y, o, Z, aQ, aa, aR, ab, aS, aT, ac, aU int32
	var ad, aV, ae, aW, aX, af, ag, ah, ai, aj, f, ak, g, p, al, am int32
	var q, an, ao, r, ap, aq, ar, s, aY, aZ, a0, t, as, at, u, au int32
	var av, v, aw, ax, ay, j int32
	var a1, a2 int64
	_, _, _ = aI, aL, a0
	w = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == w {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29060
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	T = h + 7696
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 2 {
		goto v
	}
	U = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, h+106516, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ay = m.G1
	Fn10030(m, ay+86796, 1571, ay+1036)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+106516, b+32)
	a = m.M
	goto e
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = 1572
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d == 0 {
		f = n
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	aM = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[240])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if X == 0 {
		goto y
	}
	aO = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, d)
	a = m.M
	Y = aO
z:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y < 0 {
		goto A
	}
	if 1073741823 < o {
		goto o
	}
	Z = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[241])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if ab == 0 {
		goto B
	}
	aS = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, i)
	a = m.M
	ac = aS
C:
	if 0 <= ac {
		goto D
	}
	f = 1573
b:
	ak = m.G1
	Fn10030(m, ak+86796, f, ak+1036)
	a = m.M
	g = 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = g
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		j = g
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = g
	goto d
j:
	switch l2 + -2 {
	case 0:
		D = w
		goto q
	case 1:
		goto E
	default:
		goto s
	}
k:
	B = 0
	aA = m.G1
	aB = Fn10131(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aA+86993, B)
	a = m.M
	if aB < B {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K != 0 {
		k = K
		goto F
	}
	aC = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < L {
		goto G
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = L + 1
G:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	k = N
F:
	if 1 < uint32(l2) {
		e = k
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aE == 0 {
		ar = l2
		goto n
	}
	C = l2 + 1
	if C == 2 {
		e = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aF == 0 {
		ar = C
		goto n
	}
	e = k
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto m
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		e = D
		goto a
	}
	aG = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < R {
		goto M
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = R + 1
M:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	e = S
	goto a
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	D = l
	goto q
t:
	T = h + 8377
	goto u
v:
	U = 2
	goto w
y:
	aP = m.Env.PyObject_SetAttr(m, c, W, d)
	a = m.M
	Y = aP
	goto z
A:
	if 1073741823 < o {
		f = n
		goto b
	}
	aj = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		f = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = n
	goto b
B:
	aT = m.Env.PyObject_SetAttr(m, c, aa, i)
	a = m.M
	ac = aT
	goto C
D:
	aU = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[242])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if ae == 0 {
		goto O
	}
	aW = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, e)
	a = m.M
	af = aW
P:
	if 0 <= af {
		goto Q
	}
	f = 1574
	goto b
O:
	aX = m.Env.PyObject_SetAttr(m, c, ad, e)
	a = m.M
	af = aX
	goto P
Q:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		g = ag
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	g = ai
	goto p
}
func Fn10280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, J, az, o, K, y, L, z, N, A, aA, aB, B, O, C int32
	var P, p, aC, aD, aE, D, aF, aG, Q, E, F, R, aH, S, T, G int32
	var f, g, aI, aJ, aK, aL, U, c, V, h, aM, aN, aO, aP, W, X int32
	var q, Y, Z, d, r, e, aa, aQ, ab, aR, ac, aS, aT, ad, s, ae int32
	var aU, af, aV, ag, aW, aX, ah, ai, aj, ak, al, j, H, I, am, k int32
	var i, an, ao, t, ap, aq, u, ar, as, l, v, aY, aZ, a0, w, at int32
	var au, x, av, aw, ax, n int32
	var a1 int64
	_, _ = aE, a0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+106516, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ax = m.G1
	Fn10030(m, ax+86297, 1597, ax+1036)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29060
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+106516, b+32)
	a = m.M
	goto b
u:
	l = f + 2
	goto a
v:
	l = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = m.G26
	if c == aM {
		goto l
	}
	aN = m.G14
	if c == aN {
		goto l
	}
	aO = m.G5
	if c != aO {
		goto x
	}
l:
	aP = m.G26
	X = base.B2i32(c == aP)
y:
	if X == 0 {
		goto z
	}
	d = c
h:
	r = 1600
	e = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e == 0 {
		j = r
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aQ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[240])))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if ac == 0 {
		goto B
	}
	aS = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, h, ab, e)
	a = m.M
	ad = aS
C:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad < 0 {
		goto D
	}
	if 1073741823 < s {
		goto m
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aU = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[245])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if ag == 0 {
		goto E
	}
	aW = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, h, af, d)
	a = m.M
	ah = aW
F:
	if 0 <= ah {
		goto G
	}
	j = 1601
f:
	H = d
	I = j
n:
	am = m.G1
	Fn10030(m, am+86297, I, am+1036)
	a = m.M
	k = H
	i = 0
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		n = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = i
	goto d
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
I:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if aH == 0 {
		l = E
		goto a
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto I
	}
	G = S
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = G
	g = b + 72 + G<<2
J:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		l = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto K
	}
	l = f + 1
	goto a
r:
	D = 0
	aF = m.G1
	aG = Fn10131(m, l3, K, b+56, D, b+72, l2, o, aF+86993, D)
	a = m.M
	if aG < D {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto e
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aA = m.G1
	aB = Fn10131(m, l3, K, b+56, A, b+72, l2, o, aA+86993, A)
	a = m.M
	if aB < A {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
K:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto v
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto J
	}
	goto e
x:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= W {
		X = W
		goto y
	}
	H = c
	I = 1598
	goto n
z:
	q = m.Env.PyObject_Repr(m, c)
	a = m.M
	if q == 0 {
		H = c
		I = 1599
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		d = q
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		d = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = q
	goto h
B:
	aT = m.Env.PyObject_SetAttr(m, h, ab, e)
	a = m.M
	ad = aT
	goto C
D:
	if 1073741823 < s {
		j = r
		goto f
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		j = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = r
	goto f
E:
	aX = m.Env.PyObject_SetAttr(m, h, af, d)
	a = m.M
	ah = aX
	goto F
G:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if !(aj <= 1073741823) {
		k = d
		i = ai
		goto o
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	k = d
	i = ak
	goto o
}
func Fn10973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aB, b, aC, G, H, Q, I, aD, aE, g, n, aF, aG, aH, o int32
	var R, c, aI, S, aJ, T, aK, p, aL, aM, aN, U, V, aO, h, k int32
	var W, J, aP, q, aQ, aR, aS, X, d, Y, Z, aT, aa, aU, ab, aV int32
	var aW, i, ac, aX, r, aY, aZ, a0, ad, e, ae, af, a1, ag, a2, ah int32
	var a3, a4, j, a5, s, a6, a7, a8, ai, f, aj, ak, t, a9, ba, bb int32
	var bc, al, am, u, bd, be, bf, K, L, N, an, ao, v, w, x, y int32
	var ap, aq, ar, as, at, au, av, O, z, A, B, C, D, aw, ax, E int32
	var F, ay, az, aA, l int32
	var bg int64
	_, _ = aH, aN
	P = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aC = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == P {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 90471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107136
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+106516, b)
	a = m.M
a:
	aA = m.G1
	Fn10742(m, aA+89765, 307, aA+3421)
	a = m.M
	l = 0
b:
	m.G0 = b + 96
	return l
h:
	k = 309
	W = 0
	if h != 0 {
		goto t
	}
	J = 0
	v = J
	w = J
	x = J
	y = k
c:
	z = v
	A = 0
	B = w
	C = x
	D = y
d:
	Fn10699(m, A)
	a = m.M
	Fn10699(m, z)
	a = m.M
	Fn10699(m, B)
	a = m.M
	Fn10699(m, C)
	a = m.M
	aw = m.G1
	Fn10742(m, aw+89765, D, aw+3421)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		l = W
		goto b
	}
	E = ax
	F = W
u:
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		l = F
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		l = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	l = F
	goto b
v:
	aO = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = aO
	goto h
w:
	if g == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[247])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if T == 0 {
		goto v
	}
	aK = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = aK
	goto h
f:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto e
g:
	I = 0
	aD = m.G1
	aE = Fn10931(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, aD+90471, I)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE < I {
		goto w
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 90471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107136
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+106516, b+32)
	a = m.M
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
i:
	O = 0
	z = O
	A = h
	B = O
	C = O
	D = k
	goto d
j:
	av = 0
	z = d
	A = i
	B = av
	C = av
	D = k
	goto d
k:
	z = d
	A = j
	B = e
	C = 0
	D = 310
	goto d
z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	E = c
	F = ao
	goto u
t:
	aP = m.G1
	q = m.Env.PyObject_Repr(m, h)
	a = m.M
	if q == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[248])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = m.G33
	if aR == aS {
		d = q
		goto A
	}
	X = Fn10974(m, q, aQ)
	a = m.M
	if X == 0 {
		goto i
	}
	d = X
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[249])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto B
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	i = aV
C:
	if i != 0 {
		goto D
	}
	ac = 0
	v = d
	w = ac
	x = ac
	y = k
	goto c
B:
	aW = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	i = aW
	goto C
D:
	aX = m.G1
	r = m.Env.PyObject_Repr(m, i)
	a = m.M
	if r == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[248])))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = m.G33
	if aZ == a0 {
		e = r
		goto E
	}
	ad = Fn10974(m, r, aY)
	a = m.M
	if ad == 0 {
		goto j
	}
	e = ad
E:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[250])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ah == 0 {
		goto F
	}
	a3 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	j = a3
G:
	if j != 0 {
		goto H
	}
	v = d
	w = e
	x = 0
	y = 310
	goto c
F:
	a4 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	j = a4
	goto G
H:
	a5 = m.G1
	s = m.Env.PyObject_Repr(m, j)
	a = m.M
	if s == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[248])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = m.G33
	if a7 == a8 {
		f = s
		goto I
	}
	ai = Fn10974(m, s, a6)
	a = m.M
	if ai == 0 {
		goto k
	}
	f = ai
I:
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
	t = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	u = 7
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = 25
	L = 31
	N = 2
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = Fn10975(m, b+64, u, bd+be+bf+33, am<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(am)>>(uint(N)%32))&u|(al<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(al)>>(uint(N)%32))&u)|(an<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(an)>>(uint(N)%32))&u))
	a = m.M
	if ao != 0 {
		goto z
	}
	v = d
	w = e
	x = f
	y = k
	goto c
}
func Fn11343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, az, b, y, z, e, aA, v, w, A, B, C, aB, aC, f, D int32
	var E, F, G, H, I, J, K, L, N, n, O, o, aD, aE, aF, g int32
	var aG, p, P, Q, R, S, c, aH, aI, aJ, aK, T, U, V, aL, W int32
	var aM, X, aN, aO, h, Y, q, Z, aP, aQ, r, aa, x, ab, d, aR int32
	var aS, aT, aU, ac, ad, ae, af, ag, aV, ah, aW, ai, aX, aY, aj, ak int32
	var al, am, an, j, k, ao, ap, aq, ar, i, s, as, at, au, av, t int32
	var aZ, a0, a1, aw, ax, ay, l int32
	var a2 int64
	_, _ = aF, a1
	u = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	y = 1
	if y < l2 {
		goto u
	}
	z = y
v:
	e = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if e == 0 {
		l = u
		goto b
	}
	aA = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
	if l2 == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
w:
	B = 1
	if l2 < B {
		goto y
	}
	C = B
z:
	aB = m.G1
	aC = Fn11330(m, l3, l1+l2<<2, b+64, b+76, C, v, aB+82426)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC < 0 {
		goto A
	}
	if 0 < l2 {
		g = f
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto B
	}
	E = l2
	F = D
C:
	if f == 0 {
		goto g
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto C
	}
	I = G
B:
	if uint32(l2+6) < 7 {
		g = f
		goto d
	}
	J = I + -1
D:
	if f == 0 {
		goto g
	}
	K = J + 8
	if K != 0 {
		J = K
		goto D
	}
	g = f
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aG == 0 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		c = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	c = p
h:
	aH = m.G26
	if c == aH {
		goto i
	}
	aI = m.G14
	if c == aI {
		goto i
	}
	aJ = m.G5
	if c != aJ {
		goto F
	}
i:
	aK = m.G26
	U = base.B2i32(c == aK)
G:
	if U != 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V < 1073741824 {
		x = c
		ab = V
		goto j
	}
	d = c
k:
	aR = m.G26
	if d == aR {
		goto l
	}
	aS = m.G14
	if d == aS {
		goto l
	}
	aT = m.G5
	if d != aT {
		goto I
	}
l:
	aU = m.G26
	ag = base.B2i32(d == aU)
J:
	if ag == 0 {
		goto m
	}
	aV = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[256])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ai == 0 {
		goto K
	}
	aX = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, g, ah, e)
	a = m.M
	aj = aX
L:
	if 0 <= aj {
		goto m
	}
	ak = 66
M:
	al = m.G1
	Fn11275(m, al+82384, ak, al+896)
	a = m.M
	am = d
N:
	j = am
	k = 0
n:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j == 0 {
		i = k
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		i = k
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		i = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = k
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		l = i
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		l = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = i
b:
	m.G0 = b + 80
	return l
u:
	z = l2
	goto v
a:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ay = m.G1
	Fn11275(m, ay+82384, 62, ay+896)
	a = m.M
	l = u
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 82426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107136
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+106516, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto O
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
y:
	C = l2
	goto z
A:
	if f == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107136
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+106516, b)
	a = m.M
	goto a
E:
	Q = 0
	R = Fn11339(m, e, Q)
	a = m.M
	if R != 0 {
		c = R
		goto h
	}
	S = m.G1
	Fn11275(m, S+82384, 63, S+896)
	a = m.M
	i = Q
	goto c
m:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an <= 1073741823 {
		goto Q
	}
	j = d
	k = d
	goto n
q:
	am = 0
	goto N
r:
	af = m.G1
	Fn11275(m, af+82384, 64, af+896)
	a = m.M
	goto q
F:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto r
	}
	U = T
	goto G
R:
	if 1073741823 < q {
		goto s
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ae = m.G1
	Fn11275(m, ae+82384, 64, ae+896)
	a = m.M
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	d = x
	goto k
H:
	aL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[257])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if X == 0 {
		goto S
	}
	aN = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	h = aN
T:
	if h == 0 {
		goto r
	}
	Y = m.Env.PyObject_IsSubclass(m, c, h)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == -1 {
		goto R
	}
	if 1073741823 < q {
		goto t
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aP = m.G14
	aQ = m.G26
	if Y != 0 {
		goto U
	}
	r = aP
V:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		d = r
		goto k
	}
	x = r
	ab = aa
	goto j
S:
	aO = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	h = aO
	goto T
U:
	r = aQ
	goto V
I:
	ac = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ac {
		ag = ac
		goto J
	}
	ak = 65
	goto M
K:
	aY = m.Env.PyObject_SetAttr(m, g, ah, e)
	a = m.M
	aj = aY
	goto L
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
	j = d
	k = d
	goto n
}
func Fn11488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, c, P, aT, d, aU, aV, aW, aX, Q int32
	var aY, R, z, S, A, B, T, U, C, V, aZ, h, W, D, E, X int32
	var a0, Y, F, f, a1, a2, a3, q, G, Z, H, aa, a4, ab, I, ac int32
	var a5, ad, i, J, a6, K, a7, ae, af, ag, r, ah, ai, a8, a9, ba int32
	var aj, bb, bc, bd, j, ak, al, be, am, an, s, ao, ap, k, aq, ar int32
	var bf, L, t, as, at, bg, bh, l, au, av, aw, ax, ay, bi, az, bj int32
	var bk, bl, bm, bn, u, bo, N, aA, aB, bp, bq, br, bs, v, aC, aD int32
	var bt, bu, bv, bw, aE, aF, bx, O, g, n, aG, aH, aI, by, bz, bA int32
	var bB, bC, bD, bE, bF, o, p, w, bG, x, aJ, aK, y, aL, aM, e int32
	_, _, _, _ = bd, bh, bC, bG
	aN = m.G0
	b = aN - 64
	m.G0 = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aP)
	if aO == 0 {
		goto y
	}
	aQ = m.G1
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+58079)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
z:
	aT = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	if l1 == d {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aW&64 == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if -1 < Q {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aY&64 == 0 {
		goto o
	}
	R = 1
	if l1 == d {
		h = R
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= S {
		goto C
	}
	W = 0
D:
	K = W
p:
	if K == 0 {
		goto E
	}
A:
	a7 = Fn11491(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if 0 <= a7 {
		goto f
	}
a:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	aL = Fn11472(m, l0, y, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aL != 1 {
		goto F
	}
	e = aM
	goto b
f:
	bi = m.G5
	if l3 == bi {
		u = 0
		goto i
	}
	az = 0
	if l3 == az {
		u = az
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bk = m.G28
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+67928)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[258])))
	if a9 != ba {
		goto G
	}
	aj = Fn11488(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	k = aj
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto H
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	e = k
	goto b
g:
	a6 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = a6
	goto p
o:
	if Q&67108864 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto I
	}
	J = 0
s:
	K = J
	goto p
c:
	W = h
	goto D
B:
	C = l1
J:
	if C == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if V != d {
		C = V
		goto J
	}
	h = R
	goto c
C:
	A = z + 16
	B = S + -1
L:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(T == d)
	if T == d {
		h = U
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto L
	}
	h = U
	goto c
K:
	aZ = m.G23
	h = base.B2i32(d == aZ)
	goto c
I:
	E = d + 16
	X = D
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a0 {
		goto N
	}
	Y = X + -1
	if Y != 0 {
		E = E + 4
		X = Y
		goto M
	}
	F = 0
O:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a3&64 == 0 {
		goto d
	}
	q = 1
	if l1 == f {
		i = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Z < 1 {
		goto d
	}
	H = G + 16
	aa = Z
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == f {
		i = q
		goto e
	}
	ab = aa + -1
	if ab == 0 {
		goto d
	}
	H = H + 4
	aa = ab
	goto Q
N:
	J = 1
	goto s
e:
	J = i
	goto s
R:
	i = 0
	goto e
d:
	ad = F + 1
	if ad != D {
		F = ad
		goto O
	}
	goto R
P:
	I = l1
S:
	if I == 0 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ac != f {
		I = ac
		goto S
	}
	i = q
	goto e
T:
	a5 = m.G23
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn11477(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[259])))
	bd = m.Env.PyObject_GetOptionalAttr(m, c, bc, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto U
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	e = am
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto W
	}
	an = 1
X:
	s = Fn11479(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		k = s
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		k = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = s
	goto j
W:
	an = 2
	goto X
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = Fn11478(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn11472(m, l0, l, b+60)
	a = m.M
	if l == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 1 {
		e = ay
		goto b
	}
	Fn11473(m, au, ay, 0)
	a = m.M
	e = ax
	goto b
i:
	bo = m.G5
	if l2 == bo {
		goto Y
	}
	N = l2
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if aB&1073741824 == 0 {
		goto aa
	}
	if N != 0 {
		goto ab
	}
	o = l1
	p = 0
	w = aA
m:
	m.Env.PyErr_SetObject(m, w, o)
	a = m.M
	if u == 0 {
		goto ac
	}
	bG = m.Env.PyException_SetTraceback(m, o, u)
	a = m.M
ac:
	if p == 0 {
		goto a
	}
	x = p
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
Y:
	N = 0
	goto Z
aa:
	if -1 < aB {
		goto u
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bs&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if aC&1073741824 == 0 {
		aE = aC
		goto v
	}
	aD = 0
	if v != l1 {
		goto af
	}
	o = l2
	p = aD
	w = l1
	goto m
ab:
	bp = m.G1
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+61436)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+47931)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if by&64 == 0 {
		goto ag
	}
	o = n
	p = n
	w = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	g = O
	goto n
v:
	if aE&67108864 == 0 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		g = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
	g = l2
	goto n
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	aE = bw
	goto v
ae:
	bu = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bu
	goto x
af:
	bt = m.Env.PyObject_IsSubclass(m, v, l1)
	a = m.M
	switch bt + 1 {
	case 0:
		goto a
	case 1:
		goto ai
	default:
		o = l2
		p = aD
		w = v
		goto m
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bx = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bx
	goto x
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+96686, b)
	a = m.M
	x = n
	goto ad
F:
	Fn11473(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn11588(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, n, T, U, V, W, X, x, h, Y, Z, aa, ab int32
	var ac, ad, y, i, ae, af, ag, ah, ai, aj, z, o, ak, al, am, an int32
	var ao, A, d, ap, aq, ar, as, at, au, av, B, e, aw, ax, ay, az int32
	var aA, aB, aC, C, f, aD, aE, aF, aG, aH, aI, aJ, D, g, aK, aL int32
	var aM, aN, aO, aP, aQ, E, p, aR, aS, aT, aU, aV, F, j, aW, aX int32
	var aY, aZ, a0, a1, G, k, a2, a3, a4, a5, a6, a7, H, q, a8, a9 int32
	var ba, bb, bc, I, l, bd, be, bf, bg, bh, bi, J, r, bj, bk, bl int32
	var bm, bn, K, s, bo, bp, bq, br, bs, L, N, O, u, P, v, Q int32
	var R, t int32
	S = m.G0
	b = S - 80
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	n = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	x = Fn11600(m, b+64, b+68, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	y = Fn11600(m, b+60, b+68, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	z = Fn11600(m, b+56, b+68, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[262])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[277])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
	A = Fn11600(m, b+52, b+68, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[279]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	B = Fn11600(m, b+48, b+68, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	C = Fn11600(m, b+44, b+68, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	D = Fn11600(m, b+40, b+68, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291]))) = D
	if D == 0 {
		goto a
	}
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	E = Fn11600(m, b+36, b+68, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[296])))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[297])))
	F = Fn11600(m, b+32, b+68, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[298]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302])))
	G = Fn11600(m, b+28, b+68, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[305])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	H = Fn11600(m, b+24, b+68, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[308])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[309])))
	I = Fn11600(m, b+20, b+68, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[310]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	J = Fn11600(m, b+16, b+68, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[317])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[318])))
	K = Fn11600(m, b+12, b+68, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[319]))) = K
	if K == 0 {
		goto a
	}
	s = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[262])))
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[321])))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[322])))
	L = Fn11600(m, b+8, b+68, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[323]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = 0
	if O == u {
		R = u
		goto c
	}
	t = u
b:
	m.G0 = b + 80
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = w
		goto b
	}
	v = -1
	Q = P + v
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		t = v
		goto b
	}
	R = v
	goto c
}
func Fn11743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, o, H, w, I, x, J, aw, ax, y, K, z, L int32
	var p, ay, az, aA, aB, aC, N, A, B, O, aD, P, Q, C, e, f int32
	var aE, aF, aG, aH, R, S, aI, aJ, aK, D, aL, i, T, U, aM, aN int32
	var aO, V, c, aP, aQ, E, F, W, X, Y, Z, g, aa, j, ab, d int32
	var ac, ad, ae, af, ag, q, ah, aR, aS, k, ai, aj, ak, h, r, al int32
	var am, s, an, ao, l, t, aT, aU, aV, u, ap, aq, v, ar, as, at int32
	var n int32
	var aW int64
	_, _ = aA, aV
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81297
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+106516, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn11677(m, at+81261, 85, at+934)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 81297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29060
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+106516, b+32)
	a = m.M
	goto c
u:
	l = e + 2
	goto b
v:
	l = e + 3
	goto b
f:
	S = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[326])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[327])))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aK, D, aL)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G32
	if aP == aQ {
		goto x
	}
	g = 0
	aa = b + 60
	j = c
	ab = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn11674(m, j, aa, ab)
	a = m.M
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	ag = m.Env.PySequence_Contains(m, d, aJ)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag < 0 {
		goto z
	}
	if 1073741823 < q {
		goto n
	}
	ah = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aR = m.G14
	aS = m.G26
	if ag == 1 {
		goto A
	}
	k = aR
B:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		h = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	h = k
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		n = h
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
D:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 0 {
		l = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		l = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	l = e + 1
	goto b
r:
	aB = m.G1
	aC = Fn11717(m, l3, H, b+56, b+72, l2, o, aB+81297)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aw = m.G1
	ax = Fn11717(m, l3, H, b+56, b+72, l2, o, aw+81297)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto v
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn11677(m, ak+81261, 87, ak+934)
	a = m.M
	h = 0
	goto o
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aM = m.G20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, U, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn11683(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	g = F
	aa = b + 56
	j = E
	ab = 2
	goto y
z:
	if 1073741823 < q {
		goto a
	}
	aj = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
A:
	k = aS
	goto B
}
func Fn11745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, z, aq, l, A, r, B, s, C, ar, as, t, D, u, E int32
	var n, at, au, av, aw, ax, F, v, w, G, ay, H, I, x, f, g int32
	var az, aA, aB, aC, J, e, K, d, L, aD, aE, c, N, O, P, Q int32
	var R, aF, aG, h, S, T, aH, aI, U, V, W, X, Y, Z, aa, ab int32
	var y, ac, ad, ae, af, i, ag, ah, ai, aj, j, o, aJ, aK, aL, p int32
	var ak, al, q, am, an, ao, k int32
	var aM int64
	_, _ = av, aL
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aM = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 5175
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+106516, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ao = m.G1
	Fn11677(m, ao+5139, 94, ao+934)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 5175
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29060
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+106516, b+32)
	a = m.M
	goto c
t:
	j = f + 2
	goto b
u:
	j = f + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
w:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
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
	if U == 0 {
		goto a
	}
	i = U
z:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if d == 0 {
		k = i
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		k = i
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = i
	goto e
p:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto A
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
B:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == 0 {
		j = v
		goto b
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto B
	}
	x = H
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = x
	g = b + 72 + x<<2
C:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		j = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA != 0 {
		goto D
	}
	j = f + 1
	goto b
q:
	aw = m.G1
	ax = Fn11717(m, l3, A, b+56, b+72, l2, l, aw+5175)
	a = m.M
	if ax < 0 {
		goto c
	}
	goto p
h:
	if l2 != 2 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ar = m.G1
	as = Fn11717(m, l3, A, b+56, b+72, l2, l, ar+5175)
	a = m.M
	if as < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
D:
	aB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aB == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aC == 0 {
		goto u
	}
	J = f + 4
	if J != 2 {
		f = J
		g = g + 16
		goto C
	}
	goto f
a:
	af = m.G1
	Fn11677(m, af+5139, 95, af+934)
	a = m.M
	i = 0
	goto z
y:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto a
	}
	y = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ad = y
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac
I:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn12001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aL, b, aM, C, D, S, aN, aO, g, v, aP, aQ, aR, w, T int32
	var e, aS, aT, U, x, aU, aV, aW, V, W, X, Y, Z, h, aa, aX int32
	var aY, c, E, ab, ac, ad, aZ, ae, a0, a1, a2, a3, j, af, k, a4 int32
	var a5, d, a6, y, a7, a8, a9, ag, i, ba, bb, l, ah, ai, bc, bd int32
	var F, G, aj, ak, al, am, an, H, n, ao, o, ap, aq, ar, as, p int32
	var I, at, au, av, aw, z, q, r, s, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, J, t, K, L, N, O, aH, be, P, Q, A, aI, f int32
	var B, aJ, aK, u int32
	var bf int64
	_, _, _ = aR, aW, a3
	R = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aM = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	if l3 == R {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 54713
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 107136
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+106516, b+16)
	a = m.M
a:
	Z = m.G1
	Fn11799(m, Z+54703, 153, Z+1278)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		u = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		u = f
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		u = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto c
k:
	if 1073741823 < P {
		f = A
		goto b
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	if aI != 0 {
		f = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = A
	goto b
f:
	Fn11758(m, J)
	a = m.M
	Fn11758(m, L)
	a = m.M
	Fn11758(m, O)
	a = m.M
	Fn11758(m, K)
	a = m.M
	aH = m.G1
	Fn11799(m, aH+54703, N, aH+1278)
	a = m.M
	if t != 0 {
		goto u
	}
	f = 0
	goto b
l:
	J = aC
	t = 0
	K = aD
	L = aE
	N = aF
	O = aG
	goto f
m:
	aB = 0
	aC = aB
	aD = aB
	aE = ay
	aF = az
	aG = aA
	goto l
g:
	aa = 155
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[333])))
	c = m.Env.PyUnicode_Split(m, h, aY, int32(-1))
	a = m.M
	if c != 0 {
		goto v
	}
	E = 0
	aC = h
	aD = E
	aE = E
	aF = aa
	aG = E
	goto l
w:
	X = m.Env.PyObject_Str(m, e)
	a = m.M
	if X != 0 {
		h = X
		goto g
	}
	Y = 0
	ay = Y
	az = 155
	aA = Y
	goto m
x:
	if g == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = m.G33
	if aS != aT {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	h = e
	goto g
i:
	if l2 != 1 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	e = w
	goto h
j:
	aN = m.G1
	aO = Fn11985(m, l3, l1+l2<<2, b+72, b+68, l2, C, aN+54713)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO < 0 {
		goto x
	}
	if l2 != 0 {
		e = g
		goto h
	}
	if g != 0 {
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 54713
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 107136
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, v+106516, b+48)
	a = m.M
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto j
v:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G11
	if ad != aZ {
		ae = m.G1
		a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ae + 7995
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
		a1 = m.G16
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, ae+28825, b)
		a = m.M
		ay = c
		az = aa
		aA = 0
		goto m
	}
	j = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af != -1 {
		goto A
	}
	q = j
	r = 156
	s = 0
d:
	ax = 0
	J = ax
	t = c
	K = ax
	L = q
	N = r
	O = s
	goto f
A:
	if af < 3 {
		goto B
	}
	k = 157
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[334])))
	d = Fn11794(m, a5)
	a = m.M
	if d == 0 {
		z = j
		goto e
	}
	a6 = m.G1
	y = m.Env.PyObject_Repr(m, e)
	a = m.M
	if y == 0 {
		q = j
		r = k
		s = d
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[335])))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = m.G33
	if a8 == a9 {
		i = y
		goto C
	}
	ag = Fn11986(m, y, a7)
	a = m.M
	if ag == 0 {
		q = j
		r = k
		s = d
		goto d
	}
	i = ag
C:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[336])))
	l = m.Env.PyUnicode_Concat(m, bb, i)
	a = m.M
	if l != 0 {
		goto D
	}
	J = 0
	t = c
	K = i
	L = j
	N = k
	O = d
	goto f
e:
	q = z
	r = k
	s = 0
	goto d
B:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto E
	}
	f = c
	goto b
D:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G32
	if bc == bd {
		goto F
	}
	an = b + 76
	H = 0
	n = d
	ao = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	o = Fn11792(m, n, an, ao)
	a = m.M
	Fn11758(m, H)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	p = 0
	if o == p {
		z = p
		goto e
	}
	I = 0
	Fn11833(m, o, I, I, I)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		z = p
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = p
	r = k
	s = 0
	goto d
F:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
H:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
I:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	an = b + 72
	H = G
	n = F
	ao = 2
	goto G
E:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	P = aw
	Q = c
	A = c
	goto k
u:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	P = be
	Q = t
	A = 0
	goto k
}
func Fn12339(m *base.Module) int32 {
	a := m.M
	var F, b, q, f, g, G, H, I, J, K, L, N, O, P, Q, R int32
	var r, l, S, T, U, V, W, s, i, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, t, d, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, u, c, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, v, e, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, w, h, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, x, j, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, y, k, bn, bo, bp, bq, br, bs, bt, bu, z, A, B, o, C int32
	var p, D, E, n int32
	var bv, bw, bx, by, bz, bA, bB int64
	F = m.G0
	b = F - 128
	m.G0 = b
	q = -1
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		n = q
		goto b
	}
	g = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[344])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[345])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	r = Fn12365(m, b+44, b+48, O, P, Q, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348]))) = r
	if r == 0 {
		goto a
	}
	l = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350])))
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[351])))
	s = Fn12365(m, b+40, b+48, U, V, W, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[352]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[344])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[357])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[358])))
	t = Fn12365(m, b+36, b+48, ad, ae, af, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[359]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	bv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	u = Fn12365(m, b+32, b+48, av, aw, ax, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374]))) = u
	if u == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bw
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[344])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[389])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[390])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	v = Fn12365(m, b+28, b+48, aN, aO, aP, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[392]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	bz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bz
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[396])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[397])))
	w = Fn12365(m, b+24, b+48, a1, a2, a3, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[398]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	bA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[344])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[345])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[402])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	x = Fn12365(m, b+20, b+48, ba, bb, bc, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[404]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[407])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[408])))
	y = Fn12365(m, b+16, b+48, bk, bl, bm, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[409]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bB = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[344])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[412])))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[413])))
	z = Fn12365(m, b+12, b+48, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[414]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 128
	return n
c:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
