//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p123"
	"unsafe"
)

func Fn344(m *base.Module, l0 int32) {
	a := m.M
	var aG, aH, aI, aJ, aK, aL, aM, b, D, E, c, F, G, d, H, I int32
	var e, J, K, f, L, N, g, O, P, h, Q, R, i, S, T, j int32
	var U, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad, p, ae int32
	var af, q, ag, ah, r, ai, aj, s, ak, al, t, am, an, u, ao, ap int32
	var v, aq, ar, w, as, at, x, au, av, y, aw, ax, z, ay, az, A int32
	var aA, aB, B, aC, aD, aN, aE, C, aO, aF, aP int32
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+196))
	if aH == 0 {
		goto a
	}
	aI = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aI != 0 {
		goto a
	}
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL != aJ+12 {
		goto a
	}
	aM = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aM != 0 {
		goto B
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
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
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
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
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	aN = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	if 7 < C {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if aO != 120 {
		goto C
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0]))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(aF+905140+C<<2+3088))) = l0
	return
B:
	return
C:
	aP = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto B
}
func Fn1265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn1273(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ay, b, az, x, y, C, aA, aB, f, p, aC, aD, aE, q, D int32
	var r, E, aF, z, aG, k, F, s, aH, aI, aJ, G, H, I, aK, aL int32
	var aM, J, d, aN, aO, t, g, K, L, N, O, aP, aQ, P, aR, A int32
	var aS, Q, h, l, n, R, S, T, i, U, V, W, X, Y, Z, aT int32
	var aa, aU, ab, aV, aW, c, aX, ac, aY, ad, aZ, a0, ae, a1, a2, a3 int32
	var a4, af, ag, u, ah, ai, aj, ak, v, al, am, an, ao, ap, aq, ar int32
	var as, j, at, au, e, w, av, aw, ax, o int32
	var a5 int64
	_, _ = aE, aJ
	B = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	az = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 72686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+106331, b)
	a = m.M
a:
	ax = m.G1
	Fn1773(m, ax+72671, 19, ax+1457)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		o = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		o = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = e
	goto c
d:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		e = j
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		e = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	goto b
l:
	j = 0
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	as = m.G1
	Fn1773(m, as+72671, 22, as+1457)
	a = m.M
	goto l
w:
	ap = m.G1
	Fn1773(m, ap+72671, 22, ap+1457)
	a = m.M
	goto l
n:
	ao = m.G1
	Fn1773(m, ao+72671, 20, ao+1457)
	a = m.M
	e = 0
	goto b
g:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G32
	if aN != aO {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
y:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
z:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aQ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	if P == 0 {
		goto A
	}
	h = P
	l = t
	n = g
	R = b + 64
	S = 2
B:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
C:
	i = m.Env.PyObject_Vectorcall(m, l, R, S, h)
	a = m.M
	if n == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if i == 0 {
		goto f
	}
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto D
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, i, aa)
	a = m.M
	c = aV
E:
	if c == 0 {
		goto w
	}
	aX = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ad == 0 {
		goto F
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+14034)
	a = m.M
	if a0 != 0 {
		goto e
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		u = ae
		goto r
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		goto e
	}
	a2 = m.G1
	a3 = m.G24
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+53150)
	a = m.M
	goto e
G:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto H
	}
	aK = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, I, aL)
	a = m.M
	if aM == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	J = Fn1814(m, z)
	a = m.M
	if J == 0 {
		goto n
	}
	d = J
	goto g
I:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	E = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	z = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, z, aG)
	a = m.M
	if k == 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	d = k
	goto g
j:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	r = q
	goto i
k:
	aA = m.G1
	aB = Fn1813(m, l3, l1+l2<<2, b+64, b+60, l2, x, aA+72686)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < 0 {
		goto I
	}
	if l2 != 0 {
		r = f
		goto i
	}
	if f != 0 {
		r = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 72686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+106331, b+32)
	a = m.M
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
f:
	an = m.G1
	Fn1773(m, an+72671, 20, an+1457)
	a = m.M
	e = 0
	goto b
s:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto f
A:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	v = t
	goto s
x:
	aR = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aS = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	if Q == A {
		v = d
		goto s
	}
	h = Q
	l = d
	n = A
	R = b + 68
	S = -2147483647
	goto B
D:
	aW = m.Env.PyObject_GetAttr(m, i, aa)
	a = m.M
	c = aW
	goto E
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		j = u
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		j = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
	goto d
F:
	af = 0
	ag = m.Env.PyObject_Call(m, c, ac, af)
	a = m.M
	if ag == af {
		goto e
	}
	u = ag
	goto r
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ax, b, ay, v, w, F, az, aA, f, q, aB, aC, aD, r, G int32
	var c, x, H, y, aE, aF, g, I, aG, aH, l, J, K, L, N, O int32
	var aI, z, aJ, n, P, s, aK, aL, aM, Q, R, S, aN, aO, aP, T int32
	var d, aQ, aR, A, B, U, V, W, X, Y, o, h, Z, i, aa, ab int32
	var ac, ad, ae, aS, aT, t, af, ag, ah, ai, aj, aU, aV, aW, ak, al int32
	var am, an, ao, C, D, ap, j, k, aq, ar, as, at, e, u, au, av int32
	var aw, p int32
	var aX int64
	_, _ = aD, aM
	E = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	ay = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == E {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 55745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+106331, b)
	a = m.M
a:
	aw = m.G1
	Fn1773(m, aw+55730, 36, aw+1457)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = e
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		p = e
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = e
	goto c
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if j == 0 {
		e = k
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		e = k
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto b
f:
	ap = m.G1
	Fn1773(m, ap+55730, D, ap+1457)
	a = m.M
	j = C
	k = 0
	goto e
g:
	C = 0
	D = 42
	goto f
d:
	ao = m.G1
	Fn1773(m, ao+55730, 41, ao+1457)
	a = m.M
	e = 0
	goto b
v:
	if 1073741823 < y {
		goto d
	}
	an = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G32
	if aQ == aR {
		goto w
	}
	Y = b + 60
	o = d
	h = 0
	Z = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = Fn1793(m, o, Y, Z)
	a = m.M
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if t != 0 {
		goto z
	}
	C = i
	D = 43
	goto f
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto B
	}
	aN = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, S, aO)
	a = m.M
	if aP == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	T = Fn1814(m, z)
	a = m.M
	if T == 0 {
		goto g
	}
	d = T
	goto h
C:
	if f == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		y = x
		goto D
	}
	H = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	y = H
D:
	aE = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aF = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	if g == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
E:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[9])))
	l = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483647), g)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto q
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if l == 0 {
		goto d
	}
	O = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aI, z, aJ)
	a = m.M
	if n == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		d = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	d = n
	goto h
k:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto j
l:
	az = m.G1
	aA = Fn1813(m, l3, l1+l2<<2, b+56, b+52, l2, v, az+55745)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < 0 {
		goto C
	}
	if l2 != 0 {
		c = f
		goto j
	}
	if f != 0 {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 55745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+106331, b+32)
	a = m.M
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto l
w:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	Y = b + 56
	o = A
	h = B
	Z = 2
	goto x
z:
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
	aj = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	aW = m.Env.PyObject_SetItem(m, c, aU, aV)
	a = m.M
	if !(0 <= aW) {
		C = i
		D = 44
		goto f
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = i
		k = ak
		goto e
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = i
	k = am
	goto e
}
func Fn1889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, n, H, u, I, v, J, w, az, aA, x, K, y int32
	var L, o, aB, aC, aD, z, aE, aF, N, A, B, O, aG, P, Q, C int32
	var h, i, aH, aI, aJ, aK, R, e, d, f, aL, aM, aN, S, T, U int32
	var p, D, aO, aP, aQ, V, W, aR, aS, c, X, Y, Z, aT, aU, q int32
	var aa, E, ab, ac, ad, ae, af, aV, ag, aW, ah, aX, aY, ai, aj, ak int32
	var al, am, an, F, j, ao, ap, g, aq, ar, k, r, aZ, a0, a1, s int32
	var as, at, t, au, av, aw, l int32
	var a2 int64
	_, _ = aD, a1
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+106331, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aw = m.G1
	Fn1841(m, aw+83333, 100, aw+1324)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+106331, b+32)
	a = m.M
	goto b
t:
	k = h + 2
	goto a
u:
	k = h + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+52997)
	a = m.M
l:
	an = m.G1
	Fn1841(m, an+83333, 101, an+1324)
	a = m.M
	F = 0
	if d == F {
		g = F
		goto g
	}
	j = F
h:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		g = j
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = j
g:
	if e == 0 {
		l = g
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		l = g
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = g
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
x:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto x
	}
	C = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
y:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH == 0 {
		k = h
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aI != 0 {
		goto z
	}
	k = h + 1
	goto a
q:
	z = 0
	aE = m.G1
	aF = Fn1882(m, l3, H, b+64, z, b+56, l2, n, aE+86808, z)
	a = m.M
	if aF < z {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	az = m.G1
	aA = Fn1882(m, l3, H, b+64, w, b+56, l2, n, az+86808, w)
	a = m.M
	if aA < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aK == 0 {
		goto u
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto y
	}
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	T = b + 68
	U = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	if D != aO {
		goto F
	}
	V = 24
G:
	W = *(*int32)(unsafe.Add(a, uint32(p+V)))
	if W == 0 {
		goto n
	}
	aR = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, T, -2147483646, 0)
	a = m.M
	c = aR
H:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto i
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		ac = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if q == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[19])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ah == 0 {
		goto K
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, d, ag, e)
	a = m.M
	ai = aX
L:
	if -1 < ai {
		goto M
	}
	aj = m.G1
	Fn1841(m, aj+83333, 102, aj+1324)
	a = m.M
	j = 0
	goto h
n:
	aS = m.Env.PyObject_VectorcallDict(m, p, T, int32(-2147483646), int32(0))
	a = m.M
	c = aS
	goto H
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aP&8 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+28))
	V = aQ
	goto G
K:
	aY = m.Env.PyObject_SetAttr(m, d, ag, e)
	a = m.M
	ai = aY
	goto L
M:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto h
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ar, b, as, v, w, z, at, au, h, n, av, aw, ax, o, A int32
	var c, ay, B, az, C, aA, p, aB, aC, aD, D, E, aE, d, F, aF int32
	var aG, G, aH, H, aI, aJ, aK, aL, e, I, J, aM, K, aN, L, aO int32
	var aP, f, aQ, aR, aS, aT, N, O, P, Q, R, aU, S, T, aV, aW int32
	var i, j, U, V, aX, W, aY, X, aZ, a0, Y, Z, aa, a1, ab, ac int32
	var a2, a3, a4, a5, ad, ae, af, q, r, ag, ah, k, ai, aj, s, ak int32
	var al, am, a6, x, t, an, g, u, ao, ap, aq, l int32
	var a7 int64
	_, _ = ax, aD
	y = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	as = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == y {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 72196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+106331, b)
	a = m.M
a:
	aq = m.G1
	Fn1914(m, aq+72168, 210, aq+2217)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
i:
	if d != 0 {
		goto u
	}
	F = m.G1
	Fn1914(m, F+72168, 211, F+2217)
	a = m.M
	g = 0
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		l = g
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		l = g
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = g
	goto d
v:
	aE = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = aE
	goto i
w:
	if h == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	ay = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[21])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if C == 0 {
		goto v
	}
	aA = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = aA
	goto i
g:
	if l2 != 1 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto f
h:
	at = m.G1
	au = Fn2001(m, l3, l1+l2<<2, b+64, b+76, l2, v, at+72196)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < 0 {
		goto w
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 72196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 106951
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+106331, b+32)
	a = m.M
	goto a
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
u:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = m.G11
	if aF != aG {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G <= aH>>1 {
		goto A
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+H<<2)))
	e = aJ
j:
	if e != 0 {
		goto B
	}
	aj = 211
	s = d
C:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	am = m.G1
	Fn1914(m, am+72168, aj, am+2217)
	a = m.M
	if e != 0 {
		goto l
	}
	g = 0
	goto b
z:
	aL = Fn2009(m, d)
	a = m.M
	e = aL
	goto j
A:
	aK = Fn2008(m, d)
	a = m.M
	e = aK
	goto j
m:
	if 1073741823 < x {
		g = t
		goto b
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		g = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = t
	goto b
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	x = a6
	t = 0
	goto m
B:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto n
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aM = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[21])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if L == 0 {
		goto D
	}
	aO = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	f = aO
E:
	if f != 0 {
		goto F
	}
	k = 212
c:
	ai = m.G1
	Fn1914(m, ai+72168, k, ai+2217)
	a = m.M
	goto l
D:
	aP = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	f = aP
	goto E
F:
	aQ = m.G26
	if f == aQ {
		goto o
	}
	aR = m.G14
	if f == aR {
		goto o
	}
	aS = m.G5
	if f != aS {
		goto G
	}
o:
	aT = m.G26
	O = base.B2i32(f == aT)
H:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto p
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == 0 {
		goto I
	}
	aU = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	T = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if T == 0 {
		goto J
	}
	aV = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	i = aV
K:
	if i != 0 {
		goto L
	}
	k = 213
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		k = r
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		k = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = r
	goto c
G:
	N = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= N {
		O = N
		goto H
	}
	q = f
	r = 212
	goto q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 1073741823 {
		goto M
	}
	g = e
	goto b
I:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	ac = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if ac == 0 {
		goto N
	}
	a2 = m.G5
	a3 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, a2)
	a = m.M
	ad = a3
O:
	if 0 <= ad {
		goto e
	}
	k = 215
	goto c
J:
	aW = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	i = aW
	goto K
L:
	j = Fn2018(m, i, -1, 1)
	a = m.M
	if j == 0 {
		q = i
		r = 213
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if X == 0 {
		goto P
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, j)
	a = m.M
	Y = aZ
Q:
	if 0 <= Y {
		goto R
	}
	aj = 213
	s = j
	goto C
P:
	a0 = m.Env.PyObject_SetAttr(m, c, W, j)
	a = m.M
	Y = a0
	goto Q
R:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
N:
	a4 = m.G5
	a5 = m.Env.PyObject_SetAttr(m, c, ab, a4)
	a = m.M
	ad = a5
	goto O
M:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	x = af
	t = e
	goto m
}
func Fn2393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, t, av, k, D, u, E, v, F, w, aw, ax, x, ay, az int32
	var aA, aB, l, aC, aD, aE, y, aF, aG, G, H, z, A, aH, I, J int32
	var B, d, e, aI, aJ, aK, aL, K, f, i, n, aM, aN, aO, g, aP int32
	var L, h, c, aQ, N, aR, aS, O, P, aT, Q, aU, R, aV, aW, S int32
	var aX, T, aY, U, aZ, a0, V, W, X, Y, C, Z, j, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, a1, a2, a3, a4, a5, o, ak, al, p int32
	var am, an, q, ao, ap, r, aq, ar, as, s int32
	var at, a6, a7 int64
	_, _, _, _ = aB, aE, aO, a5
	au = m.G0
	b = au - 144
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	t = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 29040
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+106331, b+16)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	as = m.G1
	Fn2266(m, as+11699, 198, as+777)
	a = m.M
	s = 0
g:
	m.G0 = b + 144
	return s
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
l:
	aj = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, aj+96443, b+48)
	a = m.M
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g != 0 {
		goto v
	}
	ai = b + 96 | 12
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 29040
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+106331, b+64)
	a = m.M
	goto a
w:
	i = e + 3
	goto b
x:
	i = e + 2
	goto b
y:
	i = e + 1
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f != 0 {
		goto u
	}
	ai = b + 96 | 8
	goto l
m:
	G = (2 - l2) & 3
	if G == 0 {
		B = l2
		goto z
	}
	H = G
	z = b + 128 + l2<<2
	A = l2
A:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if aH == 0 {
		i = A
		goto b
	}
	I = A + 1
	J = H + -1
	if J != 0 {
		H = J
		z = z + 4
		A = I
		goto A
	}
	B = I
z:
	if uint32(l2+1) < 3 {
		goto h
	}
	d = b + 128 + B<<2
	e = B
B:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI == 0 {
		i = e
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aJ == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aK == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aL == 0 {
		goto w
	}
	K = e + 4
	if K != 2 {
		d = d + 16
		e = K
		goto B
	}
	goto h
r:
	y = 0
	aF = m.G1
	aG = Fn2356(m, l3, D, b+96, y, b+128, l2, k, aF+11825, y)
	a = m.M
	if aG < y {
		goto a
	}
	goto m
j:
	if l2 != 2 {
		goto t
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 11825
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, x+96443, b)
	a = m.M
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	w = 0
	aw = m.G1
	ax = Fn2356(m, l3, D, b+96, w, b+128, l2, k, aw+11825, w)
	a = m.M
	if ax < w {
		goto a
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	goto k
v:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[27])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if N == 0 {
		goto E
	}
	aR = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, L, h)
	a = m.M
	O = aR
F:
	P = 0
	if P <= O {
		goto G
	}
	C = 199
n:
	Z = m.G1
	Fn2266(m, Z+11699, C, Z+777)
	a = m.M
	j = P
o:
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
	if h == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		s = j
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		s = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = j
	goto g
E:
	aS = m.Env.PyObject_SetAttr(m, c, L, h)
	a = m.M
	O = aS
	goto F
G:
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[28])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if R == 0 {
		goto H
	}
	aV = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, f)
	a = m.M
	S = aV
I:
	if 0 <= S {
		goto J
	}
	C = 200
	goto n
H:
	aW = m.Env.PyObject_SetAttr(m, c, Q, f)
	a = m.M
	S = aW
	goto I
J:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[29])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if U == 0 {
		goto K
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = aZ
L:
	if 0 <= V {
		goto M
	}
	C = 201
	goto n
K:
	a0 = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = a0
	goto L
M:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		j = W
		goto o
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	j = Y
	goto o
}
func Fn2396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aE, b, aF, B, C, J, D, aG, aH, k, u, aI, aJ, aK, v int32
	var K, c, L, aL, E, aM, q, N, w, aN, aO, aP, O, P, Q, aQ int32
	var aR, aS, R, S, l, aT, T, aU, U, aV, aW, d, V, x, aX, W int32
	var aY, X, aZ, a0, n, Y, Z, aa, ab, a1, ac, a2, ad, a3, a4, e int32
	var a5, ae, a6, af, a7, a8, r, ag, ah, ai, a9, ba, aj, ak, y, o int32
	var al, F, bb, bc, G, am, an, s, ao, ap, f, g, h, i, j, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, p, aA, H, aB, z, A, aC int32
	var aD, t int32
	var bd int64
	_, _ = aK, aP
	I = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aF = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == I {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 95696
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+106331, b)
	a = m.M
a:
	S = m.G1
	Fn2266(m, S+95531, 211, S+777)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
l:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		t = A
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		t = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = A
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	z = c
	A = s
	goto l
b:
	aA = m.G1
	Fn2266(m, aA+95531, p, aA+777)
	a = m.M
	H = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == H {
		t = H
		goto c
	}
	z = aB
	A = H
	goto l
e:
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[33])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto v
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aV
w:
	V = 215
	x = 0
	if d != 0 {
		goto x
	}
	Y = 0
y:
	Z = 0
	f = Y
	g = Z
	h = Z
	i = V
	j = x
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if f == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if j == 0 {
		p = i
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		p = i
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		p = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = i
	goto b
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto n
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Q, aR)
	a = m.M
	if aS != 0 {
		goto A
	}
	p = 213
	goto b
B:
	if k == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	L = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	E = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aL, E, aM)
	a = m.M
	if q == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	l = q
	goto e
j:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto i
k:
	D = 0
	aG = m.G1
	aH = Fn2356(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aG+95696, D)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < D {
		goto B
	}
	if l2 != 0 {
		c = k
		goto i
	}
	if k != 0 {
		c = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 95696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+106331, b+32)
	a = m.M
	goto a
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
n:
	R = Fn2273(m, E)
	a = m.M
	if R != 0 {
		l = R
		goto e
	}
	p = 213
	goto b
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
v:
	aW = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aW
	goto w
E:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a1 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[33])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ad == 0 {
		goto F
	}
	a3 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = a3
G:
	if e != 0 {
		goto H
	}
	ag = 0
I:
	f = ag
	g = n
	h = 0
	i = 216
	j = x
	goto d
x:
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[34])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if X == 0 {
		goto J
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	n = aZ
K:
	if n != 0 {
		goto E
	}
	Y = d
	goto y
J:
	a0 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	n = a0
	goto K
F:
	a4 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = a4
	goto G
L:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G33
	if a9 != ba {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		y = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	y = c
q:
	o = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if o == 0 {
		f = y
		g = n
		h = r
		i = V
		j = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
N:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), F)
	a = m.M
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
	if G != 0 {
		goto O
	}
	ao = 0
	ap = 219
P:
	f = ao
	g = F
	h = 0
	i = ap
	j = o
	goto d
H:
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[35])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto Q
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	r = a7
R:
	if r != 0 {
		goto L
	}
	ag = e
	goto I
Q:
	a8 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	r = a8
	goto R
M:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		y = ak
		goto q
	}
	f = 0
	g = n
	h = r
	i = 217
	j = x
	goto d
O:
	s = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if s != 0 {
		goto u
	}
	ao = G
	ap = 213
	goto P
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aA, b, aB, z, A, G, B, aC, aD, i, s, aE, aF, aG, t int32
	var H, c, aH, I, aI, J, aJ, u, aK, aL, aM, K, L, aN, k, N int32
	var O, aO, aP, P, aQ, Q, aR, aS, e, l, R, v, S, aT, T, U int32
	var f, aU, aV, V, W, X, Y, j, Z, aW, n, aX, aY, aZ, a0, a1 int32
	var d, aa, ab, ac, ad, a2, a3, ae, o, af, ag, ah, ai, aj, C, D int32
	var w, ak, g, a4, al, a5, am, a6, a7, an, x, ao, ap, aq, ar, a8 int32
	var as, a9, at, ba, bb, E, au, av, h, aw, p, y, ax, ay, az, q int32
	var bc, r int64
	_, _, _ = aG, aM, aU
	F = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aB = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == F {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 25078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 106951
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+106331, b)
	a = m.M
b:
	az = m.G1
	Fn2266(m, az+25006, 372, az+777)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
j:
	if k != 0 {
		goto t
	}
	h = 374
a:
	aw = m.G1
	Fn2266(m, aw+25006, h, aw+777)
	a = m.M
	p = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = p
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		q = p
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = p
	goto c
v:
	aN = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	k = aN
	goto j
w:
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[37])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if J == 0 {
		goto v
	}
	aJ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	k = aJ
	goto j
h:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	c = t
	goto e
i:
	B = 0
	aC = m.G1
	aD = Fn2356(m, l3, l1+l2<<2, b+64, B, b+76, l2, z, aC+25078, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < B {
		goto w
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 25078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106951
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+106331, b+32)
	a = m.M
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aO = m.G5
	if k != aO {
		goto d
	}
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[38])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Q == 0 {
		goto z
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	e = aR
A:
	l = 375
	if e == 0 {
		h = l
		goto a
	}
	R = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	if S < 1 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aT != 44 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40]))) = U
	f = *(*int32)(unsafe.Add(a, uint32(T+924100+U<<2)+1704))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	aU = m.Env.PyObject_Init(m, f, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	j = f
B:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
C:
	aW = m.G2
	n = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	d = Fn2387(m, aX, aW+1109, aY, j, aZ, a0, a1)
	a = m.M
	if d == 0 {
		o = j
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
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
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G13
	if a2 != a3 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae <= 1073741823 {
		goto E
	}
	g = d
g:
	a4 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[37])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if am == 0 {
		goto F
	}
	a6 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = a6
G:
	if 0 <= an {
		goto H
	}
	x = g
I:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		h = l
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap == 0 {
		av = x
		goto o
	}
	h = l
	goto a
o:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = l
	goto a
J:
	if 1073741823 < C {
		h = l
		goto a
	}
	au = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		h = l
		goto a
	}
	av = d
	goto o
d:
	a8 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if at == 0 {
		goto K
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	E = ba
L:
	if E != 0 {
		p = E
		goto u
	}
	h = 377
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	e = aS
	goto A
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
p:
	if 1073741823 < D {
		g = w
		goto g
	}
	ak = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		g = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
	goto g
D:
	aj = m.Env.PySequence_Tuple(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == 0 {
		goto J
	}
	D = C
	w = aj
	goto p
E:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	D = ai
	w = d
	goto p
f:
	af = m.G1
	Fn2266(m, af+34646, 375, af+777)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	x = e
	goto I
l:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		j = V
		goto B
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		o = W
		goto f
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	o = Y
	goto f
F:
	a7 = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = a7
	goto G
K:
	bb = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	E = bb
	goto L
}
func Fn2432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ax, b, G, n, H, t, I, u, J, v, K, w, ay, az, x int32
	var L, y, N, z, O, o, aA, aB, aC, A, aD, aE, P, Q, B, C int32
	var aF, D, E, f, g, aG, aH, aI, aJ, R, aK, S, j, c, h, aL int32
	var T, aM, aN, d, U, V, aO, aP, e, W, X, aQ, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, i, ak, al, am, an, ao, ap, k int32
	var p, aR, aS, aT, q, aq, ar, r, as, at, s, au, av, aw, l int32
	var aU, aV int64
	_, _ = aC, aT
	F = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == F {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66522
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+106331, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aw = m.G1
	Fn2266(m, aw+66486, 596, aw+777)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 66522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+106331, b+32)
	a = m.M
	goto c
x:
	k = g + 2
	goto a
y:
	k = g + 3
	goto a
z:
	k = l2 + C
	goto a
f:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[48])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto A
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	d = aM
B:
	if d == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
C:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483647), V)
	a = m.M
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
	if e == 0 {
		goto n
	}
	aQ = m.Env.PyObject_SetItem(m, d, e, j)
	a = m.M
	if aQ < 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto q
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if c == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if j == 0 {
		l = i
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		l = i
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	goto e
s:
	P = 3
	Q = l2 & P
	if Q == P {
		E = l2
		goto D
	}
	B = b + 80 + l2<<2
	C = 0
E:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto z
	}
	D = C + 1
	if Q^D != 3 {
		B = B + 4
		C = D
		goto E
	}
	E = l2 + D
D:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + E<<2
	g = E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		k = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto G
	}
	k = g + 1
	goto a
u:
	A = 0
	aD = m.G1
	aE = Fn2356(m, l3, H, b+64, A, b+80, l2, n, aD+66522, A)
	a = m.M
	if aE < A {
		goto c
	}
	goto s
j:
	if l2 != 3 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = 0
	ay = m.G1
	az = Fn2356(m, l3, H, b+64, w, b+80, l2, n, ay+66522, w)
	a = m.M
	if az < w {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
G:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto y
	}
	R = g + 4
	if R != 3 {
		f = f + 16
		g = R
		goto F
	}
	goto f
A:
	aN = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	d = aN
	goto B
b:
	aj = m.G1
	Fn2266(m, aj+66486, 600, aj+777)
	a = m.M
	i = 0
	goto q
n:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, c, aY, k, l, F, aZ, a0, a1, G, a2, a3, H, I, u, a4 int32
	var J, b, w, K, f, a5, a6, L, a7, x, N, y, O, z, P, A int32
	var Q, R, a8, a9, ba, S, T, U, V, W, X, Y, v, Z, aa, ab int32
	var bb, B, bc, s, ac, ad, bd, be, bf, ae, d, bg, bh, af, bi, bj int32
	var bk, ag, bl, bm, C, D, ah, ai, aj, ak, n, al, g, am, bn, bo int32
	var bp, bq, h, an, e, ao, ap, aq, ar, as, at, au, av, aw, br, bs int32
	var bt, bu, ax, ay, az, aA, aB, bv, aC, bw, aD, bx, aE, by, bz, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, o, p, q, t, r, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, i, E, bA, aV, j, aW int32
	_, _ = a1, bk
	aX = m.G0
	c = aX - 32
	m.G0 = c
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aY != 0 {
		aW = 0
		goto w
	}
	if l2 != 0 {
		goto x
	}
	i = 266
a:
	E = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bA == E {
		j = E
		goto b
	}
	aV = m.G1
	Fn3678(m)
	a = m.M
	Fn3552(m, aV+37055, i, aV+3459)
	a = m.M
	j = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3565(m, l0)
	a = m.M
	aW = j
w:
	m.G0 = c + 32
	return aW
x:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 98141
		aZ = m.G43
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a1 = m.Env.PyErr_Format(m, a0, F+10539, c)
		a = m.M
		i = 267
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = m.G11
	if G == a2 {
		goto y
	}
	a3 = m.G13
	if G != a3 {
		goto z
	}
y:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		I = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	I = 0
A:
	b = l
	w = I
	K = 0
B:
	f = K
C:
	if w != 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 != a6 {
		goto E
	}
	if L <= f {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(a7+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N < 1073741824 {
		z = x
		P = N
		goto h
	}
	A = x
i:
	X = A
	Y = f + 1
F:
	v = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = X
	if v == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	ab = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[51])))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bb, B, bc)
	a = m.M
	if s == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		d = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	d = s
j:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if bh != 0 {
		goto H
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 22012
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, af+67398, c+16)
	a = m.M
	ag = 0
	o = d
	p = ag
	q = 266
	t = b
	r = ag
k:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if p == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if o == 0 {
		i = q
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		i = q
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = q
	goto a
m:
	o = 0
	p = aJ
	q = aK
	t = aL
	r = aM
	goto k
n:
	aI = 0
	aJ = aI
	aK = aG
	aL = aH
	aM = aI
	goto m
o:
	aG = 267
	aH = aF
	goto n
z:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u == 0 {
		i = 267
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = *(*int32)(unsafe.Add(a, uint32(a4)+112))
	if J == 0 {
		aF = u
		goto o
	}
	b = u
	w = J
	K = -1
	goto B
p:
	aG = 266
	aH = b
	goto n
I:
	bv = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aC {
		goto J
	}
	bw = m.G26
	*(*int32)(unsafe.Add(a, uint32(bw))) = aC + 1
J:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = m.G26
	if 1073741823 < aD {
		j = bx
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	by = m.G26
	if aE != 0 {
		j = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bz = m.G26
	j = bz
	goto b
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	U = m.G14
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		j = U
		goto b
	}
	W = m.G14
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	j = W
	goto b
D:
	Q = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Q != 0 {
		X = Q
		Y = f
		goto F
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto c
	}
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = Fn3576(m, R, a9)
	a = m.M
	if ba == 0 {
		aF = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	A = z
	goto i
E:
	if L <= f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		A = y
		goto i
	}
	z = y
	P = O
	goto h
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto K
	}
	bd = m.G20
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ad, be)
	a = m.M
	if bf == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ae = Fn3555(m, B)
	a = m.M
	if ae == 0 {
		goto p
	}
	d = ae
	goto j
H:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G32
	if bl == bm {
		goto L
	}
	n = d
	al = -2147483647
	g = 0
	am = c + 24
M:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	bn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bp
	bq = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[52])))
	if h == 0 {
		av = n
		aw = g
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
O:
	e = m.Env.PyObject_Vectorcall(m, n, am, al, h)
	a = m.M
	if g == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if e != 0 {
		goto P
	}
	au = 0
	av = au
	aw = au
N:
	o = av
	p = 0
	q = 266
	t = b
	r = aw
	goto k
L:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
R:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	n = C
	al = 2
	g = D
	am = c + 20
	goto M
P:
	br = m.G26
	if e == br {
		goto u
	}
	bs = m.G14
	if e == bs {
		goto u
	}
	bt = m.G5
	if e != bt {
		goto S
	}
u:
	bu = m.G26
	az = base.B2i32(e == bu)
T:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if az == 0 {
		f = Y
		goto C
	}
	goto I
S:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ax <= ay {
		az = ay
		goto T
	}
	aJ = e
	aK = 266
	aL = b
	aM = ax
	goto m
}
func Fn3911(m *base.Module, l0 int32) {
	a := m.M
	var aG, aH, aI, aJ, aK, aL, aM, b, D, E, c, F, G, d, H, I int32
	var e, J, K, f, L, N, g, O, P, h, Q, R, i, S, T, j int32
	var U, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad, p, ae int32
	var af, q, ag, ah, r, ai, aj, s, ak, al, t, am, an, u, ao, ap int32
	var v, aq, ar, w, as, at, x, au, av, y, aw, ax, z, ay, az, A int32
	var aA, aB, B, aC, aD, aN, aE, C, aO, aF, aP int32
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+196))
	if aH == 0 {
		goto a
	}
	aI = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aI != 0 {
		goto a
	}
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL != aJ+2002 {
		goto a
	}
	aM = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aM != 0 {
		goto B
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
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
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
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
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	aN = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[53])))
	if 7 < C {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if aO != 112 {
		goto C
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[53]))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(aF+936756+C<<2+2528))) = l0
	return
B:
	return
C:
	aP = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto B
}
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G34
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 57901
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn4081(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn4070(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 57929
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G28
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+67707)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[54])))
	if al != bf {
		goto I
	}
	am = Fn4075(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G23
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G23
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn4071(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[55])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn4075(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[56])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn4045(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn4082(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn4070(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn4073(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+61258)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+48016)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+96501, b)
	a = m.M
	y = n
	goto af
H:
	Fn4073(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, as, b, at, y, z, F, au, av, j, t, aw, ax, ay, u, G int32
	var d, H, az, A, aA, p, I, v, aB, aC, aD, J, K, L, aE, aF int32
	var aG, N, k, O, P, Q, R, S, T, aH, U, aI, V, aJ, aK, e int32
	var B, aL, q, aM, aN, aO, C, aP, aQ, aR, aS, aT, aU, aV, aW, W int32
	var X, c, Y, Z, aX, aY, aZ, a0, aa, ab, ac, l, ad, a1, ae, a2 int32
	var af, a3, a4, f, a5, ag, a6, ah, a7, a8, a9, ba, ai, bb, bc, bd int32
	var aj, ak, g, al, am, r, D, an, n, o, ao, be, w, x, h, i int32
	var ap, aq, ar, s int32
	var bf int64
	var bg float64
	_, _ = ay, aD
	E = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	at = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == E {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 7519
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, v+106331, b)
	a = m.M
c:
	ar = m.G1
	Fn4659(m, ar+7492, 944, ar+1823)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
a:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		s = i
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto d
g:
	if w == 0 {
		s = x
		goto d
	}
	h = w
	i = x
	goto a
b:
	Fn4616(m, n)
	a = m.M
	Fn4616(m, o)
	a = m.M
	ao = m.G1
	Fn4659(m, ao+7492, 946, ao+1823)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = be
	x = 0
	goto g
m:
	an = 0
	n = an
	o = an
	goto b
h:
	O = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	if O != -1 {
		goto v
	}
	n = k
	o = 0
	goto b
w:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto x
	}
	aE = m.G20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, L, aF)
	a = m.M
	if aG == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	N = Fn4666(m, A)
	a = m.M
	if N == 0 {
		goto m
	}
	k = N
	goto h
y:
	if j == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
i:
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	aA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, az, A, aA)
	a = m.M
	if p == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		k = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	k = p
	goto h
k:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	d = u
	goto i
l:
	au = m.G1
	av = Fn4926(m, l3, l1+l2<<2, b+64, b+76, l2, y, au+7519)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto y
	}
	if l2 != 0 {
		d = j
		goto i
	}
	if j != 0 {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7519
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, t+106331, b+32)
	a = m.M
	goto c
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
v:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if O != 0 {
		goto B
	}
	R = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		w = d
		x = R
		goto g
	}
	T = m.G14
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	w = d
	x = T
	goto g
B:
	aH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[60])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if V == 0 {
		goto C
	}
	aJ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	e = aJ
D:
	B = 0
	if e != 0 {
		goto E
	}
	n = 0
	o = B
	goto b
C:
	aK = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	e = aK
	goto D
E:
	aL = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[61])))
	aM = m.G5
	if q != aM {
		goto F
	}
	aN = m.G5
	aO = m.G26
	if e != aN {
		goto e
	}
	c = aO
f:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aX = m.G26
	if c == aX {
		goto p
	}
	aY = m.G14
	if c == aY {
		goto p
	}
	aZ = m.G5
	if c != aZ {
		goto G
	}
p:
	a0 = m.G26
	ac = base.B2i32(c == a0)
H:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac == 0 {
		goto I
	}
	if 1073741823 < l {
		goto q
	}
	ad = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[62])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto J
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = a3
K:
	if f != 0 {
		goto L
	}
	n = 0
	o = B
	goto b
e:
	X = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if X == 0 {
		n = e
		o = B
		goto b
	}
	c = X
	goto f
F:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = m.G25
	if C == aP {
		goto e
	}
	aQ = m.G27
	if C != aQ {
		goto M
	}
	aR = m.G26
	if e == q {
		c = aR
		goto f
	}
	goto e
M:
	aS = m.G33
	if C != aS {
		goto e
	}
	aT = m.G26
	if e == q {
		c = aT
		goto f
	}
	aU = m.G14
	aV = m.G26
	aW = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	if aW != 0 {
		goto N
	}
	W = aU
O:
	c = W
	goto f
N:
	W = aV
	goto O
G:
	aa = 0
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa <= ab {
		ac = ab
		goto H
	}
	n = aa
	o = c
	goto b
r:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	h = d
	i = D
	goto a
L:
	a5 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[63])))
	a6 = m.G26
	if f == ag {
		g = a6
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G27
	if ah != a7 {
		goto P
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	a9 = m.G14
	ba = m.G26
	if a8&1 != 0 {
		goto Q
	}
	ai = a9
R:
	g = ai
j:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		h = d
		i = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	if r == 1073741823 {
		h = d
		i = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		h = d
		i = g
		goto a
	}
	D = g
	goto r
I:
	if 1073741823 < l {
		h = d
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		h = d
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		D = c
		goto r
	}
	h = d
	i = c
	goto a
J:
	a4 = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = a4
	goto K
P:
	bb = m.G25
	if ah != bb {
		goto S
	}
	bg = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bc = m.G14
	bd = m.G26
	if base.F64_eq(bg, float64(0)) != 0 {
		goto T
	}
	aj = bc
U:
	g = aj
	goto j
Q:
	ai = ba
	goto R
S:
	ak = m.Env.PyObject_RichCompare(m, f, ag, int32(2))
	a = m.M
	if ak != 0 {
		g = ak
		goto j
	}
	n = 0
	o = f
	goto b
T:
	aj = bd
	goto U
}
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, j, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, k, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, l, H, I, J, Y, aR, Z int32
	var aa, n, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, o, aV, aW int32
	var ai, aX, p, aj, ak, g, al, am, an, ao, ap, aq, d, q, ar, as int32
	var r, at, au, s, av, aw, h, t, aY, aZ, a0, u, ax, ay, v, az int32
	var aA, w, aB, aC, aD, i int32
	var a1, a2 int64
	_, _, _ = aJ, aS, a0
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == K {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 22953
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+106331, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn4659(m, aD+22926, 1300, aD+1823)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 22953
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+106331, b+32)
	a = m.M
	goto b
u:
	h = f + 2
	goto a
v:
	h = f + 3
	goto a
w:
	h = l2 + E
	goto a
e:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[66])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[67])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aR != 104 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[67]))) = aa
	n = *(*int32)(unsafe.Add(a, uint32(Z+943348+aa<<2)+uint32(_consts[68])))
	base.MemoryFill(m, n, int32(0), int32(104))
	aS = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	p = Fn4943(m, aV, aU+2567, aW, c, ai, ai, aX)
	a = m.M
	if p == 0 {
		g = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		h = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	h = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn4926(m, l3, N, b+64, b+80, l2, j, aK+22953)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn4926(m, l3, N, b+64, b+80, l2, j, aF+22953)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn4659(m, al+22926, 1300, al+1823)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = g
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto i
}
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[73])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G34
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 57901
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn5202(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn5190(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 57929
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G28
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+67707)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[73])))
	if al != bf {
		goto I
	}
	am = Fn5195(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G23
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G23
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn5191(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[74])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5195(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[75])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn5198(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn5203(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn5190(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn5193(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+61258)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+48016)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+96501, b)
	a = m.M
	y = n
	goto af
H:
	Fn5193(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, c, aR, aS, aT, L, aU, aV, aW, N, aX, C, aY, u, O, P int32
	var aZ, a0, a1, Q, b, n, A, d, R, a2, D, a3, v, S, T, a4 int32
	var a5, a6, U, e, o, V, E, a7, a8, w, W, X, a9, ba, F, G int32
	var Y, Z, aa, ab, ac, x, p, ad, q, ae, af, ag, ah, ai, aj, ak int32
	var bb, bc, bd, al, am, be, bf, H, I, an, ao, ap, aq, f, g, ar int32
	var as, at, bg, l, au, av, aw, ax, ay, az, aA, aB, aC, aD, B, y int32
	var aE, aF, i, j, k, r, s, t, z, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, h, J, bh, aO, K, aP int32
	aQ = m.G0
	c = aQ - 16
	m.G0 = c
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aR != 0 {
		aP = 0
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = m.G5
	if l2 == aT {
		goto w
	}
	L = 20
	if l2 == 0 {
		h = L
		goto a
	}
	aU = m.G1
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+67988)
	a = m.M
	h = L
a:
	J = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bh == J {
		K = J
		goto g
	}
	aO = m.G1
	Fn5280(m)
	a = m.M
	Fn5172(m, aO+42688, h, aO+1420)
	a = m.M
	K = J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5182(m, l0)
	a = m.M
	aP = K
v:
	m.G0 = c + 16
	return aP
w:
	N = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, aX, C, aY)
	a = m.M
	if u == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		b = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
	b = u
h:
	n = 25
	A = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == A {
		i = A
		j = n
		k = b
		goto b
	}
	R = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[76])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, a2, D, a3)
	a = m.M
	if v == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		e = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
	e = v
i:
	o = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
z:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	w = m.Env.PyObject_VectorcallMethod(m, a8, c+4, int32(-2147483647), E)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if w == 0 {
		r = E
		s = e
		t = n
		z = b
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G32
	if a9 == ba {
		goto A
	}
	ac = c + 8
	x = e
	p = 0
	ad = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	q = Fn5198(m, x, ac, ad)
	a = m.M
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
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if q != 0 {
		goto C
	}
	i = 0
	j = n
	k = b
b:
	r = i
	s = 0
	t = j
	z = k
k:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if d == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if r == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if s == 0 {
		h = t
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		h = t
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto o
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, P, a0)
	a = m.M
	if a1 != 0 {
		goto D
	}
	h = 23
	goto a
o:
	Q = Fn5214(m, C)
	a = m.M
	if Q != 0 {
		b = Q
		goto h
	}
	h = 23
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto E
	}
	a4 = m.G20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, T, a5)
	a = m.M
	if a6 == 0 {
		i = A
		j = n
		k = b
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	U = Fn5214(m, D)
	a = m.M
	if U == 0 {
		i = A
		j = n
		k = b
		goto b
	}
	e = U
	goto i
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
F:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
G:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ac = c + 4
	x = F
	p = G
	ad = 2
	goto B
C:
	ak = 0
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[80])))
	bd = m.Env.PyDict_SetItem(m, d, bc, q)
	a = m.M
	if bd < ak {
		r = q
		s = ak
		t = n
		z = b
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = m.G32
	if be == bf {
		goto H
	}
	f = 0
	g = b
	ar = c + 8
	as = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	at = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	l = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	if l == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
K:
	av = m.Env.PyObject_Vectorcall(m, g, ar, as, l)
	a = m.M
	if f == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if av != 0 {
		K = av
		goto g
	}
	h = 23
	goto a
H:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
M:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	f = I
	g = H
	ar = c + 4
	as = 1
	goto I
J:
	B = 23
	y = 0
	if f == y {
		i = y
		j = B
		k = g
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		i = y
		j = B
		k = g
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		i = y
		j = B
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = y
	j = B
	k = g
	goto b
}
func Fn5413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G34
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 57901
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn5420(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn5408(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 57929
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G28
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+67707)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[83])))
	if al != bf {
		goto I
	}
	am = Fn5413(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G23
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G23
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn5409(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5413(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[85])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn5416(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn5421(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn5408(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn5411(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+61258)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+48016)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+96501, b)
	a = m.M
	y = n
	goto af
H:
	Fn5411(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, z, aA, t, A, aB, aC, c, aD, B, C, aE, aF, aG, aH int32
	var aI, D, E, u, aJ, aK, aL, aM, aN, F, aO, G, aP, aQ, d, H int32
	var aR, aS, aT, aU, I, J, K, L, aV, n, aW, N, aX, aY, v, aZ int32
	var O, a0, a1, f, o, a2, P, a3, Q, a4, a5, e, p, R, a6, S int32
	var a7, T, a8, a9, U, ba, bb, bc, bd, V, W, g, X, Y, Z, aa int32
	var be, bf, ab, ac, w, ad, ae, af, ag, ah, ai, aj, ak, q, bg, bh int32
	var bi, al, am, an, x, y, ao, ap, aq, h, ar, j, k, as, at, i int32
	var r, au, av, s, aw, ax, ay, l int32
	var bj int64
	_, _, _ = aI, aM, bi
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	A = 0
	aB = m.G1
	aC = Fn5817(m, l3, l1+l2<<2, b+56, b+72, A, t, aB+640)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC < A {
		goto q
	}
	if c != 0 {
		goto r
	}
	B = b + 56
s:
	C = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 640
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, C+96443, b+48)
	a = m.M
q:
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ay = m.G1
	Fn5720(m, ay+618, 273, ay+1906)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		l = i
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = i
	goto c
e:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		i = k
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		i = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = k
	goto d
a:
	ar = m.G1
	Fn5720(m, ar+618, h, ar+1906)
	a = m.M
	j = c
	k = 0
	goto e
h:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5720(m, ao+618, y, ao+1906)
	a = m.M
	aq = 0
	if ap != 0 {
		j = ap
		k = aq
		goto e
	}
	i = aq
	goto d
f:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		h = o
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	an = 276
	if am != 0 {
		h = an
		goto a
	}
	x = e
	y = an
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 640
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 29040
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, q+106331, b+16)
	a = m.M
	goto b
t:
	aN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[89])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if G == 0 {
		goto u
	}
	aP = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aP
v:
	H = 274
	if d == 0 {
		h = H
		goto a
	}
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
		goto w
	}
l:
	aU = m.G26
	J = base.B2i32(d == aU)
x:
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
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if J == 0 {
		goto y
	}
	aW = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[89])))
	if n == 0 {
		goto z
	}
	aX = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	v = aX
A:
	if v != 0 {
		j = c
		k = v
		goto e
	}
	h = 275
	goto a
j:
	if l2 != 0 {
		goto k
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 640
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+96443, b)
	a = m.M
	goto b
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD != 0 {
		goto t
	}
	B = b + 56 | 4
	goto s
u:
	aQ = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aQ
	goto v
B:
	if 1073741823 < p {
		h = o
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	ak = 276
	if aj == 0 {
		x = f
		y = ak
		goto h
	}
	h = ak
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		h = H
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = 274
	if ah != 0 {
		h = ai
		goto a
	}
	x = d
	y = ai
	goto h
w:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if I < 0 {
		goto C
	}
	J = I
	goto x
y:
	aZ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[90])))
	if n == 0 {
		goto D
	}
	a0 = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	f = a0
E:
	o = 276
	if f == 0 {
		h = o
		goto a
	}
	a2 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[91])))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Q == 0 {
		goto F
	}
	a4 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	e = a4
G:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto B
	}
	if 1073741823 < p {
		goto n
	}
	R = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[92])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if T == 0 {
		goto H
	}
	a8 = m.G1
	a9 = m.Env.Py_EnterRecursiveCall(m, a8+14034)
	a = m.M
	if a9 != 0 {
		goto f
	}
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, S, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if U != 0 {
		g = U
		goto o
	}
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba != 0 {
		goto f
	}
	bb = m.G1
	bc = m.G24
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+53150)
	a = m.M
	goto f
z:
	aY = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	v = aY
	goto A
D:
	a1 = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	f = a1
	goto E
F:
	a5 = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	e = a5
	goto G
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
I:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), aa)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto i
	}
	w = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		ae = w
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad
J:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if ab == 0 {
		h = o
		goto a
	}
	j = c
	k = ab
	goto e
H:
	V = 0
	W = m.Env.PyObject_Call(m, e, S, V)
	a = m.M
	if W == V {
		goto f
	}
	g = W
	goto o
}
func Fn7267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aC, b, aD, y, z, G, aE, aF, g, u, aG, aH, aI, v, H int32
	var e, I, aJ, A, aK, p, J, w, aL, aM, aN, K, L, N, aO, aP int32
	var aQ, O, P, c, Q, aR, B, aS, q, R, S, aT, aU, aV, T, f int32
	var U, C, aW, aX, j, V, W, aY, aZ, D, E, X, Y, Z, aa, k int32
	var ab, d, ac, ad, a0, h, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, l, r, n, o, at, au, av, aw, ax, ay, i int32
	var az, s, x, aA, aB, t int32
	var a1 int64
	_, _ = aI, aN
	F = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aD = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 39340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, w+106331, b)
	a = m.M
b:
	P = m.G1
	Fn7155(m, P+39249, 87, P+2472)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		t = s
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		t = s
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = s
	goto c
a:
	az = m.G1
	Fn7155(m, az+39249, i, az+2472)
	a = m.M
	s = 0
	goto k
d:
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[97])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if q == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		f = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	f = q
l:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
z:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483647), C)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if j != 0 {
		goto A
	}
	l = f
	r = c
	n = 91
	o = C
n:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if l == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if o == 0 {
		i = n
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		i = n
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		i = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = n
	goto a
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto p
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, N, aP)
	a = m.M
	if aQ != 0 {
		goto C
	}
	i = 88
	goto a
D:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, A, aK)
	a = m.M
	if p == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	c = p
	goto d
i:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = v
	goto f
j:
	aE = m.G1
	aF = Fn7261(m, l3, l1+l2<<2, b+64, b+60, l2, y, aE+39340)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto D
	}
	if l2 != 0 {
		e = g
		goto f
	}
	if g != 0 {
		e = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, u+106331, b+32)
	a = m.M
	goto b
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto j
p:
	O = Fn7158(m, A)
	a = m.M
	if O != 0 {
		c = O
		goto d
	}
	i = 88
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
q:
	as = 0
	l = as
	r = c
	n = 89
	o = as
	goto n
y:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto G
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, S, aU)
	a = m.M
	if aV == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	T = Fn7158(m, B)
	a = m.M
	if T == 0 {
		goto q
	}
	f = T
	goto l
A:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G32
	if aY == aZ {
		goto H
	}
	k = c
	ab = b + 64 | 4
	d = 0
	ac = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ad = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[100])))
	if h == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
K:
	af = m.Env.PyObject_Vectorcall(m, k, ab, ac, h)
	a = m.M
	if d == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if af != 0 {
		s = af
		goto k
	}
	i = 88
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
L:
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
M:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	k = D
	ab = b + 64
	d = E
	ac = 1
	goto I
J:
	if d == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	l = f
	r = k
	n = 88
	o = j
	goto n
}
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, A, B, I, C, J, aG, aH, K, aI, L, aJ, N int32
	var D, aK, q, aL, aM, aN, r, O, P, s, Q, E, F, R, aO, S int32
	var aP, T, aQ, k, aR, U, V, W, aS, aT, aU, t, X, Y, Z, d int32
	var aa, u, G, aV, aW, ab, n, c, g, ac, f, o, e, aX, ad, aY int32
	var ae, aZ, a0, af, ag, ah, a1, ai, a2, aj, a3, a4, j, a5, a6, h int32
	var ak, al, a7, am, a8, an, a9, ba, ao, v, ap, aq, ar, as, at, au int32
	var w, x, av, aw, ax, ay, i, az, l, y, aA, aB, z, aC, aD, p int32
	var bb int64
	_, _, _ = aN, aR, aU
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86808
	aR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	U = k + 7696
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 1 {
		goto v
	}
	V = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if l2 < 1 {
		goto x
	}
	W = k + 29040
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, k+106331, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	Z = m.G1
	Fn7312(m, Z+83550, 666, Z+3488)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = l
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		p = l
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		p = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = l
	goto e
a:
	az = m.G1
	Fn7312(m, az+83550, i, az+3488)
	a = m.M
	l = 0
	goto h
b:
	if n == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	e = g
c:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[103])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ae == 0 {
		goto A
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, e)
	a = m.M
	af = aZ
B:
	if 0 <= af {
		goto C
	}
	w = 677
	x = e
D:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		i = w
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		i = w
		goto a
	}
	ax = w
	ay = x
E:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	i = ax
	goto a
j:
	aa = m.G26
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = base.B2i32(d == aa)
	if d == aa {
		n = G
		c = u
		g = d
		goto b
	}
	aV = m.G14
	if d == aV {
		n = G
		c = u
		g = d
		goto b
	}
	aW = m.G5
	if d == aW {
		n = G
		c = u
		g = d
		goto b
	}
	ab = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ab {
		n = ab
		c = u
		g = d
		goto b
	}
	i = 684
	goto a
k:
	switch l2 + -1 {
	case 0:
		E = 0
		goto n
	case 1:
		goto F
	default:
		goto s
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
l:
	aG = m.G1
	aH = Fn7418(m, l3, l1+l2<<2, b+56, b+72, l2, A, aG+86808)
	a = m.M
	if aH < 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		D = K
		goto G
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto H
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
H:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	D = N
G:
	if l2 != 0 {
		d = D
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		d = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+106331, b+32)
	a = m.M
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto l
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if E != 0 {
		d = E
		goto j
	}
	aO = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < S {
		goto L
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = aQ
	g = T
	goto b
F:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	E = s
	goto n
t:
	U = k + 8377
	goto u
v:
	V = 1
	goto w
x:
	W = k + 106951
	goto y
z:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		i = 684
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	if o == 1073741823 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		e = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto c
A:
	a0 = m.Env.PyObject_SetAttr(m, c, ad, e)
	a = m.M
	af = a0
	goto B
C:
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
	a1 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aj == 0 {
		goto N
	}
	a3 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	j = a3
O:
	if j != 0 {
		goto P
	}
	i = 693
	goto a
N:
	a4 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	j = a4
	goto O
P:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[104])))
	h = m.Env.PyUnicode_Join(m, a6, j)
	a = m.M
	if h == 0 {
		w = 693
		x = j
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	a7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[105])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if an == 0 {
		goto Q
	}
	a9 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, h)
	a = m.M
	ao = a9
R:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao < 0 {
		goto S
	}
	if 1073741823 < v {
		goto q
	}
	ap = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto h
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
	goto h
Q:
	ba = m.Env.PyObject_SetAttr(m, c, am, h)
	a = m.M
	ao = ba
	goto R
S:
	if !(v <= 1073741823) {
		i = 685
		goto a
	}
	at = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	au = 685
	if at != 0 {
		i = au
		goto a
	}
	ax = au
	ay = h
	goto E
}
func Fn7551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, J, aE, n, K, A, L, B, N, aF, aG, C, O, D, P int32
	var o, aH, aI, aJ, aK, aL, Q, E, F, R, aM, S, T, G, f, g int32
	var aN, aO, aP, aQ, U, V, p, H, I, W, aR, X, Y, h, aS, aT int32
	var Z, aa, ab, ac, d, ad, ae, i, q, r, s, t, aU, c, aV, af int32
	var u, ag, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, e, v int32
	var as, at, w, au, av, k, x, aW, aX, aY, y, aw, ax, z, ay, az int32
	var aA, l int32
	var aZ, aB, aC int64
	_, _, _ = aJ, aS, aY
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+106331, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aA = m.G1
	Fn7457(m, aA+93622, 87, aA+2538)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29040
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+106331, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[109])))
	if W < 1 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != 20 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[109]))) = Y
	h = *(*int32)(unsafe.Add(a, uint32(X+971284+Y<<2)+432))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	aS = m.Env.PyObject_Init(m, h, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	d = h
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
z:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	c = m.Env.X_PyObject_GC_New(m, aU)
	a = m.M
	if c == 0 {
		j = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aV = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV + 4269
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
A:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		e = c
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		aq = d
		ar = c
		goto q
	}
	e = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = e
	goto d
r:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto B
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
C:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		k = E
		goto a
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto C
	}
	G = S
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = G
	g = b + 72 + G<<2
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if aN == 0 {
		k = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aO != 0 {
		goto E
	}
	k = f + 1
	goto a
s:
	aK = m.G1
	aL = Fn7545(m, l3, K, b+56, b+72, l2, n, aK+94439)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto r
j:
	if l2 != 2 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aF = m.G1
	aG = Fn7545(m, l3, K, b+56, b+72, l2, n, aF+94439)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto r
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
E:
	aP = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aQ == 0 {
		goto w
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto D
	}
	goto e
q:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = ar
	goto f
h:
	am = m.G1
	Fn7457(m, am+93622, 87, am+2538)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		e = 0
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	ap = 0
	if ao != 0 {
		e = ap
		goto f
	}
	aq = j
	ar = ap
	goto q
l:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto x
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		j = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	j = ac
	goto h
}
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, aF, G, H, e, j, s, I, J, t, aG, aH, K, L, N int32
	var u, v, w, O, P, x, Q, y, aI, R, S, aJ, aK, z, T, A int32
	var U, V, aL, aM, g, W, X, Y, Z, aa, ab, ac, ad, k, ae, l int32
	var aN, aO, aP, f, aQ, af, aR, ag, aS, aT, c, B, aU, ah, ai, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, n, C, D, aj, ak, d int32
	var al, a6, a7, a8, am, h, o, an, a9, ba, i, ao, ap, E, aq, ar int32
	var as, at, F, au, p, av, aw, ax, ay, q, bb, bc, bd, r, az, aA int32
	var aB, aC, aD int32
	var be int64
	_, _ = aP, bd
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aF = m.G1
	G = 1
	if G < l2 {
		goto p
	}
	H = G
q:
	e = m.Env.PyTuple_FromArray(m, l1+4, H+-1)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto h
	}
	if l2 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
r:
	J = 1
	if l2 < J {
		goto t
	}
	t = J
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if aH&4 == 0 {
		goto v
	}
	K = 2
	L = l1 + l2<<(uint(K)%32)
	N = t << (uint(K) % 32)
	u = b + 64 + N
	v = 0
w:
	w = v << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+w)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		goto x
	}
	x = u + 4
	Q = P
	y = b + 52 + N
y:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aI == O {
		goto z
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != 0 {
		x = x + R
		Q = S
		y = y + R
		goto y
	}
x:
	aJ = m.G1
	aK = Fn9007(m, O, b+64, u, b+56, aJ+87925)
	a = m.M
	switch aK + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto A
	}
i:
	V = v + 1
	if V != j {
		v = V
		goto w
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		f = g
		goto d
	}
	W = (1 - l2) & 7
	if W == 0 {
		ab = l2
		goto C
	}
	X = l2
	Y = W
D:
	if g == 0 {
		goto j
	}
	Z = X + 1
	aa = Y + -1
	if aa != 0 {
		X = Z
		Y = aa
		goto D
	}
	ab = Z
C:
	if uint32(l2+6) < 7 {
		f = g
		goto d
	}
	ac = ab + -1
E:
	if g == 0 {
		goto j
	}
	ad = ac + 8
	if ad != 0 {
		ac = ad
		goto E
	}
	f = g
d:
	aQ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[116])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if ag == 0 {
		goto F
	}
	aS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, f, af)
	a = m.M
	c = aS
G:
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G33
	if B != aU {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = c
		goto I
	}
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = ai
	aj = c
J:
	if 1073741823 < D {
		goto k
	}
	ak = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	d = aj
I:
	al = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = Fn9060(m, b+64, 3, a8+38, am<<25>>31+int32(uint32(am)>>2)&7)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto K
	}
	if 1073741823 < o {
		goto l
	}
	an = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = Fn8833(m, ba, b+60, -2147483647)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	E = 0
	Fn8878(m, i, E, E, E)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar == 0 {
		F = i
		goto e
	}
a:
	au = m.G1
	Fn8845(m, au+87898, 282, au+1770)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	m.G0 = b + 80
	return 0
p:
	H = l2
	goto q
b:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aD = m.G1
	Fn8845(m, aD+87898, 281, aD+1770)
	a = m.M
	goto g
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, q+106331, b+32)
	a = m.M
	goto c
h:
	if l2 < 1 {
		goto L
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	f = k
	goto d
t:
	t = l2
	goto u
v:
	aL = m.G1
	aM = Fn9009(m, l3, b+64, b+52, t, j, aL+87925, 1)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto B
A:
	A = *(*int32)(unsafe.Add(a, uint32(L+w)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
z:
	z = *(*int32)(unsafe.Add(a, uint32(L+w)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 87925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106951
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, l+106331, b)
	a = m.M
	goto b
F:
	aT = m.Env.PyObject_GetAttr(m, f, af)
	a = m.M
	c = aT
	goto G
e:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto a
K:
	if 1073741823 < o {
		goto a
	}
	at = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	F = d
	goto e
P:
	if 1073741823 < C {
		goto a
	}
	as = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		F = c
		goto e
	}
	goto a
H:
	aV = m.G27
	if B != aV {
		goto Q
	}
	aW = m.G27
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = aY
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto P
	}
	D = C
	aj = n
	goto J
Q:
	aZ = m.G25
	if B == aZ {
		a0 = m.G25
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
		a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		n = a2
		goto o
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[119])))
	a5 = m.Env.PyObject_Format(m, c, a4)
	a = m.M
	n = a5
	goto o
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, j, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, k, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, l, H, I, J, Y, aR, Z int32
	var aa, n, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, o, aV, aW int32
	var ai, aX, p, aj, ak, g, al, am, an, ao, ap, aq, d, q, ar, as int32
	var r, at, au, s, av, aw, h, t, aY, aZ, a0, u, ax, ay, v, az int32
	var aA, w, aB, aC, aD, i int32
	var a1, a2 int64
	_, _, _ = aJ, aS, a0
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == K {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 40004
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+106331, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn9189(m, aD+39999, 164, aD+3054)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+106331, b+32)
	a = m.M
	goto b
u:
	h = f + 2
	goto a
v:
	h = f + 3
	goto a
w:
	h = l2 + E
	goto a
e:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[122])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aR != 92 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[123]))) = aa
	n = *(*int32)(unsafe.Add(a, uint32(Z+985844+aa<<2)+1628))
	base.MemoryFill(m, n, int32(0), int32(92))
	aS = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	p = Fn9352(m, aV, aU+5263, aW, c, ai, ai, aX)
	a = m.M
	if p == 0 {
		g = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		h = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	h = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn9340(m, l3, N, b+64, b+80, l2, j, aK+40004)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn9340(m, l3, N, b+64, b+80, l2, j, aF+40004)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn9189(m, al+39999, 164, al+3054)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = g
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto i
}
func Fn9379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, au, c, av, A, B, N, aw, ax, h, u, ay, az, aA, v, O int32
	var g, aB, P, aC, aD, aE, aF, Q, w, aG, aH, aI, R, S, aJ, x int32
	var b, aK, T, aL, aM, aN, aO, k, C, U, V, aP, W, aQ, aR, aS int32
	var aT, aU, X, aV, Y, aW, l, aX, D, d, aY, aZ, Z, a0, E, aa int32
	var a1, ab, f, a2, a3, a4, a5, a6, y, ac, ad, a7, z, F, ae, af int32
	var ag, ah, ai, n, aj, G, H, I, a8, a9, J, ak, ba, bb, o, p int32
	var q, al, bc, bd, K, e, am, an, i, ao, ap, be, bf, r, aq, j int32
	var ar, as, at, s int32
	var bg int64
	var t float64
	_, _ = aA, aI
	L = 0
	au = m.G0
	c = au - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	av = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bg
	if l3 == L {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 51007
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 106951
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, w+106331, c)
	a = m.M
b:
	at = m.G1
	Fn9189(m, at+51002, 252, at+3054)
	a = m.M
	s = 0
f:
	m.G0 = c + 80
	return s
j:
	if g == 0 {
		s = j
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		s = j
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		s = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = j
	goto f
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	be = m.G14
	bf = m.G26
	if i != 0 {
		goto u
	}
	r = be
v:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		j = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	j = r
	goto j
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = e
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto c
d:
	e = 0
	goto a
k:
	e = base.B2i32(K == 0)
	goto a
w:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = bc - bd
	goto k
e:
	Fn9157(m, p)
	a = m.M
	Fn9157(m, q)
	a = m.M
	al = m.G1
	Fn9189(m, al+51002, 253, al+3054)
	a = m.M
	j = 0
	goto j
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	x = 0
	b = Fn9380(m, g, x, x)
	a = m.M
	if b != 0 {
		goto y
	}
	p = 0
	q = x
	goto e
z:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aB = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[129])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aC != 0 {
		goto x
	}
	aD = m.G1
	aE = m.G19
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+72101)
	a = m.M
	Q = 0
	p = Q
	q = Q
	goto e
m:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		g = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
	g = v
	goto g
n:
	aw = m.G1
	ax = Fn9340(m, l3, l1+l2<<2, c+64, c+76, l2, A, aw+51007)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax < 0 {
		goto z
	}
	if l2 != 0 {
		g = h
		goto g
	}
	if h != 0 {
		g = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 51007
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 106951
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+106331, c+32)
	a = m.M
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	goto n
y:
	aK = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[130])))
	if b == T {
		i = 1
		goto c
	}
	aL = m.G5
	if b == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.G33
	if aM != aN {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = k & 32
	U = int32(uint32(k)>>2) & 7
	if U == 1 {
		goto C
	}
	if U != 2 {
		goto D
	}
	if C == 0 {
		goto E
	}
	if k&64 != 0 {
		goto F
	}
	V = 28
G:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b+V))))
	l = aP
h:
	if l == 46 {
		i = 1
		goto c
	}
l:
	d = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	if d == 0 {
		p = b
		q = x
		goto e
	}
	aY = m.G5
	if d != aY {
		goto H
	}
	aZ = m.G5
	if b != aZ {
		goto p
	}
	e = 1
	goto a
B:
	aX = m.Env.PyObject_RichCompare(m, b, T, int32(2))
	a = m.M
	D = Fn9364(m, aX)
	a = m.M
	if 0 <= D {
		goto I
	}
	p = b
	q = 0
	goto e
D:
	if C == 0 {
		goto J
	}
	if k&64 != 0 {
		goto K
	}
	X = 28
L:
	Y = b + X
M:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = aW
	goto h
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	l = aU
	goto h
C:
	if C == 0 {
		goto N
	}
	if k&64 != 0 {
		goto O
	}
	W = 28
P:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+W))))
	l = aQ
	goto h
F:
	V = 20
	goto G
N:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	l = aS
	goto h
O:
	W = 20
	goto P
J:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = aV
	goto M
K:
	X = 20
	goto L
I:
	if D != 0 {
		i = D
		goto c
	}
	goto l
q:
	p = b
	q = d
	goto e
i:
	if 0 <= o {
		e = o
		goto a
	}
	goto q
p:
	ba = m.Env.PyObject_RichCompare(m, b, d, int32(2))
	a = m.M
	bb = Fn9364(m, ba)
	a = m.M
	o = bb
	goto i
H:
	if b == d {
		e = 1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G25
	if Z != a0 {
		goto Q
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(E) {
		goto R
	}
	aa = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(t, base.F64_convert_i32_s(a1*(aa-E&3))) != 0 {
		e = aa
		goto a
	}
	goto d
Q:
	a7 = m.G27
	if Z != a7 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != F {
		goto S
	}
	n = int32(uint32(z) >> 3)
T:
	if n == 0 {
		e = 1
		goto a
	}
	if n == 1 {
		goto w
	}
	aj = n<<2 + 8
	G = n
	H = b + aj
	I = d + aj
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = a8 - a9
	if uint32(G) < 2 {
		K = J
		goto k
	}
	ak = -4
	if J == 0 {
		G = G + -1
		H = H + ak
		I = I + ak
		goto U
	}
	K = J
	goto k
R:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto d
	}
	ab = E & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(ab) {
		goto d
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto d
	}
W:
	f = m.Env.PyObject_RichCompare(m, b, d, int32(2))
	a = m.M
	if f == 0 {
		goto q
	}
	a2 = m.G26
	if f == a2 {
		goto r
	}
	a3 = m.G14
	if f == a3 {
		goto r
	}
	a4 = m.G5
	if f != a4 {
		goto X
	}
r:
	a5 = m.G26
	y = base.B2i32(f == a5)
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		o = y
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		o = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = y
	goto i
V:
	if ab == 0 {
		goto d
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto W
X:
	a6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	y = a6
	goto Y
S:
	ae = 3
	af = z & ae
	if af != F&ae {
		e = 0
		goto a
	}
	ag = 0
	ah = 3
	ai = int32(uint32(z) >> (uint(ah) % 32))
	if base.B2i32(ai-int32(uint32(F)>>(uint(ah)%32)) != ag)&base.B2i32(af != 1) != 0 {
		e = ag
		goto a
	}
	n = ai
	goto T
u:
	r = bf
	goto v
}
func Fn9625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, K, aC, n, L, y, N, z, O, aD, aE, A, P, B, Q int32
	var o, aF, aG, aH, aI, aJ, R, C, D, S, aK, T, U, E, f, g int32
	var aL, aM, aN, aO, V, aP, p, F, d, W, aQ, X, aR, G, aS, i int32
	var Y, Z, aT, aU, aV, aa, ab, c, aW, aX, H, I, ac, ad, ae, af int32
	var h, j, ag, ah, aY, aZ, q, ai, aj, ak, al, am, an, ao, ap, r int32
	var aq, a0, J, s, ar, e, t, as, at, u, au, av, k, v, a1, a2 int32
	var a3, w, aw, ax, x, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+106331, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aA = m.G1
	Fn9529(m, aA+74095, 148, aA+2456)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 74101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+106331, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = Fn9616(m, F, p, p)
	a = m.M
	if d == p {
		goto x
	}
	W = 0
	aQ = Fn9617(m, F, W, aP)
	a = m.M
	if W <= aQ {
		goto y
	}
	r = 160
h:
	aq = m.G1
	Fn9529(m, aq+74095, r, aq+2456)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a0
	s = 0
z:
	if 1073741823 < J {
		e = s
		goto f
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
	goto d
n:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 56 + l2<<2
	S = R
B:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		k = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto B
	}
	E = T
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
C:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		k = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto D
	}
	k = f + 1
	goto a
s:
	aI = m.G1
	aJ = Fn9608(m, l3, L, b+64, b+56, l2, n, aI+74101)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aD = m.G1
	aE = Fn9608(m, l3, L, b+64, b+56, l2, n, aD+74101)
	a = m.M
	if aE < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto m
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto w
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto C
	}
	goto e
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto I
	}
	h = 0
	j = c
	ag = b + 68
	ah = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	q = Fn9528(m, j, ag, ah)
	a = m.M
	if h == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto K
	}
	r = 161
	goto h
x:
	ab = m.G1
	Fn9529(m, ab+74095, 159, ab+2456)
	a = m.M
	e = p
	goto f
y:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[135])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, G, aS)
	a = m.M
	if i == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
	goto j
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto p
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV != 0 {
		goto M
	}
	r = 161
	goto h
p:
	aa = Fn9538(m, G)
	a = m.M
	if aa != 0 {
		c = aa
		goto j
	}
	r = 161
	goto h
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
O:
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
	h = I
	j = H
	ag = b + 64
	ah = 3
	goto J
K:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ao <= 1073741823) {
		e = d
		goto f
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	J = ap
	s = d
	goto z
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, K, aC, n, L, y, N, z, O, aD, aE, A, P, B, Q int32
	var o, aF, aG, aH, aI, aJ, R, C, D, S, aK, T, U, E, f, g int32
	var aL, aM, aN, aO, V, aP, p, F, d, W, aQ, X, aR, G, aS, i int32
	var Y, Z, aT, aU, aV, aa, ab, c, aW, aX, H, I, ac, ad, ae, af int32
	var h, j, ag, ah, aY, aZ, q, ai, aj, ak, al, am, an, ao, ap, r int32
	var aq, a0, J, s, ar, e, t, as, at, u, au, av, k, v, a1, a2 int32
	var a3, w, aw, ax, x, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5302
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+106331, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aA = m.G1
	Fn9529(m, aA+5296, 192, aA+2456)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 5302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+106331, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = Fn9616(m, F, p, p)
	a = m.M
	if d == p {
		goto x
	}
	W = 0
	aQ = Fn9617(m, F, W, aP)
	a = m.M
	if W <= aQ {
		goto y
	}
	r = 195
h:
	aq = m.G1
	Fn9529(m, aq+5296, r, aq+2456)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a0
	s = 0
z:
	if 1073741823 < J {
		e = s
		goto f
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		l = e
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		l = e
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
	goto d
n:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 56 + l2<<2
	S = R
B:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		k = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto B
	}
	E = T
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
C:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 0 {
		k = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aM != 0 {
		goto D
	}
	k = f + 1
	goto a
s:
	aI = m.G1
	aJ = Fn9608(m, l3, L, b+64, b+56, l2, n, aI+5302)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aD = m.G1
	aE = Fn9608(m, l3, L, b+64, b+56, l2, n, aD+5302)
	a = m.M
	if aE < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto m
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO == 0 {
		goto w
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto C
	}
	goto e
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto I
	}
	h = 0
	j = c
	ag = b + 68
	ah = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	q = Fn9528(m, j, ag, ah)
	a = m.M
	if h == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto K
	}
	r = 196
	goto h
x:
	ab = m.G1
	Fn9529(m, ab+5296, 194, ab+2456)
	a = m.M
	e = p
	goto f
y:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[136])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, G, aS)
	a = m.M
	if i == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
	goto j
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto p
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV != 0 {
		goto M
	}
	r = 196
	goto h
p:
	aa = Fn9538(m, G)
	a = m.M
	if aa != 0 {
		c = aa
		goto j
	}
	r = 196
	goto h
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
O:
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
	h = I
	j = H
	ag = b + 64
	ah = 3
	goto J
K:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ao <= 1073741823) {
		e = d
		goto f
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	J = ap
	s = d
	goto z
}
func Fn9786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aH, b, aI, A, B, N, aJ, aK, f, p, aL, aM, aN, q, O int32
	var c, C, aO, P, Q, r, aP, aQ, aR, R, S, s, aS, aT, D, E int32
	var T, U, V, W, X, g, k, Y, Z, aa, ab, ac, ad, ae, F, aU int32
	var aV, af, ag, ah, h, aW, aX, aY, aZ, G, a0, ai, aj, a1, H, a2 int32
	var i, d, t, a3, a4, a5, a6, a7, ak, al, am, I, an, u, a8, ao int32
	var ap, aq, ar, as, at, au, av, J, v, K, e, w, aw, a9, ba, ax int32
	var ay, az, aA, x, j, y, aB, aC, l, n, aD, aE, z, aF, aG, o int32
	var bb int64
	_, _ = aN, aR
	L = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aI = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == L {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 37359
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 106951
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+106331, b)
	a = m.M
a:
	av = m.G1
	Fn9685(m, av+37354, 29, av+3039)
	a = m.M
	o = 0
b:
	m.G0 = b + 64
	return o
l:
	if l == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		o = n
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		o = n
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = n
	goto b
c:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	l = y
	n = x
	goto l
e:
	aw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ax = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if ax != 0 {
		x = ax
		j = e
		y = w
		goto c
	}
	aA = m.G1
	Fn9685(m, aA+37354, 36, aA+3039)
	a = m.M
	x = 0
	j = e
	y = w
	goto c
o:
	if 1073741823 < J {
		e = v
		w = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	e = v
	w = K
	goto e
v:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+64))
	if aS == 0 {
		goto w
	}
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
x:
	aT = m.G32
	if C == aT {
		goto y
	}
	X = b + 60
	g = 0
	k = c
	Y = -2147483648
z:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aa = Fn9690(m, k, X, Y)
	a = m.M
	if g == Z {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aa != 0 {
		h = aa
		goto q
	}
	ar = 0
A:
	as = ar
	at = 33
B:
	au = m.G1
	Fn9685(m, au+37354, at, au+3039)
	a = m.M
	l = as
	n = 0
	goto l
C:
	if f == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if aO&16 == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		e = c
		w = 0
		goto e
	}
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	J = Q
	v = c
	K = 0
	goto o
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
k:
	aJ = m.G1
	aK = Fn9787(m, l3, l1+l2<<2, b+56, b+52, l2, A, aJ+37359)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 37359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+106331, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
q:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[139])))
	aY = m.Env.PyObject_GetOptionalAttr(m, h, aX, b+56)
	a = m.M
	if aY != 0 {
		goto F
	}
	aZ = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < G {
		aj = G
		goto G
	}
	a0 = m.G5
	ai = G + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ai
	aj = ai
G:
	a1 = m.G5
	i = aj
	d = a1
H:
	if 1073741823 < i {
		goto h
	}
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if i == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 2
	if 1073741821 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	am = t
	I = a4
J:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		u = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = I
i:
	if u&268435456 == 0 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a8
	v = d
	K = h
	goto o
w:
	if 1073741823 < s {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
L:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), F)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if af == 0 {
		ar = F
		goto A
	}
	h = af
	goto q
y:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
M:
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	X = b + 56
	g = E
	k = D
	Y = 1
	goto z
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		as = h
		at = 34
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	i = a2
	d = H
	goto H
I:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		u = ak
		goto i
	}
	am = al
	I = ak
	goto J
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	u = a6
	goto i
K:
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		x = ao
		j = d
		y = h
		goto c
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	x = aq
	j = d
	y = h
	goto c
}
func Fn9812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aI, b, L, y, z, N, A, O, B, P, aJ, aK, Q, aL, R int32
	var aM, S, C, T, aN, k, U, D, aO, l, aP, aQ, aR, n, V, W int32
	var o, X, Y, p, Z, E, F, G, aa, aS, ab, aT, ac, H, aU, q int32
	var ad, r, s, ae, aV, aW, I, aX, f, af, d, aY, ag, ah, ai, aZ int32
	var a0, a1, t, aj, ak, u, al, am, an, ao, a2, a3, a4, ap, c, a5 int32
	var a6, J, K, aq, ar, as, at, e, g, au, av, aw, ax, ay, az, aA int32
	var aB, h, v, aC, aD, w, aE, aF, x, aG, aH, i int32
	var a7, a8 int64
	_, _, _ = aR, aY, a1
	j = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	if l3 == j {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5419
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ag = d + 7696
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto y
	}
	ah = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto A
	}
	ai = d + 29040
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, d+106331, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	an = m.G1
	Fn9685(m, an+5414, 220, an+3039)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		i = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		i = h
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = h
	goto b
i:
	aB = m.G1
	Fn9685(m, aB+5414, 237, aB+3039)
	a = m.M
	h = 0
	goto p
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G32
	if a5 == a6 {
		goto C
	}
	e = 0
	g = c
	au = b + 80 | 4
	av = -2147483645
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aw = Fn9690(m, g, au, av)
	a = m.M
	if e == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if aw != 0 {
		h = aw
		goto p
	}
	goto i
E:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto F
	}
	a2 = m.G20
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ao, a3)
	a = m.M
	if a4 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	ap = Fn9697(m, I)
	a = m.M
	if ap == 0 {
		goto i
	}
	c = ap
	goto j
c:
	ae = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145])))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[146])))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aW, I, aX)
	a = m.M
	if f == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	c = f
	goto j
l:
	switch l2 + -1 {
	case 0:
		E = 0
		F = j
		goto r
	case 1:
		Y = j
		goto s
	case 2:
		goto G
	default:
		goto v
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
m:
	aJ = m.G1
	aK = Fn9787(m, l3, l1+l2<<2, b+80, b+64, l2, y, aJ+5419)
	a = m.M
	if aK < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q != 0 {
		C = Q
		goto H
	}
	aL = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < R {
		goto I
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	C = S
H:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 0 {
		D = T
		goto J
	}
	aN = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[144])))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	D = k
J:
	if l2 != 0 {
		r = C
		s = D
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO != 0 {
		r = C
		s = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, l+106331, b+32)
	a = m.M
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto n
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto o
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if E != 0 {
		H = E
		goto P
	}
	aS = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ab {
		goto Q
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	H = ac
P:
	if F != 0 {
		r = H
		s = F
		goto c
	}
	aU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[144])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = H
	s = q
	goto c
s:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	E = p
	F = Y
	goto r
G:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	Y = o
	goto s
w:
	ag = d + 8377
	goto x
y:
	ah = 1
	goto z
A:
	ai = d + 106951
	goto B
C:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
U:
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	e = K
	g = J
	au = b + 80
	av = 4
	goto D
}
func Fn9975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, b, F, l, G, t, H, u, I, v, J, aw, ax, w, K int32
	var x, L, y, N, n, ay, az, aA, aB, aC, O, P, z, A, aD, B int32
	var C, f, g, aE, aF, aG, aH, Q, aI, h, e, i, R, aJ, aK, aL int32
	var S, c, T, aM, U, aN, aO, V, aP, W, aQ, aR, X, Y, aS, Z int32
	var aT, aa, aU, aV, ab, ac, ad, ae, af, ag, aW, o, D, ah, d, ai int32
	var aj, ak, al, am, an, j, p, aX, aY, aZ, q, ao, ap, r, aq, ar int32
	var s, as, at, au, k int32
	var a0, a1 int64
	_, _ = aA, aZ
	E = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == E {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	G = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106331, b)
	a = m.M
c:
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
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	au = m.G1
	Fn9922(m, au+81496, 196, au+3230)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 81512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, p+106331, b+32)
	a = m.M
	goto b
s:
	j = g + 2
	goto a
t:
	j = g + 3
	goto a
u:
	j = l2 + A
	goto a
e:
	aI = m.G33
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < R {
		goto v
	}
	aJ = m.G33
	*(*int32)(unsafe.Add(a, uint32(aJ))) = R + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[149])))
	S = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	c = m.Env.PyObject_VectorcallMethod(m, aL, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto n
	}
	aM = m.G33
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = U
	if U != 0 {
		goto n
	}
	aN = m.G33
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	if c == 0 {
		goto w
	}
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[150])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if W == 0 {
		goto x
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, e)
	a = m.M
	X = aQ
y:
	Y = 0
	if Y <= X {
		goto z
	}
	af = 198
A:
	ag = m.G1
	Fn9922(m, ag+81496, af, ag+3230)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Y
	D = aW
B:
	if 1073741823 < D {
		d = o
		goto f
	}
	ah = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		d = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
f:
	if i == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if e == 0 {
		goto j
	}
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
	if h == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = d
	goto d
o:
	O = 3
	P = l2 & O
	if P == O {
		C = l2
		goto C
	}
	z = b + 80 + l2<<2
	A = 0
D:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == 0 {
		goto u
	}
	B = A + 1
	if P^B != 3 {
		z = z + 4
		A = B
		goto D
	}
	C = l2 + B
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + C<<2
	g = C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	j = g + 1
	goto a
p:
	aB = m.G1
	aC = Fn9962(m, l3, G, b+64, b+80, l2, l, aB+81512)
	a = m.M
	if aC < 0 {
		goto b
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	aw = m.G1
	ax = Fn9962(m, l3, G, b+64, b+80, l2, l, aw+81512)
	a = m.M
	if ax < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto m
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto t
	}
	Q = g + 4
	if Q != 3 {
		f = f + 16
		g = Q
		goto E
	}
	goto e
M:
	ae = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	o = c
	D = ae
	goto B
w:
	ad = m.G1
	Fn9922(m, ad+81496, 197, ad+3230)
	a = m.M
	d = 0
	goto f
x:
	aR = m.Env.PyObject_SetAttr(m, c, V, e)
	a = m.M
	X = aR
	goto y
z:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[151])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if aa == 0 {
		goto N
	}
	aU = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, h)
	a = m.M
	ab = aU
O:
	if 0 <= ab {
		goto P
	}
	af = 199
	goto A
N:
	aV = m.Env.PyObject_SetAttr(m, c, Z, h)
	a = m.M
	ab = aV
	goto O
P:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac <= 1073741823 {
		goto M
	}
	d = c
	goto f
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aw, b, ax, t, u, B, v, ay, az, g, l, aA, aB, aC, n int32
	var C, c, h, aD, aE, aF, o, aG, aH, aI, D, E, F, G, H, p int32
	var w, aJ, aK, aL, I, J, aM, aN, e, K, L, N, O, aO, aP, q int32
	var P, x, Q, R, S, T, U, aQ, V, aR, W, aS, aT, d, r, aU int32
	var aV, aW, aX, X, Y, Z, aa, aY, ab, aZ, ac, a0, a1, f, ad, ae int32
	var af, a2, a3, s, ag, y, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var i, ar, as, at, z, j, au, av, k int32
	var a4 int64
	_, _ = aC, aI
	A = 0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	ax = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == A {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106951
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+106331, b)
	a = m.M
a:
	as = m.G1
	Fn10013(m, as+57054, 466, as+1036)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		k = j
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
f:
	at = m.G1
	Fn10013(m, at+57054, 467, at+1036)
	a = m.M
	z = 0
	if c == z {
		k = z
		goto c
	}
	j = z
	goto d
s:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	G = b + 68
	H = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[153])))
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[154])))
	if w != aJ {
		goto u
	}
	I = 24
v:
	J = *(*int32)(unsafe.Add(a, uint32(p+I)))
	if J == 0 {
		goto l
	}
	aM = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, G, -2147483646, 0)
	a = m.M
	e = aM
w:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
x:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	q = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto g
	}
	x = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		R = x
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
y:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[156])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto z
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aS
A:
	r = 468
	if d == 0 {
		i = r
		goto b
	}
	aU = m.G26
	if d == aU {
		goto o
	}
	aV = m.G14
	if d == aV {
		goto o
	}
	aW = m.G5
	if d != aW {
		goto B
	}
o:
	aX = m.G26
	Y = base.B2i32(d == aX)
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if Y == 0 {
		goto h
	}
	aY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[156])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ac == 0 {
		goto D
	}
	a0 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = a0
E:
	ad = 469
	if f == 0 {
		i = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
F:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	s = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto i
	}
	y = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ai = y
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
G:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if s == 0 {
		i = ad
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		j = am
		goto d
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	j = ao
	goto d
H:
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
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto s
	}
	aD = m.G1
	aE = m.G6
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+52997)
	a = m.M
	goto f
j:
	if l2 != 1 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	c = n
	goto e
k:
	v = 0
	ay = m.G1
	az = Fn10114(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ay+57079, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az < v {
		goto H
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 57079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, l+106331, b+32)
	a = m.M
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
l:
	aN = m.Env.PyObject_VectorcallDict(m, p, G, int32(-2147483646), int32(0))
	a = m.M
	e = aN
	goto w
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aK&8 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	I = aL
	goto v
z:
	aT = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aT
	goto A
b:
	ar = m.G1
	Fn10013(m, ar+57054, i, ar+1036)
	a = m.M
	j = 0
	goto d
J:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		i = r
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto b
B:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		goto J
	}
	Y = X
	goto C
D:
	a1 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a1
	goto E
}
func Fn10597(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, d, T, U, V, W, X, Y, Z, aa, x, r, ab int32
	var ac, ad, ae, af, y, j, ag, ah, ai, aj, ak, al, z, s, am, an int32
	var ao, ap, aq, A, k, ar, as, at, au, av, aw, B, l, ax, ay, az int32
	var aA, aB, aC, C, n, aD, aE, aF, aG, aH, aI, D, f, aJ, aK, aL int32
	var aM, aN, aO, aP, E, o, aQ, aR, aS, aT, aU, aV, F, g, aW, aX int32
	var aY, aZ, a0, a1, a2, G, p, a3, a4, a5, a6, a7, a8, H, e, a9 int32
	var ba, bb, bc, bd, be, bf, bg, I, h, bh, bi, bj, bk, bl, bm, bn int32
	var J, q, bo, bp, bq, br, bs, bt, K, i, bu, bv, bw, bx, by, bz int32
	var bA, L, N, O, u, P, v, Q, R, t int32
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
	d = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	x = Fn10617(m, b+60, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165]))) = x
	if x == 0 {
		goto a
	}
	r = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169])))
	y = Fn10617(m, b+56, b+64, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	z = Fn10617(m, b+52, b+64, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = z
	if z == 0 {
		goto a
	}
	s = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	A = Fn10617(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177]))) = A
	if A == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	B = Fn10617(m, b+44, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	C = Fn10617(m, b+40, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	D = Fn10617(m, b+36, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	E = Fn10617(m, b+32, b+64, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	F = Fn10617(m, b+28, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	G = Fn10617(m, b+24, b+64, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203]))) = G
	if G == 0 {
		goto a
	}
	p = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	H = Fn10617(m, b+20, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	I = Fn10617(m, b+16, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	J = Fn10617(m, b+12, b+64, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	K = Fn10617(m, b+8, b+64, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	L = Fn10617(m, b+4, b+64, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221]))) = L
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
func Fn10988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aE, b, aF, v, w, G, x, aG, aH, f, r, aI, aJ, aK, s int32
	var H, y, I, aL, z, aM, i, J, t, aN, aO, aP, K, L, N, aQ int32
	var aR, aS, O, c, P, aT, A, aU, j, Q, R, aV, aW, aX, S, d int32
	var aY, T, aZ, U, a0, a1, e, V, W, a2, a3, B, C, X, Y, Z int32
	var aa, k, g, ab, ac, ad, l, ae, af, ag, ah, a4, a5, D, E, ai int32
	var aj, ak, al, n, h, am, an, ao, ap, aq, ar, as, at, au, av, o int32
	var aw, ax, ay, az, aA, p, u, aB, aC, aD, q int32
	var a6 int64
	_, _ = aK, aP
	F = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aF = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == F {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14615
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106951
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+106331, b)
	a = m.M
b:
	aD = m.G1
	Fn10725(m, aD+14583, 504, aD+3421)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		q = p
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		q = p
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = p
	goto c
a:
	aA = m.G1
	Fn10725(m, aA+14583, 511, aA+3421)
	a = m.M
	p = 0
	goto k
d:
	P = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[223])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[225])))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aT, A, aU)
	a = m.M
	if j == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	d = j
l:
	aY = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[226])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if U == 0 {
		goto x
	}
	a0 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	e = a0
y:
	if e == 0 {
		o = d
		goto m
	}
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
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G32
	if a2 == a3 {
		goto z
	}
	k = e
	g = 0
	ab = b + 60
	ac = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ad = 0
	l = Fn10717(m, k, ab, ac, ad)
	a = m.M
	if g == ad {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G32
	if a4 == a5 {
		goto B
	}
	n = c
	h = 0
	am = b + 60
	an = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ao = 0
	ap = Fn10717(m, n, am, an, ao)
	a = m.M
	if h == ao {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ap != 0 {
		p = ap
		goto k
	}
	goto a
D:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto E
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, N, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	O = Fn10732(m, z)
	a = m.M
	if O == 0 {
		goto a
	}
	c = O
	goto d
F:
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[224])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if i == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	c = i
	goto d
i:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	y = s
	goto h
j:
	x = 0
	aG = m.G1
	aH = Fn10914(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aG+14615, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < x {
		goto F
	}
	if l2 != 0 {
		y = f
		goto h
	}
	if f != 0 {
		y = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 14615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106951
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+106331, b+32)
	a = m.M
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if o == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
f:
	o = 0
	goto m
w:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto I
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, R, aW)
	a = m.M
	if aX == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn10732(m, A)
	a = m.M
	if S == 0 {
		goto f
	}
	d = S
	goto l
x:
	a1 = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	e = a1
	goto y
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
J:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
K:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	k = B
	g = C
	ab = b + 56
	ac = 2
	goto A
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
L:
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
M:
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
	n = D
	h = E
	am = b + 56
	an = 2
	goto C
}
func Fn10992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, v, w, E, x, aA, aB, g, q, aC, aD, aE, r int32
	var F, y, z, aF, aG, G, aH, f, aI, aJ, c, j, H, I, J, K int32
	var aK, A, aL, k, L, s, aM, aN, aO, N, O, P, aP, aQ, aR, Q int32
	var d, aS, R, aT, S, aU, aV, e, T, U, aW, aX, B, C, V, W int32
	var X, Y, l, i, Z, aa, ab, n, ac, ad, ae, af, aY, aZ, ag, ah int32
	var ai, aj, ak, al, am, an, o, ao, ap, aq, ar, as, t, at, au, h int32
	var u, av, aw, ax, p int32
	var a0 int64
	_, _ = aE, aO
	D = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	az = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == D {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 72241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+106331, b)
	a = m.M
a:
	ax = m.G1
	Fn10725(m, ax+72209, 545, ax+3421)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = h
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		p = h
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = h
	goto c
m:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		h = t
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		h = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = t
	goto d
b:
	as = m.G1
	Fn10725(m, as+72209, 550, as+3421)
	a = m.M
	t = 0
	goto m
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
	if o == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
f:
	o = 0
	goto n
e:
	an = m.G1
	Fn10725(m, an+72209, 548, an+3421)
	a = m.M
	h = 0
	goto d
x:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
g:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[231])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto y
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	e = aU
z:
	if e == 0 {
		o = d
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G32
	if aW == aX {
		goto A
	}
	l = e
	i = 0
	Z = b + 60
	aa = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ab = 0
	n = Fn10717(m, l, Z, aa, ab)
	a = m.M
	if i == ab {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if ag != 0 {
		t = ag
		goto m
	}
	goto b
C:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, P, aQ)
	a = m.M
	if aR == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn10732(m, A)
	a = m.M
	if Q == 0 {
		goto f
	}
	d = Q
	goto g
E:
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	z = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	G = 1
	aH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	f = Fn10710(m, aG, b+56, G, aH, G)
	a = m.M
	if f == 0 {
		goto e
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[228])))
	c = Fn10711(m, f, aJ)
	a = m.M
	if c == 0 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto t
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
F:
	K = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[223])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[233])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aK, A, aL)
	a = m.M
	if k == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	d = k
	goto g
k:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	y = r
	goto i
l:
	x = 0
	aA = m.G1
	aB = Fn10914(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aA+72241, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < x {
		goto E
	}
	if l2 != 0 {
		y = g
		goto i
	}
	if g != 0 {
		y = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 72241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+106331, b+32)
	a = m.M
	goto a
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto l
y:
	aV = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	e = aV
	goto z
A:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = B
	i = C
	Z = b + 56
	aa = 2
	goto B
}
func Fn11010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, aC, v, w, E, x, aD, aE, f, q, aF, aG, aH, r int32
	var F, d, G, H, aI, aJ, k, I, J, K, aK, y, aL, l, L, s int32
	var aM, aN, aO, N, O, P, aP, aQ, aR, Q, c, aS, R, aT, S, aU int32
	var aV, h, aW, aX, z, A, T, U, V, W, n, X, i, Y, Z, e int32
	var aa, ab, ac, ad, ae, af, aY, aZ, B, C, ag, ah, ai, aj, j, ak int32
	var o, al, am, an, ao, ap, aq, ar, as, at, au, t, av, aw, ax, g int32
	var u, ay, az, aA, p int32
	var a0 int64
	_, _ = aH, aO
	D = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aC = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == D {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 19985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+106331, b)
	a = m.M
b:
	aA = m.G1
	Fn10725(m, aA+19953, 685, aA+3421)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = g
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		p = g
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = g
	goto c
t:
	ax = m.G1
	Fn10725(m, ax+19953, 686, ax+3421)
	a = m.M
	g = 0
	goto d
k:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		g = t
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		g = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto d
a:
	au = m.G1
	Fn10725(m, au+19953, 687, au+3421)
	a = m.M
	t = 0
	goto k
e:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[238])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto u
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	h = aU
v:
	if h == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto x
	}
	n = c
	X = b + 60
	i = 0
	Y = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	Z = 0
	e = Fn10717(m, n, X, Y, Z)
	a = m.M
	if i == Z {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if e == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G32
	if aY == aZ {
		goto z
	}
	j = 0
	ak = b + 60
	o = e
	al = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	am = 0
	an = Fn10717(m, o, ak, al, am)
	a = m.M
	if j == am {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if an == 0 {
		goto a
	}
	t = an
	goto k
B:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto C
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, P, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	Q = Fn10732(m, y)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = Q
	goto e
D:
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
E:
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if k == 0 {
		goto t
	}
	K = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[223])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[237])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aK, y, aL)
	a = m.M
	if l == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	c = l
	goto e
i:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	d = r
	goto h
j:
	x = 0
	aD = m.G1
	aE = Fn10914(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aD+19985, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < x {
		goto D
	}
	if l2 != 0 {
		d = f
		goto h
	}
	if f != 0 {
		d = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 19985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+106331, b+32)
	a = m.M
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
u:
	aV = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	h = aV
	goto v
w:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
H:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	n = z
	X = b + 56
	i = A
	Y = 2
	goto y
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
J:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
K:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	j = C
	ak = b + 56
	o = B
	al = 2
	goto A
}
func Fn11333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, G, aC, p, H, x, I, y, J, aD, aE, z, K, A, L int32
	var q, aF, aG, aH, aI, aJ, N, B, C, O, aK, P, Q, D, h, i int32
	var aL, aM, aN, aO, R, c, S, aP, T, aQ, E, aR, j, U, V, aS int32
	var aT, aU, W, d, aV, X, aW, Y, aX, aY, e, Z, aa, aZ, f, ab int32
	var a0, a1, ac, ad, ae, af, ag, ah, ai, aj, k, l, ak, al, am, an int32
	var ao, ap, aq, F, ar, r, s, as, at, g, t, au, av, n, u, a2 int32
	var a3, a4, v, aw, ax, w, ay, az, aA, o int32
	var a5 int64
	_, _ = aH, a4
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 25130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+106331, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aA = m.G1
	Fn11258(m, aA+25088, 99, aA+896)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 25130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+106331, b+32)
	a = m.M
	goto c
x:
	n = h + 2
	goto a
y:
	n = h + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
z:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[241])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, E, aR)
	a = m.M
	if j == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	d = j
l:
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[243])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if Y == 0 {
		goto B
	}
	aX = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = aX
C:
	if e != 0 {
		goto D
	}
	k = d
	l = 0
E:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b:
	aq = m.G1
	Fn11258(m, aq+25088, 118, aq+896)
	a = m.M
	F = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == F {
		g = F
		goto i
	}
	r = ar
	s = F
F:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		g = s
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		g = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = g
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		o = g
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto e
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto G
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
H:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto H
	}
	D = P
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = D
	i = b + 56 + D<<2
I:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		n = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto J
	}
	n = h + 1
	goto a
u:
	aI = m.G1
	aJ = Fn11313(m, l3, H, b+64, b+56, l2, p, aI+25130)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aD = m.G1
	aE = Fn11313(m, l3, H, b+64, b+56, l2, p, aD+25130)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
J:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto y
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto I
	}
	goto f
o:
	k = 0
	l = aj
	goto E
p:
	aj = 0
	goto o
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto O
	}
	aS = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, V, aT)
	a = m.M
	if aU == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	W = Fn11267(m, E)
	a = m.M
	if W == 0 {
		goto p
	}
	d = W
	goto l
B:
	aY = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = aY
	goto C
D:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[244])))
	if f == 0 {
		aj = e
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
P:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[245])))
	ac = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483646), f)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if ac != 0 {
		r = c
		s = ac
		goto F
	}
	goto b
	goto b
}
func Fn12059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, F, ax, l, G, t, H, u, I, ay, az, v, J, w, K int32
	var n, aA, aB, aC, aD, aE, L, x, y, N, aF, O, P, z, d, e int32
	var aG, aH, aI, aJ, Q, aK, A, aL, B, R, aM, aN, aO, aP, f, S int32
	var aQ, C, aR, h, T, U, aS, aT, aU, V, c, aV, aW, D, E, W int32
	var X, Y, Z, aa, i, g, ab, j, ac, ad, ae, af, ag, aX, ah, ai int32
	var aj, ak, al, am, o, an, ao, p, ap, aq, k, q, aY, aZ, a0, r int32
	var ar, as, s, at, au, av int32
	var a1 int64
	_, _ = aC, a0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto k
	}
	G = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55018
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+106331, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	av = m.G1
	Fn11782(m, av+54993, 461, av+1278)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 55018
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+106331, b+32)
	a = m.M
	goto c
u:
	k = d + 2
	goto a
v:
	k = d + 3
	goto a
f:
	aK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[248])))
	aL = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == aL {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(R)+84))
	aN = m.G33
	if R == aN {
		goto m
	}
	if aM&268435456 == 0 {
		goto m
	}
w:
	aO = m.Env.PyNumber_Remainder(m, A, B)
	a = m.M
	f = aO
x:
	if f == 0 {
		goto y
	}
	S = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[249])))
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[250])))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, C, aR)
	a = m.M
	if h == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		c = h
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	c = h
n:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G32
	if aV == aW {
		goto A
	}
	aa = b + 60
	i = c
	g = 0
	ab = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = Fn11775(m, i, aa, ab)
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
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto b
	}
	ag = 0
	aX = m.G5
	Fn11816(m, j, ag, ag, aX)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b:
	aj = m.G1
	Fn11782(m, aj+54993, 464, aj+1278)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
p:
	L = (2 - l2) & 3
	if L == 0 {
		z = l2
		goto C
	}
	x = l2
	y = b + 72 + l2<<2
	N = L
D:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if aF == 0 {
		k = x
		goto a
	}
	O = x + 1
	P = N + -1
	if P != 0 {
		x = O
		y = y + 4
		N = P
		goto D
	}
	z = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = z
	e = b + 72 + z<<2
E:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG == 0 {
		k = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aH != 0 {
		goto F
	}
	k = d + 1
	goto a
r:
	aD = m.G1
	aE = Fn11968(m, l3, G, b+56, b+72, l2, l, aD+55018)
	a = m.M
	if aE < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ay = m.G1
	az = Fn11968(m, l3, G, b+56, b+72, l2, l, ay+55018)
	a = m.M
	if az < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto l
F:
	aI = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aI == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aJ == 0 {
		goto v
	}
	Q = d + 4
	if Q != 2 {
		d = Q
		e = e + 16
		goto E
	}
	goto f
m:
	aP = m.Env.PyUnicode_Format(m, A, B)
	a = m.M
	f = aP
	goto x
y:
	am = m.G1
	Fn11782(m, am+54993, 463, am+1278)
	a = m.M
	goto i
z:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aS = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn11789(m, C)
	a = m.M
	if V == 0 {
		goto b
	}
	c = V
	goto n
A:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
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
	aa = b + 56
	i = D
	g = E
	ab = 2
	goto B
}
func Fn12436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aJ, b, D, j, E, F, U, G, V, H, W, I, X, J, Y int32
	var aK, aL, Z, k, aa, e, ab, l, ac, f, aM, K, aN, L, aO, n int32
	var ad, ae, o, af, N, O, P, ag, Q, ah, R, ai, p, aj, S, q int32
	var ak, g, aP, al, am, aQ, aR, aS, c, d, aT, aU, aV, r, s, an int32
	var ao, t, ap, aq, u, ar, as, v, at, au, w, av, aw, T, x, aW int32
	var aX, aY, y, ax, ay, z, az, aA, A, aB, aC, B, aD, aE, C, aF int32
	var aG, aH, h int32
	var aI, aZ, a0, a1 int64
	_, _, _ = aP, aS, aY
	i = 0
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	D = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == i {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4644
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29040
	aP = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	al = g + 7696
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 3 {
		goto z
	}
	am = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, g+106331, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aH = m.G1
	Fn12330(m, aH+4631, 221, aH+2383)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 4644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29040
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+106331, b+32)
	a = m.M
	goto d
a:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = Fn12437(m, aT, aU, aV, d, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		h = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		h = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = r
	goto c
n:
	switch l2 + -3 {
	case 0:
		N = i
		O = 0
		goto t
	case 1:
		ae = i
		goto u
	case 2:
		goto B
	default:
		goto w
	}
o:
	aK = m.G1
	aL = Fn12408(m, l3, l1+l2<<2, b+64, b+96, l2, E, aK+4644)
	a = m.M
	if aL < 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		e = Z
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = k
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab != 0 {
		f = ab
		goto E
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	f = l
E:
	if 2 < uint32(l2) {
		c = f
		d = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aM != 0 {
		goto G
	}
	T = l2
	goto i
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto r
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto s
G:
	K = l2 + 1
	if K == 3 {
		c = f
		d = e
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if aN == 0 {
		T = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		c = f
		d = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if aO == 0 {
		T = L
		goto i
	}
	c = f
	d = e
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if O != 0 {
		S = O
		goto P
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	S = p
P:
	if N != 0 {
		c = N
		d = S
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	c = q
	d = S
	goto a
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	N = ae
	O = o
	goto t
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	ae = n
	goto u
x:
	al = g + 8377
	goto y
z:
	am = 3
	goto A
}
