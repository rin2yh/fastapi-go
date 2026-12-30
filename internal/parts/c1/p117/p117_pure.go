//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p116"
	"unsafe"
)

func Fn574(m *base.Module, l0 int32) {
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
	if aL != aJ+113 {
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
	*(*int32)(unsafe.Add(a, uint32(aF+878996+C<<2+3088))) = l0
	return
B:
	return
C:
	aP = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto B
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ay, b, c, w, x, f, y, z, az, t, u, A, B, C, aA int32
	var aB, g, D, E, F, G, H, I, J, K, L, N, p, O, q, aC int32
	var aD, aE, h, P, aF, aG, j, aH, aI, d, o, Q, R, i, aJ, S int32
	var aK, aL, T, aM, aN, aO, aP, U, e, V, W, X, aQ, aR, Y, Z int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, n, am int32
	var an, ao, ap, aq, ar, as, s, aS, aT, aU, at, au, av, aw, ax, l int32
	var aV int64
	_, _ = aE, aU
	k = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	w = 1
	if w < l2 {
		goto u
	}
	x = w
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = k
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		as = k
		goto j
	}
	l = k
b:
	m.G0 = b + 64
	return l
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ax = m.G1
	Fn778(m, ax+51633, 31, ax+3501)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 51639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98397, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	if l2 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
x:
	B = 1
	if l2 < B {
		goto z
	}
	C = B
A:
	aA = m.G1
	aB = Fn817(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+51639)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto B
	}
	if 0 < l2 {
		h = g
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto C
	}
	E = l2
	F = D
D:
	if g == 0 {
		goto m
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto D
	}
	I = G
C:
	if uint32(l2+6) < 7 {
		h = g
		goto c
	}
	J = I + -1
E:
	if g == 0 {
		goto m
	}
	K = J + 8
	if K != 0 {
		J = K
		goto E
	}
	h = g
c:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	j = Fn818(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	d = Fn819(m, j, aI)
	a = m.M
	if d == 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	i = m.Env.PyDict_Copy(m, c)
	a = m.M
	if i == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if S == 0 {
		goto H
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+12836)
	a = m.M
	if aL != 0 {
		goto f
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		e = T
		goto p
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = m.G1
	aO = m.G28
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+47128)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aj = m.G1
	Fn778(m, aj+51633, 37, aj+3501)
	a = m.M
	r = 0
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = r
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
g:
	if h == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		l = n
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		l = n
		goto b
	}
	as = n
	goto j
u:
	x = l2
	goto v
n:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	h = p
	goto c
z:
	C = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 51639
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 99017
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98397, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn778(m, ag+51633, 36, ag+3501)
	a = m.M
	goto r
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	af = m.G1
	Fn778(m, af+51633, 36, af+3501)
	a = m.M
	goto r
p:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ab = v
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if Y != 0 {
		r = Y
		goto I
	}
	goto d
H:
	U = m.Env.PyObject_Call(m, d, f, i)
	a = m.M
	if U == 0 {
		goto f
	}
	e = U
	goto p
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ay, b, c, w, x, f, y, z, az, t, u, A, B, C, aA int32
	var aB, g, D, E, F, G, H, I, J, K, L, N, p, O, q, aC int32
	var aD, aE, h, P, aF, aG, j, aH, aI, d, o, Q, R, i, aJ, S int32
	var aK, aL, T, aM, aN, aO, aP, U, e, V, W, X, aQ, aR, Y, Z int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, n, am int32
	var an, ao, ap, aq, ar, as, s, aS, aT, aU, at, au, av, aw, ax, l int32
	var aV int64
	_, _ = aE, aU
	k = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	w = 1
	if w < l2 {
		goto u
	}
	x = w
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = k
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		as = k
		goto j
	}
	l = k
b:
	m.G0 = b + 64
	return l
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ax = m.G1
	Fn778(m, ax+22245, 39, ax+3501)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 22251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98397, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	if l2 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
x:
	B = 1
	if l2 < B {
		goto z
	}
	C = B
A:
	aA = m.G1
	aB = Fn817(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+22251)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto B
	}
	if 0 < l2 {
		h = g
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto C
	}
	E = l2
	F = D
D:
	if g == 0 {
		goto m
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto D
	}
	I = G
C:
	if uint32(l2+6) < 7 {
		h = g
		goto c
	}
	J = I + -1
E:
	if g == 0 {
		goto m
	}
	K = J + 8
	if K != 0 {
		J = K
		goto E
	}
	h = g
c:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	j = Fn818(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[5])))
	d = Fn819(m, j, aI)
	a = m.M
	if d == 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	i = m.Env.PyDict_Copy(m, c)
	a = m.M
	if i == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if S == 0 {
		goto H
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+12836)
	a = m.M
	if aL != 0 {
		goto f
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		e = T
		goto p
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = m.G1
	aO = m.G28
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+47128)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aj = m.G1
	Fn778(m, aj+22245, 45, aj+3501)
	a = m.M
	r = 0
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = r
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
g:
	if h == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		l = n
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		l = n
		goto b
	}
	as = n
	goto j
u:
	x = l2
	goto v
n:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	h = p
	goto c
z:
	C = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 22251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 99017
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98397, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn778(m, ag+22245, 44, ag+3501)
	a = m.M
	goto r
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	af = m.G1
	Fn778(m, af+22245, 44, af+3501)
	a = m.M
	goto r
p:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ab = v
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if Y != 0 {
		r = Y
		goto I
	}
	goto d
H:
	U = m.Env.PyObject_Call(m, d, f, i)
	a = m.M
	if U == 0 {
		goto f
	}
	e = U
	goto p
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ay, b, c, w, x, f, y, z, az, t, u, A, B, C, aA int32
	var aB, g, D, E, F, G, H, I, J, K, L, N, p, O, q, aC int32
	var aD, aE, h, P, aF, aG, j, aH, aI, d, o, Q, R, i, aJ, S int32
	var aK, aL, T, aM, aN, aO, aP, U, e, V, W, X, aQ, aR, Y, Z int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, n, am int32
	var an, ao, ap, aq, ar, as, s, aS, aT, aU, at, au, av, aw, ax, l int32
	var aV int64
	_, _ = aE, aU
	k = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	w = 1
	if w < l2 {
		goto u
	}
	x = w
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = k
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		as = k
		goto j
	}
	l = k
b:
	m.G0 = b + 64
	return l
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ax = m.G1
	Fn778(m, ax+62235, 47, ax+3501)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 62241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98397, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	if l2 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
x:
	B = 1
	if l2 < B {
		goto z
	}
	C = B
A:
	aA = m.G1
	aB = Fn817(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+62241)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto B
	}
	if 0 < l2 {
		h = g
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto C
	}
	E = l2
	F = D
D:
	if g == 0 {
		goto m
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto D
	}
	I = G
C:
	if uint32(l2+6) < 7 {
		h = g
		goto c
	}
	J = I + -1
E:
	if g == 0 {
		goto m
	}
	K = J + 8
	if K != 0 {
		J = K
		goto E
	}
	h = g
c:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	j = Fn818(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	d = Fn819(m, j, aI)
	a = m.M
	if d == 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	i = m.Env.PyDict_Copy(m, c)
	a = m.M
	if i == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if S == 0 {
		goto H
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+12836)
	a = m.M
	if aL != 0 {
		goto f
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		e = T
		goto p
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = m.G1
	aO = m.G28
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+47128)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aj = m.G1
	Fn778(m, aj+62235, 53, aj+3501)
	a = m.M
	r = 0
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = r
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
g:
	if h == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		l = n
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		l = n
		goto b
	}
	as = n
	goto j
u:
	x = l2
	goto v
n:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	h = p
	goto c
z:
	C = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 62241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 99017
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98397, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn778(m, ag+62235, 52, ag+3501)
	a = m.M
	goto r
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	af = m.G1
	Fn778(m, af+62235, 52, af+3501)
	a = m.M
	goto r
p:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ab = v
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if Y != 0 {
		r = Y
		goto I
	}
	goto d
H:
	U = m.Env.PyObject_Call(m, d, f, i)
	a = m.M
	if U == 0 {
		goto f
	}
	e = U
	goto p
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ay, b, c, w, x, f, y, z, az, t, u, A, B, C, aA int32
	var aB, g, D, E, F, G, H, I, J, K, L, N, p, O, q, aC int32
	var aD, aE, h, P, aF, aG, j, aH, aI, d, o, Q, R, i, aJ, S int32
	var aK, aL, T, aM, aN, aO, aP, U, e, V, W, X, aQ, aR, Y, Z int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, n, am int32
	var an, ao, ap, aq, ar, as, s, aS, aT, aU, at, au, av, aw, ax, l int32
	var aV int64
	_, _ = aE, aU
	k = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	w = 1
	if w < l2 {
		goto u
	}
	x = w
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = k
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		as = k
		goto j
	}
	l = k
b:
	m.G0 = b + 64
	return l
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ax = m.G1
	Fn778(m, ax+62204, 55, ax+3501)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 62210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98397, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	if l2 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
x:
	B = 1
	if l2 < B {
		goto z
	}
	C = B
A:
	aA = m.G1
	aB = Fn817(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+62210)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto B
	}
	if 0 < l2 {
		h = g
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto C
	}
	E = l2
	F = D
D:
	if g == 0 {
		goto m
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto D
	}
	I = G
C:
	if uint32(l2+6) < 7 {
		h = g
		goto c
	}
	J = I + -1
E:
	if g == 0 {
		goto m
	}
	K = J + 8
	if K != 0 {
		J = K
		goto E
	}
	h = g
c:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	j = Fn818(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[5])))
	d = Fn819(m, j, aI)
	a = m.M
	if d == 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	i = m.Env.PyDict_Copy(m, c)
	a = m.M
	if i == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if S == 0 {
		goto H
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+12836)
	a = m.M
	if aL != 0 {
		goto f
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		e = T
		goto p
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = m.G1
	aO = m.G28
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+47128)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aj = m.G1
	Fn778(m, aj+62204, 61, aj+3501)
	a = m.M
	r = 0
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = r
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
g:
	if h == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		l = n
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		l = n
		goto b
	}
	as = n
	goto j
u:
	x = l2
	goto v
n:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	h = p
	goto c
z:
	C = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 62210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 99017
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98397, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn778(m, ag+62204, 60, ag+3501)
	a = m.M
	goto r
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	af = m.G1
	Fn778(m, af+62204, 60, af+3501)
	a = m.M
	goto r
p:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ab = v
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if Y != 0 {
		r = Y
		goto I
	}
	goto d
H:
	U = m.Env.PyObject_Call(m, d, f, i)
	a = m.M
	if U == 0 {
		goto f
	}
	e = U
	goto p
}
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, A, B, C, c, g, h, r, s, i, j, t, k, D, l, u int32
	var E, v, n, w, o, p, x, y, q, z, F, b, d, G, H, e int32
	f = 1
	if l0 == l1 {
		e = f
		goto b
	}
	if l0 == l2 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if -1 < B {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C&64 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = 1
	if l0 == l1 {
		b = c
		goto a
	}
	if l0 == l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if g != 0 {
		goto f
	}
	h = l0
g:
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if r != l1 {
		h = r
		goto g
	}
	b = c
a:
	d = b
c:
	return d
b:
	return e
d:
	G = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	if G != 0 {
		e = f
		goto b
	}
	H = m.Env.PyErr_GivenExceptionMatches(m, l0, l2)
	a = m.M
	e = base.B2i32(H != 0)
	goto b
e:
	v = 1
	if l0 == l2 {
		b = v
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= w {
		goto j
	}
	d = 0
	goto c
h:
	D = m.G30
	if l1 == D {
		b = c
		goto a
	}
	l = l0
k:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if u != l2 {
		l = u
		goto k
	}
	b = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(1 <= s) {
		d = 0
		goto c
	}
	i = g + 16
	j = s + -1
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	k = base.B2i32(t == l1) | base.B2i32(t == l2)
	if k != 0 {
		b = k
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j + -1
		goto m
	}
	b = k
	goto a
l:
	E = m.G30
	d = base.B2i32(l2 == E)
	goto c
i:
	q = l0
n:
	if q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if z != l2 {
		q = z
		goto n
	}
	b = v
	goto a
j:
	o = n + 16
	p = w + -1
p:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == l2)
	if x == l2 {
		b = y
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto p
	}
	b = y
	goto a
o:
	F = m.G30
	b = base.B2i32(l2 == F)
	goto a
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 13120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 26280
	aw = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+98397, b)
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
	Fn1560(m, as+13095, 205, as+2901)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 13120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 26280
	aQ = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+98397, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[11])))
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
	aL = m.G22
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
	aA = Fn1635(m, l3, I, b+64, B, b+80, l2, k, az+13120, B)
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
	av = Fn1635(m, l3, I, b+64, x, b+80, l2, k, au+13120, x)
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
	Fn1542(m, c)
	a = m.M
	aa = m.G1
	Fn1560(m, aa+13095, 216, aa+2901)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[12])))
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
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ay, b, az, z, A, H, aA, aB, h, r, aC, aD, aE, s, I int32
	var B, f, t, aF, aG, aH, J, K, C, L, N, O, P, Q, u, v int32
	var aI, w, aJ, aK, aL, aM, aN, d, R, aO, aP, S, e, T, D, U int32
	var V, W, aQ, aR, aS, aT, aU, aV, aW, aX, l, j, X, Y, Z, aa int32
	var E, c, ab, aY, aZ, k, F, ac, ad, ae, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, af, ag, a8, i, ah, ai, aj, n, ak, al, am, an, ao, x int32
	var o, p, ap, aq, ar, as, g, y, at, au, av, q int32
	var a9, ba, bb, aw, ax int64
	var bc, bd float64
	_, _ = aE, aH
	G = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	az = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == G {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 99017
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, t+98397, b)
	a = m.M
a:
	av = m.G1
	Fn1690(m, av+49898, 49, av+2980)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		q = g
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		q = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = g
	goto e
k:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if p == 0 {
		g = o
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		g = o
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		g = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
	goto b
m:
	ao = m.G1
	Fn1690(m, ao+49898, an, ao+2980)
	a = m.M
	x = al
	o = 0
	p = am
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if u != 0 {
		goto t
	}
	n = c
u:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
v:
	x = E
	o = n
	p = n
	goto k
o:
	g = 0
	goto b
p:
	aa = m.G1
	Fn1690(m, aa+49898, 51, aa+2980)
	a = m.M
	goto o
g:
	if u&v != -1 {
		goto w
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI != 0 {
		goto c
	}
w:
	w = m.Env.PyLong_FromSsize_t(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if w == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aK = m.G11
	if aJ != aK {
		goto x
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	e = w
	T = aM
y:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D&1 == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
A:
	E = e
	c = e
	goto n
B:
	if -1 < f {
		goto C
	}
	C = 3
	L = base.I32_div_u_s(0-f, C)
	N = L*C + f
	O = N >> 31
	u = O&C + N
	v = O - L
	goto g
D:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	f = m.Env.PyObject_Size(m, B)
	a = m.M
	switch f + 1 {
	case 0:
		goto p
	case 1:
		u = f
		v = f
		goto g
	default:
		goto B
	}
i:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	B = s
	goto h
j:
	aA = m.G1
	aB = Fn1737(m, l3, l1+l2<<2, b+64, b+76, l2, z, aA+49915)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < 0 {
		goto D
	}
	if l2 != 0 {
		B = h
		goto h
	}
	if h != 0 {
		B = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 49915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 99017
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+98397, b+32)
	a = m.M
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto j
C:
	P = 3
	Q = base.I32_div_u_s(f, P)
	u = f - Q*P
	v = Q
	goto g
c:
	Z = m.G1
	Fn1690(m, Z+49898, 51, Z+2980)
	a = m.M
	goto o
G:
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	if j != 0 {
		E = l
		c = j
		goto n
	}
	al = l
	am = 0
	an = 53
	goto m
H:
	aV = m.G12
	if R != aV {
		goto I
	}
	bc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_mul(bc, float64(4)))
	a = m.M
	l = d
	j = aW
	goto f
x:
	aN = Fn1738(m, b+64)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aN < 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G11
	aP = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
	if R != aO {
		goto H
	}
	e = d
	T = S
	goto y
z:
	if D&-8 != 8 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D&2 != 0 {
		goto K
	}
	W = V
L:
	aQ = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(W)<<2)
	a = m.M
	l = e
	j = aQ
	goto f
J:
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	l = e
	j = aU
	goto f
K:
	W = 0 - V
	goto L
I:
	aX = m.Env.PyNumber_Multiply(m, d, S)
	a = m.M
	l = d
	j = aX
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G11
	aZ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[14])))
	if ab != aY {
		goto M
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F&1 == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ah = k
P:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	n = ah
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	if i != 0 {
		ah = i
		goto P
	}
	al = E
	am = c
	an = 55
	goto m
Q:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != 0 {
		goto R
	}
	ag = af
S:
	a8 = m.Env.PyLong_FromLong(m, ag+4)
	a = m.M
	i = a8
	goto d
M:
	a5 = m.G12
	if ab != a5 {
		goto T
	}
	bd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a6 = m.Env.PyFloat_FromDouble(m, base.F64_add(bd, float64(4)))
	a = m.M
	i = a6
	goto d
N:
	ad = F & 2
	ae = int32(uint32(F) >> 3)
	if ae == 1 {
		goto Q
	}
	if ae != 2 {
		goto U
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aw = ba<<30 | bb
	if ad != 0 {
		goto V
	}
	ax = aw
W:
	a0 = m.Env.PyLong_FromLongLong(m, ax+4)
	a = m.M
	i = a0
	goto d
U:
	a1 = m.G11
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	i = a4
	goto d
V:
	ax = 0 - aw
	goto W
T:
	a7 = m.Env.PyNumber_InPlaceAdd(m, c, k)
	a = m.M
	i = a7
	goto d
R:
	ag = 0 - af
	goto S
}
func Fn1757(m *base.Module) int32 {
	a := m.M
	var O, b, u, d, g, P, Q, R, S, T, U, V, W, v, i, X int32
	var Y, Z, aa, ab, ac, w, j, ad, ae, af, ag, ah, ai, x, k, aj int32
	var ak, al, am, an, ao, y, e, ap, aq, ar, as, at, au, av, aw, z int32
	var o, ax, ay, az, aA, aB, A, l, aC, aD, aE, aF, aG, aH, B, p int32
	var aI, aJ, aK, aL, aM, C, q, aN, aO, aP, aQ, aR, D, f, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, E, c, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, F, h, bl int32
	var bm, bn, bo, bp, bq, br, bs, G, n, bt, bu, bv, bw, bx, by, H int32
	var I, J, s, K, t, L, N, r int32
	var bz int64
	O = m.G0
	b = O - 128
	m.G0 = b
	u = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		r = u
		goto b
	}
	g = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	v = Fn1769(m, b+60, b+64, U, V, W, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	w = Fn1769(m, b+56, b+64, aa, ab, ac, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	x = Fn1769(m, b+52, b+64, ag, ah, ai, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	y = Fn1769(m, b+48, b+64, am, an, ao, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	bz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bz
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	z = Fn1769(m, b+44, b+64, au, av, aw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	A = Fn1769(m, b+40, b+64, az, aA, aB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	B = Fn1769(m, b+36, b+64, aF, aG, aH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	C = Fn1769(m, b+32, b+64, aK, aL, aM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	D = Fn1769(m, b+28, b+64, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	E = Fn1769(m, b+24, b+64, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	F = Fn1769(m, b+20, b+64, bi, bj, bk, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	G = Fn1769(m, b+16, b+64, bq, br, bs, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	H = Fn1769(m, b+12, b+64, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		r = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	s = 0
	if J == s {
		N = s
		goto c
	}
	r = s
b:
	m.G0 = b + 128
	return r
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		r = u
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		r = t
		goto b
	}
	N = t
	goto c
}
func Fn2047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 49661
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aK = m.G26
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+98397, b)
	a = m.M
a:
	aw = m.G1
	Fn2000(m, aw+49646, 36, aw+1538)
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
	Fn2000(m, ap+49646, D, ap+1538)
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
	Fn2000(m, ao+49646, 41, ao+1538)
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
	i = Fn2020(m, o, Y, Z)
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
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
	aN = m.G8
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, S, aO)
	a = m.M
	if aP == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	T = Fn2041(m, z)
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
	aE = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aF = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[98])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[99])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[101])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[102])))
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
	aA = Fn2040(m, l3, l1+l2<<2, b+56, b+52, l2, v, az+49661)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 49661
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aB = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+98397, b+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[103])))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[104])))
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
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 77850
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	R = g + 7019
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
	T = g + 26280
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+98397, b)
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
	Fn2068(m, W+74745, 40, W+1405)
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
	Fn2068(m, at+74745, s, at+1405)
	a = m.M
	i = 0
	goto g
a:
	aZ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109])))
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
	aB = Fn2109(m, l3, l1+l2<<2, b+64, y, b+56, l2, v, aA+77850, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, l+98397, b+32)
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
	R = g + 7679
	goto t
u:
	S = 1
	goto v
w:
	T = g + 99017
	goto x
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		aP = m.G1
		aQ = m.G6
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		m.Env.PyErr_SetString(m, aR, aP+46945)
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
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[107])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[108])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[110])))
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
func Fn2261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 63948
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 99017
	aB = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+98397, b)
	a = m.M
a:
	aq = m.G1
	Fn2141(m, aq+63920, 210, aq+2327)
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
	Fn2141(m, F+63920, 211, F+2327)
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
	B = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[112])))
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
	au = Fn2227(m, l3, l1+l2<<2, b+64, b+76, l2, v, at+63948)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 63948
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 99017
	av = m.G26
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+98397, b+32)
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
	aG = m.G22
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
	Fn2141(m, am+63920, aj, am+2327)
	a = m.M
	if e != 0 {
		goto l
	}
	g = 0
	goto b
z:
	aL = Fn2235(m, d)
	a = m.M
	e = aL
	goto j
A:
	aK = Fn2234(m, d)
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
	K = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[112])))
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
	Fn2141(m, ai+63920, k, ai+2327)
	a = m.M
	goto l
D:
	aP = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	f = aP
	goto E
F:
	aQ = m.G33
	if f == aQ {
		goto o
	}
	aR = m.G34
	if f == aR {
		goto o
	}
	aS = m.G5
	if f != aS {
		goto G
	}
o:
	aT = m.G33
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
	S = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[112])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[113])))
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
	j = Fn2244(m, i, -1, 1)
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
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[113])))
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
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	aw = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+98397, b)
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
	Fn2297(m, as+50435, 551, as+2516)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 50499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 26280
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+98397, b+32)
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
	aH = m.G22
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
	aA = Fn2386(m, l3, I, b+64, b+80, l2, n, az+50499)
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
	av = Fn2386(m, l3, I, b+64, b+80, l2, n, au+50499)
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
	Fn2275(m, c)
	a = m.M
	aa = m.G1
	Fn2297(m, aa+50435, 552, aa+2516)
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[116])))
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
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, az, b, aA, y, z, E, aB, aC, e, r, aD, aE, aF, s, F int32
	var i, G, aG, A, aH, j, H, t, aI, aJ, aK, I, J, K, aL, aM int32
	var aN, L, d, aO, N, aP, O, aQ, aR, c, u, P, Q, v, R, aS int32
	var S, T, f, aT, aU, U, V, W, X, Y, g, Z, aV, k, aW, aX int32
	var aY, aZ, a0, l, aa, ab, a1, a2, n, ac, ad, ae, af, ag, B, C int32
	var ah, ai, aj, ak, al, o, h, am, an, ao, ap, aq, ar, as, at, au int32
	var av, p, w, aw, ax, ay, q int32
	var a3, x int64
	_, _, _ = aF, aK, aT
	D = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aA = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == D {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 99017
	aI = m.G26
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+98397, b)
	a = m.M
b:
	ay = m.G1
	Fn2297(m, ay+80207, 568, ay+2516)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = p
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
a:
	av = m.G1
	Fn2297(m, av+80207, 569, av+2516)
	a = m.M
	p = 0
	goto j
d:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto u
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	c = aQ
v:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto w
	}
	if 1073741823 < u {
		goto k
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	if R < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aS != 32 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[122]))) = T
	f = *(*int32)(unsafe.Add(a, uint32(S+896388+T<<2)+1456))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	aT = m.Env.PyObject_Init(m, f, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
x:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
y:
	aV = m.G2
	k = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	l = Fn2450(m, aW, aV+1111, aX, g, aY, aZ, a0)
	a = m.M
	if l == 0 {
		n = g
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G32
	if a1 == a2 {
		goto z
	}
	al = b + 60
	o = c
	h = 0
	am = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	an = Fn2289(m, o, al, am)
	a = m.M
	if h == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if an == 0 {
		goto a
	}
	p = an
	goto j
B:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto C
	}
	aL = m.G8
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, K, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	L = Fn2300(m, A)
	a = m.M
	if L == 0 {
		goto a
	}
	d = L
	goto d
D:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	G = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[118])))
	A = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[119])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if j == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	d = j
	goto d
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	i = s
	goto g
i:
	aB = m.G1
	aC = Fn2386(m, l3, l1+l2<<2, b+56, b+52, l2, y, aB+80712)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto D
	}
	if l2 != 0 {
		i = e
		goto g
	}
	if e != 0 {
		i = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 99017
	aD = m.G26
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+98397, b+32)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto i
u:
	aR = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	c = aR
	goto v
p:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto a
z:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
H:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	al = b + 56
	o = B
	h = C
	am = 2
	goto A
e:
	ac = m.G1
	Fn2297(m, ac+34318, 569, ac+2516)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		au = c
		goto p
	}
	goto a
w:
	if 1073741823 < u {
		goto a
	}
	Y = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
	au = d
	goto p
l:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+152))
	U = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if U != 0 {
		g = U
		goto x
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		n = V
		goto e
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	n = X
	goto e
}
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 10947
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 26280
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+98397, b+16)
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
	Fn2491(m, as+10821, 198, as+843)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 10947
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = m.G26
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, aj+88246, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 10947
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 26280
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+98397, b+64)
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
	aG = Fn2580(m, l3, D, b+96, y, b+128, l2, k, aF+10947, y)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 10947
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, x+88246, b)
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
	ax = Fn2580(m, l3, D, b+96, w, b+128, l2, k, aw+10947, w)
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
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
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
	Fn2491(m, Z+10821, C, Z+843)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[133])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[134])))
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
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, at, b, I, n, J, t, K, u, L, v, N, w, au, av, x int32
	var O, y, P, z, Q, o, aw, ax, ay, A, az, aA, R, S, B, C int32
	var aB, D, E, d, e, aC, aD, aE, aF, T, f, g, h, i, U, aG int32
	var aH, aI, F, aJ, aK, V, aL, W, aM, aN, aO, aP, c, X, Y, Z int32
	var aQ, aR, aa, ab, G, ac, ad, ae, af, j, ag, ah, ai, aj, ak, al int32
	var k, p, aS, aT, aU, q, am, an, r, ao, ap, s, aq, ar, as, l int32
	var aV, aW int64
	_, _ = ay, aU
	H = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	I = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	if l3 == H {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 39824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	aw = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+98397, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	as = m.G1
	Fn2491(m, as+39803, 254, as+843)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 39824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 26280
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, p+98397, b+32)
	a = m.M
	goto b
u:
	k = e + 2
	goto a
v:
	k = e + 3
	goto a
w:
	k = l2 + C
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	U = b + 80 | 4
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[137])))
	aI = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aH != F {
		goto x
	}
	V = 24
y:
	aL = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(aL+V)))
	if W == 0 {
		goto o
	}
	aM = m.G10
	aN = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, aM, U, -2147483645, 0)
	a = m.M
	c = aN
z:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if c == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, aR, b+80, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto h
	}
	G = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ad = G
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac
B:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if aa != 0 {
		j = aa
		goto C
	}
n:
	af = m.G1
	Fn2491(m, af+39803, 255, af+843)
	a = m.M
	j = 0
C:
	if h == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		l = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		l = j
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	goto d
q:
	R = 3
	S = l2 & R
	if S == R {
		E = l2
		goto D
	}
	B = b + 64 + l2<<2
	C = 0
E:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto w
	}
	D = C + 1
	if S^D != 3 {
		B = B + 4
		C = D
		goto E
	}
	E = l2 + D
D:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + E<<2
	e = E
F:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC == 0 {
		k = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aD != 0 {
		goto G
	}
	k = e + 1
	goto a
r:
	A = 0
	az = m.G1
	aA = Fn2580(m, l3, J, b+80, A, b+64, l2, n, az+39824, A)
	a = m.M
	if aA < A {
		goto b
	}
	goto q
k:
	if l2 != 3 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = 0
	au = m.G1
	av = Fn2580(m, l3, J, b+80, w, b+64, l2, n, au+39824, w)
	a = m.M
	if av < w {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto l
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto m
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aE == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aF == 0 {
		goto v
	}
	T = e + 4
	if T != 3 {
		d = d + 16
		e = T
		goto F
	}
	goto e
o:
	aO = m.G10
	aP = m.Env.PyObject_VectorcallDict(m, aO, U, int32(-2147483645), int32(0))
	a = m.M
	c = aP
	goto z
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if aJ&8 == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(F)+28))
	V = aK
	goto y
}
func Fn2658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aB, b, L, k, N, w, O, x, P, y, Q, z, aC, aD, A int32
	var R, B, S, C, T, l, aE, aF, aG, D, aH, aI, U, V, E, F int32
	var aJ, G, H, d, e, aK, aL, aM, aN, W, aO, n, o, X, Y, Z int32
	var aa, aP, aQ, aR, aS, c, aT, aU, I, J, ab, ac, ad, ae, g, f int32
	var af, ag, ah, ai, aj, ak, al, am, an, h, p, ao, ap, q, aq, ar int32
	var r, as, at, i, s, aV, aW, aX, t, au, av, u, aw, ax, v, ay int32
	var az, aA, j int32
	var aY, aZ int64
	_, _ = aG, aX
	K = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == K {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	N = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 26280
	aE = m.G26
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, l+98397, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aA = m.G1
	Fn2491(m, aA+84906, 606, aA+843)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 26280
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+98397, b+32)
	a = m.M
	goto b
v:
	i = e + 2
	goto a
w:
	i = e + 3
	goto a
x:
	i = l2 + F
	goto a
e:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+56))
	if Z == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa == 0 {
		goto n
	}
	aP = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, o, n)
	a = m.M
	c = aP
o:
	if c == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G32
	if aT == aU {
		goto z
	}
	g = c
	f = 0
	af = b + 68
	ag = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ah = 0
	ai = Fn2482(m, g, af, ag, ah)
	a = m.M
	if f == ah {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ai != 0 {
		h = ai
		goto B
	}
y:
	an = m.G1
	Fn2491(m, an+84906, 616, an+843)
	a = m.M
	h = 0
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = h
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		j = h
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = h
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		H = l2
		goto C
	}
	E = b + 80 + l2<<2
	F = 0
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aJ == 0 {
		goto x
	}
	G = F + 1
	if V^G != 3 {
		E = E + 4
		F = G
		goto D
	}
	H = l2 + G
C:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + H<<2
	e = H
E:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK == 0 {
		i = e
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aL != 0 {
		goto F
	}
	i = e + 1
	goto a
s:
	D = 0
	aH = m.G1
	aI = Fn2580(m, l3, N, b+64, D, b+80, l2, k, aH+85870, D)
	a = m.M
	if aI < D {
		goto b
	}
	goto q
k:
	if l2 != 3 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = 0
	aC = m.G1
	aD = Fn2580(m, l3, N, b+64, z, b+80, l2, k, aC+85870, z)
	a = m.M
	if aD < z {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto l
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto m
F:
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aN == 0 {
		goto w
	}
	W = e + 4
	if W != 3 {
		d = d + 16
		e = W
		goto E
	}
	goto e
n:
	if Y == 0 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aQ != 0 {
		aR = Fn2659(m, o, n)
		a = m.M
		c = aR
		goto o
	}
M:
	aS = Fn2660(m, o, n)
	a = m.M
	c = aS
	goto o
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
O:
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
	g = I
	f = J
	af = b + 64
	ag = 3
	goto A
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, az, b, aA, x, y, H, z, aB, aC, g, r, aD, aE, aF, s int32
	var I, f, J, K, aG, aH, i, L, N, aI, O, P, Q, R, t, aJ int32
	var aK, aL, S, T, U, aM, A, aN, k, V, W, aO, aP, aQ, X, d int32
	var aR, aS, B, C, Y, Z, aa, ab, j, l, ac, ad, h, ae, af, ag int32
	var ah, D, c, u, ai, aj, ak, aT, aU, n, al, E, am, an, ao, ap int32
	var aq, ar, v, aV, o, p, F, as, at, au, av, e, w, aw, ax, ay int32
	var q int32
	var aW int64
	_, _ = aF, aL
	G = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aA = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == G {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 99017
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+98397, b)
	a = m.M
b:
	ay = m.G1
	Fn2814(m, ay+42983, 973, ay+3024)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = e
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = e
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = e
	goto d
t:
	av = m.G1
	Fn2814(m, av+42983, 979, av+3024)
	a = m.M
	e = 0
	goto c
j:
	if 1073741823 < F {
		goto k
	}
	as = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if o == 0 {
		e = p
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		e = p
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		e = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = p
	goto c
u:
	U = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if k == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		d = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	d = k
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G32
	if aR == aS {
		goto w
	}
	j = 0
	l = d
	ac = b + 60
	ad = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	h = Fn2806(m, l, ac, ad)
	a = m.M
	if j == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if h == 0 {
		goto a
	}
	D = 0
	c = Fn2930(m, h, D, D)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == D {
		goto y
	}
	if 1073741823 < u {
		goto n
	}
	ai = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
z:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto f
	}
	E = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		an = E
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto f
	}
	an = am
A:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if n == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		v = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	v = n
o:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	o = v
	p = v
	F = aV
	goto j
B:
	if g == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
C:
	K = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	i = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto p
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if i == 0 {
		goto t
	}
	aI = m.G5
	if i != aI {
		goto u
	}
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		e = O
		goto c
	}
	Q = m.G5
	R = P + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	o = 0
	p = Q
	F = R
	goto j
h:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	f = s
	goto g
i:
	z = 0
	aB = m.G1
	aC = Fn2916(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, aB+43005, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < z {
		goto B
	}
	if l2 != 0 {
		f = g
		goto g
	}
	if g != 0 {
		f = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 43005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 99017
	aD = m.G26
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+98397, b+32)
	a = m.M
	goto b
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
a:
	ar = m.G1
	Fn2814(m, ar+42983, 982, ar+3024)
	a = m.M
	v = 0
	goto o
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto F
	}
	aO = m.G8
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, W, aP)
	a = m.M
	if aQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	X = Fn2817(m, A)
	a = m.M
	if X == 0 {
		goto a
	}
	d = X
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
G:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
H:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	j = C
	l = B
	ac = b + 56
	ad = 2
	goto x
y:
	if 1073741823 < u {
		goto a
	}
	aq = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3063(m, aD+75443, 77, aD+2391)
	a = m.M
	l = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 99017
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+98397, b+32)
	a = m.M
	goto a
h:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = ay
	goto b
v:
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[147])))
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
	aH = Fn3110(m, l3, l1+l2<<2, b+64, d, b+76, F, v, aG+77850, 1)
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
	aL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[148])))
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[149])))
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
	aS = m.Env.Py_EnterRecursiveCall(m, aR+12836)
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
	aV = m.G28
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+47128)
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
	Fn3063(m, ar+75443, 93, ar+2391)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aI = m.G26
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+98397, b)
	a = m.M
	goto a
E:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto J
	}
	aN = m.G8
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
	V = Fn3069(m, x)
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
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[150])))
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
	Fn3063(m, al+75443, 93, al+2391)
	a = m.M
	n = c
	o = 0
	goto g
}
func Fn3401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aK, b, aL, F, G, S, aM, aN, n, w, aO, aP, aQ, x, T int32
	var o, U, c, V, y, aR, aS, aT, W, X, Y, aU, aV, Z, aa, z int32
	var aW, ab, ac, ad, d, H, g, f, aX, aY, ae, aZ, I, af, J, ag int32
	var K, ah, L, ai, aj, a0, a1, a2, ak, al, am, an, h, N, ao, ap int32
	var O, aq, s, a3, a4, ar, as, at, a5, P, au, a6, a7, A, av, aw int32
	var e, ax, B, ay, a8, a9, i, p, j, k, az, aA, aB, aC, t, u int32
	var aD, ba, Q, C, D, aE, q, r, aF, aG, l, E, aH, aI, aJ, v int32
	var bb int64
	_, _ = aQ, aT
	R = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aL = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == R {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 44209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 99017
	aR = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, y+98397, b)
	a = m.M
a:
	aJ = m.G1
	Fn3282(m, aJ+44197, 218, aJ+1950)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		v = l
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		v = l
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = l
	goto c
w:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = m.G22
	if Y == aU {
		goto x
	}
	aV = m.G16
	if Y != aV {
		goto y
	}
x:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		aa = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	aa = 0
z:
	ad = 0
	d = o
	H = aa
A:
	g = ad
	f = 0
m:
	if H != 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G22
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != aY {
		goto C
	}
	if ae <= g {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aZ+g<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af < 1073741824 {
		K = I
		ah = af
		goto n
	}
	L = I
o:
	h = L
	N = g + 1
D:
	if f == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	O = 0
	aq = 223
	s = Fn3402(m, h, 1, O)
	a = m.M
	if s != 0 {
		goto E
	}
	i = h
	p = d
	j = aq
	k = O
e:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if k == 0 {
		t = i
		u = j
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		t = i
		u = j
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		t = i
		u = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = i
	u = j
f:
	aD = m.G1
	Fn3282(m, aD+44197, u, aD+1950)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = ba
	C = 0
	D = t
F:
	if 1073741823 < Q {
		q = C
		r = D
		goto h
	}
	aE = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		q = C
		r = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = C
	r = D
h:
	if r == 0 {
		l = q
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		l = q
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		l = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto b
G:
	if n == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	U = 0
	c = m.Env.PyList_New(m, U)
	a = m.M
	if c != 0 {
		goto w
	}
	V = m.G1
	Fn3282(m, V+44197, 219, V+1950)
	a = m.M
	l = U
	goto b
k:
	if l2 != 1 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	o = x
	goto i
l:
	aM = m.G1
	aN = Fn3370(m, l3, l1+l2<<2, b+64, b+76, l2, F, aM+44209)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN < 0 {
		goto G
	}
	if l2 != 0 {
		o = n
		goto i
	}
	if n != 0 {
		o = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 44209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 99017
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+98397, b+32)
	a = m.M
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto l
y:
	z = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if z == 0 {
		t = 0
		u = 222
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	if ab != 0 {
		ad = -1
		d = z
		H = ab
		goto A
	}
	ac = 0
	i = ac
	p = z
	j = 222
	k = ac
	goto e
q:
	i = e
	p = d
	j = 225
	k = O
	goto e
d:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	q = c
	r = f
	goto h
B:
	ai = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ai != 0 {
		h = ai
		N = g
		goto D
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	a0 = m.G37
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn3304(m, aj, a1)
	a = m.M
	if a2 != 0 {
		goto K
	}
	i = f
	p = d
	j = 222
	k = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
	L = K
	goto o
C:
	if ae <= g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		L = J
		goto o
	}
	K = J
	ah = ag
	goto n
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	Q = an
	C = c
	D = f
	goto F
E:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[152])))
	ar = m.Env.PySequence_Contains(m, s, a4)
	a = m.M
	if !(0 <= ar) {
		i = h
		p = d
		j = aq
		k = s
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if ar == 1 {
		goto L
	}
	e = h
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax <= B {
		goto t
	}
	if B <= ax>>1 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a8+B<<2))) = e
	g = N
	f = e
	goto m
L:
	a5 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[153])))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		A = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[153])))
	A = a7
N:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		e = A
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		e = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = A
	goto j
t:
	a9 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if a9 != -1 {
		g = N
		f = e
		goto m
	}
	goto q
	goto q
}
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 10168
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 99017
	aH = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+98397, b)
	a = m.M
b:
	aw = m.G1
	Fn3770(m, aw+10138, 168, aw+3699)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[156])))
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
	aN = m.G33
	if e == aN {
		goto j
	}
	aO = m.G34
	if e == aO {
		goto j
	}
	aP = m.G5
	if e != aP {
		goto u
	}
j:
	aQ = m.G33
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
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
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
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[155])))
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
	aA = Fn3867(m, l3, l1+l2<<2, b+56, b+52, l2, s, az+10168)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10168
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 99017
	aB = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+98397, b+32)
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
	Fn3770(m, as+10138, ar, as+3699)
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
	Fn3770(m, ap+10138, g, ap+3699)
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
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[155])))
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
	a0 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a1 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[159])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[160])))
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
	aT = m.G8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, V, aU)
	a = m.M
	if aV != 0 {
		goto J
	}
	g = 170
	goto a
p:
	W = Fn3773(m, w)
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
func Fn4924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, d, aD, x, aE, aF, aG, A, aH, B, aI, C, e, D, aJ int32
	var E, aK, F, f, G, aL, H, aM, I, g, J, aN, K, aO, L, h int32
	var N, aP, O, aQ, P, i, Q, aR, R, aS, S, j, c, k, T, U int32
	var aT, aU, aV, aW, aX, l, V, W, y, aY, aZ, a0, a1, z, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, n, a2 int32
	var a3, a4, o, an, ao, p, ap, aq, q, ar, as, r, at, au, s, av int32
	var aw, t, ax, ay, u, az, aA, aB, v int32
	var w, a5, a6, a7, a8 int64
	_, _, _ = aX, a1, a4
	aC = m.G0
	b = aC - 144
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	d = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	aE = m.G1
	aF = Fn4873(m, l3, l1+l2<<2, b+64, b+112, 0, x, aE+10027)
	a = m.M
	if -1 < aF {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	l = aG
t:
	if l == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aB = m.G1
	Fn4607(m, aB+10000, 389, aB+1913)
	a = m.M
	v = 0
i:
	m.G0 = b + 144
	return v
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 10027
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 26280
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, n+98397, b+16)
	a = m.M
	goto a
u:
	z = Fn4925(m, c, k, e, f, g, h, i, j)
	a = m.M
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
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		v = z
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		v = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = z
	goto i
j:
	if l2 != 0 {
		goto k
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 10027
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+88246, b)
	a = m.M
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A != 0 {
		e = A
		goto v
	}
	aH = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < B {
		goto w
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = B + 1
w:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	e = C
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D != 0 {
		f = D
		goto x
	}
	aJ = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < E {
		goto y
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = E + 1
y:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	f = F
x:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G != 0 {
		g = G
		goto z
	}
	aL = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < H {
		goto A
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = H + 1
A:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	g = I
z:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J != 0 {
		h = J
		goto B
	}
	aN = m.G33
	K = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < K {
		goto C
	}
	aO = m.G33
	*(*int32)(unsafe.Add(a, uint32(aO))) = K + 1
C:
	L = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	h = L
B:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N != 0 {
		i = N
		goto D
	}
	aP = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < O {
		goto E
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	i = P
D:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q != 0 {
		j = Q
		goto F
	}
	aR = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < R {
		goto G
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = R + 1
G:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	j = S
F:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c != 0 {
		goto H
	}
	T = b + 64
I:
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 10027
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, U+88246, b+48)
	a = m.M
	l = c
	goto t
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if k != 0 {
		goto u
	}
	T = b + 64 | 4
	goto I
}
func Fn5229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+60006)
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
	Fn5226(m)
	a = m.M
	Fn5119(m, aO+39026, h, aO+1501)
	a = m.M
	K = J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5129(m, l0)
	a = m.M
	aP = K
v:
	m.G0 = c + 16
	return aP
w:
	N = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[167])))
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[169])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[170])))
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
	q = Fn5145(m, x, ac, ad)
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
	aZ = m.G8
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, P, a0)
	a = m.M
	if a1 != 0 {
		goto D
	}
	h = 23
	goto a
o:
	Q = Fn5160(m, C)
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
	a4 = m.G8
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
	U = Fn5160(m, D)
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[171])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	l = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[173])))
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
func Fn5809(m *base.Module) int32 {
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
	t = m.G64
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = m.G1
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174]))) = i
	if i == 0 {
		goto a
	}
	f = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bx
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	j = m.Env.PyTuple_FromArray(m, b, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	bA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	k = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	bD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bD
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	l = m.Env.PyTuple_FromArray(m, b, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bF
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	n = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))) = n
	if n == 0 {
		goto a
	}
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	o = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	p = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216]))) = p
	if p == 0 {
		goto a
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = m.G1
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[217]))) = q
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
func Fn6233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aC, b, aD, s, F, y, G, aE, aF, aG, aH, aI, t, aJ, aK int32
	var aL, z, H, I, aM, A, aN, o, J, u, aO, aP, aQ, K, aR, aS int32
	var aT, L, c, N, aU, B, aV, p, O, P, aW, aX, aY, Q, d, R int32
	var e, S, T, aZ, a0, a1, a2, a3, C, D, U, V, W, X, j, Y int32
	var f, Z, aa, a4, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, v, an, ao, ap, g, h, k, i, aq, ar, as, at, au, av, n int32
	var aw, q, w, ax, ay, x, az, aA, aB, r int32
	var a5 int64
	_, _ = aL, aQ
	E = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == E {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 36466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 99017
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+98397, b)
	a = m.M
b:
	aB = m.G1
	Fn6128(m, aB+36310, 31, aB+889)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		r = q
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	aw = m.G1
	Fn6128(m, aw+36310, n, aw+889)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[219])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[221])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if p == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
l:
	R = 44
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	g = 0
	h = d
	k = c
	i = R
c:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		n = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	goto a
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aR = m.G8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, K, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	n = 41
	goto a
g:
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[219])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[220])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if o == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	c = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
u:
	aG = m.G1
	aH = Fn6228(m, l3, F, b+64, b+60, l2, s, aG+36466)
	a = m.M
	if aH < 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 36466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 99017
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+98397, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aE = m.G1
	aF = Fn6228(m, l3, F, b+64, b+60, l2, s, aE+36466)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn6131(m, A)
	a = m.M
	if L != 0 {
		c = L
		goto e
	}
	n = 41
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	ap = 0
	g = ap
	h = ap
	k = c
	i = 42
	goto c
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aW = m.G8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn6131(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[222])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[223])))
	a1 = m.Env.PyDict_SetItem(m, e, aZ, a0)
	a = m.M
	if a1 < S {
		g = e
		h = d
		k = c
		i = R
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	j = c
	Y = b + 64 | 4
	f = S
	Z = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[225])))
	if l == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
H:
	ac = m.Env.PyObject_Vectorcall(m, j, Y, Z, l)
	a = m.M
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ac != 0 {
		q = ac
		goto k
	}
	n = 41
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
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
	j = C
	Y = b + 64
	f = D
	Z = 1
	goto F
G:
	v = 41
	if f == 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = d
	k = j
	i = v
	goto c
}
func Fn6542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aC, b, aD, s, F, y, G, aE, aF, aG, aH, aI, t, aJ, aK int32
	var aL, z, H, I, aM, A, aN, o, J, u, aO, aP, aQ, K, aR, aS int32
	var aT, L, c, N, aU, B, aV, p, O, P, aW, aX, aY, Q, d, R int32
	var e, S, T, aZ, a0, a1, a2, a3, C, D, U, V, W, X, j, Y int32
	var f, Z, aa, a4, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, v, an, ao, ap, g, h, k, i, aq, ar, as, at, au, av, n int32
	var aw, q, w, ax, ay, x, az, aA, aB, r int32
	var a5 int64
	_, _ = aL, aQ
	E = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == E {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 36466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 99017
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+98397, b)
	a = m.M
b:
	aB = m.G1
	Fn6430(m, aB+36435, 401, aB+3728)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		r = q
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	aw = m.G1
	Fn6430(m, aw+36435, n, aw+3728)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[227])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[229])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if p == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
l:
	R = 420
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	g = 0
	h = d
	k = c
	i = R
c:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		n = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	goto a
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aR = m.G8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, K, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	n = 417
	goto a
g:
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[227])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[228])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if o == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	c = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
u:
	aG = m.G1
	aH = Fn6535(m, l3, F, b+64, b+60, l2, s, aG+36466)
	a = m.M
	if aH < 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 36466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 99017
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+98397, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aE = m.G1
	aF = Fn6535(m, l3, F, b+64, b+60, l2, s, aE+36466)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn6437(m, A)
	a = m.M
	if L != 0 {
		c = L
		goto e
	}
	n = 417
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	ap = 0
	g = ap
	h = ap
	k = c
	i = 418
	goto c
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aW = m.G8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn6437(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[230])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[231])))
	a1 = m.Env.PyDict_SetItem(m, e, aZ, a0)
	a = m.M
	if a1 < S {
		g = e
		h = d
		k = c
		i = R
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	j = c
	Y = b + 64 | 4
	f = S
	Z = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[233])))
	if l == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
H:
	ac = m.Env.PyObject_Vectorcall(m, j, Y, Z, l)
	a = m.M
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ac != 0 {
		q = ac
		goto k
	}
	n = 417
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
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
	j = C
	Y = b + 64
	f = D
	Z = 1
	goto F
G:
	v = 417
	if f == 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = d
	k = j
	i = v
	goto c
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aC, b, aD, s, F, y, G, aE, aF, aG, aH, aI, t, aJ, aK int32
	var aL, z, H, I, aM, A, aN, o, J, u, aO, aP, aQ, K, aR, aS int32
	var aT, L, c, N, aU, B, aV, p, O, P, aW, aX, aY, Q, d, R int32
	var e, S, T, aZ, a0, a1, a2, a3, C, D, U, V, W, X, j, Y int32
	var f, Z, aa, a4, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, v, an, ao, ap, g, h, k, i, aq, ar, as, at, au, av, n int32
	var aw, q, w, ax, ay, x, az, aA, aB, r int32
	var a5 int64
	_, _ = aL, aQ
	E = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == E {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 36466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 99017
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+98397, b)
	a = m.M
b:
	aB = m.G1
	Fn6574(m, aB+36230, 80, aB+2648)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		r = q
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	aw = m.G1
	Fn6574(m, aw+36230, n, aw+2648)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[235])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[237])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if p == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
l:
	R = 84
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	g = 0
	h = d
	k = c
	i = R
c:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		n = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	goto a
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aR = m.G8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, K, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	n = 81
	goto a
g:
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[235])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[236])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if o == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	c = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
u:
	aG = m.G1
	aH = Fn6661(m, l3, F, b+64, b+60, l2, s, aG+36466)
	a = m.M
	if aH < 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 36466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 99017
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+98397, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aE = m.G1
	aF = Fn6661(m, l3, F, b+64, b+60, l2, s, aE+36466)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn6576(m, A)
	a = m.M
	if L != 0 {
		c = L
		goto e
	}
	n = 81
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	ap = 0
	g = ap
	h = ap
	k = c
	i = 82
	goto c
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aW = m.G8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn6576(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[238])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[239])))
	a1 = m.Env.PyDict_SetItem(m, e, aZ, a0)
	a = m.M
	if a1 < S {
		g = e
		h = d
		k = c
		i = R
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	j = c
	Y = b + 64 | 4
	f = S
	Z = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[241])))
	if l == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
H:
	ac = m.Env.PyObject_Vectorcall(m, j, Y, Z, l)
	a = m.M
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ac != 0 {
		q = ac
		goto k
	}
	n = 81
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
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
	j = C
	Y = b + 64
	f = D
	Z = 1
	goto F
G:
	v = 81
	if f == 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = d
	k = j
	i = v
	goto c
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ax, b, ay, w, x, E, az, aA, h, q, aB, aC, aD, r, F int32
	var f, G, aE, y, aF, k, H, s, aG, aH, aI, I, J, K, aJ, aK int32
	var aL, L, e, aM, N, aN, O, aO, aP, d, P, Q, aQ, R, aR, S int32
	var aS, aT, c, aU, aV, aW, T, U, aX, aY, z, aZ, A, t, V, g int32
	var a0, W, a1, X, a2, a3, i, a4, a5, B, C, Y, Z, aa, ab, j int32
	var l, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, u, an, ao, n int32
	var ap, aq, ar, as, at, o, v, au, av, aw, p int32
	var a6 int64
	_, _ = aD, aI
	D = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	ay = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 79721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aG = m.G26
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+98397, b)
	a = m.M
b:
	aw = m.G1
	Fn7660(m, aw+79702, 943, aw+1735)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		p = o
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto c
a:
	at = m.G1
	Fn7660(m, at+79702, 945, at+1735)
	a = m.M
	o = 0
	goto j
d:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[245])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if O == 0 {
		goto y
	}
	aO = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	d = aO
z:
	if d == 0 {
		u = e
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[246])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto A
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aS
B:
	if c == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G11
	if aU != aV {
		goto C
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&2 != 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T <= 1073741823 {
		goto E
	}
	g = c
e:
	a0 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[247])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if X == 0 {
		goto F
	}
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	i = a2
G:
	if i == 0 {
		n = g
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G32
	if a4 == a5 {
		goto H
	}
	j = 0
	l = d
	ac = b + 68
	ad = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ae = Fn7646(m, l, ac, ad)
	a = m.M
	if j == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ae == 0 {
		goto a
	}
	o = ae
	goto j
J:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto K
	}
	aJ = m.G8
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, K, aK)
	a = m.M
	if aL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	L = Fn7656(m, y)
	a = m.M
	if L == 0 {
		goto a
	}
	e = L
	goto d
L:
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	G = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[243])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[244])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aE, y, aF)
	a = m.M
	if k == 0 {
		goto J
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	e = k
	goto d
h:
	if l2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto g
i:
	az = m.G1
	aA = Fn7760(m, l3, l1+l2<<2, b+64, b+60, l2, w, az+79721)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA < 0 {
		goto L
	}
	if l2 != 0 {
		f = h
		goto g
	}
	if h != 0 {
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 79721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aB = m.G26
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+98397, b+32)
	a = m.M
	goto b
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto i
y:
	aP = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	d = aP
	goto z
n:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if n == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
m:
	n = 0
	goto n
k:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	goto m
A:
	aT = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aT
	goto B
t:
	if 1073741823 < A {
		g = t
		goto e
	}
	V = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		g = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = t
	goto e
u:
	if z == 0 {
		u = c
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aZ
	t = z
	goto t
C:
	aY = m.Env.PyNumber_Absolute(m, c)
	a = m.M
	z = aY
	goto u
D:
	aX = Fn7762(m, c)
	a = m.M
	z = aX
	goto u
E:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	A = U
	t = c
	goto t
F:
	a3 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	i = a3
	goto G
H:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
O:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
P:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto v
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	j = C
	l = B
	ac = b + 64
	ad = 3
	goto I
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ay, b, F, s, t, G, u, H, v, I, w, az, aA, aB, aC int32
	var J, aD, aE, aF, x, aG, y, K, L, z, N, A, O, aH, P, aI int32
	var aJ, f, aK, Q, R, aL, aM, aN, aO, g, S, T, U, aP, B, aQ int32
	var h, V, W, aR, aS, aT, X, c, aU, aV, C, D, Y, Z, aa, ab int32
	var i, e, ac, ad, ae, af, ag, ah, ai, aj, d, k, ak, al, l, am int32
	var an, n, ao, ap, aq, o, aW, aX, aY, p, ar, as, q, at, au, r int32
	var av, aw, ax, j int32
	var aZ, a0 int64
	_, _, _ = aK, aN, aY
	E = 0
	ay = m.G0
	b = ay - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == E {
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
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 78281
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 26280
	aK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	Q = f + 7019
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 2 {
		goto y
	}
	R = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	aL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, f+98397, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ax = m.G1
	Fn7935(m, ax+78156, 395, ax+1860)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 78281
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 26280
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, o+98397, b+32)
	a = m.M
	goto d
a:
	aO = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aO != S {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		d = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	d = g
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		j = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		L = 1
		goto p
	case 1:
		goto B
	default:
		goto v
	}
l:
	w = 0
	az = m.G1
	aA = Fn8095(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, az+78281, w)
	a = m.M
	if aA < w {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB != 0 {
		goto C
	}
	aC = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < J {
		goto D
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = J + 1
D:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
C:
	if 1 < uint32(l2) {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aF == 0 {
		aq = l2
		goto o
	}
	x = l2 + 1
	if x == 2 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if aG == 0 {
		aq = x
		goto o
	}
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto l
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto m
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto n
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if L == 0 {
		goto a
	}
	aH = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < P {
		goto J
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = P + 1
J:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	goto a
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	L = 0
	goto p
w:
	Q = f + 7679
	goto x
y:
	R = 2
	goto z
A:
	U = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[250])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[251])))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aP, B, aQ)
	a = m.M
	if h == 0 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		c = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	c = h
q:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G32
	if aU == aV {
		goto M
	}
	i = c
	e = 0
	ac = b + 68
	ad = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ae = Fn7923(m, i, ac, ad)
	a = m.M
	if e == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ae != 0 {
		d = ae
		goto g
	}
s:
	aj = m.G1
	Fn7935(m, aj+78156, 398, aj+1860)
	a = m.M
	d = 0
	goto g
L:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto O
	}
	aR = m.G8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, W, aS)
	a = m.M
	if aT == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	X = Fn7933(m, B)
	a = m.M
	if X == 0 {
		goto s
	}
	c = X
	goto q
M:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
P:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	i = C
	e = D
	ac = b + 64
	ad = 3
	goto N
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[253])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 78281
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 26280
	aJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	U = e + 7019
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto x
	}
	V = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aK = m.G26
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+98397, b)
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
	Fn7935(m, az+78214, 1037, az+1860)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78281
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 26280
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+98397, b+32)
	a = m.M
	goto d
a:
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[250])))
	E = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[254])))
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
	ag = Fn7923(m, h, ae, af)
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
	Fn7935(m, al+78214, 1038, al+1860)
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
	aC = Fn8095(m, l3, l1+l2<<2, b+80, z, b+64, l2, v, aB+78281, z)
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
	U = e + 7679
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
	aR = m.G8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Y, aS)
	a = m.M
	if aT == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn7933(m, E)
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
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[256])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 14062
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	U = g + 7019
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto w
	}
	V = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+98397, b)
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
	Fn8278(m, aC+14044, 526, aC+3209)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 14062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 26280
	a0 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+98397, b+32)
	a = m.M
	goto e
a:
	W = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[258])))
	if X < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 20 {
		goto p
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[258]))) = Z
	f = *(*int32)(unsafe.Add(a, uint32(Y+947236+Z<<2)+1952))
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
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[259])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	o = Fn8440(m, aV, aU+4517, aW, c, aX, aY, aZ)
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
	aG = Fn8428(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+14062)
	a = m.M
	if aG < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto D
	}
	aH = m.G34
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto E
	}
	aI = m.G34
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
E:
	O = m.G34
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
	aL = m.G34
	S = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < S {
		goto K
	}
	aM = m.G34
	*(*int32)(unsafe.Add(a, uint32(aM))) = S + 1
K:
	T = m.G34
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
	U = g + 7679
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
	Fn8278(m, aj+14044, 526, aj+3209)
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
func Fn8589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, c, A, B, f, C, D, aG, v, w, E, F, G, aH int32
	var aI, g, H, I, J, K, L, N, O, P, Q, R, p, S, q, aJ int32
	var aK, aL, r, T, aM, x, aN, n, U, V, aO, aP, aQ, W, h, aR int32
	var aS, y, z, X, Y, Z, aa, o, k, ab, ac, d, ad, ae, af, ag int32
	var e, aT, ah, aU, aV, ai, aW, aX, aY, aZ, aj, s, ak, al, am, an int32
	var ao, ap, aq, ar, as, l, t, at, au, av, aw, ax, ay, az, u, a0 int32
	var a1, a2, aA, aB, aC, aD, aE, j int32
	var a3 int64
	_, _ = aL, a2
	i = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == i {
		j = i
		goto b
	}
	A = 1
	if A < l2 {
		goto u
	}
	B = A
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, B+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		j = i
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		az = i
		goto i
	}
	j = i
b:
	m.G0 = b + 64
	return j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aE = m.G1
	Fn8527(m, aE+5454, 162, aE+3224)
	a = m.M
	j = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 99017
	a0 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+98397, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = az
	goto b
w:
	aG = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	if l2 == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
x:
	F = 1
	if l2 < F {
		goto z
	}
	G = F
A:
	aH = m.G1
	aI = Fn8579(m, l3, l1+l2<<2, b+56, c, b+52, G, v, aH+5462, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < 0 {
		goto B
	}
	if 0 < l2 {
		r = g
		goto e
	}
	H = (1 - l2) & 7
	if H == 0 {
		N = l2
		goto C
	}
	I = l2
	J = H
D:
	if g == 0 {
		goto l
	}
	K = I + 1
	L = J + -1
	if L != 0 {
		I = K
		J = L
		goto D
	}
	N = K
C:
	if uint32(l2+6) < 7 {
		r = g
		goto e
	}
	O = N + -1
E:
	if g == 0 {
		goto l
	}
	P = O + 8
	if P != 0 {
		O = P
		goto E
	}
	r = g
e:
	T = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[265])))
	x = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[266])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if n == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		h = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	h = n
n:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = m.G32
	if aR == aS {
		goto G
	}
	o = h
	k = 0
	ab = -2147483647
	ac = b + 60
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn8525(m, o, ac, ab)
	a = m.M
	if k == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if d == 0 {
		goto c
	}
	e = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aT)+64))
	if ah == 0 {
		goto I
	}
	aU = m.G1
	aV = m.Env.Py_EnterRecursiveCall(m, aU+12836)
	a = m.M
	if aV != 0 {
		goto d
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, d, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		s = ai
		goto p
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW != 0 {
		goto d
	}
	aX = m.G1
	aY = m.G28
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+47128)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	as = m.G1
	Fn8527(m, as+5454, 167, as+3224)
	a = m.M
	l = 0
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		j = l
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		j = l
		goto b
	}
	az = l
	goto i
u:
	B = l2
	goto v
m:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	r = p
	goto e
z:
	G = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5462
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 99017
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+98397, b)
	a = m.M
	goto a
F:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto L
	}
	aO = m.G8
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, V, aP)
	a = m.M
	if aQ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	W = Fn8536(m, x)
	a = m.M
	if W == 0 {
		goto c
	}
	h = W
	goto n
G:
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
N:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	o = y
	k = z
	ab = 2
	ac = b + 56
	goto H
p:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		l = s
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		l = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = s
	goto g
I:
	aj = m.Env.PyObject_Call(m, d, f, e)
	a = m.M
	if aj == 0 {
		goto d
	}
	s = aj
	goto p
}
func Fn9346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[268])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 26280
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	T = h + 7019
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 2 {
		goto v
	}
	U = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, h+98397, b)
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
	Fn9099(m, ay+77691, 1571, ay+1117)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 26280
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+98397, b+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[269])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[270])))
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
	Fn9099(m, ak+77691, f, ak+1117)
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
	aB = Fn9199(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aA+77850, B)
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
	T = h + 7679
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
	ad = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[271])))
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
func Fn9347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aF, b, aG, A, B, H, C, aH, aI, h, q, aJ, aK, aL, r int32
	var I, c, aM, J, aN, K, aO, s, aP, aQ, aR, L, N, aS, k, O int32
	var P, Q, aT, aU, R, aV, S, aW, aX, e, T, U, V, aY, D, aZ int32
	var W, a0, a1, a2, a3, l, X, Y, Z, aa, ab, ac, a4, E, ad, a5 int32
	var a6, d, a7, ae, a8, af, a9, ba, f, ag, bb, ah, bc, ai, bd, be int32
	var n, aj, ak, al, bf, am, bg, an, bh, bi, i, ao, ap, aq, F, g int32
	var ar, bj, bk, as, at, au, av, aw, ax, ay, t, u, v, o, w, az int32
	var x, y, aA, aB, j, z, aC, aD, aE, p int32
	var bl int64
	_, _ = aL, aR
	G = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aG = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == G {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aP = m.G26
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+98397, b)
	a = m.M
a:
	aE = m.G1
	Fn9099(m, aE+81526, 1575, aE+1117)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	O = 0
	if k != 0 {
		goto s
	}
	U = 1576
t:
	V = 0
	X = V
	Y = V
	Z = U
u:
	aa = 0
	t = aa
	u = X
	v = Y
	o = aa
	w = Z
d:
	Fn9066(m, u)
	a = m.M
	Fn9066(m, v)
	a = m.M
	Fn9066(m, t)
	a = m.M
	az = m.G1
	Fn9099(m, az+81526, w, az+1117)
	a = m.M
	if o == 0 {
		j = O
		goto e
	}
	x = o
	y = O
v:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		j = y
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		j = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = j
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		p = j
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		p = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = j
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	k = aS
	goto i
x:
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aM = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[271])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if K == 0 {
		goto w
	}
	aO = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	k = aO
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto f
h:
	C = 0
	aH = m.G1
	aI = Fn9199(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aH+81553, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI < C {
		goto x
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 81553
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+98397, b+32)
	a = m.M
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto h
b:
	a7 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[274])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if af == 0 {
		goto A
	}
	a9 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = a9
B:
	ag = 1580
	if f != 0 {
		goto C
	}
	aj = 0
D:
	ax = 0
	ay = aj
E:
	t = 0
	u = ax
	v = ay
	o = d
	w = ag
	goto d
F:
	a4 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[273])))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[273])))
	d = a6
	goto b
G:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		d = l
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		d = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = l
	goto b
H:
	aY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[276])))
	aZ = m.G5
	if D == aZ {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	a1 = m.G15
	if W == a1 {
		goto j
	}
	if a0&268435456 == 0 {
		goto j
	}
I:
	a2 = m.Env.PyNumber_Remainder(m, D, e)
	a = m.M
	l = a2
J:
	if l != 0 {
		goto G
	}
	X = e
	Y = 0
	Z = T
	goto u
s:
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
	aT = m.G5
	if k == aT {
		goto F
	}
	aU = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[271])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if S == 0 {
		goto K
	}
	aW = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aW
L:
	T = 1577
	if e != 0 {
		goto H
	}
	U = T
	goto t
K:
	aX = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aX
	goto L
j:
	a3 = m.Env.PyUnicode_Format(m, D, e)
	a = m.M
	l = a3
	goto J
A:
	ba = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = ba
	goto B
M:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	bf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[270])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if an == 0 {
		goto N
	}
	bh = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	i = bh
O:
	if i == 0 {
		goto m
	}
	ao = m.Env.PyObject_Size(m, i)
	a = m.M
	if ao == -1 {
		aw = i
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	F = m.Env.PyLong_FromSsize_t(m, ao)
	a = m.M
	if F == 0 {
		goto m
	}
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g == 0 {
		ax = n
		ay = F
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
P:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[277])))
	as = m.Env.PyUnicode_Format(m, bk, g)
	a = m.M
	if as != 0 {
		goto Q
	}
	at = 0
	t = g
	u = at
	v = at
	o = d
	w = ag
	goto d
C:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[275])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto R
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	n = bd
S:
	if n != 0 {
		goto M
	}
	aj = f
	goto D
R:
	be = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	n = be
	goto S
N:
	bi = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	i = bi
	goto O
n:
	t = 0
	u = n
	v = aw
	o = d
	w = 1581
	goto d
m:
	aw = 0
	goto n
Q:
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
	x = d
	y = as
	goto v
}
func Fn9348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[279])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 26280
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+98397, b)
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
	Fn9099(m, ax+77192, 1597, ax+1117)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+98397, b+32)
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
	aM = m.G33
	if c == aM {
		goto l
	}
	aN = m.G34
	if c == aN {
		goto l
	}
	aO = m.G5
	if c != aO {
		goto x
	}
l:
	aP = m.G33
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
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[269])))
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
	af = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[280])))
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
	Fn9099(m, am+77192, I, am+1117)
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
	aG = Fn9199(m, l3, K, b+56, D, b+72, l2, o, aF+77850, D)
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
	aB = Fn9199(m, l3, K, b+56, A, b+72, l2, o, aA+77850, A)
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
func Fn10049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, q, d, aR, aS, aT, aU, aV, r, Q, aW, aX, aY, R, aZ, a0 int32
	var S, T, t, a1, U, B, V, C, a2, a3, b, s, D, l, a4, a5 int32
	var W, a6, E, X, F, Y, G, Z, H, aa, ab, a7, a8, a9, I, ac int32
	var ad, ae, af, ag, ah, J, u, ai, aj, ba, ak, K, bb, al, bc, bd int32
	var c, k, be, L, am, bf, bg, bh, bi, bj, bk, bl, i, bm, an, bn int32
	var ao, bo, bp, ap, bq, br, bs, bt, aq, j, ar, as, at, au, bu, bv int32
	var bw, bx, av, aw, ax, ay, az, N, aA, by, aB, v, aC, aD, aE, aF int32
	var aG, e, f, g, h, w, x, y, z, aH, aI, n, o, p, aJ, aK int32
	var aL, aM, aN, aO, O, bz, aP, A, P int32
	_, _ = aY, bh
	aQ = m.G0
	q = aQ - 32
	m.G0 = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aR {
	case 0:
		goto v
	case 1:
		goto w
	default:
		P = 0
	}
k:
	m.G0 = q + 32
	return P
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9820(m, l0)
	a = m.M
	P = A
	goto k
b:
	O = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bz == O {
		A = O
		goto c
	}
	aP = m.G1
	Fn10009(m)
	a = m.M
	Fn9809(m, aP+34517, 345, aP+3661)
	a = m.M
	A = O
	goto c
d:
	if n == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if p == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if o == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		n = w
		o = y
		p = z
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		n = w
		o = y
		p = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = w
	o = y
	p = z
	goto d
a:
	if f == 0 {
		n = e
		o = g
		p = h
		goto d
	}
	w = e
	x = f
	y = g
	z = h
	goto l
m:
	aG = 0
	e = aG
	f = aE
	g = aF
	h = aG
	goto a
h:
	l = D
x:
	if s != 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = m.G22
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a4 != a5 {
		goto z
	}
	if W <= l {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(a6+l<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if X < 1073741824 {
		G = E
		Z = X
		goto n
	}
	H = E
o:
	ah = H
	J = l + 1
A:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	if u == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ba = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[281])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if al == 0 {
		goto B
	}
	bc = m.T0[al].(func(*base.Module, int32, int32) int32)(m, K, ak)
	a = m.M
	c = bc
C:
	k = 0
	if c == k {
		aE = b
		aF = k
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if L != 0 {
		goto D
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am + 19672
	bf = m.G9
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, am+59457, q+16)
	a = m.M
	e = c
	f = b
	g = k
	h = 0
	goto a
w:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	if l2 == C {
		aE = V
		aF = C
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = V
	s = a2
	D = a3
	goto h
v:
	aS = m.G5
	if l2 == aS {
		goto E
	}
	if l2 == 0 {
		goto b
	}
	aT = m.G1
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+35711)
	a = m.M
	goto b
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(q))) = Q + 89567
		aW = m.G50
		aX = *(*int32)(unsafe.Add(a, uint32(aW)))
		aY = m.Env.PyErr_Format(m, aX, Q+9653, q)
		a = m.M
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = m.G22
	if R == aZ {
		goto F
	}
	a0 = m.G16
	if R != a0 {
		goto G
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		T = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	T = 0
H:
	b = r
	s = T
	D = 0
	goto h
G:
	t = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if t == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	if U != 0 {
		b = t
		s = U
		D = -1
		goto h
	}
	B = 0
	w = B
	x = t
	y = B
	z = B
	goto l
I:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aA {
		aB = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = by
J:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = aB
	goto k
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		A = ae
		goto c
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	A = ag
	goto c
y:
	aa = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aa != 0 {
		ah = aa
		J = l
		goto A
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto e
	}
	a7 = m.G37
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn9832(m, ab, a8)
	a = m.M
	if a9 != 0 {
		goto K
	}
	I = 0
	e = I
	f = b
	g = I
	h = I
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
	H = G
	goto o
z:
	if W <= l {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+16+l<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		H = F
		goto o
	}
	G = F
	Z = Y
	goto n
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
B:
	bd = m.Env.PyObject_GetAttr(m, K, ak)
	a = m.M
	c = bd
	goto C
D:
	bi = m.G5
	if L == bi {
		bj = m.G1
		bk = m.G26
		bl = *(*int32)(unsafe.Add(a, uint32(bk)))
		m.Env.PyErr_SetString(m, bl, bj+59359)
		a = m.M
		e = c
		f = b
		g = k
		h = 0
		goto a
	}
	i = m.Env.PyDict_Copy(m, L)
	a = m.M
	if i == 0 {
		e = c
		f = b
		g = k
		h = 0
		goto a
	}
	bm = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[282])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if ao == 0 {
		goto L
	}
	bo = m.G1
	bp = m.Env.Py_EnterRecursiveCall(m, bo+12836)
	a = m.M
	if bp != 0 {
		e = c
		f = b
		g = k
		h = i
		goto a
	}
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ap != 0 {
		j = ap
		goto q
	}
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		e = c
		f = b
		g = k
		h = i
		goto a
	}
	br = m.G1
	bs = m.G28
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+47128)
	a = m.M
	e = c
	f = b
	g = k
	h = i
	goto a
q:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bu = m.G33
	if j == bu {
		goto t
	}
	bv = m.G34
	if j == bv {
		goto t
	}
	bw = m.G5
	if j != bw {
		goto M
	}
t:
	bx = m.G33
	ax = base.B2i32(j == bx)
N:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if ax == 0 {
		l = J
		goto x
	}
	goto I
L:
	aq = m.Env.PyObject_Call(m, c, an, i)
	a = m.M
	if aq == 0 {
		e = c
		f = b
		g = k
		h = i
		goto a
	}
	j = aq
	goto q
M:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if av <= aw {
		ax = aw
		goto N
	}
	e = 0
	f = b
	g = j
	h = av
	goto a
}
func Fn10242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ay, b, az, y, z, G, aA, H, aB, d, q, aC, aD, aE, r int32
	var I, j, J, s, K, aF, L, N, k, aG, t, aH, aI, aJ, O, P int32
	var aK, Q, R, S, T, U, V, c, W, l, aL, aM, aN, aO, n, A int32
	var B, X, Y, aP, C, aQ, o, Z, aa, aR, aS, aT, ab, f, aU, ac int32
	var ad, u, D, aV, aW, aX, ae, af, aY, aZ, g, ag, ah, ai, aj, v int32
	var E, a0, a1, a2, ak, al, a3, a4, h, am, an, a5, ao, ap, aq, ar int32
	var w, as, at, e, i, au, av, x, aw, ax, p int32
	var a6 int64
	_, _, _ = aE, aG, aJ
	F = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	az = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 42742
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 99017
	aH = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+98397, b)
	a = m.M
a:
	V = m.G1
	Fn10176(m, V+42649, 122, V+1462)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
c:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = e
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		p = e
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		p = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = e
	goto b
t:
	Y = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[288])))
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[290])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aP, C, aQ)
	a = m.M
	if o == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	f = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	ac = b + 68
	ad = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[291])))
	D = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[292])))
	if D != aV {
		goto v
	}
	ae = 24
w:
	af = *(*int32)(unsafe.Add(a, uint32(u+ae)))
	if af == 0 {
		goto k
	}
	aY = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, ac, -2147483646, 0)
	a = m.M
	g = aY
x:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = b + 68
	aj = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[291])))
	E = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[292])))
	if E != a0 {
		goto y
	}
	ak = 24
z:
	al = *(*int32)(unsafe.Add(a, uint32(v+ak)))
	if al == 0 {
		goto m
	}
	a3 = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, ai, -2147483646, 0)
	a = m.M
	h = a3
A:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	a5 = m.G23
	ao = Fn10173(m, a5, b+68, -2147483647)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if ao != 0 {
		w = ao
		goto B
	}
d:
	ar = m.G1
	Fn10176(m, ar+42649, 136, ar+1462)
	a = m.M
	w = 0
B:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		e = w
		i = c
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		e = w
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = w
	i = c
	goto c
e:
	X = m.G1
	Fn10176(m, X+42649, A, X+1462)
	a = m.M
	e = 0
	i = B
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
C:
	l = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289])))
	n = Fn10170(m, l+846528, 0, aL, c, aM, aN, aO)
	a = m.M
	if n != 0 {
		goto t
	}
	A = 129
	B = c
	goto e
q:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+152))
	Q = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if Q != 0 {
		c = Q
		goto p
	}
	R = 122
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		A = R
		B = S
		goto e
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	A = R
	B = U
	goto e
D:
	if d == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	J = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[284])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[285])))
	if K < 1 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aF != 12 {
		goto q
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[285]))) = N
	k = *(*int32)(unsafe.Add(a, uint32(L+981732+N<<2)+680))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	aG = m.Env.PyObject_Init(m, k, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	c = k
	goto p
g:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	j = r
	goto f
h:
	aA = m.G1
	H = 0
	aB = Fn10222(m, l3, l1+l2<<2, b+64, b+60, l2, y, aA+42742, H)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < H {
		goto D
	}
	if l2 != 0 {
		j = d
		goto f
	}
	if d != 0 {
		j = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 42742
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aC = m.G26
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98397, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
u:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto G
	}
	aR = m.G8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, aa, aS)
	a = m.M
	if aT == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	ab = Fn10178(m, C)
	a = m.M
	if ab == 0 {
		goto d
	}
	f = ab
	goto j
k:
	aZ = m.Env.PyObject_VectorcallDict(m, u, ac, int32(-2147483646), int32(0))
	a = m.M
	g = aZ
	goto x
v:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aW&8 == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ae = aX
	goto w
m:
	a4 = m.Env.PyObject_VectorcallDict(m, v, ai, int32(-2147483646), int32(0))
	a = m.M
	h = a4
	goto A
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a1&8 == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ak = a2
	goto z
}
func Fn11231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, D, au, k, E, v, F, w, G, av, aw, x, H, y, I int32
	var l, ax, ay, az, aA, aB, J, z, A, K, aC, L, N, B, e, f int32
	var aD, aE, aF, aG, O, aH, P, g, aI, Q, aJ, aK, c, aL, R, aM int32
	var S, aN, aO, T, aP, aQ, aR, aS, U, V, i, W, X, aT, Y, Z int32
	var n, C, aU, aV, aW, aa, ab, aX, aY, d, ac, ad, aZ, a0, o, p int32
	var ae, af, ag, ah, ai, aj, h, q, ak, al, am, an, j, r, a1, a2 int32
	var a3, s, ao, ap, t, aq, ar, as, u int32
	var a4 int64
	_, _ = az, a3
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	a4 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto k
	}
	E = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 8655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 26280
	ax = m.G26
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+98397, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	as = m.G1
	Fn10864(m, as+8637, 1241, as+1359)
	a = m.M
	u = 0
g:
	m.G0 = b + 80
	return u
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 8655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 26280
	a1 = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+98397, b+32)
	a = m.M
	goto c
u:
	j = e + 2
	goto b
v:
	j = e + 3
	goto b
e:
	aH = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[295])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if Q == 0 {
		goto w
	}
	aJ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	c = aJ
x:
	if c == 0 {
		goto a
	}
	aL = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[296])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	if S == 0 {
		goto y
	}
	aN = m.G1
	aO = m.Env.Py_EnterRecursiveCall(m, aN+12836)
	a = m.M
	if aO != 0 {
		goto h
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, R, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		i = T
		goto m
	}
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP != 0 {
		goto h
	}
	aQ = m.G1
	aR = m.G28
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+47128)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto a
	}
	ai = c
z:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a:
	aj = m.G1
	Fn10864(m, aj+8637, 1252, aj+1359)
	a = m.M
	h = 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		u = h
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		u = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = h
	goto g
n:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto A
	}
	z = l2
	A = b + 56 + l2<<2
	K = J
B:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		j = z
		goto b
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto B
	}
	B = L
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		j = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto D
	}
	j = e + 1
	goto b
r:
	aA = m.G1
	aB = Fn11049(m, l3, E, b+64, b+56, l2, k, aA+8655)
	a = m.M
	if aB < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	av = m.G1
	aw = Fn11049(m, l3, E, b+64, b+56, l2, k, av+8655)
	a = m.M
	if aw < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto l
D:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto v
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto C
	}
	goto e
w:
	aK = m.Env.PyObject_GetAttr(m, g, P)
	a = m.M
	c = aK
	goto x
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	aT = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[297])))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[298])))
	if C != aU {
		goto I
	}
	aa = 24
J:
	ab = *(*int32)(unsafe.Add(a, uint32(n+aa)))
	if ab == 0 {
		goto p
	}
	aX = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, Y, -2147483646, 0)
	a = m.M
	d = aX
K:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[299])))
	o = m.Env.PyUnicode_Join(m, a0, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto L
	}
	if 1073741823 < p {
		h = o
		goto i
	}
	ae = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		h = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = o
	goto i
y:
	U = 0
	V = m.Env.PyObject_Call(m, c, R, U)
	a = m.M
	if V == U {
		goto h
	}
	i = V
	goto m
p:
	aY = m.Env.PyObject_VectorcallDict(m, n, Y, int32(-2147483646), int32(0))
	a = m.M
	d = aY
	goto K
I:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aV&8 == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+28))
	aa = aW
	goto J
L:
	if 1073741823 < p {
		goto a
	}
	af = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto a
	}
	ai = d
	goto z
}
func Fn11403(m *base.Module) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[309])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	r = Fn11429(m, b+44, b+48, O, P, Q, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[311]))) = r
	if r == 0 {
		goto a
	}
	l = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[307])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	s = Fn11429(m, b+40, b+48, U, V, W, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[320])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[321])))
	t = Fn11429(m, b+36, b+48, ad, ae, af, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	bv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	u = Fn11429(m, b+32, b+48, av, aw, ax, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337]))) = u
	if u == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bw
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[352])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[353])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	v = Fn11429(m, b+28, b+48, aN, aO, aP, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	bz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bz
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[359])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[360])))
	w = Fn11429(m, b+24, b+48, a1, a2, a3, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[361]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	bA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	x = Fn11429(m, b+20, b+48, ba, bb, bc, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[367]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[307])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[371])))
	y = Fn11429(m, b+16, b+48, bk, bl, bm, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[372]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bB = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[307])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[375])))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[376])))
	z = Fn11429(m, b+12, b+48, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[377]))) = z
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
