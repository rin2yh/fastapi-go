//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p109"
	"unsafe"
)

func Fn1074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, E, aD, F, v, w, G, x, H, aE, aF, I, l, J, y int32
	var aG, n, aH, aI, aJ, o, K, L, p, N, z, A, O, q, P, c int32
	var aK, Q, aL, aM, g, aN, R, S, T, aO, aP, aQ, r, U, V, W int32
	var B, C, X, Y, Z, aa, ab, h, ac, i, ad, e, ae, af, ag, ah int32
	var aR, aS, ai, aT, aj, aU, aV, d, ak, aW, aX, s, al, D, am, an int32
	var ao, ap, aq, ar, as, at, au, av, j, aw, ax, f, t, ay, az, u int32
	var aA, aB, k int32
	var aY int64
	_, _, _ = aJ, aN, aQ
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67881
	aN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	R = g + 6331
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto x
	}
	S = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto z
	}
	T = g + 30434
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+123345, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	W = m.G1
	Fn936(m, W+67852, 15, W+789)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
n:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn961(m, i, ac, ab)
	a = m.M
	if h == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if e == 0 {
		goto B
	}
	aR = m.G5
	if e == aR {
		goto g
	}
	aS = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[2])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if aj == 0 {
		goto C
	}
	aU = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	d = aU
D:
	if d == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	s = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto h
	}
	D = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		an = D
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto h
	}
	an = am
F:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if s == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto q
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
q:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		f = j
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		f = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		k = f
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = f
	goto b
G:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
H:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ab = 1
	h = C
	ac = b + 56
	i = B
	goto n
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
J:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G43
	if aL == aM {
		goto G
	}
	ab = -2147483648
	h = 0
	ac = b + 60
	i = c
	goto n
k:
	switch l2 + -1 {
	case 0:
		z = 0
		goto s
	case 1:
		goto K
	default:
		goto u
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	aE = m.G1
	aF = Fn1068(m, l3, l1+l2<<2, b+56, b+72, l2, v, aE+67881)
	a = m.M
	if aF < 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		y = I
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(F)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
L:
	if l2 != 0 {
		c = y
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		c = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 67881
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 123923
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+123345, b+32)
	a = m.M
	goto d
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto l
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		c = z
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(F)+8))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto c
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	z = p
	goto s
v:
	R = g + 7301
	goto w
x:
	S = 1
	goto y
z:
	T = g + 123923
	goto A
p:
	av = m.G1
	Fn936(m, av+67852, 18, av+789)
	a = m.M
	j = 0
	goto q
B:
	au = m.G1
	Fn936(m, au+67852, 16, au+789)
	a = m.M
	f = 0
	goto i
C:
	aV = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	d = aV
	goto D
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aK, b, G, aL, aM, H, aN, aO, aP, I, aQ, A, aR, o, J int32
	var K, aS, aT, aU, L, N, f, aV, O, aW, P, aX, aY, c, B, Q int32
	var R, S, aZ, T, C, a0, U, a1, a2, g, a3, V, a4, W, a5, a6 int32
	var e, X, Y, a7, Z, D, a8, aa, a9, ba, h, bb, bc, y, i, ab int32
	var ac, ad, ae, bd, af, E, be, ag, j, ah, ai, p, q, aj, r, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, z, ay, az int32
	var aA, aB, n, s, t, u, aC, aD, v, w, x, aE, aF, k, l, aG int32
	var aH, d, bf, aI, bg, aJ int32
	F = 0
	aK = m.G0
	b = aK - 16
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aJ = F
	}
w:
	m.G0 = b + 16
	return aJ
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = bg
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bf == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aI = m.G1
	Fn2373(m, aI+50019, d, aI+2299)
	a = m.M
	goto b
c:
	aV = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if P == 0 {
		goto x
	}
	aX = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	c = aX
y:
	B = 720
	if c != 0 {
		goto z
	}
	Q = 0
	n = f
	s = B
	t = Q
	u = Q
d:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if u == 0 {
		k = s
		l = t
		goto e
	}
	v = s
	w = t
	x = u
j:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		k = v
		l = w
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		k = v
		l = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = v
	l = w
e:
	if l == 0 {
		d = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		d = k
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = k
	goto a
v:
	if l2 != 0 {
		goto A
	}
	d = 720
	goto a
u:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 719
	if l2 == 0 {
		d = H
		goto a
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+78268)
	a = m.M
	d = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, A, aR)
	a = m.M
	if o == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		f = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	f = o
	goto c
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto k
	}
	aS = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	d = 720
	goto a
k:
	L = Fn2376(m, A)
	a = m.M
	if L != 0 {
		f = L
		goto c
	}
	d = 720
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aY = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	c = aY
	goto y
z:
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
	aZ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	C = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if U == 0 {
		goto F
	}
	a1 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, C, T)
	a = m.M
	g = a1
G:
	if g != 0 {
		goto H
	}
	v = 721
	w = 0
	x = c
	goto j
F:
	a2 = m.Env.PyObject_GetAttr(m, C, T)
	a = m.M
	g = a2
	goto G
H:
	a3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[8])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if W == 0 {
		goto I
	}
	a5 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	e = a5
J:
	if e != 0 {
		goto K
	}
	n = g
	s = 721
	t = 0
	u = c
	goto d
I:
	a6 = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	e = a6
	goto J
K:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a7 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[9])))
	D = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aa == 0 {
		goto L
	}
	a9 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, D, Z)
	a = m.M
	h = a9
M:
	if h != 0 {
		goto N
	}
	v = 721
	w = e
	x = c
	goto j
L:
	ba = m.Env.PyObject_GetAttr(m, D, Z)
	a = m.M
	h = ba
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G43
	if bb != bc {
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
Q:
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	bd = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if af == 0 {
		goto R
	}
	j = af
	ah = b
	ai = 2
	p = y
	q = i
S:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
T:
	r = m.Env.PyObject_Vectorcall(m, p, ah, ai, j)
	a = m.M
	if q == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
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
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	au = 720
	if r == 0 {
		d = au
		goto a
	}
	av = Fn2879(m, l0, r, b+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if av == 1 {
		goto U
	}
	if av != 0 {
		d = au
		goto a
	}
	goto b
R:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	n = h
	s = B
	t = e
	u = y
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	be = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	if ag == E {
		n = h
		s = B
		t = e
		u = c
		goto d
	}
	j = ag
	ah = b + 4
	ai = -2147483647
	p = c
	q = E
	goto S
U:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aL, b, y, aM, aN, H, aO, aP, aQ, I, aR, A, aS, s, J int32
	var K, aT, aU, aV, L, h, aW, N, aX, O, aY, aZ, c, t, P, Q int32
	var R, a0, S, B, a1, T, a2, a3, i, a4, U, a5, V, a6, a7, d int32
	var W, X, a8, Y, C, a9, Z, ba, bb, f, bc, bd, D, E, aa, ab int32
	var ac, ad, j, ae, g, af, be, bf, l, ag, u, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, F, av, aw, ax, ay, bg, z int32
	var az, aA, aB, aC, n, k, o, p, aD, aE, v, w, x, aF, aG, q int32
	var r, aH, aI, e, bh, aJ, bi, aK int32
	var bj int64
	G = 0
	aL = m.G0
	b = aL - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aK = G
	}
w:
	m.G0 = b + 32
	return aK
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = bi
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bh == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aJ = m.G1
	Fn2373(m, aJ+35676, e, aJ+2299)
	a = m.M
	goto c
d:
	if r == 0 {
		e = q
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		e = q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
f:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		q = w
		r = x
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		q = w
		r = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
	goto d
b:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if n == 0 {
		q = o
		r = p
		goto d
	}
	v = n
	w = o
	x = p
	goto f
x:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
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
y:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
e:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		goto c
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ay + 1
	goto c
h:
	aW = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if O == 0 {
		goto z
	}
	aY = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aY
A:
	t = 769
	if c != 0 {
		goto B
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
	goto b
v:
	if l2 != 0 {
		goto e
	}
	e = 769
	goto a
u:
	aN = m.G5
	if l2 == aN {
		goto C
	}
	H = 766
	if l2 == 0 {
		e = H
		goto a
	}
	aO = m.G1
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+78268)
	a = m.M
	e = H
	goto a
C:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		h = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	h = s
	goto h
D:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto l
	}
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto E
	}
	e = 769
	goto a
l:
	L = Fn2376(m, A)
	a = m.M
	if L != 0 {
		h = L
		goto h
	}
	e = 769
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
z:
	aZ = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aZ
	goto A
B:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	B = *(*int32)(unsafe.Add(a, uint32(y)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto F
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	i = a2
G:
	if i != 0 {
		goto H
	}
	v = c
	w = 770
	x = 0
	goto f
F:
	a3 = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = a3
	goto G
H:
	a4 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[11])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if V == 0 {
		goto I
	}
	a6 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a6
J:
	if d != 0 {
		goto K
	}
	n = c
	k = i
	o = 770
	p = 0
	goto b
I:
	a7 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a7
	goto J
K:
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
	a8 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(y)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if Z == 0 {
		goto L
	}
	ba = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, C, Y)
	a = m.M
	f = ba
M:
	if f != 0 {
		goto N
	}
	v = c
	w = 770
	x = d
	goto f
L:
	bb = m.Env.PyObject_GetAttr(m, C, Y)
	a = m.M
	f = bb
	goto M
N:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G43
	if bc == bd {
		goto O
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483644
P:
	bj = *(*int64)(unsafe.Add(a, uint32(y)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	be = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	bf = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if l == 0 {
		goto x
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
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ar = 769
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if as == 1 {
		goto y
	}
	if as != 0 {
		e = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
O:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
R:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
S:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = D
	ae = b
	g = E
	af = 5
	goto P
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aL, b, E, aM, aN, F, aO, aP, aQ, G, aR, y, aS, n, H int32
	var I, aT, aU, aV, J, f, aW, K, aX, L, aY, aZ, c, N, O, P int32
	var a0, Q, z, a1, R, a2, a3, g, a4, S, a5, T, a6, a7, e, U int32
	var V, a8, W, A, a9, X, ba, bb, h, bc, bd, v, i, Y, Z, aa int32
	var ab, be, ac, B, bf, ad, j, ae, o, p, af, ag, q, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, C, av, aw, ax, ay int32
	var bg, w, az, aA, aB, aC, l, r, s, aD, aE, t, u, aF, aG, k int32
	var x, aH, aI, d, bh, aJ, bi, aK int32
	D = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto v
	case 1:
		goto w
	default:
		aK = D
	}
x:
	m.G0 = b + 16
	return aK
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = bi
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bh == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aJ = m.G1
	Fn2373(m, aJ+35597, d, aJ+2299)
	a = m.M
	goto b
c:
	x = 933
	if k == 0 {
		d = x
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		d = x
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = x
	goto a
f:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		k = u
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		k = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if r == 0 {
		k = s
		goto c
	}
	t = r
	u = s
	goto f
y:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	l = h
	r = v
	s = e
	goto d
z:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
e:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		goto b
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ay + 1
	goto b
h:
	aW = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if L == 0 {
		goto A
	}
	aY = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aY
B:
	if c != 0 {
		goto C
	}
	N = 0
	l = f
	r = N
	s = N
	goto d
w:
	if l2 != 0 {
		goto e
	}
	d = 933
	goto a
v:
	aN = m.G5
	if l2 == aN {
		goto D
	}
	F = 932
	if l2 == 0 {
		d = F
		goto a
	}
	aO = m.G1
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+78268)
	a = m.M
	d = F
	goto a
D:
	G = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aR, y, aS)
	a = m.M
	if n == 0 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	f = n
	goto h
E:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto m
	}
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, I, aU)
	a = m.M
	if aV != 0 {
		goto F
	}
	d = 933
	goto a
m:
	J = Fn2376(m, y)
	a = m.M
	if J != 0 {
		f = J
		goto h
	}
	d = 933
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
A:
	aZ = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aZ
	goto B
C:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a0 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	z = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if R == 0 {
		goto G
	}
	a2 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, z, Q)
	a = m.M
	g = a2
H:
	if g != 0 {
		goto I
	}
	t = c
	u = 0
	goto f
G:
	a3 = m.Env.PyObject_GetAttr(m, z, Q)
	a = m.M
	g = a3
	goto H
I:
	a4 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[12])))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if T == 0 {
		goto J
	}
	a6 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	e = a6
K:
	if e != 0 {
		goto L
	}
	l = g
	r = c
	s = 0
	goto d
J:
	a7 = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	e = a7
	goto K
L:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	a8 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[9])))
	A = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if X == 0 {
		goto M
	}
	ba = m.T0[X].(func(*base.Module, int32, int32) int32)(m, A, W)
	a = m.M
	h = ba
N:
	if h == 0 {
		t = c
		u = e
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G43
	if bc != bd {
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
P:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
Q:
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	if ac == 0 {
		goto y
	}
	j = ac
	ae = b
	o = v
	p = i
	af = 2
R:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	q = m.Env.PyObject_Vectorcall(m, o, ae, af, j)
	a = m.M
	if p == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	ar = 933
	if q == 0 {
		d = ar
		goto a
	}
	as = Fn2879(m, l0, q, b+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if as == 1 {
		goto z
	}
	if as != 0 {
		d = ar
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
M:
	bb = m.Env.PyObject_GetAttr(m, A, W)
	a = m.M
	h = bb
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bf = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ad == B {
		l = h
		r = c
		s = e
		goto d
	}
	j = ad
	ae = b + 4
	o = c
	p = B
	af = -2147483647
	goto R
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aL, b, y, aM, aN, H, aO, aP, aQ, I, aR, A, aS, s, J int32
	var K, aT, aU, aV, L, h, aW, N, aX, O, aY, aZ, c, t, P, Q int32
	var R, a0, S, B, a1, T, a2, a3, i, a4, U, a5, V, a6, a7, d int32
	var W, X, a8, Y, C, a9, Z, ba, bb, f, bc, bd, D, E, aa, ab int32
	var ac, ad, j, ae, g, af, be, bf, bg, l, ag, u, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, F, av, aw, ax, ay, bh int32
	var z, az, aA, aB, aC, n, k, o, p, aD, aE, v, w, x, aF, aG int32
	var q, r, aH, aI, e, bi, aJ, bj, aK int32
	G = 0
	aL = m.G0
	b = aL - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aK = G
	}
w:
	m.G0 = b + 32
	return aK
j:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = bj
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bi == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aJ = m.G1
	Fn2373(m, aJ+60988, e, aJ+2299)
	a = m.M
	goto c
d:
	if r == 0 {
		e = q
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		e = q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
f:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		q = w
		r = x
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		q = w
		r = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	r = x
	goto d
b:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if n == 0 {
		q = o
		r = p
		goto d
	}
	v = n
	w = o
	x = p
	goto f
x:
	if g == 0 {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		n = j
		k = f
		o = t
		p = d
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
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
y:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
e:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		goto c
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ay + 1
	goto c
h:
	aW = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if O == 0 {
		goto z
	}
	aY = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aY
A:
	t = 965
	if c != 0 {
		goto B
	}
	P = 0
	n = P
	k = h
	o = t
	p = P
	goto b
v:
	if l2 != 0 {
		goto e
	}
	e = 965
	goto a
u:
	aN = m.G5
	if l2 == aN {
		goto C
	}
	H = 964
	if l2 == 0 {
		e = H
		goto a
	}
	aO = m.G1
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+78268)
	a = m.M
	e = H
	goto a
C:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		h = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	h = s
	goto h
D:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto l
	}
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto E
	}
	e = 965
	goto a
l:
	L = Fn2376(m, A)
	a = m.M
	if L != 0 {
		h = L
		goto h
	}
	e = 965
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
z:
	aZ = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aZ
	goto A
B:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	B = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto F
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	i = a2
G:
	if i != 0 {
		goto H
	}
	v = c
	w = 966
	x = 0
	goto f
F:
	a3 = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = a3
	goto G
H:
	a4 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[13])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if V == 0 {
		goto I
	}
	a6 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	d = a6
J:
	if d != 0 {
		goto K
	}
	n = c
	k = i
	o = 966
	p = 0
	goto b
I:
	a7 = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	d = a7
	goto J
K:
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
	a8 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if Z == 0 {
		goto L
	}
	ba = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, C, Y)
	a = m.M
	f = ba
M:
	if f != 0 {
		goto N
	}
	v = c
	w = 966
	x = d
	goto f
L:
	bb = m.Env.PyObject_GetAttr(m, C, Y)
	a = m.M
	f = bb
	goto M
N:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G43
	if bc == bd {
		goto O
	}
	j = c
	ae = b | 4
	g = 0
	af = -2147483645
P:
	be = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	bg = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[10])))
	if l == 0 {
		goto x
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
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ar = 965
	if u == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, u, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if as == 1 {
		goto y
	}
	if as != 0 {
		e = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
O:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
R:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
S:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = D
	ae = b
	g = E
	af = 4
	goto P
}
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aH, b, s, aI, aJ, G, aK, aL, aM, H, aN, A, aO, t, I int32
	var J, aP, aQ, aR, K, L, h, aS, N, aT, O, aU, aV, c, u, P int32
	var Q, R, aW, S, B, aX, T, aY, aZ, i, a0, U, a1, V, a2, a3 int32
	var d, W, X, a4, Y, C, a5, Z, a6, a7, f, a8, a9, D, E, aa int32
	var ab, ac, ad, j, g, ae, af, ba, bb, bc, bd, be, l, ag, v, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, z, av, aw int32
	var ax, ay, n, k, o, p, az, aA, w, x, y, aB, aC, q, r, aD int32
	var aE, e, bf, aF, bg, aG int32
	F = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bg
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto h
a:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bf == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	aF = m.G1
	Fn2373(m, aF+5530, e, aF+2299)
	a = m.M
	goto c
d:
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto w
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aU
x:
	u = 1037
	if c != 0 {
		goto y
	}
	P = 0
	n = P
	k = h
	o = u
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
	w = n
	x = o
	y = p
j:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		q = x
		r = y
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		q = x
		r = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = x
	r = y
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
	e = 1037
	goto a
t:
	aJ = m.G5
	if l2 == aJ {
		goto A
	}
	G = 1030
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
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if t == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		h = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	h = t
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
	e = 1037
	goto a
k:
	K = Fn2376(m, A)
	a = m.M
	if K != 0 {
		h = K
		goto d
	}
	e = 1037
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
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	B = *(*int32)(unsafe.Add(a, uint32(s)+24))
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
	w = c
	x = 1038
	y = 0
	goto j
E:
	aZ = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	i = aZ
	goto F
G:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[14])))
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
	o = 1038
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
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(s)+24))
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
	w = c
	x = 1043
	y = d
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
	g = 0
	ae = b | 4
	af = -2147483643
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	be = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	if l == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
Q:
	v = m.Env.PyObject_Vectorcall(m, j, ae, af, l)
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
	ar = 1037
	if v == 0 {
		e = ar
		goto a
	}
	as = Fn2879(m, l0, v, b+28)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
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
	g = E
	ae = b
	af = 6
	goto O
P:
	if g == 0 {
		n = j
		k = f
		o = u
		p = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		n = j
		k = f
		o = u
		p = d
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		n = j
		k = f
		o = u
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = j
	k = f
	o = u
	p = d
	goto b
R:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G25
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 61832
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
	aZ = m.G29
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
	bd = Fn3275(m, c)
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
	aQ = Fn3263(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 61860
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
	bs = m.G26
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+77896)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[15])))
	if al != bf {
		goto I
	}
	am = Fn3268(m, c, l1, l2, l3)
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
	a5 = m.G14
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
	bb = m.G14
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn3264(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn3268(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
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
	t = Fn3271(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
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
	bp = Fn3276(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn3263(m, l0, l, b+60, ay)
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
	Fn3266(m, az, aD, 0)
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
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+69744)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+49744)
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
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+114090, b)
	a = m.M
	y = n
	goto af
H:
	Fn3266(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn4231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, w, x, D, aC, aD, g, q, aE, aF, aG, r, E int32
	var f, aH, F, aI, G, aJ, s, aK, aL, aM, H, I, aN, j, J, K int32
	var aO, L, aP, y, aQ, l, N, O, aR, aS, aT, P, aU, Q, aV, R int32
	var aW, aX, c, S, T, U, aY, aZ, V, W, z, X, Y, Z, d, a0 int32
	var a1, t, h, aa, ab, ac, ad, ae, a2, af, A, ag, a3, ah, n, i int32
	var o, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, u, B, au int32
	var av, e, aw, k, v, ax, ay, az, p int32
	var a4 int64
	_, _ = aG, aM
	C = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aB = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == C {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 30089
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 123923
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+123345, b)
	a = m.M
b:
	az = m.G1
	Fn3995(m, az+29504, 154, az+2329)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
i:
	if j != 0 {
		goto u
	}
	e = 155
a:
	aw = m.G1
	Fn3995(m, aw+29504, e, aw+2329)
	a = m.M
	k = 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		p = k
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto c
v:
	aN = m.Env.PyObject_GetAttr(m, f, F)
	a = m.M
	j = aN
	goto i
w:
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
d:
	aH = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if G == 0 {
		goto v
	}
	aJ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	j = aJ
	goto i
g:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	f = r
	goto d
h:
	aC = m.G1
	aD = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, w, aC+30089)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD < 0 {
		goto w
	}
	if l2 != 0 {
		f = g
		goto d
	}
	if g != 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 30089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+123345, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
u:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aO = m.G5
	if j != aO {
		goto z
	}
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if l == 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	d = l
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G43
	if a0 != a1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
C:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ae = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24])))
	if af == 0 {
		goto E
	}
	n = t
	i = af
	o = h
	ai = b + 56
	aj = 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
G:
	al = m.Env.PyObject_Vectorcall(m, n, ai, aj, i)
	a = m.M
	if o == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if al != 0 {
		k = al
		goto j
	}
	e = 156
	goto a
z:
	aU = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[19])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if R == 0 {
		goto H
	}
	aW = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aW
I:
	S = 158
	if c == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	z = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		Y = z
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	Y = X
K:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if V == 0 {
		e = S
		goto a
	}
	k = V
	goto j
A:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto p
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, O, aS)
	a = m.M
	if aT != 0 {
		goto L
	}
	e = 156
	goto a
p:
	P = Fn3998(m, y)
	a = m.M
	if P != 0 {
		d = P
		goto l
	}
	e = 156
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
H:
	aX = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = aX
	goto I
q:
	B = 156
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		e = B
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		e = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = B
	goto a
E:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	u = t
	goto q
B:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	ag = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	if ah == A {
		u = d
		goto q
	}
	n = d
	i = ah
	o = A
	ai = b + 60
	aj = -2147483648
	goto F
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, w, x, D, aC, aD, g, q, aE, aF, aG, r, E int32
	var f, aH, F, aI, G, aJ, s, aK, aL, aM, H, I, aN, j, J, K int32
	var aO, L, aP, y, aQ, l, N, O, aR, aS, aT, P, aU, Q, aV, R int32
	var aW, aX, c, S, T, U, aY, aZ, V, W, z, X, Y, Z, d, a0 int32
	var a1, t, h, aa, ab, ac, ad, ae, a2, af, A, ag, a3, ah, n, i int32
	var o, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, u, B, au int32
	var av, e, aw, k, v, ax, ay, az, p int32
	var a4 int64
	_, _ = aG, aM
	C = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aB = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == C {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 30089
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 123923
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+123345, b)
	a = m.M
b:
	az = m.G1
	Fn3995(m, az+29672, 529, az+2329)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
i:
	if j != 0 {
		goto u
	}
	e = 530
a:
	aw = m.G1
	Fn3995(m, aw+29672, e, aw+2329)
	a = m.M
	k = 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		p = k
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto c
v:
	aN = m.Env.PyObject_GetAttr(m, f, F)
	a = m.M
	j = aN
	goto i
w:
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
d:
	aH = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[25])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if G == 0 {
		goto v
	}
	aJ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	j = aJ
	goto i
g:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	f = r
	goto d
h:
	aC = m.G1
	aD = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, w, aC+30089)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD < 0 {
		goto w
	}
	if l2 != 0 {
		f = g
		goto d
	}
	if g != 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 30089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+123345, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
u:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aO = m.G5
	if j != aO {
		goto z
	}
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if l == 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	d = l
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G43
	if a0 != a1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
C:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ae = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24])))
	if af == 0 {
		goto E
	}
	n = t
	i = af
	o = h
	ai = b + 56
	aj = 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
G:
	al = m.Env.PyObject_Vectorcall(m, n, ai, aj, i)
	a = m.M
	if o == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if al != 0 {
		k = al
		goto j
	}
	e = 531
	goto a
z:
	aU = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[26])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if R == 0 {
		goto H
	}
	aW = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aW
I:
	S = 533
	if c == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	z = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		Y = z
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	Y = X
K:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if V == 0 {
		e = S
		goto a
	}
	k = V
	goto j
A:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto p
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, O, aS)
	a = m.M
	if aT != 0 {
		goto L
	}
	e = 531
	goto a
p:
	P = Fn3998(m, y)
	a = m.M
	if P != 0 {
		d = P
		goto l
	}
	e = 531
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
H:
	aX = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = aX
	goto I
q:
	B = 531
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		e = B
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		e = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = B
	goto a
E:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	u = t
	goto q
B:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	ag = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	if ah == A {
		u = d
		goto q
	}
	n = d
	i = ah
	o = A
	ai = b + 60
	aj = -2147483648
	goto F
}
func Fn4434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G25
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 61832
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
	aZ = m.G29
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
	bd = Fn4440(m, c)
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
	aQ = Fn4428(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 61860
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
	bs = m.G26
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+77896)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[28])))
	if al != bf {
		goto I
	}
	am = Fn4434(m, c, l1, l2, l3)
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
	a5 = m.G14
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
	bb = m.G14
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn4429(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[29])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn4434(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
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
	t = Fn4403(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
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
	bp = Fn4441(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn4428(m, l0, l, b+60, ay)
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
	Fn4432(m, az, aD, 0)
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
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+69744)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+49744)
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
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+114090, b)
	a = m.M
	y = n
	goto af
H:
	Fn4432(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn4721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aF, b, L, N, z, A, O, B, P, C, Q, aG, aH, R, k int32
	var S, l, aI, D, aJ, n, T, E, F, U, G, V, o, W, g, aK int32
	var X, Y, aL, aM, aN, e, Z, p, H, I, aa, aO, ab, ac, f, aP int32
	var aQ, ad, ae, af, ag, c, ah, ai, aj, aR, h, aS, aT, aU, aV, aW int32
	var q, ak, al, J, am, i, an, K, ao, ap, d, r, aq, ar, s, as int32
	var at, t, au, av, aw, u, aX, aY, aZ, v, ax, ay, w, az, aA, x int32
	var aB, aC, aD, j int32
	var a0, a1, aE int64
	_, _, _, _ = aK, aN, aP, aZ
	y = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58930
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	aK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	X = g + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 2 {
		goto w
	}
	Y = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, g+123345, b)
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
	Fn4407(m, aD+58852, 385, aD+2647)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 58930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+123345, b+32)
	a = m.M
	goto e
a:
	Z = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	if aa < 1 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aO != 20 {
		goto p
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34]))) = ac
	f = *(*int32)(unsafe.Add(a, uint32(ab+932916+ac<<2)+2084))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(f))) = aE
	aP = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
B:
	aR = m.G2
	h = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	q = Fn4676(m, aS, aR+2772, aT, c, aU, aV, aW)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = J
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		d = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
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
		E = y
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aG = m.G1
	aH = Fn4667(m, l3, l1+l2<<2, b+64, b+80, l2, z, aG+58930)
	a = m.M
	if aH < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R != 0 {
		l = R
		goto D
	}
	k = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = k
D:
	if 1 < uint32(l2) {
		e = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aI == 0 {
		aw = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		e = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+D<<2)))
	if aJ == 0 {
		aw = D
		goto o
	}
	e = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		e = E
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(N)+8))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	e = o
	goto a
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	E = n
	goto r
u:
	X = g + 7301
	goto v
w:
	Y = 2
	goto x
h:
	an = m.G1
	Fn4407(m, an+58852, 385, an+2647)
	a = m.M
	K = 0
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		d = K
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		d = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = K
	goto d
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ad = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ad != 0 {
		c = ad
		goto y
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		i = ae
		goto h
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	i = ag
	goto h
}
func Fn4753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aU, b, N, F, G, O, H, P, I, Q, aV, aW, e, aX, R int32
	var aY, S, p, T, aZ, U, a0, V, q, W, a1, X, a2, r, Y, Z int32
	var s, aa, J, K, g, ab, a3, ac, a4, ad, ae, af, a5, ag, a6, ah int32
	var t, u, L, a7, ai, a8, h, a9, aj, ak, ba, bb, bc, al, am, v int32
	var an, ao, w, ap, aq, ar, x, y, as, i, j, k, at, z, au, bd int32
	var av, aw, f, be, bf, ax, ay, az, aA, c, aB, aC, aD, bg, A, bh int32
	var bi, aE, bj, B, aF, aG, l, aH, aI, aJ, aK, aL, aM, d, C, aN int32
	var aO, D, aP, aQ, E, aR, aS, n int32
	var bk, bl, aT int64
	_, _, _ = a9, bc, be
	o = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	N = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	if l3 == o {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto a
	}
	if F == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44095
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	a9 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto w
	}
	aj = h + 6331
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 0 {
		goto y
	}
	ak = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, h+123345, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	ar = m.G1
	Fn4407(m, ar+44073, 567, ar+2647)
	a = m.M
	n = 0
b:
	m.G0 = b + 64
	return n
g:
	at = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42])))
	if au < 1 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bd != 20 {
		goto o
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[42]))) = aw
	f = *(*int32)(unsafe.Add(a, uint32(av+932916+aw<<2)+2624))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(f))) = aT
	be = m.Env.PyObject_Init(m, f, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
D:
	bg = m.G2
	A = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	B = Fn4676(m, bh, bg+2787, bi, c, aE, aE, bj)
	a = m.M
	if B == 0 {
		l = c
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		d = B
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG == 0 {
		aL = c
		aM = B
		goto p
	}
	d = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		n = d
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		n = d
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		n = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = d
	goto b
d:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	i = x
	j = y
	k = as
	goto g
E:
	if e == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
k:
	switch l2 {
	case 0:
		goto F
	case 1:
		J = 0
		K = o
		goto q
	case 2:
		Z = o
		goto r
	case 3:
		goto G
	default:
		goto v
	}
l:
	aV = m.G1
	aW = Fn4667(m, l3, l1+l2<<2, b+32, b+48, l2, F, aV+44095)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aW < 0 {
		goto E
	}
	if e != 0 {
		p = e
		goto H
	}
	aX = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < R {
		goto I
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	p = S
H:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		q = T
		goto J
	}
	aZ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < U {
		goto K
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = U + 1
K:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	q = V
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W != 0 {
		i = p
		j = q
		k = W
		goto g
	}
	a1 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < X {
		x = p
		y = q
		goto d
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = X + 1
	x = p
	y = q
	goto d
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto m
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	goto n
s:
	if L != 0 {
		i = t
		j = u
		k = L
		goto g
	}
	a7 = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ai {
		x = t
		y = u
		goto d
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = ai + 1
	x = t
	y = u
	goto d
t:
	a5 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ag {
		goto O
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	t = ae
	u = ah
	L = af
	goto s
F:
	a3 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ac {
		goto P
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = ad
	af = 0
	goto t
q:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	if J == 0 {
		ae = g
		af = K
		goto t
	}
	t = g
	u = J
	L = K
	goto s
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	J = s
	K = Z
	goto q
G:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	Z = r
	goto r
w:
	aj = h + 7301
	goto x
y:
	ak = 0
	goto z
p:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aM
	goto c
h:
	aH = m.G1
	Fn4407(m, aH+44073, 567, aH+2647)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		d = 0
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	aK = 0
	if aJ != 0 {
		d = aK
		goto c
	}
	aL = l
	aM = aK
	goto p
o:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ax = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto A
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		l = ay
		goto h
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	l = aA
	goto h
}
func Fn4755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aU, b, N, F, G, O, H, P, I, Q, aV, aW, e, aX, R int32
	var aY, S, p, T, aZ, U, a0, V, q, W, a1, X, a2, r, Y, Z int32
	var s, aa, J, K, g, ab, a3, ac, a4, ad, ae, af, a5, ag, a6, ah int32
	var t, u, L, a7, ai, a8, h, a9, aj, ak, ba, bb, bc, al, am, v int32
	var an, ao, w, ap, aq, ar, x, y, as, i, j, k, at, z, au, bd int32
	var av, aw, f, be, bf, ax, ay, az, aA, c, aB, aC, aD, bg, A, bh int32
	var bi, aE, bj, B, aF, aG, l, aH, aI, aJ, aK, aL, aM, d, C, aN int32
	var aO, D, aP, aQ, E, aR, aS, n int32
	var bk, bl, aT int64
	_, _, _ = a9, bc, be
	o = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	N = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	if l3 == o {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto a
	}
	if F == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44095
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	a9 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto w
	}
	aj = h + 6331
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 0 {
		goto y
	}
	ak = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, h+123345, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	ar = m.G1
	Fn4407(m, ar+44073, 575, ar+2647)
	a = m.M
	n = 0
b:
	m.G0 = b + 64
	return n
g:
	at = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[45])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46])))
	if au < 1 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bd != 20 {
		goto o
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46]))) = aw
	f = *(*int32)(unsafe.Add(a, uint32(av+932916+aw<<2)+2660))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(f))) = aT
	be = m.Env.PyObject_Init(m, f, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
D:
	bg = m.G2
	A = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	B = Fn4676(m, bh, bg+2788, bi, c, aE, aE, bj)
	a = m.M
	if B == 0 {
		l = c
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		d = B
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG == 0 {
		aL = c
		aM = B
		goto p
	}
	d = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		n = d
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		n = d
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		n = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = d
	goto b
d:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	i = x
	j = y
	k = as
	goto g
E:
	if e == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
k:
	switch l2 {
	case 0:
		goto F
	case 1:
		J = 0
		K = o
		goto q
	case 2:
		Z = o
		goto r
	case 3:
		goto G
	default:
		goto v
	}
l:
	aV = m.G1
	aW = Fn4667(m, l3, l1+l2<<2, b+32, b+48, l2, F, aV+44095)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aW < 0 {
		goto E
	}
	if e != 0 {
		p = e
		goto H
	}
	aX = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < R {
		goto I
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	p = S
H:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		q = T
		goto J
	}
	aZ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < U {
		goto K
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = U + 1
K:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	q = V
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W != 0 {
		i = p
		j = q
		k = W
		goto g
	}
	a1 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < X {
		x = p
		y = q
		goto d
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = X + 1
	x = p
	y = q
	goto d
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto m
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	goto n
s:
	if L != 0 {
		i = t
		j = u
		k = L
		goto g
	}
	a7 = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ai {
		x = t
		y = u
		goto d
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = ai + 1
	x = t
	y = u
	goto d
t:
	a5 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ag {
		goto O
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	t = ae
	u = ah
	L = af
	goto s
F:
	a3 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ac {
		goto P
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = ad
	af = 0
	goto t
q:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	if J == 0 {
		ae = g
		af = K
		goto t
	}
	t = g
	u = J
	L = K
	goto s
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	J = s
	K = Z
	goto q
G:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	Z = r
	goto r
w:
	aj = h + 7301
	goto x
y:
	ak = 0
	goto z
p:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aM
	goto c
h:
	aH = m.G1
	Fn4407(m, aH+44073, 575, aH+2647)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		d = 0
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	aK = 0
	if aJ != 0 {
		d = aK
		goto c
	}
	aL = l
	aM = aK
	goto p
o:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ax = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto A
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		l = ay
		goto h
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	l = aA
	goto h
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aU, b, N, F, G, O, H, P, I, Q, aV, aW, e, aX, R int32
	var aY, S, p, T, aZ, U, a0, V, q, W, a1, X, a2, r, Y, Z int32
	var s, aa, J, K, g, ab, a3, ac, a4, ad, ae, af, a5, ag, a6, ah int32
	var t, u, L, a7, ai, a8, h, a9, aj, ak, ba, bb, bc, al, am, v int32
	var an, ao, w, ap, aq, ar, x, y, as, i, j, k, at, z, au, bd int32
	var av, aw, f, be, bf, ax, ay, az, aA, c, aB, aC, aD, bg, A, bh int32
	var bi, aE, bj, B, aF, aG, l, aH, aI, aJ, aK, aL, aM, d, C, aN int32
	var aO, D, aP, aQ, E, aR, aS, n int32
	var bk, bl, aT int64
	_, _, _ = a9, bc, be
	o = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	N = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	if l3 == o {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F <= -1 {
		goto a
	}
	if F == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44095
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	a9 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto w
	}
	aj = h + 6331
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 0 {
		goto y
	}
	ak = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, h+123345, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	ar = m.G1
	Fn4407(m, ar+44073, 583, ar+2647)
	a = m.M
	n = 0
b:
	m.G0 = b + 64
	return n
g:
	at = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[48])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[49])))
	if au < 1 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bd != 20 {
		goto o
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[49]))) = aw
	f = *(*int32)(unsafe.Add(a, uint32(av+932916+aw<<2)+2696))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(f))) = aT
	be = m.Env.PyObject_Init(m, f, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
D:
	bg = m.G2
	A = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	B = Fn4676(m, bh, bg+2789, bi, c, aE, aE, bj)
	a = m.M
	if B == 0 {
		l = c
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		d = B
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG == 0 {
		aL = c
		aM = B
		goto p
	}
	d = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		n = d
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		n = d
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		n = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = d
	goto b
d:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	i = x
	j = y
	k = as
	goto g
E:
	if e == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
k:
	switch l2 {
	case 0:
		goto F
	case 1:
		J = 0
		K = o
		goto q
	case 2:
		Z = o
		goto r
	case 3:
		goto G
	default:
		goto v
	}
l:
	aV = m.G1
	aW = Fn4667(m, l3, l1+l2<<2, b+32, b+48, l2, F, aV+44095)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aW < 0 {
		goto E
	}
	if e != 0 {
		p = e
		goto H
	}
	aX = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < R {
		goto I
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	p = S
H:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		q = T
		goto J
	}
	aZ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < U {
		goto K
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = U + 1
K:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	q = V
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W != 0 {
		i = p
		j = q
		k = W
		goto g
	}
	a1 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < X {
		x = p
		y = q
		goto d
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = X + 1
	x = p
	y = q
	goto d
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto m
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	goto n
s:
	if L != 0 {
		i = t
		j = u
		k = L
		goto g
	}
	a7 = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ai {
		x = t
		y = u
		goto d
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = ai + 1
	x = t
	y = u
	goto d
t:
	a5 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ag {
		goto O
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	t = ae
	u = ah
	L = af
	goto s
F:
	a3 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ac {
		goto P
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = ad
	af = 0
	goto t
q:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	if J == 0 {
		ae = g
		af = K
		goto t
	}
	t = g
	u = J
	L = K
	goto s
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	J = s
	K = Z
	goto q
G:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	Z = r
	goto r
w:
	aj = h + 7301
	goto x
y:
	ak = 0
	goto z
p:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aM
	goto c
h:
	aH = m.G1
	Fn4407(m, aH+44073, 583, aH+2647)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		d = 0
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	aK = 0
	if aJ != 0 {
		d = aK
		goto c
	}
	aL = l
	aM = aK
	goto p
o:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ax = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto A
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		l = ay
		goto h
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	l = aA
	goto h
}
func Fn4800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G25
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 61832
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
	aZ = m.G29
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
	bd = Fn4807(m, c)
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
	aQ = Fn4795(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 61860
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
	bs = m.G26
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+77896)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[51])))
	if al != bf {
		goto I
	}
	am = Fn4800(m, c, l1, l2, l3)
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
	a5 = m.G14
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
	bb = m.G14
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn4796(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[52])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn4800(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[53])))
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
	t = Fn4803(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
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
	bp = Fn4808(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn4795(m, l0, l, b+60, ay)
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
	Fn4798(m, az, aD, 0)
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
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+69744)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+49744)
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
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+114090, b)
	a = m.M
	y = n
	goto af
H:
	Fn4798(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, aU, aV, P, aW, aX, aY, aZ, Q, c, R, a0, d, a1, a2 int32
	var a3, a4, S, a5, T, z, U, A, B, V, W, C, X, a6, i, Y int32
	var D, E, Z, a7, aa, F, f, a8, a9, ba, r, G, ab, H, ac, bb int32
	var ad, I, ae, bc, af, j, J, bd, K, be, ag, ah, ai, s, aj, ak int32
	var bf, al, bg, am, bh, bi, bj, an, bk, bl, bm, k, ao, ap, bn, aq int32
	var ar, as, t, at, au, g, av, aw, bo, L, u, ax, ay, bp, bq, l int32
	var az, aA, aB, aC, aD, aE, br, aF, bs, bt, bu, bv, bw, v, bx, N int32
	var aG, aH, by, bz, bA, bB, w, aI, aJ, bC, bD, bE, bF, aK, aL, bG int32
	var O, h, n, aM, aN, aO, bH, bI, bJ, bK, bL, bM, bN, bO, o, p int32
	var x, bP, y, aP, aQ, q, aR, aS, e int32
	_, _, _, _ = bm, bq, bL, bP
	aT = m.G0
	b = aT - 64
	m.G0 = b
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aV)
	if aU == 0 {
		goto y
	}
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = m.G25
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aW {
		goto z
	}
	Q = 61832
A:
	m.Env.PyErr_SetString(m, aZ, P+Q)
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
	a0 = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l1 == d {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a3&64 == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	if -1 < S {
		goto o
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a5&64 == 0 {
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
	be = Fn5056(m, c)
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
	if 0 <= be {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aR = Fn5045(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aR != 1 {
		goto H
	}
	e = aS
	goto b
z:
	Q = 61860
	goto A
g:
	br = m.G5
	if l3 == br {
		v = 0
		goto j
	}
	aF = 0
	if l3 == aF {
		v = aF
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bt = m.G26
	if bs == bt {
		v = l3
		goto j
	}
	bu = m.G1
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+77896)
	a = m.M
	goto a
G:
	bf = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[54])))
	if al != bg {
		goto I
	}
	am = Fn5050(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bo)
	e = g
	goto b
h:
	bd = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bd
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
	a6 = m.G14
	i = base.B2i32(d == a6)
	goto c
K:
	E = d + 16
	Z = D
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a7 {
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
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+84))
	if -1 < a9 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ba&64 == 0 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if bb == f {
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
	bc = m.G14
	if f == bc {
		j = r
		goto e
	}
	goto d
W:
	Fn5046(m, l0)
	a = m.M
	goto g
I:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	if al == bi {
		bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5050(m, bj, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[56])))
	bm = m.Env.PyObject_GetOptionalAttr(m, c, bl, b+32)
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
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	as = 0
	t = Fn5016(m, k, b+32|4, ar+base.B2i32(l3 != as)|-2147483648, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		g = t
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = Fn5057(m, bp, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = 0
	aA = Fn5045(m, l0, l, b+60, az)
	a = m.M
	if l == az {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 1 {
		e = aE
		goto b
	}
	Fn5048(m, aA, aE, 0)
	a = m.M
	e = aD
	goto b
j:
	bx = m.G5
	if l2 == bx {
		goto aa
	}
	N = l2
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if aH&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aG
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bP = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aH {
		goto u
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bB&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aI&1073741824 == 0 {
		aK = aI
		goto v
	}
	aJ = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aJ
	x = l1
	goto m
ad:
	by = m.G1
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+69744)
	a = m.M
	goto a
u:
	bM = m.G1
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+49744)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if bH&64 == 0 {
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
	if aK&67108864 == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aL {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
	h = l2
	goto n
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	aK = bF
	goto v
ag:
	bD = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bD
	goto x
ah:
	bC = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bC + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aJ
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bG = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bG
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	bI = m.G1
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, bI+114090, b)
	a = m.M
	y = n
	goto af
H:
	Fn5048(m, aR, aS, 0)
	a = m.M
	e = q
	goto b
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, az, b, u, g, J, v, K, w, L, x, N, y, O, z, P int32
	var aA, Q, aB, A, R, B, S, C, T, D, U, E, V, h, aC, aD int32
	var aE, aF, W, aG, X, F, Y, G, aH, Z, aa, H, c, d, aI, aJ int32
	var aK, aL, ab, aM, ac, aN, i, ad, ae, j, af, ag, k, ah, ai, l int32
	var aj, ak, aO, n, al, aP, am, aQ, aR, e, o, aS, aT, aU, p, an int32
	var ao, q, ap, aq, r, ar, as, s, at, au, t, av, aw, ax, f int32
	var ay, aV, aW, aX int64
	_, _ = aE, aU
	I = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == I {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto n
	}
	J = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, h+123345, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ax = m.G1
	Fn5024(m, ax+48880, 61, ax+2224)
	a = m.M
	f = 0
e:
	m.G0 = b + 128
	return f
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30434
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, o+123345, b+32)
	a = m.M
	goto c
w:
	e = d + 2
	goto a
x:
	e = d + 3
	goto a
b:
	aM = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ac {
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aO = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		f = aO
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = m.G5
	if 1073741823 < al {
		f = aP
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	aQ = m.G5
	if am != 0 {
		f = aQ
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aR = m.G5
	f = aR
	goto e
s:
	X = (1 - l2) & 3
	if X == 0 {
		H = l2
		goto z
	}
	F = b + 96 + l2<<2
	Y = X
	G = l2
A:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if aH == 0 {
		e = G
		goto a
	}
	Z = G + 1
	aa = Y + -1
	if aa != 0 {
		F = F + 4
		Y = aa
		G = Z
		goto A
	}
	H = Z
z:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + H<<2
	d = H
B:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		e = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto C
	}
	e = d + 1
	goto a
t:
	aF = m.G1
	W = 0
	aG = Fn5240(m, l3, J, b+64, b+96, l2, g, aF+48936, W)
	a = m.M
	if aG < W {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aA = m.G1
	Q = 0
	aB = Fn5240(m, l3, J, b+64, b+96, l2, g, aA+48936, Q)
	a = m.M
	if aB < Q {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto p
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto q
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto r
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ab = d + 4
	if ab != 5 {
		c = c + 16
		d = ab
		goto B
	}
	goto b
	goto b
}
func Fn5298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aF, b, J, z, A, K, B, L, C, N, aG, O, aH, P, aI int32
	var k, Q, l, aJ, D, aK, n, R, E, F, S, G, T, aL, o, U int32
	var g, aM, V, W, aN, aO, aP, e, X, p, H, I, Y, aQ, Z, aa int32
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
	J = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 47950
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6331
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
	aP = m.Env.PyErr_Format(m, aO, g+123345, b)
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
	Fn5024(m, aD+47916, 354, aD+2224)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47950
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+123345, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[63])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[64])))
	if Y < 1 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aQ != 20 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+936884+aa<<2)+2296))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
B:
	aT = m.G2
	h = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	q = Fn5250(m, aU, aT+3176, aV, c, aW, aX, aY)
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
		E = y
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aG = m.G1
	O = 0
	aH = Fn5240(m, l3, l1+l2<<2, b+64, b+80, l2, z, aG+47950, O)
	a = m.M
	if aH < O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P != 0 {
		l = P
		goto D
	}
	aI = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[62])))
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
	D = l2 + 1
	if D == 2 {
		e = l
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+D<<2)))
	if aK == 0 {
		aw = D
		goto o
	}
	e = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		e = E
		goto a
	}
	aL = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[62])))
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
	E = n
	goto r
u:
	V = g + 7301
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
	Fn5024(m, ak+47916, 354, ak+2224)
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
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, aU, aV, P, aW, aX, aY, aZ, Q, c, R, a0, d, a1, a2 int32
	var a3, a4, S, a5, T, z, U, A, B, V, W, C, X, a6, i, Y int32
	var D, E, Z, a7, aa, F, f, a8, a9, ba, r, G, ab, H, ac, bb int32
	var ad, I, ae, bc, af, j, J, bd, K, be, ag, ah, ai, s, aj, ak int32
	var bf, al, bg, am, bh, bi, bj, an, bk, bl, bm, k, ao, ap, bn, aq int32
	var ar, as, t, at, au, g, av, aw, bo, L, u, ax, ay, bp, bq, l int32
	var az, aA, aB, aC, aD, aE, br, aF, bs, bt, bu, bv, bw, v, bx, N int32
	var aG, aH, by, bz, bA, bB, w, aI, aJ, bC, bD, bE, bF, aK, aL, bG int32
	var O, h, n, aM, aN, aO, bH, bI, bJ, bK, bL, bM, bN, bO, o, p int32
	var x, bP, y, aP, aQ, q, aR, aS, e int32
	_, _, _, _ = bm, bq, bL, bP
	aT = m.G0
	b = aT - 64
	m.G0 = b
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aV)
	if aU == 0 {
		goto y
	}
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = m.G25
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aW {
		goto z
	}
	Q = 61832
A:
	m.Env.PyErr_SetString(m, aZ, P+Q)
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
	a0 = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l1 == d {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a3&64 == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	if -1 < S {
		goto o
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a5&64 == 0 {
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
	be = Fn5375(m, c)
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
	if 0 <= be {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aR = Fn5364(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aR != 1 {
		goto H
	}
	e = aS
	goto b
z:
	Q = 61860
	goto A
g:
	br = m.G5
	if l3 == br {
		v = 0
		goto j
	}
	aF = 0
	if l3 == aF {
		v = aF
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bt = m.G26
	if bs == bt {
		v = l3
		goto j
	}
	bu = m.G1
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+77896)
	a = m.M
	goto a
G:
	bf = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[69])))
	if al != bg {
		goto I
	}
	am = Fn5369(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bo)
	e = g
	goto b
h:
	bd = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bd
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
	a6 = m.G14
	i = base.B2i32(d == a6)
	goto c
K:
	E = d + 16
	Z = D
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a7 {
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
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+84))
	if -1 < a9 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ba&64 == 0 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if bb == f {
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
	bc = m.G14
	if f == bc {
		j = r
		goto e
	}
	goto d
W:
	Fn5365(m, l0)
	a = m.M
	goto g
I:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[70])))
	if al == bi {
		bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5369(m, bj, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[71])))
	bm = m.Env.PyObject_GetOptionalAttr(m, c, bl, b+32)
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
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	as = 0
	t = Fn5341(m, k, b+32|4, ar+base.B2i32(l3 != as)|-2147483648, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		g = t
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = Fn5376(m, bp, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = 0
	aA = Fn5364(m, l0, l, b+60, az)
	a = m.M
	if l == az {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 1 {
		e = aE
		goto b
	}
	Fn5367(m, aA, aE, 0)
	a = m.M
	e = aD
	goto b
j:
	bx = m.G5
	if l2 == bx {
		goto aa
	}
	N = l2
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if aH&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aG
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bP = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aH {
		goto u
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bB&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aI&1073741824 == 0 {
		aK = aI
		goto v
	}
	aJ = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aJ
	x = l1
	goto m
ad:
	by = m.G1
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+69744)
	a = m.M
	goto a
u:
	bM = m.G1
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+49744)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if bH&64 == 0 {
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
	if aK&67108864 == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aL {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
	h = l2
	goto n
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	aK = bF
	goto v
ag:
	bD = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bD
	goto x
ah:
	bC = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bC + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aJ
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bG = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bG
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	bI = m.G1
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, bI+114090, b)
	a = m.M
	y = n
	goto af
H:
	Fn5367(m, aR, aS, 0)
	a = m.M
	e = q
	goto b
}
func Fn5703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, l, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, n, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, o, H, I, J, Y, aR, Z int32
	var aa, g, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, p, ai, aj, i, ak, al, am, an, ao, ap, d, q, aq int32
	var ar, r, as, at, s, au, av, j, t, a0, a1, a2, u, aw, ax, v int32
	var ay, az, w, aA, aB, aC, k int32
	var a3, a4, aD int64
	_, _, _ = aJ, aS, a2
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == K {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29331
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aC = m.G1
	Fn5495(m, aC+29295, 231, aC+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29331
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+123345, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + E
	goto a
e:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[75])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 20 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[75]))) = aa
	g = *(*int32)(unsafe.Add(a, uint32(Z+940180+aa<<2)+1364))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(g))) = aD
	aS = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	p = Fn5695(m, aV, aU+3480, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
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
		j = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	j = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn5665(m, l3, N, b+64, b+80, l2, l, aK+29331)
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
	aG = Fn5665(m, l3, N, b+64, b+80, l2, l, aF+29331)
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
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto f
i:
	ak = m.G1
	Fn5495(m, ak+29295, 231, ak+1056)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto f
	}
	ao = i
	ap = an
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aE, b, I, y, z, J, A, K, B, L, aF, aG, N, aH, O int32
	var aI, P, l, aJ, C, aK, n, Q, D, E, R, F, S, aL, T, aM int32
	var U, h, aN, V, W, aO, aP, aQ, g, X, o, G, H, Y, aR, Z int32
	var aa, c, aS, aT, ab, ac, ad, ae, d, af, ag, ah, aU, i, aV, aW int32
	var aX, aY, aZ, p, ai, aj, j, ak, al, am, an, ao, ap, e, q, aq int32
	var ar, r, as, at, s, au, av, aw, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, f int64
	_, _, _, _ = aN, aQ, aS, a2
	x = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 67846
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = h + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, h+123345, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5495(m, aD+67700, 270, aD+1056)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 67846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+123345, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[83])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[84])))
	if Y < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 64 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[84]))) = aa
	c = *(*int32)(unsafe.Add(a, uint32(Z+940180+aa<<2)+1472))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aS = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
B:
	aU = m.G2
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	p = Fn5695(m, aV, aU+3483, aW, d, aX, aY, aZ)
	a = m.M
	if p == 0 {
		j = d
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		e = p
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj == 0 {
		ao = d
		ap = p
		goto q
	}
	e = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = e
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = e
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = x
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn5665(m, l3, l1+l2<<2, b+64, b+80, l2, y, aF+67846)
	a = m.M
	if aG < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		l = N
		goto D
	}
	aH = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < O {
		goto E
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	l = P
D:
	if 1 < uint32(l2) {
		g = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		aw = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		g = l
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aK == 0 {
		aw = C
		goto o
	}
	g = l
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		g = D
		goto a
	}
	aL = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < T {
		goto K
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	g = U
	goto a
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	D = n
	goto r
u:
	V = h + 7301
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	e = ap
	goto d
h:
	ak = m.G1
	Fn5495(m, ak+67700, 270, ak+1056)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		e = 0
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	an = 0
	if am != 0 {
		e = an
		goto d
	}
	ao = j
	ap = an
	goto q
p:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		d = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		j = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	j = ae
	goto h
}
func Fn5719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, l, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, n, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, o, H, I, J, Y, aR, Z int32
	var aa, g, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, p, ai, aj, i, ak, al, am, an, ao, ap, d, q, aq int32
	var ar, r, as, at, s, au, av, j, t, a0, a1, a2, u, aw, ax, v int32
	var ay, az, w, aA, aB, aC, k int32
	var a3, a4, aD int64
	_, _, _ = aJ, aS, a2
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == K {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46696
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aC = m.G1
	Fn5495(m, aC+46622, 370, aC+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 46696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+123345, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + E
	goto a
e:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 20 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91]))) = aa
	g = *(*int32)(unsafe.Add(a, uint32(Z+940180+aa<<2)+1652))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(g))) = aD
	aS = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	p = Fn5695(m, aV, aU+3488, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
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
		j = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	j = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn5665(m, l3, N, b+64, b+80, l2, l, aK+46696)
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
	aG = Fn5665(m, l3, N, b+64, b+80, l2, l, aF+46696)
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
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto f
i:
	ak = m.G1
	Fn5495(m, ak+46622, 370, ak+1056)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto f
	}
	ao = i
	ap = an
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn6507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aI, b, aJ, w, x, H, aK, aL, g, s, aM, aN, aO, t, I int32
	var f, aP, J, aQ, K, aR, u, aS, aT, aU, L, N, aV, h, O, P int32
	var aW, Q, aX, aY, R, aZ, a0, l, y, S, T, U, a1, V, a2, W int32
	var a3, a4, d, z, X, a5, A, a6, n, Y, Z, a7, a8, a9, aa, e int32
	var ba, bb, B, C, ab, ac, ad, ae, af, o, i, ag, ah, j, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, bc, bd, as, be, bf, p, D, at int32
	var au, av, aw, ax, ay, q, az, aA, aB, aC, aD, E, F, c, aE, k int32
	var v, aF, aG, aH, r int32
	var bg int64
	_, _ = aO, aU
	G = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aJ = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == G {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 63451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 123923
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+123345, b)
	a = m.M
b:
	aH = m.G1
	Fn6319(m, aH+63418, 214, aH+2770)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
i:
	if h != 0 {
		goto v
	}
	c = 215
a:
	aE = m.G1
	Fn6319(m, aE+63418, c, aE+2770)
	a = m.M
	k = 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		r = k
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		r = k
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		r = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = k
	goto c
w:
	aV = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	h = aV
	goto i
x:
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
d:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[96])))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if K == 0 {
		goto w
	}
	aR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	h = aR
	goto i
g:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	f = t
	goto d
h:
	aK = m.G1
	aL = Fn6475(m, l3, l1+l2<<2, b+56, b+52, l2, w, aK+63451)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < 0 {
		goto x
	}
	if l2 != 0 {
		f = g
		goto d
	}
	if g != 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 63451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 123923
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+123345, b+32)
	a = m.M
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
v:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aW = m.G5
	if h != aW {
		goto A
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	R = 216
	aZ = m.G6
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	l = Fn6312(m, a0, b+60, -2147483647)
	a = m.M
	if l == Q {
		c = R
		goto a
	}
	y = 0
	Fn6354(m, l, y, y, y)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		c = R
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	U = 216
	if T != 0 {
		c = U
		goto a
	}
	E = l
	F = U
l:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c = F
	goto a
A:
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[96])))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto B
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	d = a3
C:
	z = 217
	if d == 0 {
		c = z
		goto a
	}
	X = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, A, a6)
	a = m.M
	if n == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		e = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	e = n
m:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G43
	if ba == bb {
		goto E
	}
	af = b + 60
	o = e
	i = 0
	ag = -2147483648
F:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = Fn6312(m, o, af, ag)
	a = m.M
	if i == ah {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if j == 0 {
		goto f
	}
	am = Fn6508(m, d, j)
	a = m.M
	if am < 0 {
		q = j
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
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
	if am == 0 {
		goto G
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	as = 218
	be = m.G6
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	p = Fn6312(m, bf, b+60, -2147483647)
	a = m.M
	if p == ar {
		c = as
		goto a
	}
	D = 0
	Fn6354(m, p, D, D, D)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		c = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	av = 218
	if au != 0 {
		c = av
		goto a
	}
	E = p
	F = av
	goto l
B:
	a4 = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	d = a4
	goto C
o:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if q == 0 {
		c = z
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		c = z
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	aD = 217
	if aC != 0 {
		c = aD
		goto a
	}
	E = q
	F = aD
	goto l
f:
	q = 0
	goto o
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto H
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	aa = Fn6322(m, A)
	a = m.M
	if aa == 0 {
		goto f
	}
	e = aa
	goto m
E:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
I:
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
J:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	af = b + 56
	o = B
	i = C
	ag = 1
	goto F
G:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		k = aw
		goto j
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	k = ay
	goto j
}
func Fn6556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, aQ, b, o, aR, C, h, aS, N, D, O, E, P, aT, i, j int32
	var k, Q, aU, F, aV, p, R, S, aW, aX, aY, T, d, aZ, U, a0 int32
	var V, a1, a2, e, W, X, Y, Z, aa, ab, ac, ad, ae, a3, af, a4 int32
	var ag, a5, a6, c, ah, ai, aj, a7, a8, q, ak, G, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, a9, ba, bb, H, bc, f, bd, be, I int32
	var J, aw, ax, ay, az, aA, r, aB, K, bf, bg, s, aC, aD, aE, bh int32
	var aF, aG, w, x, aH, aI, g, t, y, aJ, aK, n, l, z, aL, aM int32
	var aN, L, u, v, aO, aP, A int32
	B = 0
	aQ = m.G0
	b = aQ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	C = aR
q:
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
		goto r
	}
	aS = m.G5
	if h != aS {
		goto s
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if N != 0 {
		C = N
		goto q
	}
	D = 0
	i = D
	j = D
	k = D
t:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[97])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[101])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if p == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		d = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	d = p
j:
	aZ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[102])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto v
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	e = a1
w:
	if e == 0 {
		au = d
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	if j == Y {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if i == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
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
	a3 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[103])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ag == 0 {
		goto x
	}
	a5 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	c = a5
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	ah = 689
	if c == 0 {
		n = ah
		l = e
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a8, b+12, int32(-2147483647), aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak < 1073741824 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
g:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	if q == ao {
		n = ah
		l = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		u = ar
		v = e
		goto n
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	u = at
	v = e
n:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		A = u
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		A = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	A = u
h:
	m.G0 = b + 32
	return A
s:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
B:
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
C:
	aT = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	i = h
	j = E
	k = aT
	goto t
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aN = m.G1
	Fn6319(m, aN+89252, n, aN+2770)
	a = m.M
	L = 0
	if l == L {
		A = L
		goto h
	}
	u = L
	v = l
	goto n
k:
	Fn6288(m, au)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	a9 = m.G4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = Fn6476(m, o, ba)
	a = m.M
	if bb != 0 {
		goto D
	}
	Fn6477(m, o, j, i, k)
	a = m.M
	g = 683
b:
	t = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == t {
		n = g
		l = t
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		n = g
		l = t
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		n = g
		l = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = g
	l = t
	goto a
u:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto E
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, S, aX)
	a = m.M
	if aY == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	T = Fn6322(m, F)
	a = m.M
	if T != 0 {
		d = T
		goto j
	}
F:
	au = 0
	goto k
v:
	a2 = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	e = a2
	goto w
x:
	a6 = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	c = a6
	goto y
A:
	G = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	am = G
H:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
G:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto g
	}
	am = al
	goto H
D:
	H = m.G1
	Fn6319(m, H+89252, 683, H+2770)
	a = m.M
	Fn6478(m, o, b+24, b+28, b+20)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	f = Fn6310(m, bc)
	a = m.M
	if f == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = m.G43
	if bd == be {
		goto I
	}
	aA = b + 16
	r = f
	aB = -2147483647
	K = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	s = Fn6312(m, r, aA, aB)
	a = m.M
	Fn6288(m, K)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		goto c
	}
	aE = 0
	bh = m.G5
	Fn6354(m, s, aE, aE, bh)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6477(m, o, j, i, k)
	a = m.M
	x = 685
	if w == 0 {
		g = x
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		g = x
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		g = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = x
	goto b
I:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aw + 1
K:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
L:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aA = b + 12
	r = I
	aB = 2
	K = J
	goto J
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, E, aw, n, F, u, G, v, H, ax, ay, w, I, x, J int32
	var o, az, aA, aB, aC, aD, K, y, z, L, aE, N, O, A, h, i int32
	var aF, aG, aH, aI, P, e, d, f, aJ, aK, aL, Q, R, S, p, B int32
	var aM, aN, aO, T, U, aP, aQ, c, V, W, X, aR, aS, q, Y, C int32
	var Z, aa, ab, ac, ad, aT, ae, aU, af, aV, aW, ag, ah, ai, aj, ak int32
	var al, D, j, am, an, g, ao, ap, k, r, aX, aY, aZ, s, aq, ar int32
	var t, as, at, au, l int32
	var a0 int64
	_, _ = aB, aZ
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+123345, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	au = m.G1
	Fn7375(m, au+101715, 174, au+2679)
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
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+123345, b+32)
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
	aJ = m.G1
	aK = m.G6
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+54851)
	a = m.M
l:
	al = m.G1
	Fn7375(m, al+101715, 179, al+2679)
	a = m.M
	D = 0
	if d == D {
		g = D
		goto g
	}
	j = D
h:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		g = j
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		l = g
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = g
	goto d
m:
	K = (2 - l2) & 3
	if K == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 56 + l2<<2
	L = K
x:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if aE == 0 {
		k = y
		goto a
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		y = N
		z = z + 4
		L = O
		goto x
	}
	A = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = A
	i = b + 56 + A<<2
y:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		k = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto z
	}
	k = h + 1
	goto a
q:
	aC = m.G1
	aD = Fn7495(m, l3, F, b+64, b+56, l2, n, aC+103078)
	a = m.M
	if aD < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	ax = m.G1
	ay = Fn7495(m, l3, F, b+64, b+56, l2, n, ax+103078)
	a = m.M
	if ay < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
z:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto u
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto y
	}
	goto e
v:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[110])))
	if B != aM {
		goto F
	}
	T = 24
G:
	U = *(*int32)(unsafe.Add(a, uint32(p+T)))
	if U == 0 {
		goto n
	}
	aP = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, R, -2147483646, 0)
	a = m.M
	c = aP
H:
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
	if c == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto i
	}
	C = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		aa = C
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z
J:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if q == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[112])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if af == 0 {
		goto K
	}
	aV = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, d, ae, e)
	a = m.M
	ag = aV
L:
	if -1 < ag {
		goto M
	}
	ah = m.G1
	Fn7375(m, ah+101715, 180, ah+2679)
	a = m.M
	j = 0
	goto h
n:
	aQ = m.Env.PyObject_VectorcallDict(m, p, R, int32(-2147483646), int32(0))
	a = m.M
	c = aQ
	goto H
F:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aN&8 == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)+28))
	T = aO
	goto G
K:
	aW = m.Env.PyObject_SetAttr(m, d, ae, e)
	a = m.M
	ag = aW
	goto L
M:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		j = ai
		goto h
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	j = ak
	goto h
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aE, b, I, y, z, J, A, K, B, L, aF, aG, N, aH, O int32
	var aI, P, l, aJ, C, aK, n, Q, D, E, R, F, S, aL, T, aM int32
	var U, h, aN, V, W, aO, aP, aQ, g, X, o, G, H, Y, aR, Z int32
	var aa, c, aS, aT, ab, ac, ad, ae, d, af, ag, ah, aU, i, aV, aW int32
	var aX, aY, aZ, p, ai, aj, j, ak, al, am, an, ao, ap, e, q, aq int32
	var ar, r, as, at, s, au, av, aw, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, f int64
	_, _, _, _ = aN, aQ, aS, a2
	x = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 67846
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = h + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, h+123345, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn7739(m, aD+67740, 141, aD+2712)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 67846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+123345, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[115])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[116])))
	if Y < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 64 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116]))) = aa
	c = *(*int32)(unsafe.Add(a, uint32(Z+955492+aa<<2)+1096))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aS = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
B:
	aU = m.G2
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	p = Fn7879(m, aV, aU+4877, aW, d, aX, aY, aZ)
	a = m.M
	if p == 0 {
		j = d
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		e = p
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj == 0 {
		ao = d
		ap = p
		goto q
	}
	e = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = e
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = e
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = x
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn7877(m, l3, l1+l2<<2, b+64, b+80, l2, y, aF+67846)
	a = m.M
	if aG < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		l = N
		goto D
	}
	aH = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < O {
		goto E
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	l = P
D:
	if 1 < uint32(l2) {
		g = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		aw = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		g = l
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aK == 0 {
		aw = C
		goto o
	}
	g = l
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		g = D
		goto a
	}
	aL = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < T {
		goto K
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	g = U
	goto a
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	D = n
	goto r
u:
	V = h + 7301
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	e = ap
	goto d
h:
	ak = m.G1
	Fn7739(m, ak+67740, 141, ak+2712)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		e = 0
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	an = 0
	if am != 0 {
		e = an
		goto d
	}
	ao = j
	ap = an
	goto q
p:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		d = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		j = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	j = ae
	goto h
}
func Fn8530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G25
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 61832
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
	aZ = m.G29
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
	bd = Fn8536(m, c)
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
	aQ = Fn8525(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 61860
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
	bs = m.G26
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+77896)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[122])))
	if al != bf {
		goto I
	}
	am = Fn8530(m, c, l1, l2, l3)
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
	a5 = m.G14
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
	bb = m.G14
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn8526(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[123])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn8530(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[124])))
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
	t = Fn8505(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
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
	bp = Fn8537(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn8525(m, l0, l, b+60, ay)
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
	Fn8528(m, az, aD, 0)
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
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+69744)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+49744)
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
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+114090, b)
	a = m.M
	y = n
	goto af
H:
	Fn8528(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn8903(m *base.Module) int32 {
	a := m.M
	var an, b, r, ao, s, t, ap, u, v, aq, w, j, ar, as, x, k int32
	var at, y, z, au, A, B, av, C, l, aw, ax, D, E, ay, F, g int32
	var az, aA, aB, G, c, aC, aD, aE, aF, aG, H, n, aH, aI, I, d int32
	var aJ, aK, aL, aM, aN, J, h, aO, aP, aQ, K, L, N, O, aR, P int32
	var Q, R, aS, S, T, e, aT, aU, aV, aW, U, f, aX, aY, aZ, a0 int32
	var V, o, a1, a2, W, X, a3, Y, i, a4, a5, a6, Z, p, a7, a8 int32
	var aa, ab, ac, ad, ae, a9, af, ba, bb, ag, ah, bc, ai, bd, aj, be int32
	var ak, q, al, am int32
	var bf, bg, bh, bi int64
	an = m.G0
	b = an - 32
	m.G0 = b
	r = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bf = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140]))) = C
	if C == 0 {
		goto a
	}
	l = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[145]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	G = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))) = G
	if G == 0 {
		goto a
	}
	c = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	H = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[161]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	P = m.G5
	Q = m.Env.PySlice_New(m, P, aR, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[162])))
	S = m.G5
	T = m.Env.PySlice_New(m, aS, S, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	U = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[169]))) = Y
	if Y == 0 {
		goto a
	}
	i = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	Z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170]))) = Z
	if Z == 0 {
		goto a
	}
	p = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[175]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177]))) = af
	if af == 0 {
		goto a
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = m.G1
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[178]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[179]))) = ai
	if ai == 0 {
		goto a
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	aj = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	ak = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[180]))) = ak
	if ak == 0 {
		goto a
	}
	q = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	al = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[183]))) = al
	if al != 0 {
		am = 0
		goto b
	}
a:
	am = -1
b:
	m.G0 = b + 32
	return am
}
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[185])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 47950
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30434
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6331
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
	aP = m.Env.PyErr_Format(m, aO, g+123345, b)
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
	Fn8947(m, aD+47870, 944, aD+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47950
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+123345, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[186])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[187])))
	if Y < 1 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aQ != 20 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[187]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+963908+aa<<2)+uint32(_consts[193])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	q = Fn9271(m, aU, aT+5615, aV, c, aW, aX, aY)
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
	aH = Fn9245(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aG+47950, D)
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
	k = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[174])))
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
	o = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[174])))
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
	V = g + 7301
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
	Fn8947(m, ak+47870, 944, ak+967)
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
func Fn9723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	bc = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[195])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+123345, b)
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
	Fn9575(m, aE+8440, 143, aE+1085)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, w+123345, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[196])))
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
	Fn9553(m, n)
	a = m.M
	Fn9553(m, o)
	a = m.M
	au = m.G1
	Fn9575(m, au+8440, p, au+1085)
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
	aN = Fn9685(m, l3, K, b+56, E, b+72, l2, s, aM+8546, E)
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
	aI = Fn9685(m, l3, K, b+56, B, b+72, l2, s, aH+8546, B)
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
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[196])))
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
		a3 = Fn9724(m, d, u)
		a = m.M
		e = a3
		goto o
	}
L:
	a4 = Fn9725(m, d, u)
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
	an = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[197])))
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
func Fn9754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+123345, b)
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
	Fn9575(m, au+101419, 299, au+1085)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30434
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, o+123345, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[200])))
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
	Fn9575(m, ah+101419, n, ah+1085)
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
	aC = Fn9685(m, l3, G, b+64, z, b+80, l2, k, aB+103078, z)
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
	ax = Fn9685(m, l3, G, b+64, v, b+80, l2, k, aw+103078, v)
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
	V = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[201])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[197])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[202])))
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
func Fn10731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, k, l, p, G, H, d, f, I, J, K, g, q int32
	var c, r, s, L, N, h, t, u, v, w, x, i, O, P, Q, y int32
	var z, A, B, R, n, j, C, D, e int32
	var S int64
	_, _ = K, Q
	o = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	F = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == o {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 123923
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, i+123345, b)
	a = m.M
a:
	D = m.G1
	Fn10638(m, D+109224, 59, D+1175)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
f:
	if 1073741823 < n {
		e = j
		goto b
	}
	C = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		e = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = j
	goto b
k:
	B = m.G1
	Fn10638(m, B+109224, 60, B+1175)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	n = R
	j = 0
	goto f
l:
	A = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	n = A
	j = c
	goto f
m:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
n:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, N, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if h == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto h
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 1073741823 {
		goto l
	}
	e = c
	goto b
d:
	if l2 != 1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
	goto c
e:
	G = m.G1
	H = Fn10726(m, l3, l1+l2<<2, b+56, b+52, l2, k, G+109839)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H < 0 {
		goto m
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 123923
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, f+123345, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto e
}
func Fn12006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[205])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G25
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 61832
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
	aZ = m.G29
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
	bd = Fn12013(m, c)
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
	aQ = Fn12001(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 61860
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
	bs = m.G26
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+77896)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[205])))
	if al != bf {
		goto I
	}
	am = Fn12006(m, c, l1, l2, l3)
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
	a5 = m.G14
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
	bb = m.G14
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn12002(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[206])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn12006(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[207])))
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
	t = Fn12009(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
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
	bp = Fn12014(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn12001(m, l0, l, b+60, ay)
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
	Fn12004(m, az, aD, 0)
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
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+69744)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+49744)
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
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+114090, b)
	a = m.M
	y = n
	goto af
H:
	Fn12004(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn12807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[208])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 26671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+123345, b)
	a = m.M
b:
	Q = m.G1
	Fn12714(m, Q+26664, 456, Q+3029)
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
	Fn12714(m, aw+26664, f, aw+3029)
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
	u = Fn12713(m, k, V, W)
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
	aG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[209])))
	z = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210])))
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
	aC = Fn12760(m, l3, l1+l2<<2, b+56, b+52, l2, x, aB+26671)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 26671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+123345, b+32)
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
	P = Fn12720(m, z)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[209])))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[211])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[212])))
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
	aq = Fn12713(m, n, ao, ap)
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
	ag = Fn12720(m, C)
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
func Fn13157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ay, c, az, x, y, G, z, aA, aB, k, s, aC, aD, aE, t int32
	var H, d, I, f, e, J, K, aF, A, aG, n, L, N, aH, aI, aJ int32
	var O, g, aK, P, aL, Q, aM, aN, l, R, S, aO, aP, b, T, U int32
	var V, W, B, X, Y, Z, aQ, aR, aS, aT, aU, aa, C, D, ab, ac int32
	var ad, u, ae, aV, aW, aX, aY, af, ag, ah, o, ai, aj, E, ak, al int32
	var am, an, h, i, ao, p, q, ap, aq, ar, as, j, v, at, au, av int32
	var aw, w, aZ, a0, a1, ax, r int32
	var a2 int64
	_, _ = aE, a1
	F = 0
	ay = m.G0
	c = ay - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	az = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a2
	if l3 == F {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 55104
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 123923
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, w+123345, c)
	a = m.M
b:
	ax = m.G1
	Fn13086(m, ax+55058, 113, ax+1379)
	a = m.M
	r = 0
d:
	m.G0 = c + 64
	return r
y:
	if k == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	I = 0
	f = m.Env.PyList_New(m, I)
	a = m.M
	if f == I {
		goto z
	}
	e = 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
A:
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[215])))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aF, A, aG)
	a = m.M
	if n == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		g = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	g = n
j:
	aK = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[216])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if Q == 0 {
		goto C
	}
	aM = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	l = aM
D:
	if l == 0 {
		o = g
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	b = m.Env.PyObject_VectorcallMethod(m, aP, c+56, int32(-2147483646), int32(0))
	a = m.M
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
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	B = 118
	if b == 0 {
		h = e
		i = B
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 1
E:
	if e == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aQ = m.G31
	if b == aQ {
		goto o
	}
	aR = m.G30
	if b == aR {
		goto o
	}
	aS = m.G5
	if b != aS {
		goto F
	}
o:
	aT = m.G31
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	D = aU
	ab = base.B2i32(b == aT)
G:
	if 1073741823 < D {
		goto p
	}
	ac = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	if ab == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ad <= u {
		goto q
	}
	if u <= ad>>1 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u + 1
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aV+u<<2))) = b
	e = b
	goto i
g:
	if l2 != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	d = t
	goto e
h:
	z = 0
	aA = m.G1
	aB = Fn13133(m, l3, l1+l2<<2, c+56, z, c+52, l2, x, aA+55104, z)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aB < z {
		goto y
	}
	if l2 != 0 {
		d = k
		goto e
	}
	if k != 0 {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s + 55104
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s + 123923
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+123345, c+32)
	a = m.M
	goto b
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	goto h
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if v == 0 {
		r = j
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		r = j
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		r = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = j
	goto d
r:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if q == 0 {
		j = p
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		j = p
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		j = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = p
	goto c
a:
	ao = m.G1
	Fn13086(m, ao+55058, i, ao+1379)
	a = m.M
	p = 0
	q = h
	goto r
t:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	h = an
	i = 118
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	E = 118
	if o == 0 {
		h = e
		i = E
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		h = e
		i = E
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		h = e
		i = E
		goto a
	}
	am = o
	an = e
	goto t
v:
	o = 0
	goto k
z:
	ah = m.G1
	Fn13086(m, ah+55058, 114, ah+1379)
	a = m.M
	j = 0
	goto c
L:
	if C <= 1073741823 {
		goto M
	}
	h = b
	i = B
	goto a
H:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[218])))
	af = m.Env.PyBytes_Join(m, aY, f)
	a = m.M
	if af == 0 {
		goto N
	}
	p = af
	q = b
	goto r
O:
	h = b
	i = 119
	goto a
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto P
	}
	aH = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, N, aI)
	a = m.M
	if aJ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	O = Fn13088(m, A)
	a = m.M
	if O == 0 {
		goto v
	}
	g = O
	goto j
C:
	aN = m.Env.PyObject_GetAttr(m, g, P)
	a = m.M
	l = aN
	goto D
F:
	aa = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa < 0 {
		goto L
	}
	D = C
	ab = aa
	goto G
q:
	aW = m.Env.PyList_Append(m, f, b)
	a = m.M
	if aW != -1 {
		e = b
		goto i
	}
	goto O
N:
	h = b
	i = 121
	goto a
M:
	ag = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		h = b
		i = B
		goto a
	}
	am = b
	an = b
	goto t
}
func Fn13347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+123345, b)
	a = m.M
a:
	aL = m.G1
	Fn13203(m, aL+109062, 141, aL+2568)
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
	Fn13203(m, aG+109062, t, aG+2568)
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
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[220])))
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
	aP = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, F, aO+109839, R)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 109839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+123345, b+32)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[221])))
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
	a9 = Fn13226(m, ai, a8)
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[222])))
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
func Fn13604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, p, H, x, I, y, J, aB, aC, z, K, A, L int32
	var q, aD, aE, aF, aG, aH, N, B, C, O, aI, P, Q, D, h, i int32
	var aJ, aK, aL, aM, R, aN, S, E, c, aO, T, aP, aQ, U, V, W int32
	var l, aR, aS, d, aT, X, aU, Y, aV, aW, e, r, Z, aX, aa, aY int32
	var ab, aZ, a0, ac, s, ad, a1, ae, a2, af, a3, a4, a5, a6, ag, ah int32
	var ai, aj, ak, al, f, am, an, ao, ap, F, j, k, aq, ar, g, t int32
	var as, at, n, u, a7, a8, a9, v, au, av, w, aw, ax, ay, o int32
	var ba int64
	_, _ = aF, a9
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	ba = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+123345, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	ay = m.G1
	Fn13562(m, ay+98989, 15, ay+2144)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30434
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+123345, b+32)
	a = m.M
	goto c
s:
	n = h + 2
	goto b
t:
	n = h + 3
	goto b
f:
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[225])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if T == 0 {
		goto u
	}
	aP = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, E)
	a = m.M
	U = aP
v:
	V = 0
	if V <= U {
		goto w
	}
	f = 16
a:
	am = m.G1
	Fn13562(m, am+98989, f, am+2144)
	a = m.M
	j = V
	k = c
h:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		g = j
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		g = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = j
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = g
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		o = g
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto e
l:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto x
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
y:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		n = B
		goto b
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto y
	}
	D = P
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = D
	i = b + 72 + D<<2
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		n = h
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aK != 0 {
		goto A
	}
	n = h + 1
	goto b
p:
	aG = m.G1
	aH = Fn13605(m, l3, H, b+56, b+72, l2, p, aG+103078)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aB = m.G1
	aC = Fn13605(m, l3, H, b+56, b+72, l2, p, aB+103078)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
A:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL == 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aM == 0 {
		goto t
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto z
	}
	goto f
u:
	aQ = m.Env.PyObject_SetAttr(m, c, S, E)
	a = m.M
	U = aQ
	goto v
m:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13562(m, ao+98989, 17, ao+2144)
	a = m.M
	F = 0
	if ap == F {
		g = F
		goto i
	}
	j = F
	k = ap
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	l = 17
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[226])))
	d = Fn13558(m, aS, b+60, -2147483647)
	a = m.M
	if d == W {
		f = l
		goto a
	}
	aT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[227])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Y == 0 {
		goto F
	}
	aV = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = aV
G:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto H
	}
	if 1073741823 < r {
		goto n
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aX = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[228])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ab == 0 {
		goto I
	}
	aZ = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, e)
	a = m.M
	ac = aZ
J:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac < 0 {
		goto K
	}
	if 1073741823 < s {
		goto o
	}
	ad = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[229])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if af == 0 {
		goto L
	}
	a3 = m.G5
	a4 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, a3)
	a = m.M
	ag = a4
M:
	if 0 <= ag {
		goto N
	}
	f = 18
	goto a
F:
	aW = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = aW
	goto G
K:
	if 1073741823 < s {
		f = l
		goto a
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al == 0 {
		an = e
		goto m
	}
	f = l
	goto a
H:
	if 1073741823 < r {
		f = l
		goto a
	}
	ak = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		f = l
		goto a
	}
	an = d
	goto m
I:
	a0 = m.Env.PyObject_SetAttr(m, c, aa, e)
	a = m.M
	ac = a0
	goto J
L:
	a5 = m.G5
	a6 = m.Env.PyObject_SetAttr(m, c, ae, a5)
	a = m.M
	ag = a6
	goto M
N:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		j = ah
		k = c
		goto h
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	j = aj
	k = c
	goto h
}
func Fn13615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+123345, b)
	a = m.M
b:
	at = m.G1
	Fn13562(m, at+94373, 64, at+2144)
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
	O = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[233])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[235])))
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
	i = Fn13614(m, b+64, 4, be+bf+5, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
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
	j = Fn13558(m, bh, b+60, -2147483647)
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
	Fn13611(m, j)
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
	Fn13562(m, aq+94373, 65, aq+2144)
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
	G = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[231])))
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
	ax = Fn13605(m, l3, l1+l2<<2, b+64, b+52, l2, w, aw+94662)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+123345, b+32)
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[232])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[232])))
	ba = m.Env.PyObject_Format(m, d, a9)
	a = m.M
	r = ba
	goto u
}
