//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p123"
	"unsafe"
)

func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aI, b, J, w, x, K, y, L, z, N, aJ, aK, O, aL, P int32
	var aM, Q, A, R, aN, S, aO, T, B, aP, k, aQ, aR, aS, l, U int32
	var V, n, W, X, o, Y, C, D, E, Z, aT, aa, aU, ab, F, aV int32
	var ac, aW, ad, p, q, ae, aX, aY, G, aZ, f, af, d, a0, ag, ah int32
	var ai, a1, a2, a3, r, aj, ak, s, al, am, an, ao, a4, a5, a6, ap int32
	var c, a7, a8, H, I, aq, ar, as, at, e, g, au, av, aw, ax, ay int32
	var az, aA, aB, h, t, aC, aD, u, aE, aF, v, aG, aH, i int32
	var a9, ba int64
	_, _, _ = aS, a0, a3
	j = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	J = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	if l3 == j {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 58319
	a0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ag = d + 6745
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
	ai = d + 27635
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, d+124861, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	an = m.G1
	Fn249(m, an+58312, 322, an+3523)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		i = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		i = h
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = h
	goto b
i:
	aB = m.G1
	Fn249(m, aB+58312, 324, aB+3523)
	a = m.M
	h = 0
	goto p
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G12
	if a7 == a8 {
		goto C
	}
	e = 0
	g = c
	au = b + 80 | 4
	av = -2147483645
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aw = Fn253(m, g, au, av)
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
	a4 = m.G22
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, ao, a5)
	a = m.M
	if a6 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	ap = Fn269(m, G)
	a = m.M
	if ap == 0 {
		goto i
	}
	c = ap
	goto j
c:
	ae = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aY, G, aZ)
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
		C = 0
		D = j
		goto r
	case 1:
		X = j
		goto s
	case 2:
		goto G
	default:
		goto v
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	aJ = m.G1
	aK = Fn346(m, l3, l1+l2<<2, b+80, b+64, l2, w, aJ+58319)
	a = m.M
	if aK < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O != 0 {
		A = O
		goto H
	}
	aL = m.G17
	P = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < P {
		goto I
	}
	aM = m.G17
	*(*int32)(unsafe.Add(a, uint32(aM))) = P + 1
I:
	Q = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	A = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R != 0 {
		B = R
		goto J
	}
	aN = m.G17
	S = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < S {
		goto K
	}
	aO = m.G17
	*(*int32)(unsafe.Add(a, uint32(aO))) = S + 1
K:
	T = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	B = T
J:
	if l2 != 0 {
		p = A
		q = B
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP != 0 {
		p = A
		q = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, k+124861, b+32)
	a = m.M
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto n
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto o
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	if C != 0 {
		F = C
		goto P
	}
	aT = m.G17
	aa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aa {
		goto Q
	}
	aU = m.G17
	*(*int32)(unsafe.Add(a, uint32(aU))) = aa + 1
Q:
	ab = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	F = ab
P:
	if D != 0 {
		p = F
		q = D
		goto c
	}
	aV = m.G17
	ac = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ac {
		goto R
	}
	aW = m.G17
	*(*int32)(unsafe.Add(a, uint32(aW))) = ac + 1
R:
	ad = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	p = F
	q = ad
	goto c
s:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	C = o
	D = X
	goto r
G:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	X = n
	goto s
w:
	ag = d + 7219
	goto x
y:
	ah = 1
	goto z
A:
	ai = d + 125320
	goto B
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
U:
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ar + 1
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
	e = I
	g = H
	au = b + 80
	av = 4
	goto D
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aM, b, aN, w, x, J, aO, aP, g, y, K, z, L, h, aQ int32
	var N, O, aR, aS, aT, P, Q, A, R, u, B, k, S, T, aU, C int32
	var aV, l, U, V, aW, aX, aY, W, c, X, aZ, D, a0, n, Y, Z int32
	var a1, a2, a3, aa, d, a4, a5, E, F, ab, ac, ad, ae, i, af, e int32
	var ag, a6, f, ah, o, ai, aj, ak, al, am, an, a7, a8, G, H, ao int32
	var ap, aq, ar, j, as, p, at, au, av, aw, ax, ay, az, aA, aB, q int32
	var r, aC, aD, aE, aF, aG, aH, aI, s, v, aJ, aK, aL, t int32
	var a9 int64
	_ = aT
	I = 0
	aM = m.G0
	b = aM - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	aN = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	if l3 == I {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto b
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 51511
	aQ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	if -1 < l2 {
		goto y
	}
	N = h + 7219
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if -1 < l2 {
		goto A
	}
	O = h + 27635
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, h+124861, b)
	a = m.M
b:
	aL = m.G1
	Fn911(m, aL+51489, 21, aL+4364)
	a = m.M
	t = 0
c:
	m.G0 = b + 32
	return t
l:
	T = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, C, aV)
	a = m.M
	if l == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		c = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	c = l
m:
	X = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	D = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, D, a0)
	a = m.M
	if n == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		d = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	d = n
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G12
	if a4 == a5 {
		goto E
	}
	i = d
	af = b + 28
	e = 0
	ag = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	a6 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8])))
	if f == 0 {
		q = i
		r = e
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
G:
	o = m.Env.PyObject_Vectorcall(m, i, af, ag, f)
	a = m.M
	if e == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if o == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G12
	if a7 == a8 {
		goto H
	}
	j = 0
	as = b + 28
	p = c
	at = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	au = Fn906(m, p, as, at)
	a = m.M
	if j == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if au != 0 {
		s = au
		goto J
	}
a:
	aI = m.G1
	Fn911(m, aI+51489, 32, aI+4364)
	a = m.M
	s = 0
J:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == 0 {
		t = s
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		t = s
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	t = s
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	S = k
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	k = u
	goto d
K:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= R {
		k = A
		goto d
	}
	u = A
	B = R
	goto h
L:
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
j:
	switch l2 {
	case 0:
		goto M
	case 1:
		goto K
	default:
		goto x
	}
k:
	aO = m.G1
	aP = Fn950(m, l3, l1+l2<<2, b+24, b+20, l2, w, aO+51511)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aP < 0 {
		goto L
	}
	if g != 0 {
		S = g
		goto l
	}
	y = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if K < 1073741824 {
		u = y
		B = K
		goto h
	}
	k = y
	goto d
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	goto k
M:
	z = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if L < 1073741824 {
		u = z
		B = L
		goto h
	}
	k = z
	goto d
y:
	N = h + 6745
	goto z
A:
	O = h + 125320
	goto B
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto O
	}
	aW = m.G22
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, V, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	W = Fn908(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto m
o:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if r == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if q == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
f:
	aB = 0
	q = aB
	r = aB
	goto o
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, Z, a2)
	a = m.M
	if a3 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn908(m, D)
	a = m.M
	if aa == 0 {
		goto f
	}
	d = aa
	goto n
E:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	i = E
	af = b + 24
	e = F
	ag = 1
	goto F
H:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
S:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
T:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	j = H
	as = b + 24
	p = G
	at = 2
	goto I
}
func Fn959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aI, b, aJ, x, y, J, aK, aL, j, z, K, A, L, k, aM int32
	var N, O, aN, aO, aP, P, Q, B, R, t, C, n, D, S, aQ, E int32
	var aR, o, T, U, aS, aT, aU, V, c, W, aV, F, aW, p, X, Y int32
	var aX, aY, aZ, Z, aa, e, a0, a1, u, g, ab, ac, ad, ae, a2, af int32
	var G, a3, ag, h, q, r, ah, ai, aj, f, ak, al, am, an, ao, ap int32
	var aq, ar, as, a4, a5, at, au, av, aw, l, i, ax, ay, az, aA, aB int32
	var aC, aD, a6, H, v, aE, d, w, aF, aG, aH, s int32
	var a7 int64
	_ = aP
	I = 0
	aI = m.G0
	b = aI - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	aJ = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	if l3 == I {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x <= -1 {
		goto b
	}
	if x == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 59202
	aM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if -1 < l2 {
		goto y
	}
	N = k + 7219
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if -1 < l2 {
		goto A
	}
	O = k + 27635
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, k+124861, b)
	a = m.M
b:
	aH = m.G1
	Fn911(m, aH+59180, 94, aH+4364)
	a = m.M
	s = 0
c:
	m.G0 = b + 48
	return s
k:
	S = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, E, aR)
	a = m.M
	if o == 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	c = o
l:
	W = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aV, F, aW)
	a = m.M
	if p == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		e = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	e = p
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G12
	if a0 != a1 {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
F:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
G:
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	a2 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[8])))
	if af == 0 {
		goto H
	}
	h = af
	q = u
	r = g
	ah = b + 32
	ai = 2
I:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
J:
	f = m.Env.PyObject_Vectorcall(m, q, ah, ai, h)
	a = m.M
	if r == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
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
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if f != 0 {
		goto K
	}
	as = m.G1
	Fn911(m, as+59180, 95, as+4364)
	a = m.M
	d = 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		s = d
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		s = d
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = d
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	D = n
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
	n = t
	goto d
L:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= R {
		n = B
		goto d
	}
	t = B
	C = R
	goto g
M:
	if j == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto N
	case 1:
		goto L
	default:
		goto x
	}
j:
	aK = m.G1
	aL = Fn950(m, l3, l1+l2<<2, b+32, b+28, l2, x, aK+59202)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aL < 0 {
		goto M
	}
	if j != 0 {
		D = j
		goto k
	}
	z = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K < 1073741824 {
		t = z
		C = K
		goto g
	}
	n = z
	goto d
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	goto j
N:
	A = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L < 1073741824 {
		t = A
		C = L
		goto g
	}
	n = A
	goto d
y:
	N = k + 6745
	goto z
A:
	O = k + 125320
	goto B
r:
	if 1073741823 < H {
		d = v
		goto a
	}
	aE = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = v
	goto a
P:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC != 0 {
		goto Q
	}
	aD = m.G1
	Fn911(m, aD+59180, 98, aD+4364)
	a = m.M
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = a6
	v = aC
	goto r
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if i == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aB = m.G1
	Fn911(m, aB+59180, 95, aB+4364)
	a = m.M
	d = 0
	goto a
t:
	aa = m.G1
	Fn911(m, aa+59180, 95, aa+4364)
	a = m.M
	d = 0
	goto a
C:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto R
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	V = Fn908(m, E)
	a = m.M
	if V == 0 {
		goto t
	}
	c = V
	goto l
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto u
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Y, aY)
	a = m.M
	if aZ != 0 {
		goto S
	}
	l = c
	i = 0
	goto e
u:
	Z = Fn908(m, F)
	a = m.M
	if Z != 0 {
		e = Z
		goto m
	}
	l = c
	i = 0
	goto e
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	l = u
	i = e
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[8])))
	if ag == G {
		l = c
		i = e
		goto e
	}
	h = ag
	q = c
	r = G
	ah = b + 36
	ai = -2147483647
	goto I
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5&32 == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(at <= 1073741823) {
		d = f
		goto a
	}
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	H = au
	v = f
	goto r
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, R, aM, S, C, D, T, E, U, aN, aO, V, q, W, F int32
	var aP, r, aQ, aR, aS, s, X, Y, t, Z, G, H, aa, u, ab, d int32
	var ac, g, ad, c, aT, ae, af, aU, j, I, h, aV, ag, ah, ai, aW int32
	var aX, aY, v, aj, ak, al, am, J, an, ao, ap, aq, k, ar, K, L int32
	var N, aZ, a0, O, as, a1, a2, a3, a4, P, a5, a6, l, at, w, n int32
	var au, av, aw, ax, Q, a7, ay, az, o, a8, i, aA, aB, a9, ba, x int32
	var y, z, aC, aD, aE, aF, bb, bc, bd, be, bf, f, aG, e, A, aH int32
	var aI, B, aJ, aK, p int32
	var bg int64
	_, _, _, _ = aS, aV, aY, bf
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	R = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto h
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 54790
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ag = h + 6745
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto A
	}
	ah = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto C
	}
	ai = h + 27635
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, h+124861, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	al = m.G1
	Fn996(m, al+54756, 22, al+4083)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		p = e
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		p = e
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		p = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = e
	goto e
a:
	aG = m.G1
	Fn996(m, aG+54756, f, aG+4083)
	a = m.M
	e = 0
	goto b
o:
	bb = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = m.G1
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, bc+65850, b+32)
	a = m.M
	f = 26
	goto a
E:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		e = x
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = x
	goto b
p:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		f = y
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = y
	goto a
c:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if n == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
	e = g
	goto b
f:
	n = base.B2i32(w < 1)
	goto c
k:
	if l != 0 {
		goto G
	}
	n = 1
	goto c
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = a5 - a6
	goto k
r:
	if 0 <= P {
		n = P
		goto c
	}
	y = 24
	z = c
	goto p
s:
	a3 = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	a4 = Fn1097(m, a3)
	a = m.M
	P = a4
	goto r
I:
	a1 = m.G10
	if af != a1 {
		goto s
	}
	a2 = Fn1096(m, c, d)
	a = m.M
	P = a2
	goto r
t:
	if k == 0 {
		n = ae
		goto c
	}
	if k == 1 {
		goto H
	}
	ar = k<<2 + 8
	K = d + ar
	L = k
	N = c + ar
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	O = aZ - a0
	if uint32(L) < 2 {
		l = O
		goto k
	}
	as = -4
	if O == 0 {
		K = K + as
		L = L + -1
		N = N + as
		goto J
	}
	l = O
	goto k
K:
	am = 3
	J = j & am
	an = I & am
	if uint32(J) <= uint32(an) {
		goto L
	}
	w = -1
	goto f
g:
	ac = 24
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = m.Env.PyObject_Size(m, g)
	a = m.M
	if ad == -1 {
		f = ac
		goto a
	}
	c = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if c == 0 {
		f = ac
		goto a
	}
	aT = m.G5
	if c == aT {
		goto s
	}
	ae = 1
	if c == d {
		n = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G26
	if af != aU {
		goto I
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != I {
		goto K
	}
	k = int32(uint32(j) >> 3)
	goto t
l:
	switch l2 + -1 {
	case 0:
		G = 0
		goto u
	case 1:
		goto M
	default:
		goto x
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
m:
	aN = m.G1
	aO = Fn1095(m, l3, l1+l2<<2, b+72, b+88, l2, C, aN+54790)
	a = m.M
	if aO < 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V != 0 {
		F = V
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(S)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	F = q
N:
	if l2 != 0 {
		d = F
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		d = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 54790
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+124861, b+48)
	a = m.M
	goto h
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto n
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if G != 0 {
		d = G
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	d = u
	goto g
M:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	G = t
	goto u
y:
	ag = h + 7219
	goto z
A:
	ah = 1
	goto B
C:
	ai = h + 125320
	goto D
L:
	if !(uint32(an) <= uint32(J)) {
		w = 1
		goto f
	}
	ao = 3
	ap = int32(uint32(j) >> (uint(ao) % 32))
	aq = (ap - int32(uint32(I)>>(uint(ao)%32))) * (1 - J)
	if aq != 0 {
		w = aq
		goto f
	}
	k = ap
	goto t
G:
	if j&2 != 0 {
		goto U
	}
	at = l
V:
	w = at
	goto f
U:
	at = 0 - l
	goto V
F:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if Q == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if a7 == 0 {
		goto o
	}
	ay = 26
	az = m.G5
	o = m.Env.PySlice_New(m, az, d, az)
	a = m.M
	if o == 0 {
		f = ay
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if i == 0 {
		f = ay
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[13])))
	x = m.Env.PyNumber_Add(m, i, ba)
	a = m.M
	if x != 0 {
		goto E
	}
	y = 26
	z = i
	goto p
}
func Fn1204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, G, aE, w, x, H, y, I, aF, aG, J, aH, K, aI, L int32
	var z, aJ, o, aK, aL, aM, p, N, O, q, P, A, B, Q, aN, R int32
	var aO, aP, aQ, h, aR, S, T, U, aS, aT, aU, r, V, W, X, d int32
	var aV, Y, Z, aW, aX, aa, ab, ac, ad, ae, af, aY, C, aZ, j, ag int32
	var ah, a0, a1, a2, ai, e, a3, a4, k, l, aj, ak, D, E, al, am int32
	var g, f, s, t, an, c, ao, ap, aq, ar, as, a5, a6, at, au, F int32
	var av, aw, ax, ay, i, u, az, aA, v, aB, aC, n int32
	var a7 int64
	_, _, _ = aM, aR, aU
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	a7 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 58873
	aR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	S = h + 6745
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto x
	}
	T = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto z
	}
	U = h + 27635
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, h+124861, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	X = m.G1
	Fn1153(m, X+58851, 59, X+3864)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = i
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		n = i
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		n = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = i
	goto c
a:
	ay = m.G1
	Fn1153(m, ay+58851, 71, ay+3864)
	a = m.M
	i = 0
	goto f
o:
	af = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if j == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	e = j
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G12
	if a3 == a4 {
		goto C
	}
	g = e
	f = 0
	s = ae
	t = -2147483648
h:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = Fn1150(m, g, s, t)
	a = m.M
	if f == an {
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
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	at = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto j
	}
	F = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aw = F
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto j
	}
	aw = av
E:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if at != 0 {
		i = at
		goto f
	}
	goto a
k:
	aV = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d != aV {
		goto F
	}
	ad = Y
	ae = b + 60
	goto o
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto r
	case 1:
		goto G
	default:
		goto u
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	aF = m.G1
	aG = Fn1199(m, l3, l1+l2<<2, b+56, b+72, l2, w, aF+58873)
	a = m.M
	if aG < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		z = J
		goto H
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		goto I
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
I:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	z = L
H:
	if l2 != 0 {
		d = z
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ != 0 {
		d = z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+124861, b+32)
	a = m.M
	goto d
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		d = A
		goto k
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto M
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
M:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = aQ
	ae = b + 60
	goto o
G:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	A = q
	goto r
v:
	S = h + 7219
	goto w
x:
	T = 1
	goto y
z:
	U = h + 125320
	goto A
F:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aa = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if aa == 0 {
		goto a
	}
	i = aa
	goto f
B:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a0 = m.G22
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ah, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn1155(m, C)
	a = m.M
	if ai == 0 {
		goto a
	}
	e = ai
	goto p
C:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
R:
	D = 1
	E = b + 56
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		g = k
		f = l
		s = E
		t = D
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = k
		f = l
		s = E
		t = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = k
	f = l
	s = E
	t = D
	goto h
}
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, Q, aD, o, R, C, S, D, T, E, aE, aF, F, U, G int32
	var V, p, aG, aH, aI, H, aJ, aK, W, I, J, X, aL, Y, Z, K int32
	var g, h, aM, aN, aO, aP, aa, c, ab, aQ, q, aR, aS, aT, aU, ac int32
	var L, aV, ad, aW, aX, d, ae, aY, N, aZ, af, a0, a1, a2, a3, r int32
	var ag, ah, s, a4, a5, j, k, ai, aj, t, i, ak, u, v, e, al int32
	var am, an, a6, ao, ap, aq, ar, w, O, P, as, f, x, at, au, y int32
	var av, aw, l, z, a7, a8, a9, A, ax, ay, B, az, aA, aB, n int32
	var ba int64
	_, _ = aI, a9
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	ba = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13875
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+124861, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	aB = m.G1
	Fn3199(m, aB+13866, 357, aB+2677)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 13875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+124861, b+32)
	a = m.M
	goto b
u:
	l = g + 2
	goto a
v:
	l = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = 0
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
	aT = m.Env.PyObject_HasAttrWithError(m, c, aS)
	a = m.M
	switch aT + 1 {
	case 0:
		u = q
		v = 359
		e = q
		goto g
	case 1:
		goto x
	default:
	}
	i = Fn3351(m, c, aQ, 1)
	a = m.M
	if i != 0 {
		goto y
	}
	ak = 362
z:
	u = 0
	v = ak
	e = q
g:
	Fn3174(m, u)
	a = m.M
	al = m.G1
	Fn3199(m, al+13866, v, al+2677)
	a = m.M
	if e == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	O = c
	P = a6
A:
	if 1073741823 < P {
		f = w
		goto i
	}
	as = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	if as != 0 {
		f = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		n = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		n = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = f
	goto d
n:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto B
	}
	I = l2
	J = b + 72 + l2<<2
	X = W
C:
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if aL == 0 {
		l = I
		goto a
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto C
	}
	K = Y
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 72 + K<<2
D:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM == 0 {
		l = g
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aN != 0 {
		goto E
	}
	l = g + 1
	goto a
r:
	H = 0
	aJ = m.G1
	aK = Fn3314(m, l3, R, b+56, H, b+72, l2, o, aJ+13875, H)
	a = m.M
	if aK < H {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = 0
	aE = m.G1
	aF = Fn3314(m, l3, R, b+56, E, b+72, l2, o, aE+13875, E)
	a = m.M
	if aF < E {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
E:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aO == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aP == 0 {
		goto v
	}
	aa = g + 4
	if aa != 2 {
		g = aa
		h = h + 16
		goto D
	}
	goto e
y:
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
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		f = i
		goto i
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	w = i
	O = i
	P = ar
	goto A
x:
	aU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[22])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ad == 0 {
		goto J
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	d = aW
K:
	ae = 360
	if d == 0 {
		ak = ae
		goto z
	}
	aY = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[23])))
	aZ = m.G5
	if N == aZ {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+84))
	a1 = m.G27
	if af == a1 {
		goto p
	}
	if a0&268435456 == 0 {
		goto p
	}
L:
	a2 = m.Env.PyNumber_Remainder(m, N, d)
	a = m.M
	r = a2
M:
	if r == 0 {
		u = d
		v = ae
		e = q
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	j = Fn3226(m, a5, b+60, -2147483647, s)
	a = m.M
	if j == s {
		t = s
		goto k
	}
	k = 0
	Fn3234(m, j, k, k)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		t = k
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		t = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = k
k:
	u = t
	v = 361
	e = r
	goto g
J:
	aX = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	d = aX
	goto K
p:
	a3 = m.Env.PyUnicode_Format(m, N, d)
	a = m.M
	r = a3
	goto M
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, I, aD, n, J, w, K, x, L, y, aE, aF, z, N, A int32
	var O, o, aG, aH, aI, B, aJ, aK, P, C, D, Q, aL, R, S, E int32
	var e, f, aM, aN, aO, aP, T, U, aQ, aR, aS, F, aT, i, V, W int32
	var aU, aV, aW, X, c, aX, Y, aY, Z, aZ, a0, d, p, aa, a1, a2 int32
	var G, H, ab, ac, ad, ae, j, g, af, ag, ah, q, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, h, r, at, au, s, av, aw, k, t int32
	var a3, a4, a5, u, ax, ay, v, az, aA, aB, l int32
	var a6 int64
	_, _ = aI, a5
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	a6 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	J = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 45956
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+124861, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aB = m.G1
	Fn3457(m, aB+45943, 1425, aB+4472)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45956
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124861, b+32)
	a = m.M
	goto c
v:
	k = e + 2
	goto b
w:
	k = e + 3
	goto b
f:
	U = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aS, F, aT)
	a = m.M
	if i == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	c = i
l:
	aX = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[28])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Z == 0 {
		goto y
	}
	aZ = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = aZ
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto A
	}
	if 1073741823 < p {
		goto m
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G12
	if a1 == a2 {
		goto B
	}
	j = d
	g = 0
	af = b + 68
	ag = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ah = 0
	q = Fn3468(m, j, af, ag, ah)
	a = m.M
	if g == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if q == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		h = ao
		goto p
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	h = aq
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = h
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		l = h
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
q:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto D
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
E:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aL == 0 {
		k = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto E
	}
	E = R
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
F:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 0 {
		k = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aN != 0 {
		goto G
	}
	k = e + 1
	goto b
s:
	B = 0
	aJ = m.G1
	aK = Fn3584(m, l3, J, b+64, B, b+56, l2, n, aJ+45956, B)
	a = m.M
	if aK < B {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aE = m.G1
	aF = Fn3584(m, l3, J, b+64, y, b+56, l2, n, aE+45956, y)
	a = m.M
	if aF < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
G:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aO == 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aP == 0 {
		goto w
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto F
	}
	goto f
a:
	as = m.G1
	Fn3457(m, as+45943, 1431, as+4472)
	a = m.M
	h = 0
	goto p
x:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto L
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, W, aV)
	a = m.M
	if aW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	X = Fn3476(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto l
y:
	a0 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a0
	goto z
A:
	if 1073741823 < p {
		goto a
	}
	ar = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
M:
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	j = G
	g = H
	af = b + 64
	ag = 3
	goto C
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, w, I, x, J, aB, aC, y, K, z, L int32
	var o, aD, aE, aF, aG, aH, N, A, B, O, aI, P, Q, C, e, f int32
	var aJ, aK, aL, aM, R, S, aN, aO, aP, D, aQ, i, T, U, aR, aS int32
	var aT, V, c, aU, W, aV, X, aW, aX, d, p, Y, aY, aZ, E, F int32
	var Z, aa, ab, ac, j, g, ad, ae, a0, a1, q, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, h, r, aq, ar, s, as, at, k, t, a2 int32
	var a3, a4, u, au, av, v, aw, ax, ay, l int32
	var a5 int64
	_, _ = aF, a4
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 115288
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124861, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn3790(m, ay+115276, 104, ay+1905)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 115288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+124861, b+32)
	a = m.M
	goto c
v:
	k = e + 2
	goto b
w:
	k = e + 3
	goto b
f:
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if i == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[33])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if X == 0 {
		goto y
	}
	aW = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = aW
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto A
	}
	if 1073741823 < p {
		goto m
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G12
	if aY == aZ {
		goto B
	}
	j = d
	g = 0
	ad = b + 64 | 4
	ae = -2147483645
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	q = Fn3820(m, j, ad, ae)
	a = m.M
	if g == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if q == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto p
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
q:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto D
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
E:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI == 0 {
		k = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto E
	}
	C = P
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 56 + C<<2
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ == 0 {
		k = e
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aK != 0 {
		goto G
	}
	k = e + 1
	goto b
s:
	aG = m.G1
	aH = Fn3872(m, l3, H, b+64, b+56, l2, n, aG+115288)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aB = m.G1
	aC = Fn3872(m, l3, H, b+64, b+56, l2, n, aB+115288)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
G:
	aL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aM == 0 {
		goto w
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto F
	}
	goto f
a:
	ap = m.G1
	Fn3790(m, ap+115276, 108, ap+1905)
	a = m.M
	h = 0
	goto p
x:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto L
	}
	aR = m.G22
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	V = Fn3802(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
y:
	aX = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = aX
	goto z
A:
	if 1073741823 < p {
		goto a
	}
	ao = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	j = E
	g = F
	ad = b + 64
	ae = 4
	goto C
}
func Fn4237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, r, aC, s, t, F, u, G, v, H, w, I, aD, aE, J int32
	var aF, K, aG, L, g, aH, x, aI, y, aJ, j, N, z, A, O, B int32
	var P, C, Q, aK, R, aL, S, h, aM, T, U, aN, aO, aP, d, aQ int32
	var V, e, f, c, aR, W, aS, aT, X, Y, aU, Z, aV, aa, aW, aX int32
	var ab, aY, ac, aZ, ad, a0, a1, a2, a3, ae, af, ag, ah, D, ai, i int32
	var aj, ak, al, am, an, ao, ap, aq, E, k, a4, a5, a6, l, ar, as int32
	var n, at, au, o, av, aw, p, ax, ay, az, q int32
	var aA, a7, a8 int64
	_, _, _ = aM, aP, a6
	aB = m.G0
	b = aB - 112
	m.G0 = b
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	r = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	a7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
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
		goto o
	case 4:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	aM = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto v
	}
	T = h + 6745
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 3 {
		goto x
	}
	U = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, h+124861, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	az = m.G1
	Fn4121(m, az+91116, 262, az+3506)
	a = m.M
	q = 0
g:
	m.G0 = b + 112
	return q
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, k+124861, b+32)
	a = m.M
	goto c
a:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[38])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if W == 0 {
		goto z
	}
	aS = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, f)
	a = m.M
	X = aS
A:
	Y = 0
	if Y <= X {
		goto B
	}
	D = 263
p:
	ai = m.G1
	Fn4121(m, ai+91116, D, ai+3506)
	a = m.M
	i = Y
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if f == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if e == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		q = i
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		q = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = i
	goto g
k:
	switch l2 + -3 {
	case 0:
		z = 0
		goto s
	case 1:
		goto C
	default:
		goto u
	}
l:
	aD = m.G1
	aE = Fn4214(m, l3, l1+l2<<2, b+64, b+96, l2, s, aD+94045)
	a = m.M
	if aE < 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		g = J
		goto D
	}
	aF = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto E
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
E:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	g = L
D:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aH != 0 {
		goto F
	}
	E = l2
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
F:
	x = l2 + 1
	if x == 3 {
		d = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if aI == 0 {
		E = x
		goto h
	}
	y = l2 + 2
	if y == 3 {
		d = g
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if aJ == 0 {
		E = y
		goto h
	}
	d = g
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	if z != 0 {
		d = z
		goto a
	}
	aK = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < R {
		goto N
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
	goto a
C:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	z = j
	goto s
v:
	T = h + 7219
	goto w
x:
	U = 3
	goto y
z:
	aT = m.Env.PyObject_SetAttr(m, c, V, f)
	a = m.M
	X = aT
	goto A
B:
	aU = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[39])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if aa == 0 {
		goto P
	}
	aW = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, e)
	a = m.M
	ab = aW
Q:
	if 0 <= ab {
		goto R
	}
	D = 264
	goto p
P:
	aX = m.Env.PyObject_SetAttr(m, c, Z, e)
	a = m.M
	ab = aX
	goto Q
R:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[40])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ad == 0 {
		goto S
	}
	a0 = m.G5
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, a0)
	a = m.M
	ae = a1
T:
	if 0 <= ae {
		goto U
	}
	D = 265
	goto p
S:
	a2 = m.G5
	a3 = m.Env.PyObject_SetAttr(m, c, ac, a2)
	a = m.M
	ae = a3
	goto T
U:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto q
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto q
}
func Fn4353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7612
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124861, b)
	a = m.M
b:
	at = m.G1
	Fn4121(m, at+7594, 1413, at+3506)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn4121(m, aq+7594, 1414, aq+3506)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G22
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn4134(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn4214(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+7612)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 7612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+124861, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G12
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn4130(m, l, U, V)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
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
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn4131(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G14
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn4355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 115201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124861, b)
	a = m.M
b:
	at = m.G1
	Fn4121(m, at+115183, 1421, at+3506)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn4121(m, aq+115183, 1422, aq+3506)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G22
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn4134(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn4214(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+115201)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 115201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+124861, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G12
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn4130(m, l, U, V)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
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
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn4131(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G14
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ao, b, ap, v, w, B, aq, ar, g, o, as, at, au, p, C int32
	var d, D, E, av, aw, f, F, G, H, I, J, ax, ay, az, aA, aB int32
	var q, aC, aD, aE, K, L, aF, aG, c, N, O, j, aH, x, P, Q int32
	var aI, R, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var k, aX, y, z, S, aY, aZ, a0, T, e, a1, a2, U, r, V, a3 int32
	var a4, a5, a6, a7, W, s, X, Y, Z, aa, ab, ac, ad, ae, af, t int32
	var l, ag, ah, ai, aj, h, u, ak, al, am, n int32
	var a8 int64
	var a9, ba, bb, bc, bd, i, an float64
	_, _, _ = au, aB, aE
	A = 0
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	ap = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	if l3 == A {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 13509
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 125320
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+124861, b+16)
	a = m.M
b:
	am = m.G1
	Fn4121(m, am+13491, 1447, am+3506)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		n = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		n = h
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = h
	goto d
a:
	aj = m.G1
	Fn4121(m, aj+13491, 1448, aj+3506)
	a = m.M
	h = 0
	goto f
l:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto a
	}
	ai = l
	goto l
v:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[51])))
	c = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	if c == 0 {
		l = f
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G10
	if j != aH {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		Q = x
		goto x
	}
	P = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	y = c
	z = Q
y:
	if 1073741823 < z {
		goto n
	}
	S = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = m.G10
	if aY == aZ {
		e = y
		goto z
	}
	a0 = Fn4362(m, b+84)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 < 0 {
		t = T
		goto h
	}
	e = T
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G14
	if a1 != a2 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U <= r {
		goto o
	}
	if r <= U>>1 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a3+r<<2))) = e
e:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		h = ab
		goto f
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	h = ad
	goto f
C:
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
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aw, b+88, int32(-2147483647), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto q
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	if I == 0 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J != 0 {
		goto v
	}
E:
	ax = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = m.G1
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, ay+65850, b)
	a = m.M
	l = f
	goto g
j:
	if l2 != 1 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d = p
	goto i
k:
	aq = m.G1
	ar = Fn4214(m, l3, l1+l2<<2, b+88, b+80, l2, v, aq+13509)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar < 0 {
		goto C
	}
	if l2 != 0 {
		d = g
		goto i
	}
	if g != 0 {
		d = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 13509
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 125320
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124861, b+48)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto k
h:
	if t == 0 {
		goto a
	}
	l = t
	goto g
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto a
	}
	ai = c
	goto l
w:
	aI = m.G26
	if j != aI {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(R) {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(aJ*(1-R&3)))
	a = m.M
	k = aK
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	y = k
	z = aX
	goto y
J:
	aW = m.Env.PyNumber_Float(m, c)
	a = m.M
	k = aW
	goto s
c:
	if base.F64_ne(i, float64(-1)) != 0 {
		an = i
		goto K
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		goto r
	}
	an = float64(-1)
K:
	aV = m.Env.PyFloat_FromDouble(m, an)
	a = m.M
	k = aV
	goto s
I:
	bd = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	i = bd
	goto c
H:
	aL = m.G27
	if j != aL {
		goto L
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM&64 == 0 {
		goto M
	}
	aN = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+88)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = Fn4360(m, c, aN, aO)
	a = m.M
	i = a9
	goto c
L:
	aP = m.G31
	if j != aP {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = Fn4360(m, c, c+16, aQ)
	a = m.M
	i = bb
	goto c
M:
	ba = Fn4361(m, c)
	a = m.M
	i = ba
	goto c
N:
	aR = m.G32
	if j != aR {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = Fn4360(m, c, aS, aT)
	a = m.M
	i = bc
	goto c
A:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	W = 0
	s = m.Env.PyObject_VectorcallMethod(m, a7, b+88, int32(-2147483646), W)
	a = m.M
	if s == W {
		t = e
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
o:
	a4 = m.Env.PyList_Append(m, d, e)
	a = m.M
	if -1 < a4 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = a5
	goto h
}
func Fn4365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124861, b)
	a = m.M
b:
	at = m.G1
	Fn4121(m, at+13432, 1451, at+3506)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn4121(m, aq+13432, 1452, aq+3506)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G22
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn4134(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn4214(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+13450)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 13450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+124861, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G12
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn4130(m, l, U, V)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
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
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn4131(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G14
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn4382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, s, t, y, ao, ap, e, k, aq, ar, as, l, z int32
	var c, A, B, at, au, f, C, D, u, h, n, E, F, av, aw, i int32
	var G, H, v, ax, ay, I, az, aA, w, o, aB, aC, aD, J, K, aE int32
	var aF, L, aG, N, aH, aI, aJ, aK, d, O, P, aL, aM, Q, p, R int32
	var aN, aO, aP, S, q, T, U, V, W, aQ, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, ai, g, aj, ak, al, r int32
	var aR int64
	_, _ = as, aD
	x = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	an = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 67182
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+124861, b)
	a = m.M
a:
	al = m.G1
	Fn4121(m, al+67164, 1563, al+3506)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		r = g
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = g
	goto e
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		g = j
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = j
	goto b
c:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto f
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
	goto f
j:
	j = 0
	goto f
k:
	ab = m.G1
	Fn4121(m, ab+67164, 1565, ab+3506)
	a = m.M
	goto j
y:
	aa = m.G1
	Fn4121(m, aa+67164, 1564, aa+3506)
	a = m.M
	g = 0
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	Z = m.G1
	Fn4121(m, Z+67164, 1565, Z+3506)
	a = m.M
	goto j
n:
	aQ = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aQ {
		goto c
	}
	goto l
z:
	if 1073741823 < n {
		goto o
	}
	V = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	W = m.G1
	Fn4121(m, W+67164, 1564, W+3506)
	a = m.M
	g = 0
	goto b
p:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto q
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G14
	if aL != aM {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= p {
		goto n
	}
	if p <= Q>>1 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aN+p<<2))) = d
	goto c
r:
	aJ = m.G27
	aK = m.Env.PyObject_VectorcallDict(m, aJ, I, int32(-2147483645), int32(0))
	a = m.M
	d = aK
	goto p
s:
	aG = m.G27
	N = *(*int32)(unsafe.Add(a, uint32(aG+L)))
	if N == 0 {
		goto r
	}
	aH = m.G27
	aI = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, I, -2147483645, 0)
	a = m.M
	d = aI
	goto p
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aE&8 == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+28))
	L = aF
	goto s
D:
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
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
E:
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, au, b+64, int32(-2147483646), int32(0))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto t
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if f == 0 {
		goto y
	}
	u = 0
	h = Fn4131(m, f, u, u)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == u {
		goto z
	}
	if 1073741823 < n {
		goto u
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aw, b+64, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto v
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	v = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	I = b + 64 | 4
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	aA = m.G27
	w = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if az != w {
		goto C
	}
	L = 24
	goto s
g:
	if l2 != 1 {
		goto x
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	c = l
	goto d
h:
	ao = m.G1
	ap = Fn4214(m, l3, l1+l2<<2, b+64, b+60, l2, s, ao+67182)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < 0 {
		goto D
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 67182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+124861, b+32)
	a = m.M
	goto a
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
A:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = 0
	q = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483646), S)
	a = m.M
	if q == S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn4426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, az, y, z, D, aA, aB, h, t, aC, aD, aE, u, E int32
	var c, aF, F, aG, G, aH, v, aI, aJ, aK, H, I, aL, d, aM, J int32
	var aN, K, aO, aP, e, A, aQ, aR, L, w, N, aS, aT, aU, aV, O int32
	var x, P, Q, R, S, T, U, i, aW, V, aX, W, aY, aZ, X, Y int32
	var Z, a0, aa, a1, ab, a2, a3, f, a4, ac, a5, ad, a6, a7, g, ae int32
	var af, a8, ag, a9, ah, ba, bb, ai, aj, ak, al, am, an, ao, k, l int32
	var n, ap, aq, o, p, ar, as, j, at, B, au, q, r, av, aw, ax int32
	var s int32
	var bc int64
	_, _ = aE, aK
	C = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	az = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == C {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 52528
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, v+124861, b)
	a = m.M
a:
	ax = m.G1
	Fn4121(m, ax+52510, 1878, ax+3506)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
i:
	if d != 0 {
		goto u
	}
	j = 1879
b:
	at = m.G1
	Fn4121(m, at+52510, j, at+3506)
	a = m.M
	B = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == B {
		s = B
		goto c
	}
	q = au
	r = B
j:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		s = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
v:
	aL = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aL
	goto i
w:
	if h == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	aF = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[58])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if G == 0 {
		goto v
	}
	aH = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aH
	goto i
g:
	if l2 != 1 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto e
h:
	aA = m.G1
	aB = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, y, aA+52528)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto w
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+124861, b+32)
	a = m.M
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto h
u:
	aM = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[59])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if K == 0 {
		goto z
	}
	aO = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	e = aO
A:
	A = 1879
	if e != 0 {
		goto B
	}
	k = d
	l = 0
	n = A
f:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l == 0 {
		j = n
		goto b
	}
	o = l
	p = n
l:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = p
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	goto b
z:
	aP = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	e = aP
	goto A
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G14
	if aQ != aR {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L <= w {
		goto m
	}
	if w <= L>>1 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w + 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aS+w<<2))) = e
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto E
	}
	j = 1880
	goto b
C:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = 0
	x = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), O)
	a = m.M
	if x == O {
		k = d
		l = e
		n = A
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
m:
	aT = m.Env.PyList_Append(m, d, e)
	a = m.M
	if aT < 0 {
		k = d
		l = e
		n = A
		goto f
	}
	goto d
E:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[59])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if W == 0 {
		goto F
	}
	aY = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, i)
	a = m.M
	X = aY
G:
	if 0 <= X {
		goto H
	}
	o = i
	p = 1880
	goto l
F:
	aZ = m.Env.PyObject_SetAttr(m, c, V, i)
	a = m.M
	X = aZ
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[59])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto I
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	f = a2
J:
	if f != 0 {
		goto K
	}
	j = 1881
	goto b
I:
	a3 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	f = a3
	goto J
K:
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[47])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto L
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	g = a6
M:
	if g != 0 {
		goto N
	}
	o = f
	p = 1881
	goto l
L:
	a7 = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	g = a7
	goto M
N:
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
	a8 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[47])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if ah == 0 {
		goto O
	}
	ba = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, g)
	a = m.M
	ai = ba
P:
	aj = 0
	if aj <= ai {
		goto Q
	}
	k = g
	l = aj
	n = 1881
	goto f
O:
	bb = m.Env.PyObject_SetAttr(m, c, ag, g)
	a = m.M
	ai = bb
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		q = c
		r = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	q = c
	r = ao
	goto j
}
func Fn4628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aC, b, aD, E, F, K, aE, aF, f, r, aG, aH, aI, s, L int32
	var j, aJ, N, aK, O, aL, t, aM, aN, aO, P, Q, aP, c, u, G int32
	var R, v, S, aQ, T, U, h, aR, aS, V, W, X, Y, g, Z, aT int32
	var k, aU, aV, aW, aX, aY, d, aa, ab, ac, ad, aZ, a0, H, a1, a2 int32
	var a3, l, w, ae, af, ag, a4, a5, I, i, ah, ai, a6, a7, n, x int32
	var y, aj, ak, al, a8, a9, ba, e, am, an, bb, bc, bd, ao, ap, aq int32
	var ar, as, z, A, B, C, at, au, av, o, p, aw, ax, D, ay, az int32
	var aA, q int32
	var be, aB int64
	_, _, _, _ = aI, aO, aR, a5
	J = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aD = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == J {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+124861, b)
	a = m.M
a:
	aA = m.G1
	Fn4518(m, aA+98442, 230, aA+3249)
	a = m.M
	q = 0
b:
	m.G0 = b + 80
	return q
j:
	u = 231
	if c != 0 {
		goto t
	}
	G = 0
	z = G
	A = G
	B = G
	C = u
d:
	Fn4501(m, A)
	a = m.M
	Fn4501(m, B)
	a = m.M
	at = m.G1
	Fn4518(m, at+98442, C, at+3249)
	a = m.M
	o = z
	p = 0
u:
	if o == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		q = p
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		q = p
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	if az != 0 {
		q = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = p
	goto b
v:
	aP = m.Env.PyObject_GetAttr(m, j, N)
	a = m.M
	c = aP
	goto j
w:
	if f == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	aJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if O == 0 {
		goto v
	}
	aL = m.T0[O].(func(*base.Module, int32, int32) int32)(m, j, N)
	a = m.M
	c = aL
	goto j
h:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	j = s
	goto f
i:
	aE = m.G1
	aF = Fn4602(m, l3, l1+l2<<2, b+64, b+60, l2, E, aE+99445)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto w
	}
	if l2 != 0 {
		j = f
		goto f
	}
	if f != 0 {
		j = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+124861, b+32)
	a = m.M
	goto a
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto i
z:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	o = n
	p = ap
	goto u
t:
	R = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[62])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[63])))
	if S < 1 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aQ != 20 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[63]))) = U
	h = *(*int32)(unsafe.Add(a, uint32(T+989380+U<<2)+1336))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	aR = m.Env.PyObject_Init(m, h, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	g = h
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
B:
	aT = m.G2
	k = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	d = Fn4630(m, aU, aT+2413, aV, g, aW, aX, aY)
	a = m.M
	if d == 0 {
		l = g
		goto g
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
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a0)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	if aZ == H {
		goto C
	}
	a1 = m.G1
	a2 = m.G9
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+54900)
	a = m.M
	z = 0
	A = H
	B = d
	C = u
	goto d
o:
	z = aq
	A = 0
	B = ar
	C = as
	goto d
D:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a8 = m.G5
	if n != a8 {
		e = n
		goto E
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[69])))
	e = ba
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
F:
	an = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = Fn4631(m, b+64, 3, bd+15, ao<<25>>31+int32(uint32(ao)>>2)&7)
	a = m.M
	if ap != 0 {
		goto z
	}
	aq = n
	ar = e
	as = 232
	goto o
c:
	aj = 0
	z = aj
	A = x
	B = aj
	C = y
	goto d
C:
	a4 = m.G5
	a5 = Fn4534(m, d, a4, b+64)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(I)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == I {
		aq = I
		ar = d
		as = u
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	n = m.Env.PyUnicode_Join(m, a7, i)
	a = m.M
	if n != 0 {
		goto D
	}
	x = i
	y = u
	goto c
g:
	w = 231
	ae = m.G1
	Fn4518(m, ae+35667, w, ae+3249)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		x = c
		y = w
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		x = c
		y = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = c
	y = w
	goto c
l:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		g = V
		goto A
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		l = W
		goto g
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	l = Y
	goto g
}
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aN, b, i, aO, D, O, c, P, e, Q, aP, aQ, aR, aS, R int32
	var aT, aU, aV, S, aW, aX, T, aY, U, V, W, X, l, Y, Z, aZ int32
	var a0, E, F, aa, ab, a1, u, v, r, G, H, d, ac, ad, s, a2 int32
	var w, a3, ae, af, x, a4, ag, ah, ai, j, I, a5, aj, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, q, n, bi, bj, k, ak, bk int32
	var bl, bm, J, al, am, o, bn, bo, an, bp, bq, ao, ap, aq, ar, as int32
	var p, at, au, av, aw, br, K, bs, L, ax, ay, y, az, aA, z, f int32
	var g, aB, aC, aD, aE, h, A, aF, aG, B, aH, aI, aJ, aK, N, bt int32
	var aL, t, aM int32
	_, _ = aR, aV
	C = 0
	aN = m.G0
	b = aN - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aO != 0 {
		aM = C
		goto t
	}
	D = 0
	if l2 == D {
		h = D
		goto b
	}
	O = 0
	c = m.Env.PyList_New(m, O)
	a = m.M
	if c == O {
		h = D
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto u
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 117444
	aP = m.G41
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, Q+9038, b)
	a = m.M
	z = P
f:
	f = 0
	g = z
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		h = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		h = g
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	N = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == N {
		t = N
		goto c
	}
	aL = m.G1
	Fn4632(m)
	a = m.M
	Fn4518(m, aL+35888, 231, aL+3249)
	a = m.M
	t = N
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4529(m, l0)
	a = m.M
	aM = t
t:
	m.G0 = b + 48
	return aM
u:
	aS = m.G5
	if e == aS {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 20102
		aT = m.G4
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, R+125025, b+16)
		a = m.M
		z = 0
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G16
	aX = m.G1
	if S == aW {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[73])))
	aY = m.G35
	if S != aY {
		goto w
	}
v:
	U = m.Env.PyDict_Size(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		r = e
		G = U
		H = 1
		goto n
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V + W
	r = e
	G = U
	H = W
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r != 0 {
		d = r
		ac = G
		ad = H
		goto o
	}
	z = 0
	goto f
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
x:
	a2 = Fn4624(m, d, ac, b+44, b+40, b+36, ad)
	a = m.M
	switch a2 + 1 {
	case 0:
		f = d
		g = s
		goto a
	case 1:
		goto y
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a3
	if w == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a4
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	if x == ag {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = m.G27
	if I != a5 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj < 1073741824 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	n = j
B:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.Env.PyObject_Repr(m, bj)
	a = m.M
	if k != 0 {
		goto C
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	f = d
	g = ak
	goto a
p:
	d = l
	ac = 0
	ad = X
	goto o
w:
	if T == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	X = 0
	l = m.Env.PyObject_VectorcallMethod(m, T, b+24, int32(-2147483647), X)
	a = m.M
	if l != 0 {
		goto E
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	z = Y
	goto f
d:
	r = u
	G = v
	H = 0
	goto n
D:
	a1 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	u = a1
	v = 0
	goto d
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = m.G13
	if Z == aZ {
		goto p
	}
	a0 = m.G14
	if Z == a0 {
		goto p
	}
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	F = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		u = E
		v = F
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		u = E
		v = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = E
	v = F
	goto d
y:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		t = c
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		t = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = c
	goto c
F:
	f = d
	g = p
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		f = d
		g = s
		goto a
	}
	n = q
	goto B
z:
	a7 = m.G26
	if I != a7 {
		goto G
	}
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	q = ba
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = a6
	goto e
G:
	bb = m.G10
	if I == bb {
		bc = m.G10
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+44))
		be = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		q = be
		goto e
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[74])))
	bh = m.Env.PyObject_Format(m, j, bg)
	a = m.M
	q = bh
	goto e
C:
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[74])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = m.G27
	if bl != bm {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	o = k
I:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ap = 25
	aq = 31
	ar = 2
	as = 7
	p = Fn4631(m, b+24, 3, bp+bq+1, ao<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(ao)>>(uint(ar)%32))&as|(an<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(an)>>(uint(ar)%32))&as))
	a = m.M
	if p == 0 {
		f = d
		g = s
		goto a
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bs+K<<2))) = p
	y = 0
l:
	if y == 0 {
		goto x
	}
	goto F
H:
	J = m.Env.PyObject_Format(m, k, bk)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	if J == 0 {
		f = d
		g = s
		goto a
	}
	o = J
	goto I
J:
	L = m.Env.PyList_Append(m, c, p)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		y = L
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		y = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = L
	goto l
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, v, I, w, J, az, aA, x, K, y, L int32
	var p, aB, aC, aD, aE, aF, N, z, A, O, aG, P, Q, B, i, j int32
	var aH, aI, aJ, aK, R, k, d, f, aL, aM, aN, S, T, U, q, C int32
	var aO, aP, aQ, V, W, aR, aS, c, X, Y, Z, aT, aU, e, aa, D int32
	var ab, ac, ad, aV, ae, af, aW, ag, aX, aY, ah, ai, aj, ak, al, aZ int32
	var E, r, am, an, F, g, ao, ap, h, aq, ar, l, s, a0, a1, a2 int32
	var t, as, at, u, au, av, aw, n int32
	var a3 int64
	_, _ = aD, a2
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a3 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 10101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+124861, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aw = m.G1
	Fn5316(m, aw+10048, 20, aw+3034)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 10101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+124861, b+32)
	a = m.M
	goto b
t:
	l = i + 2
	goto a
u:
	l = i + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+51400)
	a = m.M
l:
	an = m.G1
	Fn5316(m, an+10048, 21, an+3034)
	a = m.M
	F = 0
	if d == F {
		h = F
		goto h
	}
	g = F
f:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		h = g
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		h = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
h:
	if k == 0 {
		n = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		n = h
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = h
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	O = N
x:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if aG == 0 {
		l = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = B
	j = b + 56 + B<<2
y:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH == 0 {
		l = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aI != 0 {
		goto z
	}
	l = i + 1
	goto a
q:
	aE = m.G1
	aF = Fn5357(m, l3, H, b+64, b+56, l2, o, aE+10101)
	a = m.M
	if aF < 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	az = m.G1
	aA = Fn5357(m, l3, H, b+64, b+56, l2, o, az+10101)
	a = m.M
	if aA < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aK == 0 {
		goto u
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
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
	q = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	if C != aO {
		goto F
	}
	V = 24
G:
	W = *(*int32)(unsafe.Add(a, uint32(q+V)))
	if W == 0 {
		goto n
	}
	aR = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, T, -2147483646, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto i
	}
	D = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ac = D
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
	if e == 0 {
		goto l
	}
	aV = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ag == 0 {
		goto K
	}
	aX = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, d, ae, af)
	a = m.M
	ah = aX
L:
	ai = 0
	if ah < ai {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj <= 1073741823 {
		goto N
	}
	g = e
	goto f
n:
	aS = m.Env.PyObject_VectorcallDict(m, q, T, int32(-2147483646), int32(0))
	a = m.M
	c = aS
	goto H
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aP&8 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	V = aQ
	goto G
K:
	aY = m.Env.PyObject_SetAttr(m, d, ae, af)
	a = m.M
	ah = aY
	goto L
p:
	if 1073741823 < E {
		g = r
		goto f
	}
	am = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = r
	goto f
M:
	al = m.G1
	Fn5316(m, al+10048, 22, al+3034)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aZ
	r = ai
	goto p
N:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	E = ak
	r = e
	goto p
}
func Fn6017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, F, az, n, G, w, H, x, I, aA, aB, y, J, z, K int32
	var o, aC, aD, aE, aF, aG, L, A, B, N, aH, O, P, C, f, g int32
	var aI, aJ, aK, aL, Q, e, R, aM, aN, aO, D, E, S, T, U, V int32
	var W, i, h, X, c, Y, Z, aa, ab, aP, aQ, aR, aS, aT, aU, aV int32
	var p, ac, ad, ae, aW, q, af, ag, ah, d, ai, aX, aY, aZ, aj, ak int32
	var al, am, an, ao, j, r, ap, aq, s, ar, as, k, t, a0, a1, a2 int32
	var u, at, au, v, av, aw, ax, l int32
	var a3 int64
	_, _ = aE, a2
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 113820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ax = m.G1
	Fn5700(m, ax+113756, 725, ax+3818)
	a = m.M
	l = 0
f:
	m.G0 = b + 80
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 113820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+124861, b+32)
	a = m.M
	goto d
u:
	k = f + 2
	goto a
v:
	k = f + 3
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G12
	if aN == aO {
		goto x
	}
	W = b + 60
	i = e
	h = 0
	X = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = Fn5687(m, i, W, X)
	a = m.M
	if h == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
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
	if c == 0 {
		goto b
	}
	aP = m.G5
	if c != aP {
		goto z
	}
	aQ = m.G1
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+62604)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto b
	}
	an = c
A:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b:
	ao = m.G1
	Fn5700(m, ao+113756, 725, ao+3818)
	a = m.M
	j = 0
B:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = j
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		l = j
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		l = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto f
o:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
D:
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if aH == 0 {
		k = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto D
	}
	C = O
C:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = C
	g = b + 72 + C<<2
E:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto F
	}
	k = f + 1
	goto a
r:
	aF = m.G1
	aG = Fn5903(m, l3, G, b+56, b+72, l2, n, aF+113820)
	a = m.M
	if aG < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto g
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aA = m.G1
	aB = Fn5903(m, l3, G, b+56, b+72, l2, n, aA+113820)
	a = m.M
	if aB < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
F:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto v
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto E
	}
	goto g
x:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	W = b + 56
	i = D
	h = E
	X = 2
	goto y
z:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G16
	if aT != aU {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV != 1 {
		goto N
	}
	d = c
c:
	ai = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[84])))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
	aZ = m.Env.PyDict_SetItem(m, d, aX, aY)
	a = m.M
	if -1 < aZ {
		j = d
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto b
	}
	an = d
	goto A
q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = ah
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	aW = m.G16
	q = Fn5687(m, aW, b+60, -2147483647)
	a = m.M
	if q == ae {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = q
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		d = q
		goto c
	}
	ah = q
	goto q
N:
	p = m.Env.PyDict_Copy(m, c)
	a = m.M
	if p == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ah = p
		goto q
	}
	d = p
	goto c
}
func Fn6140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aQ, b, aR, z, A, K, aS, aT, g, s, aU, aV, aW, t, L int32
	var h, N, aX, aY, O, P, u, aZ, a0, a1, Q, R, v, a2, S, T int32
	var U, c, B, i, j, a3, a4, V, a5, C, W, D, X, E, Y, F int32
	var Z, aa, a6, a7, a8, ab, ac, ad, ae, af, ag, d, ah, ai, aj, a9 int32
	var ak, ba, al, bb, bc, f, G, am, bd, an, be, ao, bf, bg, e, ap int32
	var aq, bh, bi, bj, bk, ar, as, at, au, av, bl, aw, bm, ax, bn, ay int32
	var bo, bp, az, aA, aB, aC, k, o, w, x, l, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, H, I, p, q, aM, aN, n, y, aO, aP, r int32
	var bq int64
	_, _ = aW, a1
	J = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aR = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == J {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 9821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125320
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+124861, b)
	a = m.M
a:
	T = m.G1
	Fn5700(m, T+9785, 2696, T+3818)
	a = m.M
	r = 0
b:
	m.G0 = b + 80
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		r = n
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		r = n
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		r = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = n
	goto b
d:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		n = q
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		n = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	n = q
	goto c
m:
	if H == 0 {
		n = I
		goto c
	}
	p = H
	q = I
	goto d
n:
	aL = m.G1
	Fn5700(m, aL+9785, aK, aL+3818)
	a = m.M
	H = aJ
	I = 0
	goto m
e:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if k == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aJ = w
	aK = x
	goto n
p:
	aC = 0
	k = aC
	o = az
	w = aA
	x = aB
	l = aC
	goto e
q:
	i = 0
	j = U
z:
	if B != 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G14
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != a4 {
		goto B
	}
	if V <= j {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(a5+j<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W < 1073741824 {
		E = C
		Y = W
		goto r
	}
	F = C
s:
	d = F
	ah = j + 1
C:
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
	a9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[87])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if al == 0 {
		goto D
	}
	bb = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	f = bb
E:
	G = 2707
	am = 0
	if f != 0 {
		goto F
	}
	k = 0
	o = c
	w = d
	x = G
	l = am
	goto e
G:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto H
	}
	aJ = 0
	aK = 2706
	goto n
I:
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
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = m.G14
	if N == aX {
		goto J
	}
	aY = m.G13
	if N != aY {
		goto G
	}
J:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	P = 0
K:
	U = 0
	c = h
	B = P
	goto q
k:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	h = t
	goto j
l:
	aS = m.G1
	aT = Fn5903(m, l3, l1+l2<<2, b+64, b+76, l2, z, aS+9821)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT < 0 {
		goto I
	}
	if l2 != 0 {
		h = g
		goto j
	}
	if g != 0 {
		h = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+124861, b+32)
	a = m.M
	goto a
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if S != 0 {
		U = -1
		c = v
		B = S
		goto q
	}
	az = v
	aA = 0
	aB = 2706
	goto p
N:
	bl = m.G18
	aw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aw {
		goto O
	}
	bm = m.G18
	*(*int32)(unsafe.Add(a, uint32(bm))) = aw + 1
O:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = m.G18
	if 1073741823 < ax {
		p = d
		q = bn
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	bo = m.G18
	if ay != 0 {
		p = d
		q = bo
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bp = m.G18
	p = d
	q = bp
	goto d
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		ag = ad
		goto P
	}
	af = m.G17
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	ag = af
P:
	H = i
	I = ag
	goto m
A:
	Z = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if Z != 0 {
		d = Z
		ah = j
		goto C
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto f
	}
	a6 = m.G25
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = Fn5724(m, aa, a7)
	a = m.M
	if a8 != 0 {
		goto Q
	}
	az = c
	aA = i
	aB = 2706
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	F = E
	goto s
B:
	if V <= j {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		F = D
		goto s
	}
	E = D
	Y = X
	goto r
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
D:
	bc = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	f = bc
	goto E
F:
	bd = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[88])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ao == 0 {
		goto R
	}
	bf = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	e = bf
S:
	if e != 0 {
		goto T
	}
	k = f
	o = c
	w = d
	x = G
	l = am
	goto e
R:
	bg = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	e = bg
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bh = m.G18
	if e == bh {
		goto v
	}
	bi = m.G17
	if e == bi {
		goto v
	}
	bj = m.G5
	if e != bj {
		goto U
	}
v:
	bk = m.G18
	at = base.B2i32(e == bk)
V:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if at == 0 {
		i = d
		j = ah
		goto z
	}
	goto N
U:
	ar = 0
	as = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ar <= as {
		at = as
		goto V
	}
	k = ar
	o = c
	w = d
	x = G
	l = e
	goto e
}
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, x, y, E, aA, aB, g, s, aC, aD, aE, t, F int32
	var i, G, h, H, aF, aG, aH, u, aI, aJ, aK, I, J, K, aL, aM int32
	var L, f, N, O, aN, aO, aP, aQ, P, Q, j, aR, aS, c, z, R int32
	var aT, aU, aV, aW, aX, aY, d, S, T, aZ, a0, a1, U, k, V, W int32
	var a2, a3, A, B, X, Y, Z, aa, l, ab, C, ac, a4, a5, n, ad int32
	var ae, af, ag, ah, ai, aj, ak, o, al, am, v, an, ao, e, ap, aq int32
	var ar, as, at, p, q, au, av, w, aw, ax, r int32
	var a6 int64
	_, _, _, _ = aE, aH, aK, aV
	D = 0
	ay = m.G0
	b = ay - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	az = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	if l3 == D {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 73150
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+124861, b+32)
	a = m.M
b:
	ap = m.G1
	Fn6245(m, ap+73084, 319, ap+3732)
	a = m.M
	r = 0
c:
	m.G0 = b + 128
	return r
h:
	if p == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		r = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		r = q
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto c
i:
	at = m.G1
	Fn6245(m, at+73084, as, at+3732)
	a = m.M
	p = ar
	q = 0
	goto h
j:
	ar = aq
	as = 320
	goto i
t:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	L = 0
	f = m.Env.PyObject_VectorcallMethod(m, aM, b+112, int32(-2147483646), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if f == 0 {
		aq = L
		goto j
	}
	aN = m.G18
	if f == aN {
		goto l
	}
	aO = m.G17
	if f == aO {
		goto l
	}
	aP = m.G5
	if f != aP {
		goto v
	}
l:
	aQ = m.G18
	Q = base.B2i32(f == aQ)
w:
	if Q != 0 {
		goto x
	}
	j = 322
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[91])))
	c = Fn6236(m, aS)
	a = m.M
	if c == 0 {
		e = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if z != 0 {
		goto y
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 64401
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, R+62705, b+16)
	a = m.M
	o = 0
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	v = 324
	if o == 0 {
		e = v
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		e = v
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = v
a:
	ar = f
	as = e
	goto i
A:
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
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if h != 0 {
		goto t
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 48537
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, H+62705, b)
	a = m.M
	aq = 0
	goto j
f:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	i = t
	goto e
g:
	aA = m.G1
	aB = Fn6341(m, l3, l1+l2<<2, b+112, b+96, l2, x, aA+73150)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB < 0 {
		goto A
	}
	if l2 != 0 {
		i = g
		goto e
	}
	if g != 0 {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 73150
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 125320
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+124861, b+64)
	a = m.M
	goto b
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	goto g
v:
	P = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= P {
		Q = P
		goto w
	}
	e = 321
	goto a
x:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
D:
	p = f
	q = i
	goto h
y:
	aW = m.G5
	if z != aW {
		d = z
		goto E
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[92])))
	d = aY
E:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
F:
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn6364(m, b+112, 3, a1+16, U<<25>>31+int32(uint32(U)>>2)&7)
	a = m.M
	if k == 0 {
		o = d
		goto z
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G12
	if a2 == a3 {
		goto G
	}
	l = c
	ab = b + 104
	C = 0
	ac = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	n = Fn6238(m, l, ab, ac, 0)
	a = m.M
	Fn6225(m, C)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		e = j
		goto a
	}
	ah = 0
	Fn6282(m, n, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		e = j
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = j
	goto a
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
I:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
J:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	l = A
	ab = b + 100
	C = B
	ac = 3
	goto H
}
func Fn6682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, I, az, o, J, w, K, x, L, y, aA, aB, z, N, A int32
	var O, p, aC, aD, aE, B, aF, aG, P, C, D, Q, aH, R, S, E int32
	var h, i, aI, aJ, aK, aL, T, aM, U, e, j, aN, V, aO, aP, d int32
	var W, X, aQ, aR, c, Y, F, Z, aa, ab, aS, aT, aU, aV, ac, ad int32
	var ae, af, ag, ah, ai, aj, aW, aX, aY, aZ, q, G, r, a0, a1, k int32
	var H, ak, al, f, am, s, an, ao, g, ap, aq, ar, as, l, t, a2 int32
	var a3, a4, u, at, au, v, av, aw, ax, n int32
	var a5 int64
	_, _ = aE, a4
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a5 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+124861, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ax = m.G1
	Fn6546(m, ax+97086, 282, ax+2985)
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
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+124861, b+32)
	a = m.M
	goto c
v:
	l = h + 2
	goto b
w:
	l = h + 3
	goto b
f:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[98])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if V == 0 {
		goto x
	}
	aO = m.T0[V].(func(*base.Module, int32, int32) int32)(m, j, U)
	a = m.M
	d = aO
y:
	if d == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto h
	}
	F = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		aa = F
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
A:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if c == 0 {
		goto l
	}
	aS = m.G18
	if c == aS {
		goto m
	}
	aT = m.G17
	if c == aT {
		goto m
	}
	aU = m.G5
	if c != aU {
		goto B
	}
m:
	aV = m.G18
	ae = base.B2i32(c == aV)
C:
	if ae == 0 {
		goto n
	}
	af = m.Env.PySequence_Contains(m, c, e)
	a = m.M
	if 0 <= af {
		goto D
	}
	f = 285
a:
	am = m.G1
	Fn6546(m, am+97086, f, am+2985)
	a = m.M
	s = 0
E:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		g = s
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		g = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = s
i:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if e == 0 {
		n = g
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		n = g
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = g
	goto e
p:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
G:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		l = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto G
	}
	E = R
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = E
	i = b + 72 + E<<2
H:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == 0 {
		l = h
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aJ != 0 {
		goto I
	}
	l = h + 1
	goto b
s:
	B = 0
	aF = m.G1
	aG = Fn6648(m, l3, J, b+56, B, b+72, l2, o, aF+97431, B)
	a = m.M
	if aG < B {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aA = m.G1
	aB = Fn6648(m, l3, J, b+56, y, b+72, l2, o, aA+97431, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aK == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aL == 0 {
		goto w
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto H
	}
	goto f
x:
	aP = m.Env.PyObject_GetAttr(m, j, U)
	a = m.M
	d = aP
	goto y
l:
	ad = m.G1
	Fn6546(m, ad+97086, 284, ad+2985)
	a = m.M
	g = 0
	goto i
B:
	ac = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ac {
		ae = ac
		goto C
	}
	f = 285
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	r = 287
	a0 = m.G4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = Fn6537(m, a1, b+60, -2147483647, G)
	a = m.M
	if k == G {
		f = r
		goto a
	}
	H = 0
	Fn6579(m, k, H, H, H)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		f = r
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = r
	goto a
D:
	if af != 1 {
		goto n
	}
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
	aW = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	q = aW
r:
	if q != 0 {
		s = q
		goto E
	}
	f = 286
	goto a
q:
	if ah == 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aX != 0 {
		aY = Fn6683(m, c, e)
		a = m.M
		q = aY
		goto r
	}
N:
	aZ = Fn6684(m, c, e)
	a = m.M
	q = aZ
	goto r
}
func Fn7435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, az, b, c, aA, w, x, A, aB, aC, i, r, aD, aE, aF, s int32
	var B, d, C, e, t, aG, aH, aI, D, E, F, G, H, aJ, I, f int32
	var g, aK, y, J, aL, k, z, K, aM, j, L, N, O, P, aN, aO int32
	var aP, Q, R, aQ, aR, aS, l, n, S, T, U, V, h, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, aT, aU, u, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, o, v, as, at, au, av, aw, ax, ay, p int32
	var aV int64
	_, _ = aF, aI
	q = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == q {
		p = q
		goto d
	}
	aA = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 62907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, t+124861, b)
	a = m.M
a:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ay = m.G1
	Fn7353(m, ay+62881, 142, ay+2057)
	a = m.M
	p = q
d:
	m.G0 = b + 80
	return p
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		p = o
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	goto d
b:
	ar = m.G1
	Fn7353(m, ar+62881, 143, ar+2057)
	a = m.M
	o = 0
	goto e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if g == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if u == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		o = ao
		goto e
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	o = aq
	goto e
c:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto u
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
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
	if h == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = m.Env.PyDict_Size(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
z:
	aJ = m.Env.PyDict_Size(m, c)
	a = m.M
	if G != aJ {
		Q = F
		R = 0
		goto A
	}
	I = 0
	f = I
	g = I
B:
	aK = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if aK == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		k = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = aL
C:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		j = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = aM
D:
	if g == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aN = m.G5
	if j == aN {
		goto E
	}
	aO = m.Env.PyDict_SetItem(m, e, k, j)
	a = m.M
	if aO != 0 {
		l = j
		n = k
		goto F
	}
E:
	aP = m.Env.PyDict_Size(m, c)
	a = m.M
	if G == aP {
		f = j
		g = k
		goto B
	}
	Q = j
	R = k
A:
	aQ = m.G1
	aR = m.G6
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+48711)
	a = m.M
	l = Q
	n = R
F:
	if n == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		h = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		h = c
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = c
	goto c
G:
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
H:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	h = 0
	goto c
n:
	if l2 != 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto m
o:
	aB = m.G1
	aC = Fn7404(m, l3, l1+l2<<2, b+64, c, b+60, l2, w, aB+62907, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC < 0 {
		goto G
	}
	if l2 != 0 {
		d = i
		goto m
	}
	if i != 0 {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 62907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124861, b+32)
	a = m.M
	goto a
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto o
}
func Fn8057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124861, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn7921(m, aw+106709, 101, aw+2740)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124861, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[107])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[108])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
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
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn8050(m, l3, L, b+64, b+80, l2, j, aD+107328)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn8050(m, l3, L, b+64, b+80, l2, j, ay+107328)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn7921(m, ah+106709, 105, ah+2740)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn7921(m, ag+106709, 106, ag+2740)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn8683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, E, aC, p, F, w, G, x, H, aD, aE, y, I, z, J int32
	var q, aF, aG, aH, aI, aJ, K, A, B, L, aK, N, O, C, h, i int32
	var aL, aM, aN, aO, P, j, c, Q, aP, R, aQ, S, aR, aS, d, aT int32
	var aU, k, e, T, U, V, W, aV, X, D, aW, Y, f, l, Z, n int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, g, an, ao int32
	var ap, aq, ar, r, as, at, au, av, o, s, aX, aY, aZ, t, aw, ax int32
	var u, ay, az, aA, v int32
	var a0 int64
	_, _ = aH, aZ
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 36308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+124861, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aA = m.G1
	Fn8573(m, aA+36076, 85, aA+1635)
	a = m.M
	v = 0
h:
	m.G0 = b + 80
	return v
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 36308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+124861, b+32)
	a = m.M
	goto d
v:
	o = h + 2
	goto a
w:
	o = h + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	aP = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if S == 0 {
		goto y
	}
	aR = m.T0[S].(func(*base.Module, int32, int32) int32)(m, j, R)
	a = m.M
	d = aR
z:
	if d == 0 {
		g = c
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G12
	if aT != aU {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
C:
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[112])))
	if X == 0 {
		goto D
	}
	f = X
	l = k
	Z = b + 56
	n = e
	aa = 1
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
F:
	ac = m.Env.PyObject_Vectorcall(m, l, Z, aa, f)
	a = m.M
	if n == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if ac == 0 {
		goto c
	}
	r = ac
G:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		v = r
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		v = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = r
	goto h
q:
	K = (2 - l2) & 3
	if K == 0 {
		C = l2
		goto H
	}
	A = l2
	B = b + 72 + l2<<2
	L = K
I:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if aK == 0 {
		o = A
		goto a
	}
	N = A + 1
	O = L + -1
	if O != 0 {
		A = N
		B = B + 4
		L = O
		goto I
	}
	C = N
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = C
	i = b + 72 + C<<2
J:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		o = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto K
	}
	o = h + 1
	goto a
s:
	aI = m.G1
	aJ = Fn8678(m, l3, F, b+56, b+72, l2, p, aI+36308)
	a = m.M
	if aJ < 0 {
		goto d
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aD = m.G1
	aE = Fn8678(m, l3, F, b+56, b+72, l2, p, aD+36308)
	a = m.M
	if aE < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
K:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto w
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto J
	}
	goto f
y:
	aS = m.Env.PyObject_GetAttr(m, j, R)
	a = m.M
	d = aS
	goto z
c:
	ar = m.G1
	Fn8573(m, ar+36076, 87, ar+1635)
	a = m.M
	r = 0
	goto G
b:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
P:
	g = c
	goto b
D:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		g = k
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = k
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[112])))
	if Y == D {
		goto P
	}
	f = Y
	l = c
	Z = b + 60
	n = D
	aa = -2147483648
	goto E
}
func Fn9069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, C, ay, l, D, u, E, v, F, az, aA, w, G, x, H int32
	var n, aB, aC, aD, aE, aF, I, y, z, J, aG, K, L, A, f, g int32
	var aH, aI, aJ, aK, N, h, O, P, aL, aM, e, Q, R, aN, S, aO int32
	var T, aP, aQ, c, o, U, aR, V, aS, W, aT, aU, X, aV, aW, aX int32
	var aY, Y, Z, d, aa, ab, ac, ad, aZ, a0, ae, af, B, ag, ah, ai int32
	var aj, ak, al, am, an, i, p, ao, ap, q, aq, ar, j, r, a1, a2 int32
	var a3, s, as, at, t, au, av, aw, k int32
	var a4 int64
	_, _ = aD, a3
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a4 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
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
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+124861, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aw = m.G1
	Fn8765(m, aw+64125, 2367, aw+3787)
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
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 64165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+124861, b+32)
	a = m.M
	goto c
u:
	j = f + 2
	goto b
v:
	j = f + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
w:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), P)
	a = m.M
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
	if e == 0 {
		goto a
	}
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[116])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if T == 0 {
		goto x
	}
	aP = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	c = aP
y:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < o {
		goto n
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[117])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if W == 0 {
		goto A
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+12782)
	a = m.M
	if aU != 0 {
		goto h
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		d = X
		goto o
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto h
	}
	aW = m.G1
	aX = m.G20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+51519)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	am = c
B:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a:
	an = m.G1
	Fn8765(m, an+64125, 2376, an+3787)
	a = m.M
	i = 0
C:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		k = i
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = i
	goto e
p:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto D
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
E:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG == 0 {
		j = y
		goto b
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto E
	}
	A = K
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 72 + A<<2
F:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		j = f
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto G
	}
	j = f + 1
	goto b
r:
	aE = m.G1
	aF = Fn8903(m, l3, D, b+56, b+72, l2, l, aE+64165)
	a = m.M
	if aF < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	az = m.G1
	aA = Fn8903(m, l3, D, b+56, b+72, l2, l, az+64165)
	a = m.M
	if aA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto l
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto v
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto F
	}
	goto f
x:
	aQ = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	c = aQ
	goto y
z:
	if 1073741823 < o {
		goto a
	}
	aj = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto a
	}
	am = e
	goto B
o:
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
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
L:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ae = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto j
	}
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		ah = B
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
M:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if ae == 0 {
		goto a
	}
	i = ae
	goto C
A:
	Y = 0
	Z = m.Env.PyObject_Call(m, c, V, Y)
	a = m.M
	if Z == Y {
		goto h
	}
	d = Z
	goto o
}
func Fn9116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aS, b, i, aT, D, Q, c, R, e, S, aU, aV, aW, aX, T int32
	var aY, aZ, a0, U, a1, a2, V, a3, W, X, Y, Z, l, aa, ab, a4 int32
	var a5, E, F, ac, ad, a6, s, t, o, G, H, d, ae, af, u, a7 int32
	var v, a8, ag, ah, w, a9, ai, aj, I, ak, ba, J, bb, p, al, am int32
	var bc, bd, be, an, f, bf, bg, x, K, ao, ap, aq, ar, q, as, at int32
	var au, bh, bi, y, av, aw, ax, ay, az, g, L, aA, bj, aB, bk, N int32
	var bl, O, aC, aD, z, aE, aF, n, j, k, aG, aH, aI, aJ, h, A int32
	var aK, aL, B, aM, aN, aO, aP, P, bm, aQ, r, aR int32
	_, _ = aW, a0
	C = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aT != 0 {
		aR = C
		goto t
	}
	D = 0
	if l2 == D {
		h = D
		goto a
	}
	Q = 0
	c = m.Env.PyList_New(m, Q)
	a = m.M
	if c == Q {
		h = D
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto u
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 117444
	aU = m.G41
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, S+9038, b)
	a = m.M
	n = R
b:
	j = n
	k = 0
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		h = k
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		h = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = k
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	P = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == P {
		r = P
		goto d
	}
	aQ = m.G1
	Fn8917(m)
	a = m.M
	Fn8765(m, aQ+35888, 2987, aQ+3787)
	a = m.M
	r = P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8778(m, l0)
	a = m.M
	aR = r
t:
	m.G0 = b + 48
	return aR
u:
	aX = m.G5
	if e == aX {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 20102
		aY = m.G4
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
		a0 = m.Env.PyErr_Format(m, aZ, T+125025, b+16)
		a = m.M
		n = 0
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = m.G16
	a2 = m.G1
	if U == a1 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[119])))
	a3 = m.G35
	if U != a3 {
		goto w
	}
v:
	W = m.Env.PyDict_Size(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X <= 1073741823 {
		goto x
	}
	o = e
	G = 1
	H = W
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		d = o
		ae = G
		af = H
		goto o
	}
	n = 0
	goto b
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
y:
	a7 = Fn8923(m, d, af, b+44, b+40, b+36, ae)
	a = m.M
	switch a7 + 1 {
	case 0:
		j = d
		k = u
		goto c
	case 1:
		goto z
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a8
	if v == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a9
	if w == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	ak = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[120])))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if p == I {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		f = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	f = p
p:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = m.G12
	if bf == bg {
		goto B
	}
	q = f
	as = 0
	at = -2147483647
	au = b + 32
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = Fn8758(m, q, au, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		n = d
		goto b
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		n = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		aB = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = bj
D:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bl+N<<2))) = g
	z = 0
l:
	if z == 0 {
		goto y
	}
	j = d
	k = g
	goto c
r:
	d = l
	ae = Z
	af = 0
	goto o
w:
	if V == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Z = 0
	l = m.Env.PyObject_VectorcallMethod(m, V, b+28, int32(-2147483647), Z)
	a = m.M
	if l != 0 {
		goto G
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	n = aa
	goto b
x:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X + Y
	o = e
	G = Y
	H = W
	goto n
e:
	o = s
	G = 0
	H = t
	goto n
F:
	a6 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	s = a6
	t = 0
	goto e
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = m.G13
	if ab == a4 {
		goto r
	}
	a5 = m.G14
	if ab == a5 {
		goto r
	}
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	F = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		s = E
		t = F
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		s = E
		t = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = E
	t = F
	goto e
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		r = c
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		r = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	goto d
A:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto H
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, am, bd)
	a = m.M
	if be == 0 {
		j = d
		k = u
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	an = Fn8768(m, J)
	a = m.M
	if an == 0 {
		j = d
		k = u
		goto c
	}
	f = an
	goto p
B:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	q = K
	as = x
	at = 2
	au = b + 28
	goto C
E:
	O = m.Env.PyList_Append(m, c, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		z = O
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		z = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = O
	goto l
}
func Fn9324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124861, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn9155(m, aw+106421, 1239, aw+2093)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124861, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[127])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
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
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn9212(m, l3, L, b+64, b+80, l2, j, aD+107328)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn9212(m, l3, L, b+64, b+80, l2, j, ay+107328)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn9155(m, ah+106421, 1243, ah+2093)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn9155(m, ag+106421, 1244, ag+2093)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn9328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124861, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn9155(m, aw+107164, 1278, aw+2093)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124861, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[127])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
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
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn9212(m, l3, L, b+64, b+80, l2, j, aD+107328)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn9212(m, l3, L, b+64, b+80, l2, j, ay+107328)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn9155(m, ah+107164, 1282, ah+2093)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn9155(m, ag+107164, 1283, ag+2093)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn9332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124861, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn9155(m, aw+106993, 1319, aw+2093)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124861, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[127])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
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
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn9212(m, l3, L, b+64, b+80, l2, j, aD+107328)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn9212(m, l3, L, b+64, b+80, l2, j, ay+107328)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn9155(m, ah+106993, 1323, ah+2093)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn9155(m, ag+106993, 1324, ag+2093)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn9626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, L, ax, p, N, x, O, y, P, ay, az, z, Q, A, R int32
	var q, aA, aB, aC, aD, aE, S, B, C, T, aF, U, V, D, i, j int32
	var aG, aH, aI, aJ, W, aK, aL, aM, aN, X, aO, d, aP, E, Y, Z int32
	var aQ, aa, aR, ab, aS, aT, c, aU, k, aV, aW, F, aX, aY, aZ, a0 int32
	var e, a1, a2, a3, a4, a5, G, ac, ad, l, ae, af, H, ag, ah, I int32
	var ai, r, J, K, f, g, aj, ak, al, am, h, s, an, ao, t, ap int32
	var aq, n, u, a6, a7, a8, v, ar, as, w, at, au, av, o int32
	var a9 int64
	_, _ = aC, a8
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 18505
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	av = m.G1
	Fn9498(m, av+18471, 140, av+2696)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 18505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
	a = m.M
	goto b
x:
	n = i + 2
	goto a
y:
	n = i + 3
	goto a
e:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = m.Env.PyObject_GetOptionalAttr(m, aK, aL, b+56)
	a = m.M
	if aM != 0 {
		goto z
	}
	aN = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < X {
		goto p
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = X + 1
p:
	E = m.G17
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	Z = m.G5
	if Y < 1073741824 {
		r = E
		J = Z
		K = Y
		goto j
	}
	f = E
	g = Z
f:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		h = f
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		h = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		o = h
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto d
q:
	S = (2 - l2) & 3
	if S == 0 {
		D = l2
		goto A
	}
	B = l2
	C = b + 72 + l2<<2
	T = S
B:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == 0 {
		n = B
		goto a
	}
	U = B + 1
	V = T + -1
	if V != 0 {
		B = U
		C = C + 4
		T = V
		goto B
	}
	D = U
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = D
	j = b + 72 + D<<2
C:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if aG == 0 {
		n = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aH != 0 {
		goto D
	}
	n = i + 1
	goto a
u:
	aD = m.G1
	aE = Fn9603(m, l3, N, b+56, b+72, l2, p, aD+18505)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto q
n:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	ay = m.G1
	az = Fn9603(m, l3, N, b+56, b+72, l2, p, ay+18505)
	a = m.M
	if az < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto o
D:
	aI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aJ == 0 {
		goto y
	}
	W = i + 4
	if W != 2 {
		i = W
		j = j + 16
		goto C
	}
	goto e
I:
	al = 0
	Fn9478(m, al)
	a = m.M
	am = m.G1
	Fn9498(m, am+18471, 144, am+2696)
	a = m.M
	h = al
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	f = r
	g = J
	goto f
J:
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[132])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if ab == 0 {
		goto K
	}
	aS = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = aS
L:
	if c == 0 {
		goto m
	}
	aU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[133])))
	aV = m.G5
	if k != aV {
		goto M
	}
	aW = m.G5
	if c != aW {
		goto g
	}
	l = 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if l == 0 {
		goto N
	}
	H = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag < 1073741824 {
		r = H
		J = d
		K = ag
		goto j
	}
	f = H
	g = d
	goto f
z:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto I
	}
	aP = m.G5
	if d != aP {
		goto J
	}
	goto p
K:
	aT = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = aT
	goto L
N:
	I = m.G18
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741824 <= ai {
		f = I
		g = d
		goto f
	}
	r = I
	J = d
	K = ai
	goto j
m:
	Fn9478(m, c)
	a = m.M
	ah = m.G1
	Fn9498(m, ah+18471, 147, ah+2696)
	a = m.M
	f = 0
	g = d
	goto f
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e == 0 {
		goto m
	}
	a1 = m.G18
	if e == a1 {
		goto s
	}
	a2 = m.G17
	if e == a2 {
		goto s
	}
	a3 = m.G5
	if e != a3 {
		goto O
	}
s:
	a4 = m.G18
	G = base.B2i32(e == a4)
P:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if G < 0 {
		goto m
	}
	l = G
	goto h
M:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G10
	if F == aX {
		goto g
	}
	aY = m.G26
	if F != aY {
		goto Q
	}
	if c != k {
		goto g
	}
	l = 1
	goto h
Q:
	aZ = m.G27
	if F != aZ {
		goto g
	}
	if c == k {
		l = 1
		goto h
	}
	a0 = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(a0 != 0)
	goto h
O:
	a5 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a5
	goto P
}
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, B, aw, n, C, s, D, t, E, ax, ay, u, F, v, G int32
	var o, az, aA, aB, aC, aD, H, w, x, I, aE, J, K, y, f, g int32
	var aF, aG, aH, aI, L, aJ, N, d, h, aK, O, aL, aM, c, P, Q int32
	var R, aN, aO, i, S, T, aP, aQ, e, U, V, W, X, Y, Z, aa int32
	var ab, aR, aS, ac, ad, z, ae, af, ag, ah, A, ai, aj, ak, al, j int32
	var am, an, ao, ap, k, p, aT, aU, aV, q, aq, ar, r, as, at, au int32
	var l int32
	var aW int64
	_, _ = aB, aV
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aW = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 28020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+124861, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn9657(m, au+27994, 2713, au+2429)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 28020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27635
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+124861, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto b
u:
	k = f + 3
	goto b
f:
	aJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[136])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if O == 0 {
		goto v
	}
	aL = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aL
w:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
x:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
y:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483647), R)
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
	if i == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	if e == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
A:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ac = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto h
	}
	z = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		af = z
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto h
	}
	af = ae
B:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if ac == 0 {
		goto a
	}
	j = ac
C:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if d == 0 {
		l = j
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		l = j
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
	goto e
p:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto D
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
E:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE == 0 {
		k = w
		goto b
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto E
	}
	y = J
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = y
	g = b + 72 + y<<2
F:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		k = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG != 0 {
		goto G
	}
	k = f + 1
	goto b
q:
	aC = m.G1
	aD = Fn9762(m, l3, C, b+56, b+72, l2, n, aC+28020)
	a = m.M
	if aD < 0 {
		goto c
	}
	goto p
i:
	if l2 != 2 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ax = m.G1
	ay = Fn9762(m, l3, C, b+56, b+72, l2, n, ax+28020)
	a = m.M
	if ay < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
G:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aI == 0 {
		goto u
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto F
	}
	goto f
v:
	aM = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aM
	goto w
a:
	al = m.G1
	Fn9657(m, al+27994, 2722, al+2429)
	a = m.M
	j = 0
	goto C
z:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		aj = A
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai
L:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, c, W, h, o, p, u, q, X, Y, Z, aa, v, ab, ac int32
	var ad, ae, w, af, ag, ah, ai, x, aj, ak, al, am, y, an, ao, ap int32
	var aq, z, ar, as, at, au, A, av, aw, ax, ay, B, az, aA, aB, aC int32
	var C, aD, aE, aF, aG, D, aH, aI, aJ, i, aK, aL, aM, r, E, aN int32
	var d, aO, F, aP, G, aQ, aR, aS, e, aT, H, aU, I, aV, aW, aX int32
	var f, aY, J, aZ, K, a0, a1, a2, L, a3, s, j, N, O, a4, P int32
	var k, a5, a6, a7, l, t, n, Q, R, S, T, U int32
	var g, a8, a9, ba, bb, bc int64
	_, _ = aM, a7
	V = m.G0
	b = V - 160
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto e
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < h {
		l = h
		goto a
	}
	if o == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 125320
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, k+124861, b)
	a = m.M
	l = 0
a:
	t = l
m:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+t)))
	if n == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	S = t + 4
	if S != 40 {
		t = S
		goto m
	}
	T = m.G1
	Fn10601(m, T+16607, 157, T+2275)
	a = m.M
	U = 0
n:
	m.G0 = b + 160
	return U
c:
	a2 = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < L {
		goto o
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = L + 1
o:
	s = 0
p:
	j = *(*int32)(unsafe.Add(a, uint32(b+112+s)))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	a4 = m.G5
	P = s + 4
	if P != 40 {
		s = P
		goto p
	}
	U = a4
	goto n
e:
	if l2 != 1 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aN = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d < 1073741824 {
		goto r
	}
	aO = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
s:
	aP = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
g:
	aR = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	aS = m.G17
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	if e < 1073741824 {
		goto t
	}
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
u:
	aU = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
h:
	aW = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	if f < 1073741824 {
		goto v
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
i:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ
j:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a1
	goto c
f:
	q = 0
	X = m.G1
	Y = Fn10720(m, l3, l1+l2<<2, b+64, q, b+112, l2, o, X+16631, q)
	a = m.M
	if Y < q {
		l = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z != 0 {
		goto w
	}
	aa = m.G18
	v = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < v {
		goto x
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(ab))) = v + 1
x:
	ac = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 0 {
		goto y
	}
	ae = m.G18
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < w {
		goto z
	}
	af = m.G18
	*(*int32)(unsafe.Add(a, uint32(af))) = w + 1
z:
	ag = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		goto A
	}
	ai = m.G18
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < x {
		goto B
	}
	aj = m.G18
	*(*int32)(unsafe.Add(a, uint32(aj))) = x + 1
B:
	ak = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto C
	}
	am = m.G17
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < y {
		goto D
	}
	an = m.G17
	*(*int32)(unsafe.Add(a, uint32(an))) = y + 1
D:
	ao = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		goto E
	}
	aq = m.G17
	z = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < z {
		goto F
	}
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(ar))) = z + 1
F:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at != 0 {
		goto G
	}
	au = m.G17
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < A {
		goto H
	}
	av = m.G17
	*(*int32)(unsafe.Add(a, uint32(av))) = A + 1
H:
	aw = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto I
	}
	ay = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < B {
		goto J
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = B + 1
J:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
I:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aB != 0 {
		goto K
	}
	aC = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < C {
		goto L
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = C + 1
L:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
K:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		goto M
	}
	aG = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < D {
		goto N
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = D + 1
N:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
M:
	if l2 != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 16631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, i+124861, b+32)
	a = m.M
	l = h
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto f
P:
	G = m.G18
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if 1073741821 < d {
		goto g
	}
	aQ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d + 3
	goto g
r:
	F = m.G18
	*(*int32)(unsafe.Add(a, uint32(F))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if d != 1073741823 {
		goto P
	}
	goto s
Q:
	I = m.G17
	*(*int32)(unsafe.Add(a, uint32(I))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	if 1073741821 < e {
		goto h
	}
	aV = m.G17
	*(*int32)(unsafe.Add(a, uint32(aV))) = e + 3
	goto h
t:
	H = m.G17
	*(*int32)(unsafe.Add(a, uint32(H))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	if e != 1073741823 {
		goto Q
	}
	goto u
R:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	if 1073741821 < f {
		goto j
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = f + 3
	goto j
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	if f != 1073741823 {
		goto R
	}
	goto i
	goto i
}
func Fn10979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, G, aH, y, z, H, A, aI, aJ, i, aK, I, aL, J, q int32
	var K, aM, L, aN, B, N, aO, aP, aQ, O, P, Q, R, C, r, aR int32
	var j, aS, S, T, aT, aU, aV, U, V, s, W, X, Y, k, Z, t int32
	var g, aa, u, ab, aW, ac, ad, l, aX, aY, ae, af, ag, ah, ai, e int32
	var aj, c, D, E, ak, al, aZ, a0, a1, am, a2, a3, a4, n, a5, a6 int32
	var a7, a8, d, o, a9, ba, bb, bc, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, bd, ax, ay, v, F, az, h, f, aA, aB, w, aC, aD, x int32
	var aE, aF, p int32
	var be int64
	_, _ = aV, aX
	aG = m.G0
	b = aG - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	G = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	be = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	if l3 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 14847
	aS = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if -1 < l2 {
		goto x
	}
	S = j + 7219
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if -1 < l2 {
		goto z
	}
	T = j + 27635
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, j+124861, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Y = m.G1
	Fn10905(m, Y+14825, 30, Y+2645)
	a = m.M
	p = 0
c:
	m.G0 = b + 48
	return p
k:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[147])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[148])))
	if ab < 1 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aW != 12 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[148]))) = ad
	l = *(*int32)(unsafe.Add(a, uint32(ac+1057828+ad<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aX = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	e = l
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
C:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto D
	}
	D = e
	E = 35
m:
	ak = m.G1
	Fn10905(m, ak+14825, E, ak+2645)
	a = m.M
	ar = D
E:
	h = ar
	f = 0
d:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == 0 {
		p = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		p = f
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto c
b:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	t = Z
	g = k
	goto k
F:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	default:
		goto w
	}
j:
	A = 0
	aI = m.G1
	aJ = Fn10971(m, l3, l1+l2<<2, b+24, A, b+40, l2, y, aI+14847, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ < A {
		goto F
	}
	if i != 0 {
		q = i
		goto I
	}
	aK = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < I {
		goto J
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = I + 1
J:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	q = J
I:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K != 0 {
		t = K
		g = q
		goto k
	}
	aM = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < L {
		k = q
		goto b
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = L + 1
	k = q
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if 1073741823 < C {
		k = r
		goto b
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = C + 1
	k = r
	goto b
G:
	aQ = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if O < 1073741824 {
		goto L
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	k = P
	goto b
H:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
M:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	r = B
	goto o
L:
	Q = m.G5
	R = O + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	C = R
	r = Q
	goto o
x:
	S = j + 6745
	goto y
z:
	T = j + 125320
	goto A
p:
	if 1073741823 < F {
		h = e
		f = v
		goto d
	}
	az = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		h = e
		f = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = e
	f = v
	goto d
N:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto O
	}
	h = e
	f = d
	goto d
q:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aw
	F = bd
	goto p
r:
	av = m.G1
	Fn10905(m, av+14825, au, av+2645)
	a = m.M
	aw = 0
	goto q
s:
	if as == 0 {
		goto N
	}
	at = Fn10980(m, d, g)
	a = m.M
	if at != 0 {
		aw = at
		goto q
	}
	au = 49
	goto r
D:
	al = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[149])))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[150])))
	a1 = m.Env.PyDict_SetItem(m, c, aZ, a0)
	a = m.M
	if a1 < 0 {
		goto g
	}
	am = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[151])))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[150])))
	a4 = m.Env.PyDict_SetItem(m, c, a2, a3)
	a = m.M
	if a4 < 0 {
		goto g
	}
	n = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	d = Fn10901(m, n+931876, a5, e, a6, a7, a8)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	a9 = m.G18
	if g == a9 {
		goto t
	}
	ba = m.G17
	if g == ba {
		goto t
	}
	bb = m.G5
	if g != bb {
		goto P
	}
t:
	bc = m.G18
	as = base.B2i32(g == bc)
	goto s
l:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ae = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ae != 0 {
		e = ae
		goto B
	}
	af = 30
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		D = ag
		E = af
		goto m
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	D = ai
	E = af
	goto m
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aq = m.G1
	Fn10905(m, aq+14825, 35, aq+2645)
	a = m.M
	ar = e
	goto E
P:
	an = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= an {
		as = an
		goto s
	}
	au = 48
	goto r
O:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	v = d
	F = ay
	goto p
}
func Fn11001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aC, b, d, x, y, i, z, A, aD, v, w, B, C, D, aE int32
	var aF, g, E, F, G, H, I, J, K, L, p, N, c, O, aG, aH int32
	var j, P, Q, aI, R, aJ, S, aK, q, aL, aM, aN, T, U, aO, e int32
	var aP, aQ, aR, aS, aT, V, r, aU, W, f, aV, X, aW, Y, aX, aY int32
	var Z, aZ, a0, a1, aa, s, ab, ac, ad, ae, af, ag, ah, a2, h, ai int32
	var aj, ak, al, am, n, an, ao, ap, o, t, aq, ar, as, at, au, av int32
	var aw, u, a3, a4, a5, ax, ay, az, aA, aB, l int32
	var a6 int64
	_, _ = aN, a5
	k = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		l = k
		goto b
	}
	x = 1
	if x < l2 {
		goto t
	}
	y = x
u:
	i = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if i != 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		l = k
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		aw = k
		goto i
	}
	l = k
b:
	m.G0 = b + 80
	return l
a:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aB = m.G1
	Fn10905(m, aB+67712, 128, aB+2645)
	a = m.M
	l = k
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 67752
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+124861, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = aw
	goto b
v:
	aD = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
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
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
w:
	C = 1
	if l2 < C {
		goto y
	}
	D = C
z:
	aE = m.G1
	aF = Fn10971(m, l3, l1+l2<<2, b+64, d, b+60, D, v, aE+67752, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto A
	}
	if 0 < l2 {
		c = g
		goto e
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto B
	}
	F = l2
	G = E
C:
	if g == 0 {
		goto l
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto C
	}
	J = H
B:
	if uint32(l2+6) < 7 {
		c = g
		goto e
	}
	K = J + -1
D:
	if g == 0 {
		goto l
	}
	L = K + 8
	if L != 0 {
		K = L
		goto D
	}
	c = g
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483645), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto F
	}
	aI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[158])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if S == 0 {
		goto G
	}
	aK = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aK
H:
	if e == 0 {
		goto d
	}
	aP = m.G1
	aQ = m.G5
	aR = m.G15
	if j != aQ {
		goto I
	}
	af = 0
	ag = aR
	ah = aP + 62604
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, a2, ah)
	a = m.M
	h = af
c:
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
	if h == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	am = m.G1
	Fn10905(m, am+67712, 130, am+2645)
	a = m.M
	n = 0
f:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		o = n
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		o = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = n
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		l = o
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = o
		goto b
	}
	aw = o
	goto i
t:
	y = l2
	goto u
F:
	ap = m.G1
	Fn10905(m, ap+67712, 129, ap+2645)
	a = m.M
	o = 0
	goto g
G:
	aO = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aO
	goto H
A:
	if g == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 67752
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125320
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+124861, b)
	a = m.M
	goto a
m:
	if l2 < 1 {
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	c = p
	goto e
y:
	D = l2
	goto z
I:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = m.G16
	if aS != aT {
		goto M
	}
	V = m.Env.PyDict_Copy(m, j)
	a = m.M
	if V != 0 {
		f = V
		goto q
	}
	h = 0
	goto c
q:
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[159])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+64))
	if Y == 0 {
		goto N
	}
	aX = m.G1
	aY = m.Env.Py_EnterRecursiveCall(m, aX+12782)
	a = m.M
	if aY == 0 {
		goto O
	}
	h = f
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aU = m.G16
	W = Fn10902(m, aU, b+68, -2147483647, r)
	a = m.M
	if W == r {
		h = r
		goto c
	}
	f = W
	goto q
P:
	af = f
	ag = a0
	ah = aZ + 51519
	goto J
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		n = s
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = s
	goto f
N:
	aa = m.Env.PyObject_Call(m, e, X, f)
	a = m.M
	if aa != 0 {
		s = aa
		goto r
	}
	h = f
	goto c
O:
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, X, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Z != 0 {
		s = Z
		goto r
	}
	aZ = m.G1
	a0 = m.G20
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto P
	}
	h = f
	goto c
}
func Fn11378(m *base.Module) int32 {
	a := m.M
	var G, b, f, H, g, h, I, i, d, J, K, j, k, L, l, n int32
	var N, o, p, O, q, r, P, s, t, Q, u, v, R, w, x, S int32
	var y, z, T, A, B, U, C, e, V, D, c, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var E, F int32
	var bt, bu, bv, bw, bx int64
	G = m.G0
	b = G - 384
	m.G0 = b
	f = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[182]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[184]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))) = D
	if D == 0 {
		goto a
	}
	c = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	bv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bw
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	bx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(bx, int64(32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bs
	E = m.Env.PyTuple_FromArray(m, b, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277]))) = E
	if E != 0 {
		F = 0
		goto b
	}
a:
	F = -1
b:
	m.G0 = b + 384
	return F
}
func Fn11494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, at, b, C, j, D, t, E, u, au, av, v, aw, ax, ay, az int32
	var k, aA, aB, aC, w, aD, aE, aF, l, aG, aH, aI, f, g, h, d int32
	var F, G, H, n, x, aJ, aK, aL, I, J, aM, aN, c, K, L, y int32
	var N, z, aO, e, O, aP, aQ, o, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, A, aa, ab, ac, aR, aS, aT, ad, i, ae, af, ag, ah int32
	var ai, aj, ak, al, aU, aV, aW, aX, aY, p, am, an, q, ao, ap, r int32
	var aq, ar, as, s int32
	var aZ, a0 int64
	_, _, _, _ = az, aC, aI, aY
	B = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	C = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	if l3 == B {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 125320
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+124861, b+16)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	as = m.G1
	Fn11392(m, as+90167, 310, as+1743)
	a = m.M
	s = 0
f:
	m.G0 = b + 128
	return s
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f != 0 {
		goto u
	}
	ak = b + 96 | 4
v:
	al = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, al+109862, b+48)
	a = m.M
	goto b
r:
	w = 0
	aD = m.G1
	aE = Fn11476(m, l3, D, b+96, w, b+112, l2, j, aD+94045, w)
	a = m.M
	if aE < w {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 125320
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, l+124861, b+64)
	a = m.M
	goto b
h:
	if l2 != 1 {
		goto t
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 94045
	aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, v+109862, b)
	a = m.M
	goto b
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	u = 0
	au = m.G1
	av = Fn11476(m, l3, D, b+96, u, b+112, l2, j, au+94045, u)
	a = m.M
	if av < u {
		goto b
	}
	goto i
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g == 0 {
		ak = b + 96 | 8
		goto v
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	G = b + 100
	H = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[280])))
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[281])))
	if x != aJ {
		goto z
	}
	I = 24
A:
	J = *(*int32)(unsafe.Add(a, uint32(n+I)))
	if J == 0 {
		goto j
	}
	aM = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, G, -2147483646, 0)
	a = m.M
	c = aM
B:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto C
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aO = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[166])))
	if e == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
E:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[282])))
	o = m.Env.PyObject_VectorcallMethod(m, aQ, b+96, int32(-2147483647), e)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto p
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
p:
	if h == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		s = i
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		s = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = i
	goto f
a:
	ad = m.G1
	Fn11392(m, ad+90167, 311, ad+1743)
	a = m.M
	i = 0
	goto p
x:
	aR = m.G1
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+51400)
	a = m.M
	goto a
j:
	aN = m.Env.PyObject_VectorcallDict(m, n, G, int32(-2147483646), int32(0))
	a = m.M
	c = aN
	goto B
z:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	I = aL
	goto A
D:
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		ab = A
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa
F:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
