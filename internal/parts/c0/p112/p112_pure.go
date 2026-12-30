//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p111"
	"unsafe"
)

func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aB, b, I, J, d, K, v, w, L, x, N, y, O, P, Q int32
	var aC, R, aD, S, T, z, A, aE, B, C, e, f, aF, aG, aH, aI int32
	var U, D, V, E, W, F, X, l, aJ, aK, aL, Y, G, aM, H, aN int32
	var i, Z, aa, aO, aP, aQ, ab, c, ac, ad, ae, af, aR, aS, aT, aU int32
	var g, ag, ah, ai, aj, h, n, ak, al, o, am, an, p, ao, ap, aq int32
	var ar, j, q, aV, aW, aX, r, as, at, s, au, av, t, aw, ax, ay int32
	var az, aA, k int32
	var aY, aZ int64
	_, _ = aL, aX
	u = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = 3
	if I < l2 {
		goto r
	}
	J = I
s:
	d = m.Env.PyTuple_FromArray(m, l1+12, J+-3)
	a = m.M
	if d == 0 {
		k = u
		goto a
	}
	K = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto l
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
t:
	P = 3
	if l2 < P {
		goto z
	}
	Q = P
A:
	aC = m.G1
	R = 0
	aD = Fn524(m, l3, l1+l2<<2, b+64, 0, b+80, Q, v, aC+80910, R)
	a = m.M
	if aD < R {
		goto l
	}
	if 2 < l2 {
		goto b
	}
	S = 3
	T = l2 & S
	if T == S {
		C = l2
		goto B
	}
	z = b + 80 + l2<<2
	A = 0
C:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if aE == 0 {
		goto D
	}
	B = A + 1
	if T^B != 3 {
		z = z + 4
		A = B
		goto C
	}
	C = l2 + B
B:
	if uint32(l2) < 3 {
		goto b
	}
	e = C
	f = b + 80 + C<<2
E:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF == 0 {
		j = e
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aG != 0 {
		goto F
	}
	j = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+123345, b+32)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aA = m.G1
	Fn388(m, aA+80741, 187, aA+2422)
	a = m.M
	k = u
a:
	m.G0 = b + 96
	return k
r:
	J = l2
	goto s
G:
	j = e + 2
	goto c
H:
	j = e + 3
	goto c
D:
	j = l2 + A
	goto c
b:
	Y = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	aN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aM, H, aN)
	a = m.M
	if i == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		c = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	c = i
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ae == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto o
	}
	aR = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	g = aR
p:
	if g == 0 {
		ai = c
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		h = g
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		h = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aq {
		k = h
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		k = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = h
	goto a
k:
	if l2 < 3 {
		goto J
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto b
z:
	Q = l2
	goto A
F:
	aH = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aH == 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aI == 0 {
		goto H
	}
	U = e + 4
	if U != 3 {
		e = U
		f = f + 16
		goto E
	}
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, l+123345, b)
	a = m.M
	goto d
q:
	Fn368(m, ai)
	a = m.M
	aj = m.G1
	Fn388(m, aj+80741, 188, aj+2422)
	a = m.M
	h = 0
	goto g
I:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto N
	}
	aO = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, aa, aP)
	a = m.M
	if aQ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ab = Fn410(m, H)
	a = m.M
	if ab != 0 {
		c = ab
		goto n
	}
O:
	ai = 0
	goto q
o:
	if ad == 0 {
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if aS != 0 {
		aT = Fn534(m, c, G)
		a = m.M
		g = aT
		goto p
	}
P:
	aU = Fn535(m, c, G)
	a = m.M
	g = aU
	goto p
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ax, b, ay, A, B, L, C, az, aA, h, r, aB, aC, aD, s int32
	var N, c, aE, O, aF, P, aG, t, aH, aI, aJ, Q, R, aK, i, j int32
	var aL, u, aM, aN, aO, S, d, T, U, aP, V, aQ, W, aR, aS, k int32
	var X, aT, v, aU, aV, aW, Y, e, Z, aa, aX, ab, aY, ac, aZ, a0 int32
	var f, a1, w, a2, a3, a4, ad, g, ae, af, D, a5, ag, a6, ah, ai int32
	var x, a7, a8, a9, E, F, G, aj, ak, H, I, al, am, an, ao, ap int32
	var aq, ar, J, l, n, o, p, as, at, y, z, au, av, aw, q int32
	var ba int64
	_, _ = aD, aJ
	K = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	ay = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == K {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+123345, b)
	a = m.M
a:
	aw = m.G1
	Fn388(m, aw+105932, 5718, aw+2422)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
g:
	j = 0
	if i == j {
		l = j
		n = j
		o = j
		p = j
		goto b
	}
	aL = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[6])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G17
	if aN == aO {
		d = u
		goto t
	}
	S = Fn797(m, u, aM)
	a = m.M
	if S == 0 {
		goto h
	}
	d = S
t:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto u
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	k = aR
v:
	if k != 0 {
		goto w
	}
	X = 0
	H = X
	I = X
j:
	l = d
	n = 0
	o = H
	p = I
b:
	Fn368(m, n)
	a = m.M
	Fn368(m, l)
	a = m.M
	Fn368(m, o)
	a = m.M
	Fn368(m, p)
	a = m.M
	as = m.G1
	Fn388(m, as+105932, 5719, as+2422)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		q = j
		goto c
	}
	y = at
	z = j
x:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		q = z
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		q = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = z
	goto c
y:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto g
z:
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	aE = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if P == 0 {
		goto y
	}
	aG = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aG
	goto g
e:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto d
f:
	C = 0
	az = m.G1
	aA = Fn524(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, az+106629, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA < C {
		goto z
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+123345, b+32)
	a = m.M
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
h:
	J = 0
	l = J
	n = i
	o = J
	p = J
	goto b
u:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	k = aS
	goto v
k:
	ar = 0
	l = d
	n = k
	o = ar
	p = ar
	goto b
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	y = c
	z = ak
	goto x
w:
	aT = m.G1
	v = m.Env.PyObject_Repr(m, k)
	a = m.M
	if v == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[6])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G17
	if aV == aW {
		e = v
		goto D
	}
	Y = Fn797(m, v, aU)
	a = m.M
	if Y == 0 {
		goto k
	}
	e = Y
D:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aX = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[8])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ac == 0 {
		goto E
	}
	aZ = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = aZ
F:
	if f != 0 {
		goto G
	}
	H = e
	I = 0
	goto j
E:
	a0 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a0
	goto F
G:
	a1 = m.G1
	w = m.Env.PyObject_Repr(m, f)
	a = m.M
	if w == 0 {
		l = d
		n = f
		o = e
		p = 0
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a4 = m.G17
	if a3 == a4 {
		g = w
		goto p
	}
	ad = Fn797(m, w, a2)
	a = m.M
	if ad != 0 {
		g = ad
		goto p
	}
	l = d
	n = f
	o = e
	p = 0
	goto b
p:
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
	D = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	ag = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	x = 7
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = 25
	F = 31
	G = 2
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = Fn551(m, b+64, x, a7+a8+a9+6, ai<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(ai)>>(uint(G)%32))&x|(ah<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(ah)>>(uint(G)%32))&x)|(aj<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(aj)>>(uint(G)%32))&x))
	a = m.M
	if ak != 0 {
		goto C
	}
	H = e
	I = g
	goto j
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, G, as, l, H, u, I, v, J, w, at, au, x, K, y int32
	var L, n, av, aw, ax, z, ay, az, N, A, B, O, aA, P, Q, C int32
	var g, h, aB, aC, aD, aE, R, aF, i, c, aG, aH, aI, S, T, U int32
	var aJ, D, V, aK, aL, W, aM, aN, X, aO, aP, aQ, f, Y, aR, Z int32
	var aa, ab, ac, ad, ae, aS, aT, af, aU, aV, aW, E, aX, F, ag, aY int32
	var aZ, o, p, ah, a0, d, e, ai, aj, q, ak, al, j, r, a1, a2 int32
	var a3, s, am, an, t, ao, ap, aq, k int32
	var a4 int64
	_, _ = ax, a3
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 51559
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+123345, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aq = m.G1
	Fn388(m, aq+51548, 6431, aq+2422)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 51559
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+123345, b+32)
	a = m.M
	goto c
r:
	j = g + 2
	goto a
s:
	j = g + 3
	goto a
f:
	aF = m.G31
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == c {
		goto l
	}
	aG = m.G30
	if c == aG {
		goto l
	}
	aH = m.G5
	if c != aH {
		goto t
	}
l:
	aI = m.G31
	U = base.B2i32(c == aI)
u:
	if U == 0 {
		goto v
	}
	aJ = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[14])))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		d = D
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	d = aL
	e = c
b:
	if e == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = d
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		k = d
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		k = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = d
	goto e
m:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
x:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if aA == 0 {
		j = A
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
		goto f
	}
	g = C
	h = b + 72 + C<<2
y:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB == 0 {
		j = g
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aC != 0 {
		goto z
	}
	j = g + 1
	goto a
o:
	z = 0
	ay = m.G1
	az = Fn524(m, l3, H, b+56, z, b+72, l2, l, ay+51559, z)
	a = m.M
	if az < z {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	at = m.G1
	au = Fn524(m, l3, H, b+56, w, b+72, l2, l, at+51559, w)
	a = m.M
	if au < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
z:
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aD == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aE == 0 {
		goto s
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto y
	}
	goto f
g:
	Fn368(m, o)
	a = m.M
	ah = m.G1
	Fn388(m, ah+51548, p, ah+2422)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = 0
	e = a0
	goto b
t:
	S = 0
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if S <= T {
		U = T
		goto u
	}
	o = S
	p = 6434
	goto g
v:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = m.G9
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	if W == aM {
		goto E
	}
	aO = m.G28
	if W != aO {
		goto F
	}
E:
	aP = Fn782(m, i, X)
	a = m.M
	f = aP
G:
	Y = 6436
	if f != 0 {
		goto H
	}
	o = 0
	p = Y
	goto g
F:
	aQ = m.Env.PyObject_GetItem(m, i, X)
	a = m.M
	f = aQ
	goto G
H:
	aR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[15])))
	if f != Z {
		goto I
	}
	ab = 0
J:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if ab != 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = m.G9
	aT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	if ae == aS {
		goto L
	}
	aU = m.G28
	if ae != aU {
		goto M
	}
L:
	aV = Fn782(m, i, af)
	a = m.M
	E = aV
N:
	if E != 0 {
		d = E
		e = c
		goto b
	}
	o = 0
	p = 6437
	goto g
I:
	aa = m.Env.PyUnicode_Contains(m, Z, f)
	a = m.M
	if aa < 0 {
		o = f
		p = Y
		goto g
	}
	ab = base.B2i32(aa != 1)
	goto J
K:
	aX = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[16])))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		d = F
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[16])))
	d = aZ
	e = c
	goto b
M:
	aW = m.Env.PyObject_GetItem(m, i, af)
	a = m.M
	E = aW
	goto N
}
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, f, b, aT, aU, P, aV, aW, aX, aY, Q, A, aZ, R, a0, a1 int32
	var e, S, T, U, a2, a3, d, V, B, W, X, Y, Z, a4, a5, aa int32
	var ab, ac, n, a6, ad, a7, C, s, t, u, ae, af, ag, a8, a9, D int32
	var ah, ai, q, k, c, l, ba, bb, aj, bc, E, ak, F, al, am, G int32
	var H, an, ao, bd, be, bf, ap, aq, ar, as, at, au, I, v, av, aw int32
	var J, ax, bg, i, bh, bi, K, L, ay, az, aA, aB, r, aC, o, aD int32
	var aE, w, aF, aG, aH, aI, x, aJ, aK, bj, p, bk, aL, bl, aM, y int32
	var aN, aO, g, h, aP, aQ, j, N, bm, aR, z, O int32
	aS = m.G0
	f = aS - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aT {
	case 0:
		goto t
	case 1:
		goto u
	default:
		O = 0
	}
j:
	m.G0 = f + 16
	return O
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn947(m, l0)
	a = m.M
	O = z
	goto j
a:
	N = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == N {
		z = N
		goto d
	}
	aR = m.G1
	Fn1078(m)
	a = m.M
	Fn936(m, aR+110470, j, aR+789)
	a = m.M
	z = N
	goto d
b:
	if h == 0 {
		j = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		j = g
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		j = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto a
c:
	l = q
v:
	if k != 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G20
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != bb {
		goto x
	}
	if aj <= l {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bc+l<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if ak < 1073741824 {
		am = ak
		G = E
		goto k
	}
	H = E
l:
	au = H
	I = l + 1
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	if v == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		i = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = bg
z:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = m.G43
	if bh == bi {
		goto A
	}
	r = i
	aC = -2147483648
	o = 0
	aD = f + 12
B:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	w = Fn961(m, r, aD, aC)
	a = m.M
	if o == aE {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if w != 0 {
		goto C
	}
	g = 26
	h = c
	goto b
n:
	D = 25
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		g = D
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		g = D
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = D
	h = n
	goto b
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	if l2 == ag {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = a9
	k = a8
	c = af
	goto c
t:
	aU = m.G5
	if l2 == aU {
		goto E
	}
	P = 24
	if l2 == 0 {
		j = P
		goto a
	}
	aV = m.G1
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+34336)
	a = m.M
	j = P
	goto a
E:
	aY = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[17])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if R == 0 {
		goto F
	}
	a0 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, A, Q)
	a = m.M
	e = a0
G:
	S = 25
	if e == 0 {
		j = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
H:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a3, f+8, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto h
	}
	B = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		X = B
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto h
	}
	X = W
I:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		j = S
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G20
	if Z == a4 {
		goto J
	}
	a5 = m.G21
	if Z != a5 {
		goto K
	}
J:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa <= 1073741823 {
		goto L
	}
	q = 0
	k = 0
	c = d
	goto c
F:
	a1 = m.Env.PyObject_GetAttr(m, A, Q)
	a = m.M
	e = a1
	goto G
o:
	if 1073741823 < C {
		q = s
		k = t
		c = u
		goto c
	}
	ae = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		q = s
		k = t
		c = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = s
	k = t
	c = u
	goto c
K:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ad == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = a7
	s = -1
	t = ad
	u = n
	goto o
L:
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = 0
	C = ab
	s = ac
	t = ac
	u = d
	goto o
D:
	g = 30
	h = af
	goto b
p:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		aM = p
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = bl
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = aM
	goto j
e:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		z = ar
		goto d
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	z = at
	goto d
w:
	an = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if an != 0 {
		au = an
		I = l
		goto y
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto e
	}
	bd = m.G22
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn958(m, ao, be)
	a = m.M
	if bf != 0 {
		goto N
	}
	g = 25
	h = c
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
	H = G
	goto l
x:
	if aj <= l {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		H = F
		goto l
	}
	am = al
	G = F
	goto k
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
A:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
O:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
P:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	r = K
	aC = 1
	o = L
	aD = f + 8
	goto B
C:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if x == 0 {
		p = w
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		p = w
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = bj
s:
	bk = m.G5
	if p == bk {
		l = I
		goto v
	}
	goto p
	goto p
}
func Fn1541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, K, aB, q, L, w, N, x, O, y, aC, aD, z, P, A int32
	var Q, r, aE, aF, aG, B, aH, aI, R, C, D, S, aJ, T, U, E int32
	var g, h, aK, aL, aM, aN, V, W, F, i, aO, G, aP, n, X, Y int32
	var aQ, aR, aS, Z, e, aT, aa, aU, ab, aV, aW, c, ac, ad, d, ae int32
	var af, ag, ah, ai, aj, aX, aY, aZ, a0, j, ak, al, am, an, ao, H int32
	var I, ap, J, aq, k, l, ar, as, f, s, at, au, o, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, p int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 106824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30434
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	az = m.G1
	Fn1370(m, az+106799, 345, az+2819)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 106824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+123345, b+32)
	a = m.M
	goto b
w:
	o = g + 2
	goto a
x:
	o = g + 3
	goto a
e:
	W = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aO, G, aP)
	a = m.M
	if n == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
	e = n
k:
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto z
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	c = aV
A:
	if c != 0 {
		goto B
	}
	H = 0
	I = e
l:
	Fn1339(m, I)
	a = m.M
	Fn1339(m, H)
	a = m.M
	ap = m.G1
	Fn1370(m, ap+106799, 346, ap+2819)
	a = m.M
	J = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == J {
		f = J
		goto g
	}
	k = J
	l = aq
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		f = k
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		f = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		p = f
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		p = f
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = f
	goto d
m:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	S = R
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		o = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto D
	}
	E = T
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
E:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK == 0 {
		o = g
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL != 0 {
		goto F
	}
	o = g + 1
	goto a
t:
	B = 0
	aH = m.G1
	aI = Fn1495(m, l3, L, b+56, B, b+72, l2, q, aH+106824, B)
	a = m.M
	if aI < B {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aC = m.G1
	aD = Fn1495(m, l3, L, b+56, y, b+72, l2, q, aC+106824, y)
	a = m.M
	if aD < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
F:
	aM = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aM == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aN == 0 {
		goto x
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto e
n:
	H = ao
	I = 0
	goto l
o:
	ao = 0
	goto n
y:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto K
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Y, aR)
	a = m.M
	if aS == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Z = Fn1373(m, G)
	a = m.M
	if Z == 0 {
		goto o
	}
	e = Z
	goto k
z:
	aW = m.Env.PyObject_GetAttr(m, e, aa)
	a = m.M
	c = aW
	goto A
B:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		ao = c
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ai == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto q
	}
	aX = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	j = aX
r:
	if j == 0 {
		H = c
		I = d
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		k = j
		l = i
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		k = j
		l = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = j
	l = i
	goto h
q:
	if ah == 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aY != 0 {
		aZ = Fn1523(m, c, d)
		a = m.M
		j = aZ
		goto r
	}
N:
	a0 = Fn1524(m, c, d)
	a = m.M
	j = a0
	goto r
}
func Fn1542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, K, aB, q, L, w, N, x, O, y, aC, aD, z, P, A int32
	var Q, r, aE, aF, aG, B, aH, aI, R, C, D, S, aJ, T, U, E int32
	var g, h, aK, aL, aM, aN, V, W, F, i, aO, G, aP, n, X, Y int32
	var aQ, aR, aS, Z, e, aT, aa, aU, ab, aV, aW, c, ac, ad, d, ae int32
	var af, ag, ah, ai, aj, aX, aY, aZ, a0, j, ak, al, am, an, ao, H int32
	var I, ap, J, aq, k, l, ar, as, f, s, at, au, o, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, p int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 106734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30434
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	az = m.G1
	Fn1370(m, az+106709, 348, az+2819)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 106734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+123345, b+32)
	a = m.M
	goto b
w:
	o = g + 2
	goto a
x:
	o = g + 3
	goto a
e:
	W = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aO, G, aP)
	a = m.M
	if n == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
	e = n
k:
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto z
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	c = aV
A:
	if c != 0 {
		goto B
	}
	H = 0
	I = e
l:
	Fn1339(m, I)
	a = m.M
	Fn1339(m, H)
	a = m.M
	ap = m.G1
	Fn1370(m, ap+106709, 349, ap+2819)
	a = m.M
	J = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == J {
		f = J
		goto g
	}
	k = J
	l = aq
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		f = k
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		f = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		p = f
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		p = f
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = f
	goto d
m:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	S = R
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		o = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto D
	}
	E = T
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
E:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK == 0 {
		o = g
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL != 0 {
		goto F
	}
	o = g + 1
	goto a
t:
	B = 0
	aH = m.G1
	aI = Fn1495(m, l3, L, b+56, B, b+72, l2, q, aH+106734, B)
	a = m.M
	if aI < B {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aC = m.G1
	aD = Fn1495(m, l3, L, b+56, y, b+72, l2, q, aC+106734, y)
	a = m.M
	if aD < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
F:
	aM = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aM == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aN == 0 {
		goto x
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto e
n:
	H = ao
	I = 0
	goto l
o:
	ao = 0
	goto n
y:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto K
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Y, aR)
	a = m.M
	if aS == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Z = Fn1373(m, G)
	a = m.M
	if Z == 0 {
		goto o
	}
	e = Z
	goto k
z:
	aW = m.Env.PyObject_GetAttr(m, e, aa)
	a = m.M
	c = aW
	goto A
B:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		ao = c
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ai == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto q
	}
	aX = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	j = aX
r:
	if j == 0 {
		H = c
		I = d
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		k = j
		l = i
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		k = j
		l = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = j
	l = i
	goto h
q:
	if ah == 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aY != 0 {
		aZ = Fn1523(m, c, d)
		a = m.M
		j = aZ
		goto r
	}
N:
	a0 = Fn1524(m, c, d)
	a = m.M
	j = a0
	goto r
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ax, b, ay, x, y, E, z, az, aA, g, r, aB, aC, aD, s int32
	var F, l, aE, G, aF, H, aG, t, aH, aI, aJ, I, J, aK, c, aL int32
	var aM, K, aN, A, aO, n, L, N, aP, aQ, aR, O, d, aS, P, aT int32
	var Q, aU, aV, e, u, R, aW, aX, j, h, S, T, U, V, aY, W int32
	var B, aZ, X, o, i, p, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, k, an, ao, ap, aq, ar, a0, v, C, as, at int32
	var f, w, au, av, aw, q int32
	var a1 int64
	_, _ = aD, aJ
	D = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ay = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == D {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 7337
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+123345, b)
	a = m.M
b:
	aw = m.G1
	Fn1370(m, aw+7310, 460, aw+2819)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
j:
	if c == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if aM&16 == 0 {
		goto t
	}
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if n == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		d = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	d = n
k:
	aS = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[27])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if Q == 0 {
		goto v
	}
	aU = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	e = aU
w:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto x
	}
	if 1073741823 < u {
		goto l
	}
	R = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G43
	if aW != aX {
		goto y
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
z:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
A:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aY = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[28])))
	if W == 0 {
		goto B
	}
	o = j
	i = W
	p = h
	Y = b + 56
	Z = 1
C:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
D:
	ab = m.Env.PyObject_Vectorcall(m, o, Y, Z, i)
	a = m.M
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
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if ab == 0 {
		goto a
	}
	ar = ab
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	v = ar
	C = a0
F:
	if 1073741823 < C {
		f = v
		goto d
	}
	as = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		f = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = f
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		q = f
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		q = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto c
G:
	aK = m.Env.PyObject_GetAttr(m, l, G)
	a = m.M
	c = aK
	goto j
H:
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
g:
	aE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[25])))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if H == 0 {
		goto G
	}
	aG = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l, G)
	a = m.M
	c = aG
	goto j
h:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	l = s
	goto g
i:
	z = 0
	az = m.G1
	aA = Fn1495(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, az+7337, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < z {
		goto H
	}
	if l2 != 0 {
		l = g
		goto g
	}
	if g != 0 {
		l = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 7337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+123345, b+32)
	a = m.M
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
s:
	at = m.G1
	Fn1370(m, at+7310, 461, at+2819)
	a = m.M
	f = 0
	goto d
a:
	aq = m.G1
	Fn1370(m, aq+7310, 463, aq+2819)
	a = m.M
	ar = 0
	goto E
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
e:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto a
	}
	ap = k
	goto p
K:
	k = e
	goto e
x:
	if 1073741823 < u {
		goto a
	}
	am = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ap = d
		goto p
	}
	goto a
B:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		k = j
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		k = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto e
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= 1073741823 {
		goto L
	}
	f = c
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto M
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, N, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	O = Fn1373(m, A)
	a = m.M
	if O == 0 {
		goto a
	}
	d = O
	goto k
v:
	aV = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	e = aV
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aZ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[28])))
	if X == B {
		goto K
	}
	o = e
	i = X
	p = B
	Y = b + 60
	Z = -2147483648
	goto C
L:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	v = c
	C = aj
	goto F
}
func Fn1613(m *base.Module) int32 {
	a := m.M
	var R, b, v, c, l, S, T, U, V, w, j, W, X, Y, Z, aa int32
	var x, k, ab, ac, ad, ae, y, g, af, ag, ah, ai, aj, z, h, ak int32
	var al, am, an, A, n, ao, ap, aq, ar, as, B, o, at, au, av, aw int32
	var ax, C, p, ay, az, aA, aB, aC, D, f, aD, aE, aF, s, aG, aH int32
	var aI, aJ, E, d, aK, aL, aM, aN, F, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, G, i, aW, aX, aY, aZ, a0, a1, a2, H, q, a3, a4, a5, a6 int32
	var a7, I, e, a8, a9, ba, bb, J, bc, bd, be, bf, bg, K, L, N int32
	var t, O, u, P, Q, r int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	R = m.G0
	b = R - 112
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		r = v
		goto b
	}
	l = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	w = Fn1634(m, b+60, b+64, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bi
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	x = Fn1634(m, b+56, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	y = Fn1634(m, b+52, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	bl = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bm
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	z = Fn1634(m, b+48, b+64, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	A = Fn1634(m, b+44, b+64, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	B = Fn1634(m, b+40, b+64, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	C = Fn1634(m, b+36, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))) = C
	if C == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	D = Fn1634(m, b+32, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	E = Fn1634(m, b+28, b+64, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	G = Fn1634(m, b+24, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	H = Fn1634(m, b+20, b+64, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	I = Fn1634(m, b+16, b+64, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	K = Fn1634(m, b+12, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))) = K
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		r = 0
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	t = 0
	if N == t {
		Q = t
		goto c
	}
	r = t
b:
	m.G0 = b + 112
	return r
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = Q
	goto b
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		r = v
		goto b
	}
	u = -1
	P = O + u
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		r = u
		goto b
	}
	Q = u
	goto c
}
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = m.G25
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+61832)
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
	aT = m.G29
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
	a7 = Fn2215(m, c)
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
	aL = Fn2198(m, l0, y, b+32)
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
	bk = m.G26
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+77896)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[96])))
	if a9 != ba {
		goto G
	}
	aj = Fn2212(m, c, l1, l2, l3)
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
	aZ = m.G14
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
	a5 = m.G14
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn2203(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[97])))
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
	s = Fn2185(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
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
	bh = Fn2204(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn2198(m, l0, l, b+60)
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
	Fn2199(m, au, ay, 0)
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
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+69744)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+49744)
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
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+114090, b)
	a = m.M
	x = n
	goto ad
F:
	Fn2199(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aE, b, w, aF, aG, D, aH, aI, aJ, E, aK, x, aL, q, F int32
	var G, aM, aN, aO, H, I, h, aP, J, aQ, K, aR, aS, c, L, N int32
	var O, aT, P, y, aU, Q, aV, aW, i, aX, R, aY, S, aZ, a0, d int32
	var T, U, a1, V, z, a2, W, a3, a4, f, a5, a6, A, B, X, Y int32
	var Z, aa, j, ab, g, ac, a7, a8, l, ad, r, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, u, as, at, au, av, n, k int32
	var o, aw, ax, s, t, ay, az, p, v, aA, aB, e, a9, aC, ba, aD int32
	C = 0
	aE = m.G0
	b = aE - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aD = C
	}
v:
	m.G0 = b + 32
	return aD
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = ba
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aC = m.G1
	Fn2373(m, aC+91538, e, aC+2299)
	a = m.M
	goto c
d:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if K == 0 {
		goto w
	}
	aR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = aR
x:
	if c != 0 {
		goto y
	}
	L = 0
	n = L
	k = h
	o = L
b:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		p = o
		goto e
	}
	s = n
	t = o
j:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		p = t
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = t
e:
	v = 122
	if p == 0 {
		e = v
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		e = v
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = v
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 122
	goto a
t:
	aG = m.G5
	if l2 == aG {
		goto A
	}
	D = 121
	if l2 == 0 {
		e = D
		goto a
	}
	aH = m.G1
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+78268)
	a = m.M
	e = D
	goto a
A:
	E = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aK, x, aL)
	a = m.M
	if q == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		h = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	h = q
	goto d
B:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto k
	}
	aM = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, G, aN)
	a = m.M
	if aO != 0 {
		goto C
	}
	e = 122
	goto a
k:
	H = Fn2376(m, x)
	a = m.M
	if H != 0 {
		h = H
		goto d
	}
	e = 122
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aS
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[101])))
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Q == 0 {
		goto E
	}
	aV = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, y, P)
	a = m.M
	i = aV
F:
	if i != 0 {
		goto G
	}
	s = c
	t = 0
	goto j
E:
	aW = m.Env.PyObject_GetAttr(m, y, P)
	a = m.M
	i = aW
	goto F
G:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[102])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto H
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	d = aZ
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 0
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	d = a0
	goto I
J:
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
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto K
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, V)
	a = m.M
	f = a3
L:
	if f == 0 {
		s = c
		t = d
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G43
	if a5 == a6 {
		goto M
	}
	j = c
	ab = b | 4
	g = 0
	ac = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
	if l == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
P:
	r = m.Env.PyObject_Vectorcall(m, j, ab, ac, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ao = 122
	if r == 0 {
		e = ao
		goto a
	}
	ap = Fn2879(m, l0, r, b+28)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if ap == 1 {
		goto Q
	}
	if ap != 0 {
		e = ao
		goto a
	}
	goto c
K:
	a4 = m.Env.PyObject_GetAttr(m, z, V)
	a = m.M
	f = a4
	goto L
M:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = A
	ab = b
	g = B
	ac = 3
	goto N
O:
	if g == 0 {
		n = j
		k = f
		o = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = j
		k = f
		o = d
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = j
		k = f
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = d
	goto b
Q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aE, b, w, aF, aG, D, aH, aI, aJ, E, aK, x, aL, q, F int32
	var G, aM, aN, aO, H, I, h, aP, J, aQ, K, aR, aS, c, L, N int32
	var O, aT, P, y, aU, Q, aV, aW, i, aX, R, aY, S, aZ, a0, d int32
	var T, U, a1, V, z, a2, W, a3, a4, f, a5, a6, A, B, X, Y int32
	var Z, aa, j, ab, g, ac, a7, a8, l, ad, r, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, u, as, at, au, av, n, k int32
	var o, aw, ax, s, t, ay, az, p, v, aA, aB, e, a9, aC, ba, aD int32
	C = 0
	aE = m.G0
	b = aE - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aD = C
	}
v:
	m.G0 = b + 32
	return aD
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = ba
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aC = m.G1
	Fn2373(m, aC+115737, e, aC+2299)
	a = m.M
	goto c
d:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if K == 0 {
		goto w
	}
	aR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = aR
x:
	if c != 0 {
		goto y
	}
	L = 0
	n = L
	k = h
	o = L
b:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		p = o
		goto e
	}
	s = n
	t = o
j:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		p = t
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = t
e:
	v = 125
	if p == 0 {
		e = v
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		e = v
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = v
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 125
	goto a
t:
	aG = m.G5
	if l2 == aG {
		goto A
	}
	D = 124
	if l2 == 0 {
		e = D
		goto a
	}
	aH = m.G1
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+78268)
	a = m.M
	e = D
	goto a
A:
	E = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aK, x, aL)
	a = m.M
	if q == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		h = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	h = q
	goto d
B:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto k
	}
	aM = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, G, aN)
	a = m.M
	if aO != 0 {
		goto C
	}
	e = 125
	goto a
k:
	H = Fn2376(m, x)
	a = m.M
	if H != 0 {
		h = H
		goto d
	}
	e = 125
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aS
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[101])))
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Q == 0 {
		goto E
	}
	aV = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, y, P)
	a = m.M
	i = aV
F:
	if i != 0 {
		goto G
	}
	s = c
	t = 0
	goto j
E:
	aW = m.Env.PyObject_GetAttr(m, y, P)
	a = m.M
	i = aW
	goto F
G:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[105])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto H
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	d = aZ
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 0
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	d = a0
	goto I
J:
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
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto K
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, V)
	a = m.M
	f = a3
L:
	if f == 0 {
		s = c
		t = d
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G43
	if a5 == a6 {
		goto M
	}
	j = c
	ab = b | 4
	g = 0
	ac = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
	if l == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
P:
	r = m.Env.PyObject_Vectorcall(m, j, ab, ac, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ao = 125
	if r == 0 {
		e = ao
		goto a
	}
	ap = Fn2879(m, l0, r, b+28)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if ap == 1 {
		goto Q
	}
	if ap != 0 {
		e = ao
		goto a
	}
	goto c
K:
	a4 = m.Env.PyObject_GetAttr(m, z, V)
	a = m.M
	f = a4
	goto L
M:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = A
	ab = b
	g = B
	ac = 3
	goto N
O:
	if g == 0 {
		n = j
		k = f
		o = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = j
		k = f
		o = d
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = j
		k = f
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = d
	goto b
Q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aE, b, w, aF, aG, D, aH, aI, aJ, E, aK, x, aL, q, F int32
	var G, aM, aN, aO, H, I, h, aP, J, aQ, K, aR, aS, c, L, N int32
	var O, aT, P, y, aU, Q, aV, aW, i, aX, R, aY, S, aZ, a0, d int32
	var T, U, a1, V, z, a2, W, a3, a4, f, a5, a6, A, B, X, Y int32
	var Z, aa, j, ab, g, ac, a7, a8, l, ad, r, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, u, as, at, au, av, n, k int32
	var o, aw, ax, s, t, ay, az, p, v, aA, aB, e, a9, aC, ba, aD int32
	C = 0
	aE = m.G0
	b = aE - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aD = C
	}
v:
	m.G0 = b + 32
	return aD
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = ba
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aC = m.G1
	Fn2373(m, aC+45672, e, aC+2299)
	a = m.M
	goto c
d:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if K == 0 {
		goto w
	}
	aR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = aR
x:
	if c != 0 {
		goto y
	}
	L = 0
	n = L
	k = h
	o = L
b:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		p = o
		goto e
	}
	s = n
	t = o
j:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		p = t
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = t
e:
	v = 134
	if p == 0 {
		e = v
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		e = v
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = v
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 134
	goto a
t:
	aG = m.G5
	if l2 == aG {
		goto A
	}
	D = 133
	if l2 == 0 {
		e = D
		goto a
	}
	aH = m.G1
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+78268)
	a = m.M
	e = D
	goto a
A:
	E = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aK, x, aL)
	a = m.M
	if q == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		h = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	h = q
	goto d
B:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto k
	}
	aM = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, G, aN)
	a = m.M
	if aO != 0 {
		goto C
	}
	e = 134
	goto a
k:
	H = Fn2376(m, x)
	a = m.M
	if H != 0 {
		h = H
		goto d
	}
	e = 134
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aS
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[101])))
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Q == 0 {
		goto E
	}
	aV = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, y, P)
	a = m.M
	i = aV
F:
	if i != 0 {
		goto G
	}
	s = c
	t = 0
	goto j
E:
	aW = m.Env.PyObject_GetAttr(m, y, P)
	a = m.M
	i = aW
	goto F
G:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[106])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto H
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	d = aZ
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 0
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	d = a0
	goto I
J:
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
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto K
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, V)
	a = m.M
	f = a3
L:
	if f == 0 {
		s = c
		t = d
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G43
	if a5 == a6 {
		goto M
	}
	j = c
	ab = b | 4
	g = 0
	ac = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	a8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
	if l == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
P:
	r = m.Env.PyObject_Vectorcall(m, j, ab, ac, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ao = 134
	if r == 0 {
		e = ao
		goto a
	}
	ap = Fn2879(m, l0, r, b+28)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if ap == 1 {
		goto Q
	}
	if ap != 0 {
		e = ao
		goto a
	}
	goto c
K:
	a4 = m.Env.PyObject_GetAttr(m, z, V)
	a = m.M
	f = a4
	goto L
M:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = A
	ab = b
	g = B
	ac = 3
	goto N
O:
	if g == 0 {
		n = j
		k = f
		o = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = j
		k = f
		o = d
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = j
		k = f
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = d
	goto b
Q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aE, b, w, aF, aG, D, aH, aI, aJ, E, aK, x, aL, q, F int32
	var G, aM, aN, aO, H, I, h, aP, J, aQ, K, aR, aS, c, L, N int32
	var O, aT, P, y, aU, Q, aV, aW, i, aX, R, aY, S, aZ, a0, d int32
	var T, U, a1, V, z, a2, W, a3, a4, f, a5, a6, A, B, X, Y int32
	var Z, aa, j, ab, g, ac, a7, a8, l, ad, r, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, u, as, at, au, av, n, k int32
	var o, aw, ax, s, t, ay, az, p, v, aA, aB, e, a9, aC, ba, aD int32
	C = 0
	aE = m.G0
	b = aE - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aD = C
	}
v:
	m.G0 = b + 32
	return aD
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = ba
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aC = m.G1
	Fn2373(m, aC+115552, e, aC+2299)
	a = m.M
	goto c
d:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if K == 0 {
		goto w
	}
	aR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = aR
x:
	if c != 0 {
		goto y
	}
	L = 0
	n = L
	k = h
	o = L
b:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		p = o
		goto e
	}
	s = n
	t = o
j:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		p = t
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = t
e:
	v = 137
	if p == 0 {
		e = v
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		e = v
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = v
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 137
	goto a
t:
	aG = m.G5
	if l2 == aG {
		goto A
	}
	D = 136
	if l2 == 0 {
		e = D
		goto a
	}
	aH = m.G1
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+78268)
	a = m.M
	e = D
	goto a
A:
	E = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aK, x, aL)
	a = m.M
	if q == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		h = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	h = q
	goto d
B:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto k
	}
	aM = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, G, aN)
	a = m.M
	if aO != 0 {
		goto C
	}
	e = 137
	goto a
k:
	H = Fn2376(m, x)
	a = m.M
	if H != 0 {
		h = H
		goto d
	}
	e = 137
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aS
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[101])))
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Q == 0 {
		goto E
	}
	aV = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, y, P)
	a = m.M
	i = aV
F:
	if i != 0 {
		goto G
	}
	s = c
	t = 0
	goto j
E:
	aW = m.Env.PyObject_GetAttr(m, y, P)
	a = m.M
	i = aW
	goto F
G:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[107])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto H
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	d = aZ
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 0
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	d = a0
	goto I
J:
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
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto K
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, V)
	a = m.M
	f = a3
L:
	if f == 0 {
		s = c
		t = d
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G43
	if a5 == a6 {
		goto M
	}
	j = c
	ab = b | 4
	g = 0
	ac = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	a8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
	if l == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
P:
	r = m.Env.PyObject_Vectorcall(m, j, ab, ac, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ao = 137
	if r == 0 {
		e = ao
		goto a
	}
	ap = Fn2879(m, l0, r, b+28)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if ap == 1 {
		goto Q
	}
	if ap != 0 {
		e = ao
		goto a
	}
	goto c
K:
	a4 = m.Env.PyObject_GetAttr(m, z, V)
	a = m.M
	f = a4
	goto L
M:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = A
	ab = b
	g = B
	ac = 3
	goto N
O:
	if g == 0 {
		n = j
		k = f
		o = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = j
		k = f
		o = d
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = j
		k = f
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = d
	goto b
Q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aE, b, w, aF, aG, D, aH, aI, aJ, E, aK, x, aL, q, F int32
	var G, aM, aN, aO, H, I, h, aP, J, aQ, K, aR, aS, c, L, N int32
	var O, aT, P, y, aU, Q, aV, aW, i, aX, R, aY, S, aZ, a0, d int32
	var T, U, a1, V, z, a2, W, a3, a4, f, a5, a6, A, B, X, Y int32
	var Z, aa, j, ab, g, ac, a7, a8, l, ad, r, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, u, as, at, au, av, n, k int32
	var o, aw, ax, s, t, ay, az, p, v, aA, aB, e, a9, aC, ba, aD int32
	C = 0
	aE = m.G0
	b = aE - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aD = C
	}
v:
	m.G0 = b + 32
	return aD
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = ba
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aC = m.G1
	Fn2373(m, aC+70611, e, aC+2299)
	a = m.M
	goto c
d:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if K == 0 {
		goto w
	}
	aR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = aR
x:
	if c != 0 {
		goto y
	}
	L = 0
	n = L
	k = h
	o = L
b:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		p = o
		goto e
	}
	s = n
	t = o
j:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		p = t
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = t
e:
	v = 146
	if p == 0 {
		e = v
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		e = v
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = v
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 146
	goto a
t:
	aG = m.G5
	if l2 == aG {
		goto A
	}
	D = 145
	if l2 == 0 {
		e = D
		goto a
	}
	aH = m.G1
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+78268)
	a = m.M
	e = D
	goto a
A:
	E = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aK, x, aL)
	a = m.M
	if q == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		h = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	h = q
	goto d
B:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto k
	}
	aM = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, G, aN)
	a = m.M
	if aO != 0 {
		goto C
	}
	e = 146
	goto a
k:
	H = Fn2376(m, x)
	a = m.M
	if H != 0 {
		h = H
		goto d
	}
	e = 146
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aS
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[101])))
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Q == 0 {
		goto E
	}
	aV = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, y, P)
	a = m.M
	i = aV
F:
	if i != 0 {
		goto G
	}
	s = c
	t = 0
	goto j
E:
	aW = m.Env.PyObject_GetAttr(m, y, P)
	a = m.M
	i = aW
	goto F
G:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[108])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto H
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	d = aZ
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 0
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	d = a0
	goto I
J:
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
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto K
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, V)
	a = m.M
	f = a3
L:
	if f == 0 {
		s = c
		t = d
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G43
	if a5 == a6 {
		goto M
	}
	j = c
	ab = b | 4
	g = 0
	ac = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	a8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
	if l == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
P:
	r = m.Env.PyObject_Vectorcall(m, j, ab, ac, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ao = 146
	if r == 0 {
		e = ao
		goto a
	}
	ap = Fn2879(m, l0, r, b+28)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if ap == 1 {
		goto Q
	}
	if ap != 0 {
		e = ao
		goto a
	}
	goto c
K:
	a4 = m.Env.PyObject_GetAttr(m, z, V)
	a = m.M
	f = a4
	goto L
M:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = A
	ab = b
	g = B
	ac = 3
	goto N
O:
	if g == 0 {
		n = j
		k = f
		o = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = j
		k = f
		o = d
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = j
		k = f
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = d
	goto b
Q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aH, b, z, aI, aJ, G, aK, aL, aM, H, aN, A, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, B, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, C, a5, Z, a6, a7, f, a8, a9, D, E, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	F = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = F
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+28607, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 157
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 157
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 156
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 157
	goto a
k:
	K = Fn2376(m, A)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 157
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[101])))
	B = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 158
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[109])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 158
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	C = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, C, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 158
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, C, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[104])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 157
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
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
	j = D
	ae = b
	g = E
	af = 3
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn2912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aE, b, w, aF, aG, D, aH, aI, aJ, E, aK, x, aL, q, F int32
	var G, aM, aN, aO, H, I, h, aP, J, aQ, K, aR, aS, c, L, N int32
	var O, aT, P, y, aU, Q, aV, aW, i, aX, R, aY, S, aZ, a0, d int32
	var T, U, a1, V, z, a2, W, a3, a4, f, a5, a6, A, B, X, Y int32
	var Z, aa, j, ab, g, ac, a7, a8, l, ad, r, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, u, as, at, au, av, n, k int32
	var o, aw, ax, s, t, ay, az, p, v, aA, aB, e, a9, aC, ba, aD int32
	C = 0
	aE = m.G0
	b = aE - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aD = C
	}
v:
	m.G0 = b + 32
	return aD
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = ba
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aC = m.G1
	Fn2373(m, aC+71901, e, aC+2299)
	a = m.M
	goto c
d:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if K == 0 {
		goto w
	}
	aR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = aR
x:
	if c != 0 {
		goto y
	}
	L = 0
	n = L
	k = h
	o = L
b:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		p = o
		goto e
	}
	s = n
	t = o
j:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		p = t
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = t
e:
	v = 162
	if p == 0 {
		e = v
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		e = v
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = v
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 162
	goto a
t:
	aG = m.G5
	if l2 == aG {
		goto A
	}
	D = 161
	if l2 == 0 {
		e = D
		goto a
	}
	aH = m.G1
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+78268)
	a = m.M
	e = D
	goto a
A:
	E = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aK, x, aL)
	a = m.M
	if q == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		h = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	h = q
	goto d
B:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto k
	}
	aM = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, G, aN)
	a = m.M
	if aO != 0 {
		goto C
	}
	e = 162
	goto a
k:
	H = Fn2376(m, x)
	a = m.M
	if H != 0 {
		h = H
		goto d
	}
	e = 162
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aS = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aS
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[101])))
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Q == 0 {
		goto E
	}
	aV = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, y, P)
	a = m.M
	i = aV
F:
	if i != 0 {
		goto G
	}
	s = c
	t = 0
	goto j
E:
	aW = m.Env.PyObject_GetAttr(m, y, P)
	a = m.M
	i = aW
	goto F
G:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[110])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto H
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	d = aZ
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 0
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	d = a0
	goto I
J:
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
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[103])))
	z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto K
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, z, V)
	a = m.M
	f = a3
L:
	if f == 0 {
		s = c
		t = d
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G43
	if a5 == a6 {
		goto M
	}
	j = c
	ab = b | 4
	g = 0
	ac = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
	if l == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
P:
	r = m.Env.PyObject_Vectorcall(m, j, ab, ac, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ao = 162
	if r == 0 {
		e = ao
		goto a
	}
	ap = Fn2879(m, l0, r, b+28)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if ap == 1 {
		goto Q
	}
	if ap != 0 {
		e = ao
		goto a
	}
	goto c
K:
	a4 = m.Env.PyObject_GetAttr(m, z, V)
	a = m.M
	f = a4
	goto L
M:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	j = A
	ab = b
	g = B
	ac = 3
	goto N
O:
	if g == 0 {
		n = j
		k = f
		o = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = j
		k = f
		o = d
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = j
		k = f
		o = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = d
	goto b
Q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+83924, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 676
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 676
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 675
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 676
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 676
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 677
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[112])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 677
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 677
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 676
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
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
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+35805, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 692
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 692
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 691
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 692
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 692
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 693
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[114])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 693
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 693
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 692
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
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
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+48414, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 697
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 697
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 696
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 697
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 697
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 698
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[115])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 698
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 698
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 697
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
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
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+80340, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 713
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 713
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 712
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 713
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 713
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 714
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[116])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 714
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 714
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 713
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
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
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+15149, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 735
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 735
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 734
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 735
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 735
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 736
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[117])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 736
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 736
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 735
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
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
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+58437, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 740
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 740
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 739
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 740
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 740
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 741
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[118])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 741
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 741
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 740
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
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
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+19849, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 762
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 762
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 761
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 762
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 762
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 763
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[119])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 763
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 763
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 762
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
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
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aH, b, F, aI, aJ, G, aK, aL, aM, H, aN, z, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, A, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, B, a5, Z, a6, a7, f, a8, a9, C, D, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	E = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = E
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+38430, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 824
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 824
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 823
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 824
	goto a
k:
	K = Fn2376(m, z)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 824
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 825
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[120])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 825
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, B, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 825
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, B, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 824
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
T:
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
	j = C
	ae = b
	g = D
	af = 2
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aH, b, z, aI, aJ, G, aK, aL, aM, H, aN, A, aO, s, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, t, P int32
	var Q, R, aW, S, B, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, C, a5, Z, a6, a7, f, a8, a9, D, E, aa int32
	var ab, ac, ad, j, ae, g, af, ba, bb, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, ay, n int32
	var k, o, p, az, aA, v, w, x, aB, aC, q, r, aD, aE, e, bc int32
	var aF, bd, aG int32
	F = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aG = F
	}
v:
	m.G0 = b + 32
	return aG
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bd
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+26762, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	t = 1026
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
b:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if n == 0 {
		q = o
		r = p
		goto e
	}
	v = n
	w = o
	x = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = w
		r = x
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = w
		r = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
e:
	if r == 0 {
		e = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		e = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
u:
	if l2 != 0 {
		goto z
	}
	e = 1026
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 1025
	if l2 == 0 {
		e = G
		goto a
	}
	aK = m.G1
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+78268)
	a = m.M
	e = G
	goto a
A:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if s == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = s
	goto d
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto k
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, J, aQ)
	a = m.M
	if aR != 0 {
		goto C
	}
	e = 1026
	goto a
k:
	K = Fn2376(m, A)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 1026
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
z:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aV
	goto x
y:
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
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	B = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto E
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	i = aY
F:
	if i != 0 {
		goto G
	}
	v = c
	w = 1027
	x = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[121])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto H
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a2
I:
	if d != 0 {
		goto J
	}
	n = c
	k = i
	o = 1027
	p = 0
	goto b
H:
	a3 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[103])))
	C = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto K
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, C, Y)
	a = m.M
	f = a6
L:
	if f != 0 {
		goto M
	}
	v = c
	w = 1027
	x = d
	goto j
K:
	a7 = m.Env.PyObject_GetAttr(m, C, Y)
	a = m.M
	f = a7
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G43
	if a8 == a9 {
		goto N
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[104])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	u = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
	a = m.M
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ar = 1026
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if as == 1 {
		goto R
	}
	if as != 0 {
		e = ar
		goto a
	}
	goto c
N:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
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
	j = D
	ae = b
	g = E
	af = 3
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = t
	p = d
	goto b
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, av, b, aw, u, v, C, ax, ay, g, q, az, aA, aB, r, D int32
	var e, E, aC, w, aD, k, F, s, aE, aF, aG, G, H, I, aH, aI int32
	var aJ, J, c, aK, K, aL, L, aM, aN, h, x, N, O, P, i, aO int32
	var Q, aP, R, aQ, aR, d, S, T, aS, aT, l, U, y, V, W, X int32
	var aU, aV, z, A, Y, Z, aa, ab, n, ac, j, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, f, an, ao, ap, aq, ar, o, t, as, at, au int32
	var p int32
	var aW int64
	_, _ = aB, aG
	B = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	aw = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == B {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 30089
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 123923
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+123345, b)
	a = m.M
b:
	au = m.G1
	Fn3995(m, au+29785, 379, au+2329)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		p = o
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		p = o
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = o
	goto c
a:
	ar = m.G1
	Fn3995(m, ar+29785, 385, ar+2329)
	a = m.M
	o = 0
	goto k
e:
	aK = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[125])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if L == 0 {
		goto t
	}
	aM = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, K)
	a = m.M
	h = aM
u:
	x = 0
	if h == x {
		f = x
		goto d
	}
	N = m.Env.PyObject_Size(m, h)
	a = m.M
	if N != -1 {
		goto v
	}
	f = h
d:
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
	if f == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
w:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto x
	}
	aH = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, I, aI)
	a = m.M
	if aJ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	J = Fn3998(m, w)
	a = m.M
	if J == 0 {
		goto a
	}
	c = J
	goto e
y:
	if g == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[123])))
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aC, w, aD)
	a = m.M
	if k == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	c = k
	goto e
i:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	e = r
	goto f
j:
	ax = m.G1
	ay = Fn4207(m, l3, l1+l2<<2, b+64, b+60, l2, u, ax+30089)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay < 0 {
		goto y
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 30089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+123345, b+32)
	a = m.M
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
t:
	aN = m.Env.PyObject_GetAttr(m, e, K)
	a = m.M
	h = aN
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	i = m.Env.PyLong_FromSsize_t(m, N)
	a = m.M
	if i == 0 {
		f = x
		goto d
	}
	aO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[126])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if R == 0 {
		goto B
	}
	aQ = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	d = aQ
C:
	if d != 0 {
		goto D
	}
	f = i
	goto d
B:
	aR = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	d = aR
	goto C
D:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
E:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, aT, b+64, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto g
	}
	y = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		W = y
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto g
	}
	W = V
F:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if l == 0 {
		f = i
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G43
	if aU == aV {
		goto G
	}
	n = c
	ac = b + 68
	j = 0
	ad = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ae = Fn3987(m, n, ac, ad)
	a = m.M
	if j == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if ae != 0 {
		o = ae
		goto k
	}
	goto a
G:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = z
	ac = b + 64
	j = A
	ad = 3
	goto H
}
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, aj, c, ak, al, am, v, an, ao, ap, g, w, x, aq, ar, b int32
	var y, z, A, as, p, at, au, av, aw, ax, ay, B, C, az, D, E int32
	var F, G, aA, aB, aC, aD, H, aE, aF, j, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, f, aT, q, aU, aV, aW, aX, aY, r int32
	var I, J, aZ, a0, a1, a2, a3, a4, s, K, L, d, a5, N, a6, a7 int32
	var a8, a9, ba, bb, O, P, bc, Q, R, h, S, T, bd, U, be, V int32
	var W, bf, bg, k, X, Y, l, n, e, Z, aa, t, ab, ac, ad, ae int32
	var bh, o, af, ag, i, bi, ah, bj, ai int32
	_, _ = aS, aY
	u = 0
	aj = m.G0
	c = aj - 32
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch al {
	case 0:
		goto r
	case 1:
		goto s
	default:
		ai = u
	}
t:
	m.G0 = c + 32
	return ai
i:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = bj
	goto t
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5356(m, l0)
	a = m.M
	goto i
b:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bi == 0 {
		goto c
	}
	ah = m.G1
	Fn5451(m)
	a = m.M
	Fn5345(m, ah+97798, i, ah+2023)
	a = m.M
	goto c
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		goto c
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae + 1
	goto c
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	if e == 1 {
		goto u
	}
	if e != 0 {
		i = A
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
e:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
h:
	a5 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[129])))
	if N != a6 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a7 == 0 {
		goto w
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+3639)
	a = m.M
	h = -1
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		e = h
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		l = d
		n = h
		goto e
	}
	e = h
	goto a
f:
	if f != 0 {
		goto x
	}
	Fn5455(m, b)
	a = m.M
	e = -1
	goto a
s:
	if l2 != 0 {
		goto d
	}
	i = 35
	goto b
r:
	am = m.G5
	if l2 == am {
		goto y
	}
	v = 29
	if l2 == 0 {
		i = v
		goto b
	}
	an = m.G1
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+78268)
	a = m.M
	i = v
	goto b
y:
	g = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
z:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	b = m.Env.PyObject_VectorcallMethod(m, ar, c+20, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto l
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	A = 35
	if b == 0 {
		i = A
		goto b
	}
	as = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[129])))
	if p != at {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if au == 0 {
		goto B
	}
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+3639)
	a = m.M
	e = -1
	goto a
A:
	F = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if F == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto m
	}
	aA = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	f = aA
	goto f
B:
	ay = m.G5
	B = Fn5361(m, b, ay, c+28)
	a = m.M
	if B != 1 {
		e = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
C:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(az)+40))
	if D == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = 1
	goto a
m:
	aB = m.G64
	if p != aB {
		goto o
	}
	aC = m.Env.PyGen_GetCode(m, b)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+25)))
	if aD&1 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= H {
		d = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	d = b
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[130])))
	j = m.Env.PyObject_VectorcallMethod(m, aF, c+20, int32(-2147483647), int32(0))
	a = m.M
	if j != 0 {
		f = j
		goto f
	}
	aG = m.G4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_ExceptionMatches(m, aH)
	a = m.M
	if aI == 0 {
		f = j
		goto f
	}
	aJ = m.G1
	aK = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[130])))
	aM = m.Env.PyObject_HasAttr(m, b, aL)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, aK)
	a = m.M
	if aM != 0 {
		f = j
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	aP = m.G1
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, aP+50827, c+16)
	a = m.M
	e = -1
	goto a
x:
	aT = m.Env.PyIter_Check(m, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aT != 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	aV = m.G1
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, aV+123655, c)
	a = m.M
	r = -1
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		e = r
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J == 0 {
		l = f
		n = r
		goto e
	}
	e = r
	goto a
D:
	aZ = m.G65
	a0 = m.G1
	if q == aZ {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[129])))
	if q != a1 {
		d = f
		goto h
	}
E:
	a2 = m.G1
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+78395)
	a = m.M
	s = -1
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		e = s
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		l = f
		n = s
		goto e
	}
	e = s
	goto a
v:
	bd = *(*int32)(unsafe.Add(a, uint32(N)+112))
	U = m.T0[bd].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	if U == 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(be)+40))
	if V == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if W == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
w:
	bb = m.G5
	O = Fn5361(m, d, bb, c+28)
	a = m.M
	if O != 1 {
		h = O
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
G:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bc)+40))
	if Q == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	h = 1
	goto k
F:
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bg = Fn5376(m, bf, c+28)
	a = m.M
	if bg != 0 {
		goto H
	}
	k = 0
I:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		e = k
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto e
H:
	k = -1
	goto I
}
func Fn5664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aE, b, C, N, D, E, O, F, P, G, Q, aF, aG, R, e int32
	var S, f, T, aH, U, aI, V, g, W, aJ, X, aK, Y, h, aL, H int32
	var aM, i, Z, I, J, aa, K, ab, j, ac, ad, aN, k, aO, ae, aP int32
	var L, c, aQ, af, ag, aR, aS, aT, l, n, o, aU, aV, p, q, ah int32
	var ai, r, aj, ak, s, al, am, t, an, ao, u, ap, aq, ar, v, aW int32
	var aX, aY, w, as, at, x, au, av, y, aw, ax, z, ay, az, A, aA int32
	var aB, aC, d int32
	var aD, aZ, a0, a1 int64
	_, _, _ = aQ, aT, aY
	B = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	C = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == B {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 17774
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 30434
	aQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	af = c + 6331
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 2 {
		goto x
	}
	ag = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, c+123345, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aC = m.G1
	Fn5495(m, aC+17755, 32, aC+1056)
	a = m.M
	d = 0
b:
	m.G0 = b + 128
	return d
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 17774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+123345, b+32)
	a = m.M
	goto d
c:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = Fn5666(m, aU, aV, n, l, o)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		d = p
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		d = p
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		d = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = p
	goto b
m:
	switch l2 + -2 {
	case 0:
		I = B
		goto r
	case 1:
		goto z
	default:
		goto u
	}
n:
	aF = m.G1
	aG = Fn5665(m, l3, l1+l2<<2, b+64, b+96, l2, D, aF+17774)
	a = m.M
	if aG < 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		f = R
		goto A
	}
	e = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	f = e
A:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		g = T
		goto C
	}
	aH = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < U {
		goto D
	}
	aI = m.G30
	*(*int32)(unsafe.Add(a, uint32(aI))) = U + 1
D:
	V = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	g = V
C:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		h = W
		goto E
	}
	aJ = m.G30
	X = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < X {
		goto F
	}
	aK = m.G30
	*(*int32)(unsafe.Add(a, uint32(aK))) = X + 1
F:
	Y = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	h = Y
E:
	if 1 < uint32(l2) {
		l = g
		n = f
		o = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aL == 0 {
		ar = l2
		goto q
	}
	H = l2 + 1
	if H == 2 {
		l = g
		n = f
		o = h
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if aM == 0 {
		ar = H
		goto q
	}
	l = g
	n = f
	o = h
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto o
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if I != 0 {
		ad = I
		goto L
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	ad = j
L:
	aN = m.G30
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	if k < 1073741824 {
		goto N
	}
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
s:
	L = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	l = L
	n = ad
	o = L
	goto c
z:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	I = i
	goto r
N:
	ae = m.G30
	*(*int32)(unsafe.Add(a, uint32(ae))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	if k == 1073741823 {
		goto s
	}
	aP = m.G30
	*(*int32)(unsafe.Add(a, uint32(aP))) = k + 2
	goto s
v:
	af = c + 7301
	goto w
x:
	ag = 2
	goto y
}
func Fn6953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6923(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+948980+g<<2)+1740))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, b, v, l, N, w, O, x, P, y, Q, z, R, A, S int32
	var B, aA, aB, C, T, D, U, E, V, F, W, G, X, n, aC, aD int32
	var aE, H, aF, aG, Y, I, Z, J, aH, aa, ab, K, c, d, aI, aJ int32
	var aK, aL, ac, e, f, g, h, i, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j, p, aM, aN, aO, q, an, ao, r, ap, aq, s, ar int32
	var as, t, at, au, u, av, aw, ax, k int32
	var ay, aP, aQ, aR int64
	_, _ = aE, aO
	L = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	v = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == L {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 4522
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+123345, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = m.G1
	Fn8628(m, ax+4472, 254, ax+775)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 4522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+123345, b+32)
	a = m.M
	goto c
w:
	j = d + 2
	goto a
x:
	j = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = Fn8793(m, l0, e, f, g, h, i)
	a = m.M
	if e == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		k = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = o
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = o
	goto e
s:
	Y = (1 - l2) & 3
	if Y == 0 {
		K = l2
		goto y
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
z:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		j = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto z
	}
	K = aa
y:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + K<<2
	d = K
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		j = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto B
	}
	j = d + 1
	goto a
t:
	H = 0
	aF = m.G1
	aG = Fn8746(m, l3, N, b+64, H, b+96, l2, l, aF+4522, H)
	a = m.M
	if aG < H {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = 0
	aA = m.G1
	aB = Fn8746(m, l3, N, b+64, B, b+96, l2, l, aA+4522, B)
	a = m.M
	if aB < B {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto r
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ac = d + 4
	if ac != 5 {
		c = c + 16
		d = ac
		goto A
	}
	goto b
	goto b
}
func Fn9907(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, av, b, y, aw, ax, ay, az, H, aA, I, aB, aC, d, aD, aE int32
	var aF, aG, J, K, L, N, O, z, A, aH, aI, aJ, aK, P, aL, Q int32
	var aM, aN, n, aO, R, aP, S, aQ, aR, e, aS, aT, aU, aV, T, U int32
	var V, W, X, aW, Y, aX, Z, aY, aZ, o, a0, aa, B, a1, ab, a2 int32
	var a3, c, C, D, a4, ac, ad, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, p, bg, q, E, ae, g, af, bh, bi, bj, ag, ah, ai, aj int32
	var ak, bk, f, F, bl, al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, r, bx, by, am, s, an, ao, ap, aq, G, t, u, ar, i, j int32
	var k, h, as, v, w, at, au, x int32
	l = 0
	av = m.G0
	b = av - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	y = 65
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[139])))
	ay = m.Env.PyObject_HasAttrWithError(m, l0, ax)
	a = m.M
	switch ay + 1 {
	case 0:
		i = y
		j = l
		k = l
		h = l
		goto a
	case 1:
		goto q
	default:
	}
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[139])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if I == 0 {
		goto r
	}
	aB = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, H)
	a = m.M
	d = aB
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		G = y
		goto b
	}
	aD = m.G31
	if d == aD {
		goto g
	}
	aE = m.G30
	if d == aE {
		goto g
	}
	aF = m.G5
	if d != aF {
		goto t
	}
g:
	aG = m.G31
	L = base.B2i32(d == aG)
u:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if L != 0 {
		goto v
	}
q:
	z = 67
	A = 0
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[140])))
	aJ = m.Env.PyObject_HasAttrWithError(m, l0, aI)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = z
		j = A
		k = A
		h = A
		goto a
	case 1:
		goto i
	default:
	}
	aO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[140])))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if S == 0 {
		goto w
	}
	aQ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, R)
	a = m.M
	e = aQ
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e == 0 {
		G = z
		goto b
	}
	aS = m.G31
	if e == aS {
		goto j
	}
	aT = m.G30
	if e == aT {
		goto j
	}
	aU = m.G5
	if e != aU {
		goto y
	}
j:
	aV = m.G31
	V = base.B2i32(e == aV)
z:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if V == 0 {
		goto i
	}
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[140])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto A
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, l0, Y)
	a = m.M
	o = aY
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if o != 0 {
		f = o
		goto c
	}
	t = 68
	u = 0
d:
	ar = 0
	i = t
	j = u
	k = ar
	h = ar
a:
	Fn9845(m, j)
	a = m.M
	Fn9845(m, k)
	a = m.M
	as = m.G1
	Fn9856(m, as+79257, i, as+1961)
	a = m.M
	if h == 0 {
		x = l
		goto e
	}
	v = l
	w = h
C:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		x = v
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		x = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = v
e:
	m.G0 = b + 16
	return x
b:
	t = G
	u = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = m.G17
	if F != bl {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
F:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[141])))
	am = Fn9898(m, b+12, by)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am != 0 {
		goto G
	}
	an = 72
	ao = s
H:
	i = an
	j = ao
	k = 0
	h = f
	goto a
i:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[140])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto I
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, B, aa)
	a = m.M
	c = a2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	C = 71
	if c == 0 {
		G = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G17
	if D != a4 {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac <= 1073741823 {
		goto L
	}
	g = c
f:
	af = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = Fn9909(m, b, 3, bj+19, ag<<25>>31+int32(uint32(ag)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	if ah != 0 {
		goto M
	}
	ai = 0
	i = C
	j = ai
	k = g
	h = ai
	goto a
v:
	aK = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[139])))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if Q == 0 {
		goto N
	}
	aM = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, P)
	a = m.M
	n = aM
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if n != 0 {
		f = n
		goto c
	}
	t = 66
	u = 0
	goto d
r:
	aC = m.Env.PyObject_GetAttr(m, l0, H)
	a = m.M
	d = aC
	goto s
t:
	J = 0
	K = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if J <= K {
		L = K
		goto u
	}
	i = y
	j = d
	k = J
	h = 0
	goto a
N:
	aN = m.Env.PyObject_GetAttr(m, l0, P)
	a = m.M
	n = aN
	goto O
w:
	aR = m.Env.PyObject_GetAttr(m, l0, R)
	a = m.M
	e = aR
	goto x
y:
	T = 0
	U = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if T <= U {
		V = U
		goto z
	}
	i = z
	j = e
	k = T
	h = 0
	goto a
A:
	aZ = m.Env.PyObject_GetAttr(m, l0, Y)
	a = m.M
	o = aZ
	goto B
I:
	a3 = m.Env.PyObject_GetAttr(m, B, aa)
	a = m.M
	c = a3
	goto J
l:
	if 1073741823 < E {
		g = q
		goto f
	}
	ae = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		g = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = q
	goto f
K:
	a5 = m.G36
	if D != a5 {
		goto P
	}
	a6 = m.G36
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = a8
m:
	if p == 0 {
		t = C
		u = c
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	E = bg
	goto l
L:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	q = c
	E = ad
	goto l
P:
	a9 = m.G35
	if D == a9 {
		ba = m.G35
		bb = *(*int32)(unsafe.Add(a, uint32(ba)+44))
		bc = m.T0[bb].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = bc
		goto m
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[144])))
	bf = m.Env.PyObject_Format(m, c, be)
	a = m.M
	p = bf
	goto m
M:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = bk
	goto c
G:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	v = am
	w = f
	goto C
D:
	bm = m.G36
	if F != bm {
		goto Q
	}
	bn = m.G36
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+44))
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	r = bp
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if r != 0 {
		goto F
	}
	an = 72
	ao = 0
	goto H
Q:
	bq = m.G35
	if F == bq {
		br = m.G35
		bs = *(*int32)(unsafe.Add(a, uint32(br)+44))
		bt = m.T0[bs].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		r = bt
		goto p
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[144])))
	bw = m.Env.PyObject_Format(m, f, bv)
	a = m.M
	r = bw
	goto p
}
func Fn10250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, D, aw, v, w, E, x, F, ax, ay, G, az, i, H, y int32
	var aA, j, aB, aC, aD, k, I, J, l, K, z, A, L, aE, n, N int32
	var e, aF, O, o, aG, P, aH, f, aI, Q, R, S, aJ, aK, aL, p int32
	var T, U, V, aM, W, X, d, aN, aO, aP, Y, Z, aa, q, B, aQ int32
	var aR, aS, ab, ac, aT, aU, c, ad, ae, af, ag, aV, aW, r, ah, C int32
	var ai, aj, ak, al, am, an, ao, ap, s, aq, g, t, ar, as, u, at int32
	var au, h int32
	var aX int64
	_, _, _ = aD, aI, aL
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 103078
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	Q = f + 6331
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
	S = f + 30434
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, f+123345, b)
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
	Fn10022(m, V+102430, 458, V+1738)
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
	s = 459
f:
	aq = m.G1
	Fn10022(m, aq+102430, s, aq+1738)
	a = m.M
	g = X
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		h = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		h = g
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = g
	goto b
A:
	aM = m.Env.PyObject_SetAttr(m, o, O, e)
	a = m.M
	W = aM
	goto l
c:
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[148])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if P == 0 {
		goto A
	}
	aH = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, o, O, e)
	a = m.M
	W = aH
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
	ax = m.G1
	ay = Fn10194(m, l3, l1+l2<<2, b+64, b+56, l2, v, ax+103078)
	a = m.M
	if ay < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G != 0 {
		y = G
		goto C
	}
	az = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[147])))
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
		e = y
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA != 0 {
		e = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, j+123345, b+32)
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
		e = z
		goto c
	}
	aE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[147])))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	e = n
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
	Q = f + 7301
	goto u
v:
	R = 1
	goto w
x:
	S = f + 123923
	goto y
z:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		aN = m.G1
		aO = m.G6
		aP = *(*int32)(unsafe.Add(a, uint32(aO)))
		m.Env.PyErr_SetString(m, aP, aN+54851)
		a = m.M
		s = 460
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
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150])))
	if B != aQ {
		goto K
	}
	ab = 24
L:
	ac = *(*int32)(unsafe.Add(a, uint32(q+ab)))
	if ac == 0 {
		goto o
	}
	aT = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Z, -2147483646, 0)
	a = m.M
	c = aT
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
	af = 460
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto h
	}
	C = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		aj = C
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai
O:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if r == 0 {
		s = af
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		g = an
		goto m
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	g = ap
	goto m
o:
	aU = m.Env.PyObject_VectorcallDict(m, q, Z, int32(-2147483646), int32(0))
	a = m.M
	c = aU
	goto M
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aR&8 == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ab = aS
	goto L
}
func Fn10365(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, g, T, U, V, W, X, Y, x, h, Z, aa, ab int32
	var ac, ad, ae, y, o, af, ag, ah, ai, aj, z, p, ak, al, am, an int32
	var ao, A, i, ap, aq, ar, as, at, au, B, q, av, aw, ax, ay, az int32
	var C, j, aA, aB, aC, aD, aE, aF, D, k, aG, aH, aI, aJ, aK, aL int32
	var E, r, aM, aN, aO, aP, aQ, F, d, aR, aS, aT, aU, aV, aW, aX int32
	var G, l, aY, aZ, a0, a1, a2, a3, H, e, a4, a5, a6, a7, a8, a9 int32
	var ba, I, n, bb, bc, bd, be, bf, J, s, bg, bh, bi, bj, bk, K int32
	var f, bl, bm, bn, bo, bp, L, N, O, u, P, v, Q, R, t int32
	var bq, br, bs int64
	S = m.G0
	b = S - 96
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	g = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	x = Fn10374(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	y = Fn10374(m, b+56, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162]))) = y
	if y == 0 {
		goto a
	}
	o = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	z = Fn10374(m, b+52, b+64, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165]))) = z
	if z == 0 {
		goto a
	}
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	an = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	A = Fn10374(m, b+48, b+64, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	B = Fn10374(m, b+44, b+64, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172]))) = B
	if B == 0 {
		goto a
	}
	q = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	C = Fn10374(m, b+40, b+64, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	D = Fn10374(m, b+36, b+64, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	E = Fn10374(m, b+32, b+64, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183]))) = E
	if E == 0 {
		goto a
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	F = Fn10374(m, b+28, b+64, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	G = Fn10374(m, b+24, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	H = Fn10374(m, b+20, b+64, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	I = Fn10374(m, b+16, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(bq, int64(32))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	J = Fn10374(m, b+12, b+64, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[201])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	K = Fn10374(m, b+8, b+64, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202]))) = K
	if K == 0 {
		goto a
	}
	f = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	br = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bs
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	L = Fn10374(m, b+4, b+64, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208]))) = L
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
	m.G0 = b + 96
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
func Fn11215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, B, at, l, C, t, D, u, E, au, av, v, F, w, G int32
	var n, aw, ax, ay, az, aA, H, x, y, I, aB, J, K, z, e, f int32
	var aC, aD, aE, aF, L, aG, N, i, c, aH, O, aI, aJ, aK, aL, P int32
	var Q, aM, R, aN, S, aO, aP, g, T, U, aQ, aR, V, aS, W, aT int32
	var aU, d, X, Y, aV, aW, o, Z, A, aa, ab, ac, ad, ae, af, ag int32
	var ah, p, ai, h, aj, ak, al, am, j, q, aX, aY, aZ, r, an, ao int32
	var s, ap, aq, ar, k int32
	var a0 int64
	_, _ = ay, aZ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	a0 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 73230
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ar = m.G1
	Fn11106(m, ar+73191, 252, ar+2272)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 73230
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, q+123345, b+32)
	a = m.M
	goto b
s:
	j = e + 2
	goto a
t:
	j = e + 3
	goto a
e:
	aG = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[211])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if O == 0 {
		goto u
	}
	aI = m.G31
	aJ = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, aI)
	a = m.M
	P = aJ
v:
	Q = 0
	if Q <= P {
		goto w
	}
	p = 253
g:
	ai = m.G1
	Fn11106(m, ai+73191, p, ai+2272)
	a = m.M
	h = Q
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if i == 0 {
		k = h
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = h
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = h
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
y:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if aB == 0 {
		j = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto y
	}
	z = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
z:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto A
	}
	j = e + 1
	goto a
p:
	az = m.G1
	aA = Fn11177(m, l3, C, b+56, b+72, l2, l, az+73230)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	au = m.G1
	av = Fn11177(m, l3, C, b+56, b+72, l2, l, au+73230)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
A:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto e
u:
	aK = m.G31
	aL = m.Env.PyObject_SetAttr(m, c, N, aK)
	a = m.M
	P = aL
	goto v
w:
	aM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[212])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if S == 0 {
		goto F
	}
	aO = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = aO
G:
	if g != 0 {
		goto H
	}
	p = 254
	goto g
F:
	aP = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = aP
	goto G
H:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aQ = m.G5
	if g == aQ {
		goto h
	}
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[212])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if W == 0 {
		goto I
	}
	aT = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aT
J:
	X = 255
	if d == 0 {
		p = X
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto i
	}
	A = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		ab = A
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if o == 0 {
		p = X
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto l
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto l
I:
	aU = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aU
	goto J
}
func Fn12684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ax, b, ay, w, x, D, y, az, aA, g, p, aB, aC, aD, q int32
	var E, f, F, aE, z, aF, l, G, r, aG, aH, aI, H, I, J, aJ int32
	var aK, aL, K, L, c, aM, N, aN, O, aO, aP, d, s, P, aQ, aR int32
	var A, B, Q, R, S, T, n, U, j, V, aS, aT, W, h, X, Y int32
	var Z, aa, aU, ab, aV, ac, aW, aX, ad, ae, af, i, aY, ag, aZ, ah int32
	var a0, a1, ai, aj, ak, al, am, an, ao, ap, t, u, aq, ar, as, at int32
	var e, au, k, v, av, aw, o int32
	var a2 int64
	_, _ = aD, aI
	C = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ay = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == C {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 123923
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+123345, b)
	a = m.M
b:
	L = m.G1
	Fn12445(m, L+100973, 920, L+903)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		o = k
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		o = k
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		o = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = k
	goto c
a:
	au = m.G1
	Fn12445(m, au+100973, e, au+903)
	a = m.M
	k = 0
	goto d
e:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[217])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if O == 0 {
		goto t
	}
	aO = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aO
u:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto v
	}
	if 1073741823 < s {
		goto j
	}
	P = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G43
	if aQ == aR {
		goto w
	}
	n = d
	U = b + 60
	j = 0
	V = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	W = 0
	h = Fn12434(m, n, U, V, W)
	a = m.M
	if j == W {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if h != 0 {
		goto y
	}
	e = 921
	goto a
z:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto l
	}
	aJ = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, J, aK)
	a = m.M
	if aL != 0 {
		goto A
	}
	e = 921
	goto a
B:
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	F = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215])))
	z = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216])))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aE, z, aF)
	a = m.M
	if l == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	c = l
	goto e
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	f = q
	goto g
i:
	y = 0
	az = m.G1
	aA = Fn12564(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, az+103078, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < y {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+123345, b+32)
	a = m.M
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto i
l:
	K = Fn12448(m, z)
	a = m.M
	if K != 0 {
		c = K
		goto e
	}
	e = 921
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
t:
	aP = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aP
	goto u
m:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = as
	goto a
n:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		e = t
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		e = t
		goto a
	}
	as = t
	at = u
	goto m
v:
	if s <= 1073741823 {
		goto E
	}
	e = 921
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	n = A
	U = b + 56
	j = B
	V = 2
	goto x
y:
	aU = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[219])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if ac == 0 {
		goto H
	}
	aW = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, f, ab, h)
	a = m.M
	ad = aW
I:
	if 0 <= ad {
		goto J
	}
	t = 921
	u = h
	goto n
H:
	aX = m.Env.PyObject_SetAttr(m, f, ab, h)
	a = m.M
	ad = aX
	goto I
J:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		e = 922
		goto a
	}
	aY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[220])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ah == 0 {
		goto K
	}
	a0 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, f, ag, i)
	a = m.M
	ai = a0
L:
	if 0 <= ai {
		goto M
	}
	t = 922
	u = i
	goto n
K:
	a1 = m.Env.PyObject_SetAttr(m, f, ag, i)
	a = m.M
	ai = a1
	goto L
M:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		k = al
		goto d
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	k = an
	goto d
E:
	ao = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	ap = 921
	if ao != 0 {
		e = ap
		goto a
	}
	as = ap
	at = c
	goto m
}
func Fn12688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, b, v, l, N, w, O, x, P, y, Q, z, R, A, S int32
	var B, aA, aB, C, T, D, U, E, V, F, W, G, X, n, aC, aD int32
	var aE, H, aF, aG, Y, I, Z, J, aH, aa, ab, K, c, d, aI, aJ int32
	var aK, aL, ac, e, f, g, h, i, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j, p, aM, aN, aO, q, an, ao, r, ap, aq, s, ar int32
	var as, t, at, au, u, av, aw, ax, k int32
	var ay, aP, aQ, aR int64
	_, _ = aE, aO
	L = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	v = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == L {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86498
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+123345, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = m.G1
	Fn12445(m, ax+86456, 941, ax+903)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 86498
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+123345, b+32)
	a = m.M
	goto c
w:
	j = d + 2
	goto a
x:
	j = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = Fn12689(m, e, f, g, h, i)
	a = m.M
	if e == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		k = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = o
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = o
	goto e
s:
	Y = (1 - l2) & 3
	if Y == 0 {
		K = l2
		goto y
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
z:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		j = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto z
	}
	K = aa
y:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + K<<2
	d = K
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		j = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto B
	}
	j = d + 1
	goto a
t:
	H = 0
	aF = m.G1
	aG = Fn12564(m, l3, N, b+64, H, b+96, l2, l, aF+86498, H)
	a = m.M
	if aG < H {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = 0
	aA = m.G1
	aB = Fn12564(m, l3, N, b+64, B, b+96, l2, l, aA+86498, B)
	a = m.M
	if aB < B {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto r
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ac = d + 4
	if ac != 5 {
		c = c + 16
		d = ac
		goto A
	}
	goto b
	goto b
}
func Fn12955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, b, v, l, N, w, O, x, P, y, Q, z, R, A, S int32
	var B, aA, aB, C, T, D, U, E, V, F, W, G, X, n, aC, aD int32
	var aE, H, aF, aG, Y, I, Z, J, aH, aa, ab, K, c, d, aI, aJ int32
	var aK, aL, ac, e, f, g, h, i, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j, p, aM, aN, aO, q, an, ao, r, ap, aq, s, ar int32
	var as, t, at, au, u, av, aw, ax, k int32
	var ay, aP, aQ, aR int64
	_, _ = aE, aO
	L = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	v = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == L {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79726
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+123345, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = m.G1
	Fn12914(m, ax+79719, 50, ax+2255)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 79726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30434
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+123345, b+32)
	a = m.M
	goto c
w:
	j = d + 2
	goto a
x:
	j = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = Fn12957(m, e, f, g, h, i)
	a = m.M
	if e == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		k = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = o
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = o
	goto e
s:
	Y = (1 - l2) & 3
	if Y == 0 {
		K = l2
		goto y
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
z:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		j = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto z
	}
	K = aa
y:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + K<<2
	d = K
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		j = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto B
	}
	j = d + 1
	goto a
t:
	H = 0
	aF = m.G1
	aG = Fn12956(m, l3, N, b+64, H, b+96, l2, l, aF+79726, H)
	a = m.M
	if aG < H {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = 0
	aA = m.G1
	aB = Fn12956(m, l3, N, b+64, B, b+96, l2, l, aA+79726, B)
	a = m.M
	if aB < B {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto r
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ac = d + 4
	if ac != 5 {
		c = c + 16
		d = ac
		goto A
	}
	goto b
	goto b
}
func Fn13415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, e, b, aY, aZ, H, a0, a1, a2, h, Z, a3, a4, a5, v, a6 int32
	var a7, aa, ab, I, w, x, a8, ac, y, J, ad, ae, a9, i, K, f int32
	var ba, af, bb, L, ag, N, ah, ai, O, P, aj, r, Q, ak, al, bc int32
	var bd, be, am, d, an, ao, z, ap, aq, bf, A, ar, bg, bh, bi, bj int32
	var as, bk, at, bl, bm, c, u, au, av, bn, bo, aw, bp, bq, br, g int32
	var R, S, T, ax, bs, U, ay, bt, bu, az, s, bv, bw, aA, aB, t int32
	var aC, aD, aE, aF, aG, j, k, aH, aI, aJ, aK, bx, aL, by, bz, V int32
	var aM, bA, bB, bC, bD, W, aN, aO, aP, aQ, aR, aS, B, aT, aU, C int32
	var aV, D, E, F, l, n, o, p, q, X, bE, aW, G, Y int32
	_, _, _ = a5, bi, br
	aX = m.G0
	e = aX - 48
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aY {
	case 0:
		goto x
	case 1:
		goto y
	default:
		Y = 0
	}
k:
	m.G0 = e + 48
	return Y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13214(m, l0)
	a = m.M
	Y = G
	goto k
a:
	Fn13174(m, o)
	a = m.M
	Fn13174(m, n)
	a = m.M
	Fn13174(m, p)
	a = m.M
	Fn13174(m, l)
	a = m.M
	Fn13174(m, q)
	a = m.M
	X = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bE == X {
		G = X
		goto b
	}
	aW = m.G1
	Fn13359(m)
	a = m.M
	Fn13203(m, aW+33520, 648, aW+2568)
	a = m.M
	G = X
	goto b
c:
	F = 0
	l = F
	n = E
	o = F
	p = F
	q = F
	goto a
l:
	D = 0
	l = D
	n = D
	o = aV
	p = D
	q = D
	goto a
e:
	k = m.Env.PyNumber_Add(m, g, j)
	a = m.M
	if k == 0 {
		l = j
		n = c
		o = d
		p = g
		q = u
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bx)+64))
	if aL == 0 {
		goto z
	}
	by = m.G1
	bz = m.Env.Py_EnterRecursiveCall(m, by+19374)
	a = m.M
	if bz == 0 {
		goto A
	}
	C = 0
f:
	l = 0
	n = c
	o = d
	p = C
	q = k
	goto a
d:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		G = aE
		goto b
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	G = aG
	goto b
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	t = r
	goto d
C:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		az = U
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	az = bu
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = az
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = m.G21
	if bv != bw {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		j = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aA + 1
	j = s
	goto e
g:
	ax = 0
	l = ax
	n = R
	o = S
	p = ax
	q = T
	goto a
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if bo != 0 {
		goto G
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw + 51597
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, aw+76954, e+32)
	a = m.M
	R = c
	S = d
	T = u
	goto g
p:
	R = 0
	S = au
	T = av
	goto g
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	if z == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	if A != 0 {
		goto H
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar + 66589
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, ar+76954, e+16)
	a = m.M
	aV = d
	goto l
r:
	ak = m.T0[Q].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ak != 0 {
		am = aj
		d = r
		an = ak
		ao = Q
		goto q
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		t = r
		goto d
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = Fn13226(m, al, bd)
	a = m.M
	if be != 0 {
		goto B
	}
	aV = r
	goto l
i:
	ba = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K != ba {
		goto I
	}
	if af <= i {
		t = f
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bb+i<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if ag < 1073741824 {
		ai = ag
		O = L
		goto s
	}
	P = L
t:
	am = i + 1
	d = f
	an = P
	ao = 0
	goto q
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if l2 == J {
		au = y
		av = J
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae != 0 {
		aj = ad
		r = y
		Q = ae
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = ad
	K = a9
	f = y
	goto i
x:
	aZ = m.G5
	if l2 == aZ {
		goto J
	}
	H = 0
	if l2 == H {
		E = H
		goto c
	}
	a0 = m.G1
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.Env.PyErr_SetString(m, a2, a0+34336)
	a = m.M
	E = H
	goto c
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = Z + 116176
		a3 = m.G27
		a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
		a5 = m.Env.PyErr_Format(m, a4, Z+11168, e)
		a = m.M
		E = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = m.G20
	if v == a6 {
		goto K
	}
	a7 = m.G21
	if v != a7 {
		goto L
	}
K:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		i = aa
		K = v
		f = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	i = aa
	K = v
	f = h
	goto i
L:
	I = 0
	w = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if w == I {
		E = I
		goto c
	}
	x = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	if ac == x {
		l = x
		n = I
		o = w
		p = x
		q = x
		goto a
	}
	aj = -1
	r = w
	Q = ac
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
	P = O
	goto t
I:
	if af <= i {
		t = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+i<<2+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		P = N
		goto t
	}
	ai = ah
	O = N
	goto s
H:
	bj = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[227])))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if at == 0 {
		goto M
	}
	bl = m.T0[at].(func(*base.Module, int32, int32) int32)(m, A, as)
	a = m.M
	c = bl
N:
	u = 0
	if c != 0 {
		goto F
	}
	au = d
	av = u
	goto p
M:
	bm = m.Env.PyObject_GetAttr(m, A, as)
	a = m.M
	c = bm
	goto N
G:
	g = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if g != 0 {
		goto C
	}
	R = c
	S = d
	T = u
	goto g
E:
	aB = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if aB != 0 {
		j = aB
		goto e
	}
	l = 0
	n = c
	o = d
	p = g
	q = u
	goto a
u:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Y = aO
	goto k
z:
	W = 0
	aN = m.Env.PyObject_Call(m, c, k, W)
	a = m.M
	if aN == W {
		C = W
		goto f
	}
	aO = aN
	goto u
A:
	V = 0
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, k, V)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		aO = aM
		goto u
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA != 0 {
		C = V
		goto f
	}
	bB = m.G1
	bC = m.G12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+55649)
	a = m.M
	C = V
	goto f
}
func Fn13610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, at, b, G, n, H, v, I, w, J, x, K, au, av, y, L int32
	var z, N, A, O, o, aw, ax, ay, az, aA, P, Q, B, C, aB, D int32
	var E, d, e, aC, aD, aE, aF, R, aG, S, f, c, aH, T, aI, aJ int32
	var g, U, V, aK, W, aL, aM, p, aN, aO, j, X, Y, aP, Z, aQ int32
	var aa, aR, aS, ab, ac, ad, ae, h, af, i, ag, ah, q, ai, aj, ak int32
	var al, k, r, aT, aU, aV, s, am, an, t, ao, ap, u, aq, ar, as int32
	var l int32
	var aW, aX int64
	_, _ = ay, aV
	F = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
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
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 113057
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+123345, b)
	a = m.M
d:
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
	Fn13562(m, as+113010, 20, as+2144)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 113057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+123345, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto a
u:
	k = e + 3
	goto a
v:
	k = l2 + C
	goto a
f:
	aG = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[230])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if T == 0 {
		goto w
	}
	aI = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = aI
x:
	if g != 0 {
		goto y
	}
	h = 21
b:
	af = m.G1
	Fn13562(m, af+113010, h, af+2144)
	a = m.M
	i = 0
m:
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if f == 0 {
		l = i
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		l = i
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = i
	goto e
o:
	P = 3
	Q = l2 & P
	if Q == P {
		E = l2
		goto z
	}
	B = b + 80 + l2<<2
	C = 0
A:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto v
	}
	D = C + 1
	if Q^D != 3 {
		B = B + 4
		C = D
		goto A
	}
	E = l2 + D
z:
	if uint32(l2) < 3 {
		goto f
	}
	d = b + 80 + E<<2
	e = E
B:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC == 0 {
		k = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aD != 0 {
		goto C
	}
	k = e + 1
	goto a
q:
	az = m.G1
	aA = Fn13605(m, l3, H, b+64, b+80, l2, n, az+113057)
	a = m.M
	if aA < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	au = m.G1
	av = Fn13605(m, l3, H, b+64, b+80, l2, n, au+113057)
	a = m.M
	if av < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
C:
	aE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aF == 0 {
		goto u
	}
	R = e + 4
	if R != 3 {
		d = d + 16
		e = R
		goto B
	}
	goto f
w:
	aJ = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = aJ
	goto x
y:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aK = m.G5
	if g == aK {
		goto J
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	p = 22
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	j = Fn13558(m, aO, b+68, -2147483647)
	a = m.M
	if j == W {
		h = p
		goto b
	}
	Fn13611(m, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		h = p
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = p
	goto b
J:
	aP = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[230])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if aa == 0 {
		goto K
	}
	aR = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, f)
	a = m.M
	ab = aR
L:
	if 0 <= ab {
		goto M
	}
	h = 23
	goto b
K:
	aS = m.Env.PyObject_SetAttr(m, c, Z, f)
	a = m.M
	ab = aS
	goto L
M:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto m
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto m
}
func Fn13612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aq, b, G, p, H, v, I, w, J, x, K, ar, as, y, L int32
	var z, N, A, O, q, at, au, av, aw, ax, P, Q, B, C, ay, D int32
	var E, d, e, az, aA, aB, aC, R, aD, h, c, i, aE, S, aF, T int32
	var aG, aH, f, j, aI, aJ, k, U, V, W, X, Y, aK, aL, aM, Z int32
	var aa, ab, g, ac, l, ad, ae, af, ag, ah, ai, n, r, aN, aO, aP int32
	var s, aj, ak, t, al, am, u, an, ao, ap, o int32
	var aQ, aR int64
	_, _ = av, aP
	F = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == F {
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
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 103464
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+123345, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ap = m.G1
	Fn13562(m, ap+103336, 25, ap+2144)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 103464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+123345, b+32)
	a = m.M
	goto c
t:
	n = e + 2
	goto a
u:
	n = e + 3
	goto a
v:
	n = l2 + C
	goto a
f:
	aD = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == i {
		goto w
	}
	aE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[230])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if T == 0 {
		goto x
	}
	aG = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	f = aG
y:
	j = 27
	if f == 0 {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aI = m.G4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	k = Fn13558(m, aJ, b+68, -2147483647)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if k == 0 {
		g = j
		goto b
	}
	Fn13611(m, k)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		g = j
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = j
b:
	ac = m.G1
	Fn13562(m, ac+103336, g, ac+2144)
	a = m.M
	l = 0
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if i == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if h == 0 {
		o = l
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		o = l
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = l
	goto e
o:
	P = 3
	Q = l2 & P
	if Q == P {
		E = l2
		goto A
	}
	B = b + 80 + l2<<2
	C = 0
B:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if ay == 0 {
		goto v
	}
	D = C + 1
	if Q^D != 3 {
		B = B + 4
		C = D
		goto B
	}
	E = l2 + D
A:
	if uint32(l2) < 3 {
		goto f
	}
	d = b + 80 + E<<2
	e = E
C:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az == 0 {
		n = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aA != 0 {
		goto D
	}
	n = e + 1
	goto a
q:
	aw = m.G1
	ax = Fn13605(m, l3, H, b+64, b+80, l2, p, aw+103464)
	a = m.M
	if ax < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ar = m.G1
	as = Fn13605(m, l3, H, b+64, b+80, l2, p, ar+103464)
	a = m.M
	if as < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
D:
	aB = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aB == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aC == 0 {
		goto u
	}
	R = e + 4
	if R != 3 {
		d = d + 16
		e = R
		goto C
	}
	goto f
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, aM, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	if Z != 0 {
		l = Z
		goto z
	}
	g = 29
	goto b
x:
	aH = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	f = aH
	goto y
}
