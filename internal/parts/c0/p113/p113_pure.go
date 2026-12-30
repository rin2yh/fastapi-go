//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p112"
	"unsafe"
)

func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = Fn529(m, l3, l1+l2<<2, b+64, 0, b+80, Q, v, aC+66911, R)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+98279, b+32)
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
	Fn393(m, aA+66742, 187, aA+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 66911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, l+98279, b)
	a = m.M
	goto d
q:
	Fn373(m, ai)
	a = m.M
	aj = m.G1
	Fn393(m, aj+66742, 188, aj+1936)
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
	ab = Fn415(m, H)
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
		aT = Fn539(m, c, G)
		a = m.M
		g = aT
		goto p
	}
P:
	aU = Fn540(m, c, G)
	a = m.M
	g = aU
	goto p
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, I, aw, o, J, y, K, z, L, A, ax, ay, B, N, C int32
	var O, p, az, aA, aB, D, aC, aD, P, E, F, Q, aE, R, S, G int32
	var h, i, aF, aG, aH, aI, T, aJ, U, V, c, aK, W, aL, aM, d int32
	var aN, aO, aP, aQ, X, Y, Z, aa, q, aR, aS, ab, ac, ad, aT, aU int32
	var j, ae, af, r, ag, ah, s, t, ai, aj, k, ak, H, al, e, f int32
	var am, an, g, u, ao, ap, l, v, aV, aW, aX, w, aq, ar, x, as int32
	var at, au, n int32
	var aY int64
	_, _ = aB, aX
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aY = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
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
	J = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 53515
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+98279, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	au = m.G1
	Fn393(m, au+53496, 1850, au+1936)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 53515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+98279, b+32)
	a = m.M
	goto c
u:
	l = h + 2
	goto a
v:
	l = h + 3
	goto a
f:
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if W == 0 {
		goto w
	}
	aL = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	d = aL
x:
	if d != 0 {
		goto y
	}
	k = 1852
b:
	ak = m.G1
	Fn393(m, ak+53496, k, ak+1936)
	a = m.M
	H = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == H {
		g = H
		goto i
	}
	e = al
	f = H
g:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		g = f
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		g = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = f
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		n = g
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = g
	goto e
l:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto z
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
A:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if aE == 0 {
		l = E
		goto a
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto A
	}
	G = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		l = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto C
	}
	l = h + 1
	goto a
r:
	D = 0
	aC = m.G1
	aD = Fn529(m, l3, J, b+56, D, b+72, l2, o, aC+53515, D)
	a = m.M
	if aD < D {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	ax = m.G1
	ay = Fn529(m, l3, J, b+56, A, b+72, l2, o, ax+53515, A)
	a = m.M
	if ay < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
C:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto v
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto B
	}
	goto f
w:
	aM = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	d = aM
	goto x
y:
	aN = m.G31
	if d == aN {
		goto m
	}
	aO = m.G30
	if d == aO {
		goto m
	}
	aP = m.G5
	if d != aP {
		goto H
	}
m:
	aQ = m.G31
	Y = base.B2i32(d == aQ)
I:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y == 0 {
		goto J
	}
	if 1073741823 < q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ab != 0 {
		e = c
		f = ab
		goto g
	}
	k = 1853
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = s
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto b
H:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= X {
		Y = X
		goto I
	}
	s = 1852
	t = d
	goto p
J:
	if 1073741823 < q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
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
	if j == 0 {
		k = 1855
		goto b
	}
	r = m.Env.PyNumber_Negative(m, j)
	a = m.M
	if r == 0 {
		s = 1855
		t = j
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = c
		f = r
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		e = c
		f = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = c
	f = r
	goto g
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, I, aw, o, J, y, K, z, L, A, ax, ay, B, N, C int32
	var O, p, az, aA, aB, D, aC, aD, P, E, F, Q, aE, R, S, G int32
	var h, i, aF, aG, aH, aI, T, aJ, U, V, c, aK, W, aL, aM, d int32
	var aN, aO, aP, aQ, X, Y, Z, aa, q, aR, aS, ab, ac, ad, aT, aU int32
	var j, ae, af, r, ag, ah, s, t, ai, aj, k, ak, H, al, e, f int32
	var am, an, g, u, ao, ap, l, v, aV, aW, aX, w, aq, ar, x, as int32
	var at, au, n int32
	var aY int64
	_, _ = aB, aX
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aY = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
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
	J = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 30934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+98279, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	au = m.G1
	Fn393(m, au+30915, 1857, au+1936)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 30934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+98279, b+32)
	a = m.M
	goto c
u:
	l = h + 2
	goto a
v:
	l = h + 3
	goto a
f:
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if W == 0 {
		goto w
	}
	aL = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	d = aL
x:
	if d != 0 {
		goto y
	}
	k = 1859
b:
	ak = m.G1
	Fn393(m, ak+30915, k, ak+1936)
	a = m.M
	H = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == H {
		g = H
		goto i
	}
	e = al
	f = H
g:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		g = f
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		g = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = f
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		n = g
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = g
	goto e
l:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto z
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
A:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if aE == 0 {
		l = E
		goto a
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto A
	}
	G = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		l = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto C
	}
	l = h + 1
	goto a
r:
	D = 0
	aC = m.G1
	aD = Fn529(m, l3, J, b+56, D, b+72, l2, o, aC+30934, D)
	a = m.M
	if aD < D {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	ax = m.G1
	ay = Fn529(m, l3, J, b+56, A, b+72, l2, o, ax+30934, A)
	a = m.M
	if ay < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
C:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto v
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto B
	}
	goto f
w:
	aM = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	d = aM
	goto x
y:
	aN = m.G31
	if d == aN {
		goto m
	}
	aO = m.G30
	if d == aO {
		goto m
	}
	aP = m.G5
	if d != aP {
		goto H
	}
m:
	aQ = m.G31
	Y = base.B2i32(d == aQ)
I:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 0 {
		goto J
	}
	if 1073741823 < q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ab != 0 {
		e = c
		f = ab
		goto g
	}
	k = 1860
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = s
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto b
H:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= X {
		Y = X
		goto I
	}
	s = 1859
	t = d
	goto p
J:
	if 1073741823 < q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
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
	if j == 0 {
		k = 1862
		goto b
	}
	r = m.Env.PyNumber_Negative(m, j)
	a = m.M
	if r == 0 {
		s = 1862
		t = j
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = c
		f = r
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		e = c
		f = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = c
	f = r
	goto g
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn952(m, l0)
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
	Fn1083(m)
	a = m.M
	Fn941(m, aR+87610, j, aR+825)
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
	w = Fn966(m, r, aD, aC)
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
	m.Env.PyErr_SetString(m, aX, aV+30419)
	a = m.M
	j = P
	goto a
E:
	aY = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[9])))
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
	bf = Fn963(m, ao, be)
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
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aD, b, aE, z, A, L, B, aF, aG, j, r, aH, aI, aJ, s int32
	var N, c, O, k, aK, C, l, aL, P, D, t, aM, aN, aO, Q, R int32
	var S, E, T, aP, o, e, f, U, aQ, aR, V, aS, aT, aU, n, W int32
	var aV, aW, aX, X, u, Y, Z, aa, ab, ac, ad, F, ae, aY, af, aZ int32
	var a0, d, a1, a2, ag, ah, ai, aj, G, ak, al, H, am, an, I, ao int32
	var ap, v, w, aq, ar, p, g, x, as, at, y, au, av, aw, ax, ay int32
	var J, az, h, i, aA, aB, aC, q int32
	var a3 int64
	_, _ = aJ, aO
	K = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aE = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == K {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 69533
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+98279, b)
	a = m.M
a:
	aC = m.G1
	Fn1375(m, aC+69519, 931, aC+2201)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
m:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G9
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[11])))
	if U == aQ {
		goto u
	}
	aS = m.G28
	if U != aS {
		goto v
	}
u:
	aT = Fn1374(m, c, V)
	a = m.M
	n = aT
w:
	if n != 0 {
		goto x
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	aV = m.G54
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn1511(m, k, aW)
	a = m.M
	if aX != 0 {
		goto y
	}
	Fn1512(m, k, e, o, f)
	a = m.M
	p = 938
	g = W
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if g == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ay = m.G1
	Fn1375(m, ay+69519, p, ay+2201)
	a = m.M
	J = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == J {
		q = J
		goto c
	}
	h = az
	i = J
b:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		q = i
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = i
	goto c
z:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
A:
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
B:
	aP = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	o = l
	e = E
	f = aP
	goto m
C:
	if j == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(k)+92))
	C = aK
D:
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	if l == 0 {
		goto E
	}
	aL = m.G5
	if l != aL {
		goto z
	}
E:
	P = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if P != 0 {
		C = P
		goto D
	}
	D = 0
	o = D
	e = D
	f = D
	goto m
k:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	c = s
	goto h
l:
	B = 0
	aF = m.G1
	aG = Fn1500(m, l3, l1+l2<<2, b+56, B, b+68, l2, z, aF+69533, B)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG < B {
		goto C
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 69533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+98279, b+32)
	a = m.M
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto l
v:
	aU = m.Env.PyObject_GetItem(m, c, V)
	a = m.M
	n = aU
	goto w
y:
	F = m.G1
	Fn1375(m, F+69519, 938, F+2201)
	a = m.M
	Fn1518(m, k, b+56, b+76, b+72)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if af == 0 {
		goto H
	}
	aZ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = aZ
I:
	if d == 0 {
		goto n
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[13])))
	ag = 0
	ah = Fn1409(m, d, a2, ag)
	a = m.M
	if ah == ag {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	Fn1512(m, k, e, o, f)
	a = m.M
	h = c
	i = ah
	goto b
x:
	X = *(*int32)(unsafe.Add(a, uint32(k)+92))
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	if u == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if e == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		h = c
		i = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		h = c
		i = n
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		h = c
		i = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = c
	i = n
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a0
	goto I
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1512(m, k, e, o, f)
	a = m.M
	w = 940
	if v == 0 {
		p = w
		g = d
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		p = w
		g = d
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		p = w
		g = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = w
	g = d
	goto d
}
func Fn2399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aF, b, K, z, A, L, B, N, C, O, D, aG, aH, P, aI int32
	var k, Q, l, aJ, E, aK, n, R, F, G, S, H, T, aL, o, U int32
	var g, aM, V, W, aN, aO, aP, e, X, p, I, J, Y, aQ, Z, aa int32
	var f, aR, aS, ab, ac, ad, ae, c, af, ag, ah, aT, h, aU, aV, aW int32
	var aX, aY, q, ai, aj, i, ak, al, am, an, ao, ap, d, r, aq, ar int32
	var s, as, at, t, au, av, aw, u, aZ, a0, a1, v, ax, ay, w, az int32
	var aA, x, aB, aC, aD, j int32
	var a2, a3, aE int64
	_, _, _, _ = aM, aP, aR, a1
	y = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 39692
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24710
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 5792
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, g+98279, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aD = m.G1
	Fn1958(m, aD+39658, 944, aD+1003)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+98279, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	if Y < 1 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aQ != 20 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+787972+aa<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(f))) = aE
	aR = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
B:
	aT = m.G2
	h = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	q = Fn2282(m, aU, aT+1066, aV, c, aW, aX, aY)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = q
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = q
		goto q
	}
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		j = d
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		j = d
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		F = y
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	D = 0
	aG = m.G1
	aH = Fn2256(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aG+39692, D)
	a = m.M
	if aH < D {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P != 0 {
		l = P
		goto D
	}
	aI = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[16])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = k
D:
	if 1 < uint32(l2) {
		e = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		aw = l2
		goto o
	}
	E = l2 + 1
	if E == 2 {
		e = l
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if aK == 0 {
		aw = E
		goto o
	}
	e = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		e = F
		goto a
	}
	aL = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[16])))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	e = o
	goto a
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	F = n
	goto r
u:
	V = g + 6863
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto d
h:
	ak = m.G1
	Fn1958(m, ak+39658, 944, ak+1003)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto d
	}
	ao = i
	ap = an
	goto q
p:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ab = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto h
}
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, H, az, n, I, x, J, y, K, z, aA, aB, A, L, B int32
	var N, o, aC, aD, aE, C, aF, aG, O, D, E, P, aH, Q, R, F int32
	var f, g, aI, aJ, aK, aL, S, aM, T, j, e, aN, U, aO, aP, d int32
	var V, W, aQ, aR, aS, aT, X, Y, Z, aa, aU, ab, aV, ac, aW, aX int32
	var c, G, aY, aZ, ad, p, ae, a0, a1, a2, a3, af, q, ag, ah, ai int32
	var aj, ak, al, am, an, r, s, ao, a4, h, i, ap, aq, t, ar, as int32
	var k, u, a5, a6, a7, v, at, au, w, av, aw, ax, l int32
	var a8 int64
	_, _ = aE, a7
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+98279, b)
	a = m.M
d:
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
	Fn1958(m, ax+50227, 1975, ax+1003)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 50261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+98279, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
f:
	aM = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if U == 0 {
		goto x
	}
	aO = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	d = aO
y:
	V = 1977
	W = 0
	if d == W {
		an = V
		goto m
	}
	aQ = m.G31
	if d == aQ {
		goto n
	}
	aR = m.G30
	if d == aR {
		goto n
	}
	aS = m.G5
	if d != aS {
		goto z
	}
n:
	aT = m.G31
	Y = base.B2i32(d == aT)
A:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if Y != 0 {
		goto i
	}
	aU = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[28])))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ac == 0 {
		goto B
	}
	aW = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, j, ab)
	a = m.M
	c = aW
C:
	G = 1978
	if c == 0 {
		an = G
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G20
	if aY != aZ {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= p {
		goto p
	}
	if p <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a0+p<<2))) = e
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		h = ak
		i = j
		goto q
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	h = am
	i = j
q:
	if i == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = h
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		l = h
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto e
r:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
G:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if aH == 0 {
		k = D
		goto a
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto G
	}
	F = Q
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 72 + F<<2
H:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto I
	}
	k = f + 1
	goto a
s:
	C = 0
	aF = m.G1
	aG = Fn2256(m, l3, I, b+56, C, b+72, l2, n, aF+50261, C)
	a = m.M
	if aG < C {
		goto c
	}
	goto r
k:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aA = m.G1
	aB = Fn2256(m, l3, I, b+56, z, b+72, l2, n, aA+50261, z)
	a = m.M
	if aB < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
I:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto w
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto H
	}
	goto f
x:
	aP = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	d = aP
	goto y
g:
	Fn1910(m, r)
	a = m.M
	ao = m.G1
	Fn1958(m, ao+50227, s, ao+1003)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = W
	i = a4
	goto q
m:
	r = 0
	s = an
	goto g
z:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		r = d
		s = V
		goto g
	}
	Y = X
	goto A
B:
	aX = m.Env.PyObject_GetAttr(m, j, ab)
	a = m.M
	c = aX
	goto C
D:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = 0
	q = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), af)
	a = m.M
	if q == af {
		r = c
		s = G
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
p:
	a1 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if a1 < 0 {
		r = c
		s = G
		goto g
	}
	goto b
	goto b
}
func Fn2734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, J, aG, s, K, z, L, A, N, B, aH, aI, C, O, D int32
	var P, t, aJ, aK, aL, E, aM, aN, Q, F, G, R, aO, S, T, H int32
	var j, k, aP, aQ, aR, aS, U, aT, V, u, c, aU, W, aV, aW, h int32
	var X, Y, Z, aa, ab, ac, ad, aX, ae, aY, af, aZ, a0, d, ag, I int32
	var ah, ai, aj, ak, a1, a2, a3, a4, e, al, am, a5, an, a6, ao, a7 int32
	var a8, l, ap, aq, ar, as, at, n, o, p, au, av, f, g, aw, ax int32
	var i, v, ay, az, q, w, a9, ba, bb, x, aA, aB, y, aC, aD, aE int32
	var r int32
	var bc int64
	_, _ = aL, bb
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	bc = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	K = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+98279, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aE = m.G1
	Fn2586(m, aE+8002, 143, aE+1061)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, w+98279, b+32)
	a = m.M
	goto c
t:
	q = j + 2
	goto a
u:
	q = j + 3
	goto a
f:
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if W == 0 {
		goto v
	}
	aV = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	h = aV
w:
	X = 0
	Y = 144
	if h != 0 {
		goto x
	}
	Z = 0
	n = Z
	o = Z
	p = Y
g:
	Fn2564(m, n)
	a = m.M
	Fn2564(m, o)
	a = m.M
	au = m.G1
	Fn2586(m, au+8002, p, au+1061)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		i = X
		goto i
	}
	f = av
	g = X
b:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		i = g
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		i = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		r = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		r = i
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = i
	goto e
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto y
	}
	F = l2
	G = b + 72 + l2<<2
	R = Q
z:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		q = F
		goto a
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto z
	}
	H = S
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = H
	k = b + 72 + H<<2
A:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if aP == 0 {
		q = j
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aQ != 0 {
		goto B
	}
	q = j + 1
	goto a
q:
	E = 0
	aM = m.G1
	aN = Fn2696(m, l3, K, b+56, E, b+72, l2, s, aM+8108, E)
	a = m.M
	if aN < E {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aH = m.G1
	aI = Fn2696(m, l3, K, b+56, B, b+72, l2, s, aH+8108, B)
	a = m.M
	if aI < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto k
B:
	aR = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aR == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aS == 0 {
		goto u
	}
	U = j + 4
	if U != 2 {
		j = U
		k = k + 16
		goto A
	}
	goto f
v:
	aW = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	h = aW
	goto w
x:
	aa = 0
	ab = m.Env.PySequence_Contains(m, h, u)
	a = m.M
	if ab < aa {
		n = h
		o = aa
		p = Y
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if ab != 1 {
		goto G
	}
	aX = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[32])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if af == 0 {
		goto H
	}
	aZ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = aZ
I:
	ag = 0
	I = 145
	if d != 0 {
		goto J
	}
	n = ag
	o = 0
	p = I
	goto g
G:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = c
		g = ar
		goto b
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = c
	g = at
	goto b
H:
	a0 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a0
	goto I
J:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if aj == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto n
	}
	a1 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	e = a1
o:
	if e != 0 {
		goto K
	}
	n = d
	o = 0
	p = I
	goto g
n:
	if ai == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if a2 != 0 {
		a3 = Fn2735(m, d, u)
		a = m.M
		e = a3
		goto o
	}
L:
	a4 = Fn2736(m, d, u)
	a = m.M
	e = a4
	goto o
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a5 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[33])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ao == 0 {
		goto M
	}
	a7 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	l = a7
N:
	if l == 0 {
		n = ag
		o = e
		p = I
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap <= 1073741823 {
		goto O
	}
	f = c
	g = l
	goto b
M:
	a8 = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	l = a8
	goto N
O:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		f = c
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = l
	goto b
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, b, F, k, G, s, H, t, I, u, J, v, aw, ax, w int32
	var K, x, L, y, N, l, ay, az, aA, z, aB, aC, O, P, A, B int32
	var aD, C, D, d, e, aE, aF, aG, aH, Q, aI, R, f, g, c, aJ int32
	var S, aK, aL, T, U, aM, V, aN, W, aO, aP, X, aQ, Y, aR, Z int32
	var aS, aT, aU, aV, aa, aW, ab, aX, ac, aY, aZ, a0, a1, ad, ae, af int32
	var ag, n, ah, h, ai, aj, ak, al, am, an, i, o, a2, a3, a4, p int32
	var ao, ap, q, aq, ar, r, as, at, au, j int32
	var a5, a6 int64
	_, _ = aA, a4
	E = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == E {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	au = m.G1
	Fn2586(m, au+80838, 299, au+1061)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, o+98279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
u:
	i = l2 + B
	goto a
e:
	aI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[36])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if S == 0 {
		goto v
	}
	aK = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, R, g)
	a = m.M
	T = aK
w:
	U = 0
	if U <= T {
		goto x
	}
	n = 300
h:
	ah = m.G1
	Fn2586(m, ah+80838, n, ah+1061)
	a = m.M
	h = U
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if f == 0 {
		j = h
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		j = h
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		goto u
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == 0 {
		i = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aF != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	z = 0
	aB = m.G1
	aC = Fn2696(m, l3, G, b+64, z, b+80, l2, k, aB+81865, z)
	a = m.M
	if aC < z {
		goto b
	}
	goto o
j:
	if l2 != 3 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	aw = m.G1
	ax = Fn2696(m, l3, G, b+64, v, b+80, l2, k, aw+81865, v)
	a = m.M
	if ax < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
B:
	aG = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aG == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aH == 0 {
		goto t
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
v:
	aL = m.Env.PyObject_SetAttr(m, c, R, g)
	a = m.M
	T = aL
	goto w
x:
	aM = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[37])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if W == 0 {
		goto I
	}
	aO = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, f)
	a = m.M
	X = aO
J:
	if 0 <= X {
		goto K
	}
	n = 301
	goto h
I:
	aP = m.Env.PyObject_SetAttr(m, c, V, f)
	a = m.M
	X = aP
	goto J
K:
	aQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[33])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if Z == 0 {
		goto L
	}
	aS = m.G5
	aT = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, aS)
	a = m.M
	aa = aT
M:
	if 0 <= aa {
		goto N
	}
	n = 302
	goto h
L:
	aU = m.G5
	aV = m.Env.PyObject_SetAttr(m, c, Y, aU)
	a = m.M
	aa = aV
	goto M
N:
	aW = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if ac == 0 {
		goto O
	}
	aY = m.G30
	aZ = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, aY)
	a = m.M
	ad = aZ
P:
	if 0 <= ad {
		goto Q
	}
	n = 303
	goto h
O:
	a0 = m.G30
	a1 = m.Env.PyObject_SetAttr(m, c, ab, a0)
	a = m.M
	ad = a1
	goto P
Q:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		h = ae
		goto m
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	h = ag
	goto m
}
func Fn2918(m *base.Module, l0 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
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
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[39])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[40])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[40])))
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
	Fn2856(m, j)
	a = m.M
	Fn2856(m, k)
	a = m.M
	as = m.G1
	Fn2867(m, as+65850, i, as+1585)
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[41])))
	am = Fn2909(m, b+12, by)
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
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[40])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = Fn2920(m, b, 3, bj+19, ag<<25>>31+int32(uint32(ag)>>2)&7)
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
	P = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[44])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[44])))
	bw = m.Env.PyObject_Format(m, f, bv)
	a = m.M
	r = bw
	goto p
}
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, w, x, h, y, z, A, b, i, j, B, C, d, k int32
	var l, n, o, p, q, r, f, g, D, s, e, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		t = 0
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = m.G5
	if l2 == x {
		goto f
	}
	h = 19
	if l2 == 0 {
		f = h
		goto b
	}
	y = m.G1
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.Env.PyErr_SetString(m, A, y+64609)
	a = m.M
	f = h
b:
	g = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if D == g {
		e = g
		goto a
	}
	s = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, s+77963, f, s+1449)
	a = m.M
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3044(m, l0)
	a = m.M
	t = e
e:
	m.G0 = c + 16
	return t
f:
	b = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, C, c+8, int32(-2147483647), j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		f = 20
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto a
}
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, u, aA, i, G, v, H, w, I, x, J, y, K, aB, aC int32
	var z, L, A, N, B, O, C, P, j, aD, aE, aF, aG, aH, Q, R int32
	var D, S, E, aI, T, U, F, d, e, aJ, aK, aL, aM, V, W, c int32
	var X, Y, aN, aO, k, Z, aa, ab, ac, ad, ae, af, ag, f, ah, ai int32
	var l, aj, ak, n, al, am, o, an, ao, g, p, aP, aQ, aR, q, ap int32
	var aq, r, ar, as, s, at, au, t, av, aw, ax, h int32
	var ay, aS, aT int64
	_, _ = aF, aR
	az = m.G0
	b = az - 112
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ax = m.G1
	Fn3649(m, ax+78195, 63, ax+1173)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+98279, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
y:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
q:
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = f
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto A
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		g = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto B
	}
	F = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + F<<2
	e = F
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		g = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	aG = m.G1
	aH = Fn3737(m, l3, G, b+64, b+96, l2, i, aG+78436)
	a = m.M
	if aH < 0 {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aB = m.G1
	aC = Fn3737(m, l3, G, b+64, b+96, l2, i, aB+78436)
	a = m.M
	if aC < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aM == 0 {
		goto x
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
z:
	ag = m.G1
	Fn3649(m, ag+78195, 64, ag+1173)
	a = m.M
	f = 0
	goto q
}
func Fn4043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, B, au, k, C, t, D, u, E, av, aw, v, F, w, G int32
	var l, ax, ay, az, aA, aB, H, x, y, I, aC, J, K, z, e, f int32
	var aD, aE, aF, aG, L, c, d, N, O, P, aH, aI, g, Q, R, aJ int32
	var aK, n, S, T, U, V, W, X, Y, Z, aL, aM, o, aa, ab, ac int32
	var ad, ae, af, ag, A, ah, ai, h, aj, i, ak, al, am, an, j, p int32
	var aN, aO, aP, q, ao, ap, r, aq, ar, as, s int32
	var aQ int64
	_, _ = az, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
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
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto i
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 51637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn3792(m, as+51591, 763, as+969)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 51637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+98279, b+32)
	a = m.M
	goto b
v:
	j = e + 2
	goto a
w:
	j = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
x:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
y:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483647), P)
	a = m.M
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
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	n = m.Env.PyObject_VectorcallMethod(m, aK, b+56, int32(-2147483646), int32(0))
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
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if n != 0 {
		goto A
	}
	h = 764
e:
	aj = m.G1
	Fn3792(m, aj+51591, h, aj+969)
	a = m.M
	i = 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		s = i
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		s = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = i
	goto g
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto B
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
C:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if aC == 0 {
		j = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto C
	}
	z = J
B:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 72 + z<<2
D:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		j = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto E
	}
	j = e + 1
	goto a
s:
	aA = m.G1
	aB = Fn3958(m, l3, C, b+56, b+72, l2, k, aA+51637)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto d
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	av = m.G1
	aw = Fn3958(m, l3, C, b+56, b+72, l2, k, av+51637)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
E:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto w
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto D
	}
	goto d
z:
	A = 764
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		h = A
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		h = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = A
	goto e
A:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
J:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), Z)
	a = m.M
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
	if o == 0 {
		h = 765
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		i = ae
		goto m
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	i = ag
	goto m
}
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aA, b, H, u, v, I, w, aB, aC, J, aD, K, aE, L, x int32
	var N, aF, O, aG, P, y, aH, j, aI, aJ, aK, k, Q, R, z, S int32
	var aL, l, aM, T, aN, A, B, C, U, aO, aP, D, aQ, f, V, n int32
	var aR, aS, aT, o, W, X, p, Y, Z, aa, ab, aU, aV, aW, ac, c int32
	var aX, ad, aY, ae, aZ, a0, d, q, af, a1, a2, E, F, ag, ah, ai int32
	var aj, g, e, ak, al, am, an, ao, ap, aq, ar, as, at, h, r, au int32
	var av, s, aw, ax, t, ay, az, i int32
	var a3, a4 int64
	_, _ = aK, aT
	G = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	H = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	if l3 == G {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 49310
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, n+98279, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	aa = m.G1
	Fn4709(m, aa+49291, 181, aa+1425)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		i = h
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		i = h
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto c
a:
	at = m.G1
	Fn4709(m, at+49291, 190, at+1425)
	a = m.M
	h = 0
	goto n
i:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[59])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ae == 0 {
		goto u
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	d = aZ
v:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto w
	}
	if 1073741823 < q {
		goto o
	}
	af = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G43
	if a1 == a2 {
		goto x
	}
	g = d
	e = 0
	ak = b + 80 | 4
	al = -2147483645
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	am = 0
	an = Fn4697(m, g, ak, al, am)
	a = m.M
	if e == am {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if an == 0 {
		goto a
	}
	h = an
	goto n
z:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto A
	}
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ab, aV)
	a = m.M
	if aW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	ac = Fn4712(m, D)
	a = m.M
	if ac == 0 {
		goto a
	}
	c = ac
	goto i
k:
	U = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57])))
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if f == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		c = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
	c = f
	goto i
l:
	if l2 != 1 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	aL = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aL)))
	if l < 1073741824 {
		goto C
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
q:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = A
	C = A
	goto k
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
m:
	w = 0
	aB = m.G1
	aC = Fn4877(m, l3, l1+l2<<2, b+80, w, b+64, l2, u, aB+49310, w)
	a = m.M
	if aC < w {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J != 0 {
		x = J
		goto D
	}
	aD = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < K {
		goto E
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = K + 1
E:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	x = L
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N != 0 {
		y = N
		goto F
	}
	aF = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < O {
		goto G
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = O + 1
G:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	y = P
F:
	if l2 != 0 {
		B = y
		C = x
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH != 0 {
		B = y
		C = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 49310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, j+98279, b+32)
	a = m.M
	goto d
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	goto m
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	if l == 1073741823 {
		goto q
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = l + 2
	goto q
u:
	a0 = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	d = a0
	goto v
w:
	if 1073741823 < q {
		goto a
	}
	as = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
I:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
J:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	g = E
	e = F
	ak = b + 80
	al = 4
	goto y
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, u, aB, i, I, v, J, w, K, x, L, y, N, z, aC int32
	var aD, A, O, B, P, C, Q, D, R, j, aE, aF, aG, E, aH, aI int32
	var S, T, F, U, G, aJ, V, W, H, d, e, aK, aL, aM, aN, X int32
	var Y, f, c, Z, aO, aP, k, aa, ab, ac, ad, ae, af, ag, ah, g int32
	var l, ai, aj, n, ak, al, am, an, ao, ap, h, o, aQ, aR, aS, p int32
	var aq, ar, q, as, at, r, au, av, s, aw, ax, ay, t int32
	var az, aT, aU int64
	_, _ = aG, aS
	aA = m.G0
	b = aA - 112
	m.G0 = b
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	u = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, j+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn5456(m, ay+49792, 220, ay+939)
	a = m.M
	t = 0
h:
	m.G0 = b + 112
	return t
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 49835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+98279, b+32)
	a = m.M
	goto b
w:
	h = e + 2
	goto a
x:
	h = e + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483646), int32(0))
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
	if k == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		g = ae
		goto r
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	g = ag
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if f == 0 {
		goto k
	}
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
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		t = g
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		t = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = g
	goto h
s:
	S = 0
	T = (S - l2) & 3
	if T == S {
		H = l2
		goto A
	}
	F = b + 96 + l2<<2
	U = T
	G = l2
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aJ == 0 {
		h = G
		goto a
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		F = F + 4
		U = W
		G = V
		goto B
	}
	H = V
A:
	if uint32(l2+-1) < 3 {
		goto d
	}
	d = b + 96 + H<<2
	e = H
C:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK == 0 {
		h = e
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aL != 0 {
		goto D
	}
	h = e + 1
	goto a
t:
	E = 0
	aH = m.G1
	aI = Fn5575(m, l3, I, b+64, E, b+96, l2, i, aH+49835, E)
	a = m.M
	if aI < E {
		goto b
	}
	goto s
l:
	if l2 != 4 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto d
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = 0
	aC = m.G1
	aD = Fn5575(m, l3, I, b+64, z, b+96, l2, i, aC+49835, z)
	a = m.M
	if aD < z {
		goto b
	}
	if 3 < uint32(l2) {
		goto d
	}
	goto s
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto m
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto n
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto o
D:
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aM == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aN == 0 {
		goto x
	}
	X = 4
	Y = e + X
	if Y != X {
		d = d + 16
		e = Y
		goto C
	}
	goto d
z:
	ah = m.G1
	Fn5456(m, ah+49792, 221, ah+939)
	a = m.M
	g = 0
	goto r
}
func Fn5647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ao, b, ap, w, x, D, y, aq, ar, h, p, as, at, au, q int32
	var E, e, F, G, z, av, aw, d, H, I, r, ax, ay, az, aA, s int32
	var aB, aC, aD, J, K, t, L, N, O, P, i, Q, aE, aF, aG, R int32
	var A, aH, aI, c, S, T, aJ, U, V, aK, aL, aM, aN, aO, W, X int32
	var Y, B, j, Z, aP, aQ, aR, aa, aS, aT, u, ab, ac, ad, ae, k int32
	var af, ag, ah, f, g, ai, l, n, aj, ak, v, al, am, an, o int32
	var aU int64
	var aV float64
	_, _, _, _ = au, aD, aG, aR
	C = 0
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	ap = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 75747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+98279, b+32)
	a = m.M
b:
	an = m.G1
	Fn5456(m, an+75672, 456, an+939)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
e:
	if l == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		o = n
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		o = n
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = n
	goto d
a:
	ai = m.G1
	Fn5456(m, ai+75672, g, ai+939)
	a = m.M
	l = f
	n = 0
	goto e
c:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag <= 1073741823 {
		goto t
	}
	l = k
	n = af
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if j != 0 {
		goto u
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 55428
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, Z+63452, b+16)
	a = m.M
v:
	f = c
	g = 460
	goto a
g:
	if B == 0 {
		k = c
		goto c
	}
	goto k
w:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		f = t
		g = r
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		f = t
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = t
	g = r
	goto a
l:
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
	if N != 0 {
		goto x
	}
	k = 0
	goto c
y:
	t = 0
	L = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if L < t {
		goto w
	}
	N = L
	goto l
z:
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
A:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aw, b+88, int32(-2147483647), z)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto n
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	r = 457
	if d == 0 {
		f = z
		g = r
		goto a
	}
	ax = m.G31
	if d == ax {
		goto o
	}
	ay = m.G30
	if d == ay {
		goto o
	}
	az = m.G5
	if d != az {
		goto y
	}
o:
	aA = m.G31
	N = base.B2i32(d == aA)
	goto l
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
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	e = q
	goto h
j:
	y = 0
	aq = m.G1
	ar = Fn5575(m, l3, l1+l2<<2, b+88, y, b+84, l2, w, aq+75747, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar < y {
		goto z
	}
	if l2 != 0 {
		e = h
		goto h
	}
	if h != 0 {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p + 75747
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p + 98896
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+98279, b+64)
	a = m.M
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto j
x:
	i = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if i == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = Q + 49114
		aE = m.G15
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, Q+63452, b)
		a = m.M
		f = 0
		g = 458
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
D:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	c = m.Env.PyObject_VectorcallMethod(m, aI, b+88, int32(-2147483647), A)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if c == 0 {
		f = A
		g = 458
		goto a
	}
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67])))
	if c == U {
		k = c
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = m.G36
	if V != aK {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL&-6 != 10 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = base.B2i32(aM != 1)
	goto g
E:
	aN = m.G35
	if V == aN {
		aV = *(*float64)(unsafe.Add(a, uint32(c)+8))
		B = base.F64_ne(aV, float64(-1))
		goto g
	}
	aO = m.Env.PyObject_RichCompare(m, c, U, int32(3))
	a = m.M
	W = Fn5573(m, aO)
	a = m.M
	if 0 <= W {
		B = W
		goto g
	}
	f = c
	g = 459
	goto a
F:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		k = c
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = c
	goto c
u:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	u = m.Env.PyObject_VectorcallMethod(m, aT, b+88, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if u != 0 {
		goto F
	}
	goto v
t:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	l = k
	n = ah
	goto e
}
func Fn5818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, az, b, aA, x, y, H, aB, aC, g, q, aD, aE, aF, r, I int32
	var s, J, aG, z, aH, j, K, t, aI, aJ, aK, L, N, O, aL, aM int32
	var aN, P, Q, d, aO, aP, A, B, R, S, T, U, h, k, V, W int32
	var u, X, Y, Z, aa, ab, ac, ad, aQ, C, aR, l, ae, af, aS, aT int32
	var aU, ag, c, aV, ah, aW, ai, aX, aY, e, v, aj, aZ, a0, D, E int32
	var ak, al, am, an, n, ao, i, ap, aq, ar, as, at, au, F, av, f int32
	var aw, o, w, ax, ay, p int32
	var a1 int64
	_, _ = aF, aK
	G = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aA = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 22844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+98279, b)
	a = m.M
b:
	Q = m.G1
	Fn5725(m, Q+22837, 456, Q+2436)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		p = o
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		p = o
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
a:
	aw = m.G1
	Fn5725(m, aw+22837, f, aw+2436)
	a = m.M
	o = 0
	goto j
d:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = m.G43
	if aO == aP {
		goto v
	}
	h = 0
	k = d
	V = b + 60
	W = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	u = Fn5724(m, k, V, W)
	a = m.M
	if h == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if u != 0 {
		goto x
	}
	f = 458
	goto a
y:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto l
	}
	aL = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, O, aM)
	a = m.M
	if aN != 0 {
		goto z
	}
	f = 458
	goto a
A:
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	J = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[70])))
	z = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71])))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aG, z, aH)
	a = m.M
	if j == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	d = j
	goto d
h:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	s = r
	goto f
i:
	aB = m.G1
	aC = Fn5771(m, l3, l1+l2<<2, b+56, b+52, l2, x, aB+22844)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto A
	}
	if l2 != 0 {
		s = g
		goto f
	}
	if g != 0 {
		s = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 22844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+98279, b+32)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
l:
	P = Fn5731(m, z)
	a = m.M
	if P != 0 {
		d = P
		goto d
	}
	f = 458
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
v:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = B
	k = A
	V = b + 56
	W = 2
	goto w
x:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	ad = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[70])))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[72])))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, C, aR)
	a = m.M
	if l == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		c = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	c = l
o:
	aV = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[73])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ai == 0 {
		goto G
	}
	aX = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	e = aX
H:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto I
	}
	if 1073741823 < v {
		goto p
	}
	aj = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = m.G43
	if aZ == a0 {
		goto J
	}
	n = e
	ao = b + 60
	i = 0
	ap = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aq = Fn5724(m, n, ao, ap)
	a = m.M
	if i == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if aq != 0 {
		o = aq
		goto j
	}
	f = 459
	goto a
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto r
	}
	aS = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, af, aT)
	a = m.M
	if aU != 0 {
		goto L
	}
	f = 459
	goto a
r:
	ag = Fn5731(m, C)
	a = m.M
	if ag != 0 {
		c = ag
		goto o
	}
	f = 459
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
G:
	aY = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	e = aY
	goto H
I:
	F = 459
	if 1073741823 < v {
		f = F
		goto a
	}
	av = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		f = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = F
	goto a
J:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	n = D
	ao = b + 56
	i = E
	ap = 2
	goto K
}
func Fn6358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aM, b, aN, F, G, Q, aO, R, aP, i, v, aQ, aR, aS, w int32
	var S, p, aT, T, aU, U, aV, x, aW, aX, aY, V, W, aZ, c, X int32
	var a0, a1, Y, Z, aa, q, a2, ab, a3, y, H, z, A, ac, B, d int32
	var r, g, f, a4, a5, ad, a6, I, ae, J, af, K, ag, L, ah, ai int32
	var a7, a8, a9, aj, ak, al, am, an, C, h, ao, ap, ba, aq, bb, ar int32
	var bc, bd, e, as, at, au, be, bf, D, av, N, aw, ax, ay, az, aA int32
	var aB, aC, O, aD, j, k, l, aE, aF, s, t, aG, n, o, aH, aI int32
	var E, aJ, aK, aL, u int32
	var bg int64
	_, _ = aS, aY
	P = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aN = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == P {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+98279, b)
	a = m.M
a:
	aL = m.G1
	Fn6214(m, aL+86668, 141, aL+2050)
	a = m.M
	u = 0
b:
	m.G0 = b + 64
	return u
n:
	if c != 0 {
		goto x
	}
	s = 0
	t = 142
c:
	aG = m.G1
	Fn6214(m, aG+86668, t, aG+2050)
	a = m.M
	n = s
	o = 0
o:
	if n == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		u = o
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		u = o
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		u = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = o
	goto b
y:
	aZ = m.Env.PyObject_GetAttr(m, p, T)
	a = m.M
	c = aZ
	goto n
z:
	if i == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto y
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, p, T)
	a = m.M
	c = aV
	goto n
l:
	if l2 != 1 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	p = w
	goto f
m:
	aO = m.G1
	R = 0
	aP = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, F, aO+87037, R)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < R {
		goto z
	}
	if l2 != 0 {
		p = i
		goto f
	}
	if i != 0 {
		p = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+98279, b+32)
	a = m.M
	goto a
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto m
x:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G20
	if X == a0 {
		goto C
	}
	a1 = m.G21
	if X != a1 {
		goto D
	}
C:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= 1073741823 {
		goto E
	}
	B = 0
	d = c
	r = 0
g:
	g = B
	f = 0
h:
	if r != 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G20
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 != a5 {
		goto G
	}
	if ad <= g {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(a6+g<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae < 1073741824 {
		K = I
		ag = ae
		goto p
	}
	L = I
q:
	C = g + 1
	h = L
H:
	if f == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ba = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[76])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ar == 0 {
		goto I
	}
	bc = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	e = bc
J:
	as = 143
	if e != 0 {
		goto K
	}
	j = h
	k = d
	l = as
j:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		s = j
		t = l
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		s = j
		t = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = j
	t = l
	goto c
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	O = 0
	aD = 142
	if q == O {
		s = O
		t = aD
		goto c
	}
	j = O
	k = q
	l = aD
	goto j
t:
	if 1073741823 < H {
		B = y
		d = z
		r = A
		goto g
	}
	ac = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		B = y
		d = z
		r = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = y
	d = z
	r = A
	goto g
D:
	q = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if q == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if ab == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	y = -1
	H = a3
	z = q
	A = ab
	goto t
E:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	aa = 0
	y = aa
	H = Z
	z = c
	A = aa
	goto t
d:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		n = f
		o = al
		goto o
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	n = f
	o = an
	goto o
F:
	ah = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ah != 0 {
		C = g
		h = ah
		goto H
	}
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto d
	}
	a7 = m.G22
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn6237(m, ai, a8)
	a = m.M
	if a9 != 0 {
		goto L
	}
	j = f
	k = d
	l = 142
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
	L = K
	goto q
G:
	if ad <= g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		L = J
		goto q
	}
	K = J
	ag = af
	goto p
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
I:
	bd = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	e = bd
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
M:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	D = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto k
	}
	N = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		ax = N
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw
N:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if D == 0 {
		j = h
		k = d
		l = as
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		g = C
		f = h
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		g = C
		f = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = C
	f = h
	goto h
}
func Fn6621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 89844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+98279, b)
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
	Fn6573(m, as+89797, 20, as+1816)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 89844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+98279, b+32)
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
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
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
	Fn6573(m, af+89797, h, af+1816)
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
	aA = Fn6616(m, l3, H, b+64, b+80, l2, n, az+89844)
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
	av = Fn6616(m, l3, H, b+64, b+80, l2, n, au+89844)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	p = 22
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	j = Fn6569(m, aO, b+68, -2147483647)
	a = m.M
	if j == W {
		h = p
		goto b
	}
	Fn6622(m, j)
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
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[80])))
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
func Fn6623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 82094
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+98279, b)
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
	Fn6573(m, ap+82011, 25, ap+1816)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 82094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+98279, b+32)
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
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[80])))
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
	k = Fn6569(m, aJ, b+68, -2147483647)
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
	Fn6622(m, k)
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
	Fn6573(m, ac+82011, g, ac+1816)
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
	ax = Fn6616(m, l3, H, b+64, b+80, l2, p, aw+82094)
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
	as = Fn6616(m, l3, H, b+64, b+80, l2, p, ar+82094)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[84])))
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
func Fn6626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, au, b, av, w, x, E, aw, ax, h, l, ay, az, aA, n, F int32
	var g, aB, G, aC, H, aD, o, aE, aF, aG, I, J, aH, c, y, aI int32
	var K, L, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, p, aU, q int32
	var z, N, e, aV, O, aW, P, aX, aY, d, A, aZ, Q, R, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, r, bb, s, B, S, f, T int32
	var bc, bd, U, be, bf, V, W, X, Y, Z, i, aa, ab, ac, ad, bg int32
	var bh, j, ae, af, ag, ah, C, t, ai, aj, ak, k, u, al, am, an int32
	var ao, ap, aq, v, ar, as, at int32
	var bi int64
	_, _ = aA, aG
	D = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	av = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == D {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+98279, b)
	a = m.M
b:
	at = m.G1
	Fn6573(m, at+76571, 64, at+1816)
	a = m.M
c:
	m.G0 = b + 80
	return 0
i:
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G17
	if y != aI {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto y
	}
	e = c
d:
	aV = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[88])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if P == 0 {
		goto z
	}
	aX = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	d = aX
A:
	if d == 0 {
		ak = e
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G17
	if A != aZ {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto C
	}
	f = d
e:
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = 25
	X = 31
	Y = 2
	Z = 7
	i = Fn6625(m, b+64, 4, be+bf+5, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
	a = m.M
	if i == 0 {
		k = f
		u = e
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	j = Fn6569(m, bh, b+60, -2147483647)
	a = m.M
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
	if j == 0 {
		goto a
	}
	Fn6622(m, j)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto a
	}
	ap = j
D:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a:
	aq = m.G1
	Fn6573(m, aq+76571, 65, aq+1816)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
E:
	aH = m.Env.PyObject_GetAttr(m, g, G)
	a = m.M
	c = aH
	goto i
F:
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
f:
	aB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[86])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if H == 0 {
		goto E
	}
	aD = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	c = aD
	goto i
g:
	if l2 != 1 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	aw = m.G1
	ax = Fn6616(m, l3, l1+l2<<2, b+64, b+52, l2, w, aw+76758)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax < 0 {
		goto F
	}
	if l2 != 0 {
		g = h
		goto f
	}
	if h != 0 {
		g = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+98279, b+32)
	a = m.M
	goto b
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
k:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if k == 0 {
		goto a
	}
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
	goto D
j:
	k = 0
	u = ak
	goto k
p:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if C == 0 {
		goto a
	}
	ak = C
	goto j
r:
	if 1073741823 < z {
		e = q
		goto d
	}
	N = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
x:
	aJ = m.G36
	if y != aJ {
		goto I
	}
	aK = m.G36
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aM
s:
	if p != 0 {
		goto J
	}
	C = 0
	t = c
	goto p
y:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	q = c
	z = L
	goto r
I:
	aN = m.G35
	if y == aN {
		aO = m.G35
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+44))
		aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aQ
		goto s
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[87])))
	aT = m.Env.PyObject_Format(m, c, aS)
	a = m.M
	p = aT
	goto s
J:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	z = aU
	goto r
z:
	aY = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	d = aY
	goto A
t:
	if 1073741823 < B {
		f = s
		goto e
	}
	S = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		f = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto e
B:
	a0 = m.G36
	if A != a0 {
		goto K
	}
	a1 = m.G36
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = a3
u:
	if r == 0 {
		C = e
		t = d
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	s = r
	B = bb
	goto t
C:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	s = d
	B = R
	goto t
K:
	a4 = m.G35
	if A == a4 {
		a5 = m.G35
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
		a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = a7
		goto u
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	ba = m.Env.PyObject_Format(m, d, a9)
	a = m.M
	r = ba
	goto u
}
func Fn7773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7735(m, ax+52707, 31, ax+2357)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 52713
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98279, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[91])))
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
	aB = Fn7774(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+52713)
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
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	j = Fn7775(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[92])))
	d = Fn7776(m, j, aI)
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
	aL = m.Env.Py_EnterRecursiveCall(m, aK+15237)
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
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+46857)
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
	Fn7735(m, aj+52707, 37, aj+2357)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 52713
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98279, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn7735(m, ag+52707, 36, ag+2357)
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
	Fn7735(m, af+52707, 36, af+2357)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[94])))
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
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7735(m, ax+22964, 39, ax+2357)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 22970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98279, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[91])))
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
	aB = Fn7774(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+22970)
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
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	j = Fn7775(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[95])))
	d = Fn7776(m, j, aI)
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
	aL = m.Env.Py_EnterRecursiveCall(m, aK+15237)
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
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+46857)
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
	Fn7735(m, aj+22964, 45, aj+2357)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 22970
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98279, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn7735(m, ag+22964, 44, ag+2357)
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
	Fn7735(m, af+22964, 44, af+2357)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[96])))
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
func Fn7781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7735(m, ax+66541, 47, ax+2357)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 66547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98279, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[97])))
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
	aB = Fn7774(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+66547)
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
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	j = Fn7775(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[92])))
	d = Fn7776(m, j, aI)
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
	aL = m.Env.Py_EnterRecursiveCall(m, aK+15237)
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
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+46857)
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
	Fn7735(m, aj+66541, 53, aj+2357)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 66547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98279, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn7735(m, ag+66541, 52, ag+2357)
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
	Fn7735(m, af+66541, 52, af+2357)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[98])))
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
func Fn7782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7735(m, ax+66510, 55, ax+2357)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 66516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+98279, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[97])))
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
	aB = Fn7774(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+66516)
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
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	j = Fn7775(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[95])))
	d = Fn7776(m, j, aI)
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
	aL = m.Env.Py_EnterRecursiveCall(m, aK+15237)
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
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+46857)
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
	Fn7735(m, aj+66510, 61, aj+2357)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 66516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98279, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn7735(m, ag+66510, 60, ag+2357)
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
	Fn7735(m, af+66510, 60, af+2357)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[98])))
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
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aC, b, aD, x, y, E, aE, aF, i, r, aG, aH, aI, s, F int32
	var c, G, aJ, H, aK, I, aL, t, aM, aN, aO, J, K, aP, d, L int32
	var aQ, N, aR, O, aS, aT, P, aU, aV, aW, aX, Q, R, e, S, T int32
	var U, V, W, aY, z, aZ, l, X, Y, a0, a1, a2, Z, f, a3, a4 int32
	var A, B, aa, ab, ac, ad, j, n, ae, af, o, ag, ah, ai, aj, C int32
	var ak, k, u, al, am, an, ao, ap, aq, ar, as, at, au, av, g, h int32
	var aw, v, p, ax, ay, w, az, aA, aB, q int32
	var a5 int64
	_, _ = aI, aO
	D = 0
	aC = m.G0
	b = aC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == D {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 36501
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+98279, b)
	a = m.M
b:
	aB = m.G1
	Fn7806(m, aB+36480, 67, aB+1614)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
i:
	L = 68
	if d == 0 {
		g = c
		h = L
		goto a
	}
	aQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[101])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aR)+64))
	if O == 0 {
		goto u
	}
	aS = m.G1
	aT = m.Env.Py_EnterRecursiveCall(m, aS+15237)
	a = m.M
	if aT != 0 {
		goto d
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		e = P
		goto j
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		goto d
	}
	aV = m.G1
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+46857)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		g = c
		h = L
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 68
	if ar != 0 {
		g = c
		h = as
		goto a
	}
	at = d
	au = c
	av = as
v:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = au
	h = av
a:
	aw = m.G1
	Fn7806(m, aw+36480, h, aw+1614)
	a = m.M
	v = g
	p = 0
w:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		q = p
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
x:
	aP = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = aP
	goto i
y:
	if i == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
z:
	aJ = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[100])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if I == 0 {
		goto x
	}
	aL = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = aL
	goto i
g:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto e
h:
	aE = m.G1
	aF = Fn7891(m, l3, l1+l2<<2, b+56, b+52, l2, x, aE+36501)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF < 0 {
		goto y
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 36501
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+98279, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto h
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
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
	W = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[102])))
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, z, aZ)
	a = m.M
	if l == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	f = l
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = m.G43
	if a3 == a4 {
		goto D
	}
	j = 0
	n = f
	ae = b + 60
	af = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	o = Fn7798(m, n, ae, af)
	a = m.M
	if j == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	C = 69
	if o != 0 {
		goto F
	}
	g = e
	h = C
	goto a
u:
	Q = 0
	R = m.Env.PyObject_Call(m, d, N, Q)
	a = m.M
	if R == Q {
		goto d
	}
	e = R
	goto j
p:
	g = e
	h = 69
	goto a
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto G
	}
	a0 = m.G11
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, Y, a1)
	a = m.M
	if a2 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Z = Fn7809(m, z)
	a = m.M
	if Z == 0 {
		goto p
	}
	f = Z
	goto n
D:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
H:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
I:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	j = B
	n = A
	ae = b + 56
	af = 2
	goto E
F:
	ak = 0
	k = m.Env.PyList_New(m, ak)
	a = m.M
	if k == ak {
		goto J
	}
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
		*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
		v = e
		p = u
		goto w
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if k == 0 {
		g = e
		h = C
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(an <= 1073741823) {
		g = e
		h = C
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	ap = 69
	if ao != 0 {
		g = e
		h = ap
		goto a
	}
	at = k
	au = e
	av = ap
	goto v
}
func Fn8618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 15497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+98279, b)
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
	Fn8517(m, as+15472, 205, as+2022)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 15497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+98279, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[106])))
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
	aL = m.G20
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
	aA = Fn8592(m, l3, I, b+64, B, b+80, l2, k, az+15497, B)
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
	av = Fn8592(m, l3, I, b+64, x, b+80, l2, k, au+15497, x)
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
	Fn8499(m, c)
	a = m.M
	aa = m.G1
	Fn8517(m, aa+15472, 216, aa+2022)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[107])))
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
func Fn8693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a9 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 50489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, t+98279, b)
	a = m.M
a:
	av = m.G1
	Fn8647(m, av+50472, 49, av+2104)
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
	Fn8647(m, ao+50472, an, ao+2104)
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
	Fn8647(m, aa+50472, 51, aa+2104)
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
	aK = m.G36
	if aJ != aK {
		goto x
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[109])))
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
	aB = Fn8694(m, l3, l1+l2<<2, b+64, b+76, l2, z, aA+50489)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 50489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+98279, b+32)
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
	Fn8647(m, Z+50472, 51, Z+2104)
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
	aV = m.G35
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
	aN = Fn8695(m, b+64)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aN < 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G36
	aP = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[109])))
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
	aR = m.G36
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
	aY = m.G36
	aZ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109])))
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
	a5 = m.G35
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
	a1 = m.G36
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
func Fn8714(m *base.Module) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	v = Fn8726(m, b+60, b+64, U, V, W, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	w = Fn8726(m, b+56, b+64, aa, ab, ac, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	x = Fn8726(m, b+52, b+64, ag, ah, ai, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	y = Fn8726(m, b+48, b+64, am, an, ao, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	bz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bz
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	z = Fn8726(m, b+44, b+64, au, av, aw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	A = Fn8726(m, b+40, b+64, az, aA, aB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	B = Fn8726(m, b+36, b+64, aF, aG, aH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	C = Fn8726(m, b+32, b+64, aK, aL, aM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	D = Fn8726(m, b+28, b+64, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	E = Fn8726(m, b+24, b+64, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	F = Fn8726(m, b+20, b+64, bi, bj, bk, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	G = Fn8726(m, b+16, b+64, bq, br, bs, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	H = Fn8726(m, b+12, b+64, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191]))) = H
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
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[192])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 50447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+98279, b)
	a = m.M
a:
	aw = m.G1
	Fn8957(m, aw+50432, 36, aw+1199)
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
	Fn8957(m, ap+50432, D, ap+1199)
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
	Fn8957(m, ao+50432, 41, ao+1199)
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
	aR = m.G43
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
	i = Fn8977(m, o, Y, Z)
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[195])))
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
	aN = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, S, aO)
	a = m.M
	if aP == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	T = Fn8998(m, z)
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
	aE = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aF = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[193])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[194])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[196])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[197])))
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
	aA = Fn8997(m, l3, l1+l2<<2, b+56, b+52, l2, v, az+50447)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+98279, b+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[198])))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[199])))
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
func Fn9065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81865
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	R = g + 5792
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
	T = g + 24710
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+98279, b)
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
	Fn9025(m, W+79463, 40, W+1150)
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
	Fn9025(m, at+79463, s, at+1150)
	a = m.M
	i = 0
	goto g
a:
	aZ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[204])))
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
	aB = Fn9066(m, l3, l1+l2<<2, b+64, y, b+56, l2, v, aA+81865, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, l+98279, b+32)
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
	R = g + 6863
	goto t
u:
	S = 1
	goto v
w:
	T = g + 98896
	goto x
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		aP = m.G1
		aQ = m.G6
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		m.Env.PyErr_SetString(m, aR, aP+46286)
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
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[202])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[203])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[205])))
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
func Fn9218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[206])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+98279, b)
	a = m.M
a:
	aq = m.G1
	Fn9098(m, aq+67725, 210, aq+1671)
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
	Fn9098(m, F+67725, 211, F+1671)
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
	B = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[207])))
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
	au = Fn9184(m, l3, l1+l2<<2, b+64, b+76, l2, v, at+67753)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 67753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+98279, b+32)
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
	aG = m.G20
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
	Fn9098(m, am+67725, aj, am+1671)
	a = m.M
	if e != 0 {
		goto l
	}
	g = 0
	goto b
z:
	aL = Fn9192(m, d)
	a = m.M
	e = aL
	goto j
A:
	aK = Fn9191(m, d)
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
	K = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[207])))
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
	Fn9098(m, ai+67725, k, ai+1671)
	a = m.M
	goto l
D:
	aP = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	f = aP
	goto E
F:
	aQ = m.G31
	if f == aQ {
		goto o
	}
	aR = m.G30
	if f == aR {
		goto o
	}
	aS = m.G5
	if f != aS {
		goto G
	}
o:
	aT = m.G31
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
	S = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[207])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[208])))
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
	j = Fn9201(m, i, -1, 1)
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
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[208])))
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
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[210])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+98279, b)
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
	Fn9254(m, as+50550, 551, as+1766)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 50645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+98279, b+32)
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
	aH = m.G20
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
	aA = Fn9343(m, l3, I, b+64, b+80, l2, n, az+50645)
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
	av = Fn9343(m, l3, I, b+64, b+80, l2, n, au+50645)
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
	Fn9232(m, c)
	a = m.M
	aa = m.G1
	Fn9254(m, aa+50550, 552, aa+1766)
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
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[211])))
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
func Fn9421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[212])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 16042
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 98896
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+98279, b+16)
	a = m.M
c:
	am = m.G1
	Fn9254(m, am+16016, 578, am+1766)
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
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[214])))
	aC = m.G31
	if f == F {
		c = aC
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = m.G36
	if G != aD {
		goto t
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aF = m.G30
	aG = m.G31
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
	aK = m.G31
	if c == aK {
		goto l
	}
	aL = m.G30
	if c == aL {
		goto l
	}
	aM = m.G5
	if c != aM {
		goto w
	}
l:
	aN = m.G31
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
	aO = m.G31
	if d == aO {
		goto n
	}
	aP = m.G30
	if d == aP {
		goto n
	}
	aQ = m.G5
	if d != aQ {
		goto z
	}
n:
	aR = m.G31
	R = base.B2i32(d == aR)
A:
	if R != 0 {
		goto B
	}
	S = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		e = S
		goto a
	}
	U = m.G31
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
	B = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[213])))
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
	aq = Fn9343(m, l3, l1+l2<<2, b+72, b+68, l2, t, ap+16042)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 16042
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 98896
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+98279, b+48)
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
	Fn9254(m, aj+16016, 579, aj+1766)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 44931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, af+24481, b)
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
	aH = m.G35
	if G != aH {
		goto I
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aI = m.G30
	aJ = m.G31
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
	aT = m.G17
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[215])))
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
	aX = m.G59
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
func Fn9574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+98279, b+16)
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
	Fn9448(m, as+12399, 198, as+741)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, aj+90986, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+98279, b+64)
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
	aG = Fn9537(m, l3, D, b+96, y, b+128, l2, k, aF+12525, y)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 12525
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, x+90986, b)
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
	ax = Fn9537(m, l3, D, b+96, w, b+128, l2, k, aw+12525, w)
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
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[220])))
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
	Fn9448(m, Z+12399, C, Z+741)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[221])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[222])))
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
func Fn9580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[224])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 35566
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+98279, b)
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
	Fn9448(m, as+35545, 254, as+741)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 35566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, p+98279, b+32)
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[225])))
	aI = m.G8
	F = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aH != F {
		goto x
	}
	V = 24
y:
	aL = m.G8
	W = *(*int32)(unsafe.Add(a, uint32(aL+V)))
	if W == 0 {
		goto o
	}
	aM = m.G8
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[226])))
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
	Fn9448(m, af+35545, 255, af+741)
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
	aA = Fn9537(m, l3, J, b+80, A, b+64, l2, n, az+35566, A)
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
	av = Fn9537(m, l3, J, b+80, w, b+64, l2, n, au+35566, w)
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
	aO = m.G8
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
func Fn9591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9459(m, l0)
	a = m.M
	ac = G
	goto j
a:
	Fn9425(m, l)
	a = m.M
	Fn9425(m, i)
	a = m.M
	Fn9425(m, j)
	a = m.M
	ab = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bO == ab {
		G = ab
		goto b
	}
	bc = m.G1
	Fn9569(m)
	a = m.M
	Fn9448(m, bc+29334, k, bc+741)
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
	bI = m.G20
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
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+30419)
	a = m.M
	E = H
	F = ad
	goto c
C:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		ae = m.G1
		*(*int32)(unsafe.Add(a, uint32(r))) = ae + 91938
		bj = m.G27
		bk = *(*int32)(unsafe.Add(a, uint32(bj)))
		bl = m.Env.PyErr_Format(m, bk, ae+11032, r)
		a = m.M
		E = 0
		F = 375
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = m.G20
	if af == bm {
		goto D
	}
	bn = m.G21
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
	bu = m.G20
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
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[227])))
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
	bz = m.G22
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn9470(m, aC, bA)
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
	bD = m.G20
	if aE == bD {
		goto Q
	}
	bE = m.G21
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
	bK = m.G22
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn9470(m, aS, bL)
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
func Fn9615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aY = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, l+98279, b)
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
	Fn9448(m, aA+88387, 606, aA+741)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+98279, b+32)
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
	aU = m.G43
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
	ai = Fn9439(m, g, af, ag, ah)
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
	Fn9448(m, an+88387, 616, an+741)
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
	aI = Fn9537(m, l3, N, b+64, D, b+80, l2, k, aH+88623, D)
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
	aD = Fn9537(m, l3, N, b+64, z, b+80, l2, k, aC+88623, z)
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
		aR = Fn9616(m, o, n)
		a = m.M
		c = aR
		goto o
	}
M:
	aS = Fn9617(m, o, n)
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
func Fn9969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 41124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+98279, b)
	a = m.M
b:
	ay = m.G1
	Fn9771(m, ay+41102, 973, ay+2156)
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
	Fn9771(m, av+41102, 979, av+2156)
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
	aM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[233])))
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234])))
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
	aS = m.G43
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
	h = Fn9763(m, l, ac, ad)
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
	c = Fn9887(m, h, D, D)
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[235])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[232])))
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
	aC = Fn9873(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, aB+41124, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 41124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+98279, b+32)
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
	Fn9771(m, ar+41102, 982, ar+2156)
	a = m.M
	v = 0
	goto o
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto F
	}
	aO = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, W, aP)
	a = m.M
	if aQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	X = Fn9774(m, A)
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
