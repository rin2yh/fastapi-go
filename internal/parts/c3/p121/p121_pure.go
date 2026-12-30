//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p120"
	"unsafe"
)

func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aI, b, aJ, A, B, T, C, aK, aL, g, t, aM, aN, aO, u int32
	var U, d, aP, v, aQ, aR, aS, V, W, aT, aU, X, aV, c, Y, Z int32
	var aW, aX, h, aY, D, l, E, aa, F, ab, ac, ad, ae, n, af, G int32
	var H, I, aZ, a0, J, ag, ah, a1, ai, a2, a3, o, aj, w, p, ak int32
	var al, i, a4, a5, f, a6, am, a7, an, a8, a9, e, ao, ap, ba, bb int32
	var K, L, aq, ar, as, at, au, q, N, av, aw, r, ax, ay, O, j int32
	var az, aA, x, y, P, Q, R, aB, aC, aD, aE, aF, k, z, aG, aH int32
	var s int32
	var bc int64
	_, _ = aO, aS
	S = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aJ = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == S {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5676
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+99579, b)
	a = m.M
a:
	aC = m.G1
	Fn265(m, aC+5648, 314, aC+1573)
	a = m.M
	s = 0
b:
	m.G0 = b + 64
	return s
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = k
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		s = k
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		s = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = k
	goto b
k:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		k = aD
		goto e
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	k = aF
	goto e
v:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G12
	if aT != aU {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		c = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	c = d
l:
	Y = 316
	Z = 0
	if c == Z {
		O = Y
		goto f
	}
	aW = m.G5
	aX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	if c == aW {
		goto m
	}
	aY = m.G5
	if h == aY {
		goto m
	}
	D = 0
	if c == h {
		p = D
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l != E {
		goto x
	}
	n = int32(uint32(l) >> 3)
y:
	if n == 0 {
		p = D
		goto c
	}
	if n == 1 {
		goto z
	}
	af = n<<2 + 8
	G = c + af
	H = n
	I = h + af
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aZ - a0
	if uint32(H) < 2 {
		o = J
		goto n
	}
	ag = -4
	if J == 0 {
		G = G + ag
		H = H + -1
		I = I + ag
		goto A
	}
	o = J
n:
	if o == 0 {
		p = D
		goto c
	}
	if l&2 != 0 {
		goto B
	}
	aj = o
C:
	w = aj
g:
	p = base.B2i32(0 < w)
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p == 0 {
		goto k
	}
	i = 317
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[2])))
	f = Fn252(m, a5)
	a = m.M
	if f == 0 {
		O = i
		goto f
	}
	a6 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if an == 0 {
		goto D
	}
	a8 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	e = a8
E:
	if e != 0 {
		goto F
	}
	P = i
	Q = f
	R = 0
p:
	Fn235(m, R)
	a = m.M
	Fn235(m, Q)
	a = m.M
	aB = m.G1
	Fn265(m, aB+5648, P, aB+1573)
	a = m.M
	k = Z
	goto e
G:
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
	aP = m.G5
	if d != aP {
		goto v
	}
	goto k
i:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto h
j:
	C = 0
	aK = m.G1
	aL = Fn393(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aK+5676, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < C {
		goto G
	}
	if l2 != 0 {
		d = g
		goto h
	}
	if g != 0 {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 5676
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+99579, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
w:
	aV = m.Env.PyNumber_Long(m, d)
	a = m.M
	c = aV
	goto l
d:
	P = x
	Q = 0
	R = y
	goto p
J:
	j = 0
	Fn300(m, r, j, j, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		x = i
		y = j
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		x = i
		y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x = i
	y = j
	goto d
f:
	x = O
	y = 0
	goto d
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = a2 - a3
	goto n
m:
	ah = 0
	a1 = m.Env.PyObject_RichCompare(m, c, h, int32(4))
	a = m.M
	ai = Fn415(m, a1)
	a = m.M
	if ai < ah {
		P = Y
		Q = ah
		R = c
		goto p
	}
	p = ai
	goto c
x:
	aa = 3
	F = l & aa
	ab = E & aa
	if !(uint32(F) <= uint32(ab)) {
		w = -1
		goto g
	}
	if !(uint32(ab) <= uint32(F)) {
		w = 1
		goto g
	}
	ac = 3
	ad = int32(uint32(l) >> (uint(ac) % 32))
	ae = (ad - int32(uint32(E)>>(uint(ac)%32))) * (1 - F)
	if ae != 0 {
		w = ae
		goto g
	}
	n = ad
	goto y
B:
	aj = 0 - o
	goto C
D:
	a9 = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	e = a9
	goto E
F:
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
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G23
	if ba == bb {
		goto K
	}
	au = b + 60
	q = e
	N = 0
	av = -2147483648
L:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	r = Fn261(m, q, au, av, aw)
	a = m.M
	Fn235(m, N)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r != 0 {
		goto J
	}
	O = i
	goto f
K:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
M:
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
N:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = b + 56
	q = K
	N = L
	av = 1
	goto L
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, I, ax, n, J, w, K, x, L, y, ay, az, z, N, A int32
	var O, o, aA, aB, aC, B, aD, aE, P, C, D, Q, aF, R, S, E int32
	var f, g, aG, aH, aI, aJ, T, U, aK, aL, F, aM, i, V, W, aN int32
	var aO, aP, X, c, aQ, aR, G, H, Y, Z, aa, ab, h, ac, j, ad int32
	var ae, d, af, ag, ah, ai, aj, p, q, ak, al, am, e, r, an, ao int32
	var s, ap, aq, k, t, aS, aT, aU, u, ar, as, v, at, au, av, l int32
	var aV int64
	_, _ = aC, aU
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aV = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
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
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto l
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+99579, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	av = m.G1
	Fn265(m, av+49476, 596, av+1573)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+99579, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto b
u:
	k = f + 3
	goto b
f:
	U = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, F, aM)
	a = m.M
	if i == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		c = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	c = i
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G23
	if aQ == aR {
		goto w
	}
	h = 0
	ac = b + 60
	j = c
	ad = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ae = 0
	d = Fn261(m, j, ac, ad, ae)
	a = m.M
	if h == ae {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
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
	if d == 0 {
		goto a
	}
	aj = 0
	p = Fn382(m, d, 1, aj)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == aj {
		goto y
	}
	if 1073741823 < q {
		e = p
		goto i
	}
	ak = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		e = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = e
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		l = e
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		l = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto e
o:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
A:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF == 0 {
		k = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto A
	}
	E = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
B:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG == 0 {
		k = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aH != 0 {
		goto C
	}
	k = f + 1
	goto b
q:
	B = 0
	aD = m.G1
	aE = Fn393(m, l3, J, b+56, B, b+72, l2, n, aD+49986, B)
	a = m.M
	if aE < B {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto s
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
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ay = m.G1
	az = Fn393(m, l3, J, b+56, y, b+72, l2, n, ay+49986, y)
	a = m.M
	if az < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
C:
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aJ == 0 {
		goto u
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto B
	}
	goto f
a:
	am = m.G1
	Fn265(m, am+49476, 598, am+1573)
	a = m.M
	e = 0
	goto i
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto H
	}
	aN = m.G18
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, W, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn268(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto m
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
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
	h = H
	ac = b + 56
	j = G
	ad = 2
	goto x
y:
	if 1073741823 < q {
		goto a
	}
	al = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ap, b, aq, y, z, G, ar, as, h, q, at, au, av, r, H int32
	var g, aw, I, ax, J, ay, s, az, aA, aB, K, L, aC, c, j, A int32
	var aD, N, O, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, t, P int32
	var aP, u, B, Q, e, aQ, R, aR, S, aS, aT, d, C, aU, T, U int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, v, a6, D, w, V int32
	var f, a7, a8, W, a9, ba, E, X, Y, Z, aa, i, ab, ac, ad, ae int32
	var af, ag, bb, bc, ah, ai, aj, ak, k, l, n, al, o, x, am, an int32
	var ao, p int32
	var bd int64
	_, _ = av, aB
	F = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aq = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 55494
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+99579, b)
	a = m.M
a:
	ao = m.G1
	Fn589(m, ao+55475, 428, ao+2522)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if c == j {
		k = j
		l = j
		n = j
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = m.G14
	if A != aD {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N <= 1073741823 {
		goto t
	}
	e = c
d:
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto u
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, R)
	a = m.M
	d = aS
v:
	if d != 0 {
		goto w
	}
	ab = 0
x:
	k = e
	l = 0
	n = ab
c:
	Fn557(m, l)
	a = m.M
	Fn557(m, k)
	a = m.M
	Fn557(m, n)
	a = m.M
	al = m.G1
	Fn589(m, al+55475, 429, al+2522)
	a = m.M
	o = j
y:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = o
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		p = o
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	if an != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	goto b
z:
	aC = m.Env.PyObject_GetAttr(m, g, I)
	a = m.M
	c = aC
	goto i
A:
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	aw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[9])))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if J == 0 {
		goto z
	}
	ay = m.T0[J].(func(*base.Module, int32, int32) int32)(m, g, I)
	a = m.M
	c = ay
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	g = r
	goto e
h:
	ar = m.G1
	as = Fn729(m, l3, l1+l2<<2, b+64, b+60, l2, y, ar+55494)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as < 0 {
		goto A
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 55494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+99579, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
j:
	if 1073741823 < B {
		e = u
		goto d
	}
	Q = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		e = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto d
s:
	aE = m.G12
	if A != aE {
		goto D
	}
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+44))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aH
k:
	if t != 0 {
		goto E
	}
	P = 0
	k = P
	l = c
	n = P
	goto c
t:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = c
	B = O
	goto j
D:
	aI = m.G34
	if A == aI {
		aJ = m.G34
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
		aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aL
		goto k
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[10])))
	aO = m.Env.PyObject_Format(m, c, aN)
	a = m.M
	t = aO
	goto k
E:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	B = aP
	goto j
u:
	aT = m.Env.PyObject_GetAttr(m, g, R)
	a = m.M
	d = aT
	goto v
F:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ag = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	ah = m.Env.PyUnicode_Replace(m, i, bb, bc, int32(-1))
	a = m.M
	if ah != 0 {
		goto G
	}
	ai = 0
	k = ai
	l = i
	n = ai
	goto c
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G14
	if C != aU {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto I
	}
	f = d
f:
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 2
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = 25
	Z = 31
	aa = 7
	i = Fn756(m, b+64, 3, a9+ba+E, X<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(E)%32))&aa|(W<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(W)>>(uint(E)%32))&aa))
	a = m.M
	if i != 0 {
		goto F
	}
	ab = f
	goto x
n:
	if 1073741823 < D {
		f = w
		goto f
	}
	V = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto f
H:
	aV = m.G12
	if C != aV {
		goto J
	}
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = aY
o:
	if v != 0 {
		goto K
	}
	k = e
	l = d
	n = 0
	goto c
I:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	D = U
	w = d
	goto n
J:
	aZ = m.G34
	if C == aZ {
		a0 = m.G34
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
		a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a2
		goto o
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[10])))
	a5 = m.Env.PyObject_Format(m, d, a4)
	a = m.M
	v = a5
	goto o
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	D = a6
	w = v
	goto n
G:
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
	o = ah
	goto y
}
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, D, av, n, E, w, F, x, G, aw, ax, y, H, z, I int32
	var o, ay, az, aA, aB, aC, J, A, B, K, aD, L, N, C, g, h int32
	var aE, aF, aG, aH, O, c, P, Q, aI, aJ, d, R, S, aK, aL, aM int32
	var aN, T, U, V, W, aO, aP, e, aQ, X, aR, Y, aS, aT, i, Z int32
	var aa, ab, ac, ad, ae, af, p, q, ag, ah, ai, aj, f, ak, j, r int32
	var al, am, s, an, ao, k, t, aU, aV, aW, u, ap, aq, v, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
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
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 13255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+99579, b)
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
	Fn942(m, at+13219, 1018, at+1742)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+99579, b+32)
	a = m.M
	goto c
v:
	k = g + 2
	goto b
w:
	k = g + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d != 0 {
		goto y
	}
	f = 1020
a:
	ak = m.G1
	Fn942(m, ak+13219, f, ak+1742)
	a = m.M
	j = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto e
m:
	J = (2 - l2) & 3
	if J == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	K = J
A:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 0 {
		k = A
		goto b
	}
	L = A + 1
	N = K + -1
	if N != 0 {
		A = L
		B = B + 4
		K = N
		goto A
	}
	C = L
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 72 + C<<2
B:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 0 {
		k = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aF != 0 {
		goto C
	}
	k = g + 1
	goto b
s:
	aB = m.G1
	aC = Fn1153(m, l3, E, b+56, b+72, l2, n, aB+13255)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aw = m.G1
	ax = Fn1153(m, l3, E, b+56, b+72, l2, n, aw+13255)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
C:
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aH == 0 {
		goto w
	}
	O = g + 4
	if O != 2 {
		g = O
		h = h + 16
		goto B
	}
	goto f
y:
	aK = m.G9
	if d == aK {
		goto n
	}
	aL = m.G10
	if d == aL {
		goto n
	}
	aM = m.G5
	if d != aM {
		goto H
	}
n:
	aN = m.G9
	U = base.B2i32(d == aN)
I:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if U != 0 {
		goto J
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	e = Fn929(m, aP)
	a = m.M
	if e != 0 {
		goto K
	}
	f = 1021
	goto a
p:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = aj
	goto a
q:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		f = q
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		f = q
		goto a
	}
	ai = p
	aj = q
	goto p
H:
	T = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= T {
		U = T
		goto I
	}
	p = d
	q = 1020
	goto q
J:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		j = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	j = c
	goto l
K:
	aQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if Y == 0 {
		goto L
	}
	aS = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	i = aS
M:
	if i != 0 {
		goto N
	}
	p = e
	q = 1021
	goto q
L:
	aT = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	i = aT
	goto M
N:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ab = 0
	Fn983(m, i, ab, ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(ac <= 1073741823) {
		f = 1021
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	ae = 1021
	if ad != 0 {
		f = ae
		goto a
	}
	ai = i
	aj = ae
	goto p
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, b, aw, v, w, F, ax, ay, f, r, az, aA, aB, s, G int32
	var g, H, aC, x, aD, j, I, t, aE, aF, aG, J, K, L, N, aH int32
	var aI, aJ, y, aK, z, k, O, P, Q, R, S, T, aL, A, aM, l int32
	var U, V, aN, aO, aP, W, c, aQ, aR, B, C, X, Y, Z, aa, h int32
	var n, ab, ac, d, ad, ae, af, ag, ah, aS, D, aT, o, ai, aj, aU int32
	var aV, aW, ak, i, al, am, an, ao, aX, aY, p, ap, aq, ar, as, e int32
	var u, at, au, q int32
	var aZ int64
	_, _ = aB, aG
	E = 0
	av = m.G0
	b = av - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aw = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == E {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 53637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+99579, b)
	a = m.M
b:
	S = m.G1
	Fn1341(m, S+53618, 432, S+2240)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		q = e
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		q = e
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = e
	goto d
a:
	as = m.G1
	Fn1341(m, as+53618, 433, as+2240)
	a = m.M
	e = 0
	goto c
e:
	T = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aL, A, aM)
	a = m.M
	if l == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		c = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	c = l
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G23
	if aQ == aR {
		goto w
	}
	h = 0
	n = c
	ab = b + 60
	ac = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	d = Fn1347(m, n, ab, ac)
	a = m.M
	if h == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if d == 0 {
		goto a
	}
	ah = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aS, D, aT)
	a = m.M
	if o == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		i = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
	i = o
m:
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
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	aX = m.G10
	aY = m.G9
	if d == i {
		goto z
	}
	p = aX
A:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		e = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	e = p
	goto c
g:
	P = m.G9
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		e = P
		goto c
	}
	R = m.G9
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	e = R
	goto c
p:
	if 1073741823 < z {
		goto q
	}
	O = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	if g != k {
		goto e
	}
	goto g
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto C
	}
	aH = m.G18
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, N, aI)
	a = m.M
	if aJ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	y = Fn1353(m, x)
	a = m.M
	if y == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aK
	k = y
	goto p
D:
	L = I + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	z = L
	k = j
	goto p
E:
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	H = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aC, x, aD)
	a = m.M
	if j == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I < 1073741824 {
		goto D
	}
	if g == j {
		goto g
	}
	goto e
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	g = s
	goto h
j:
	ax = m.G1
	ay = Fn1439(m, l3, l1+l2<<2, b+56, b+52, l2, v, ax+53637)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay < 0 {
		goto E
	}
	if l2 != 0 {
		g = f
		goto h
	}
	if f != 0 {
		g = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 53637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+99579, b+32)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
q:
	if g != k {
		goto e
	}
	goto g
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto H
	}
	aN = m.G18
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	W = Fn1353(m, A)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto k
w:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
I:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
J:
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
	h = C
	n = B
	ab = b + 56
	ac = 2
	goto x
s:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
y:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto K
	}
	aU = m.G18
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, aj, aV)
	a = m.M
	if aW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ak = Fn1353(m, D)
	a = m.M
	if ak == 0 {
		goto s
	}
	i = ak
	goto m
z:
	p = aY
	goto A
}
func Fn1484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, al, b, am, x, y, C, an, ao, j, s, ap, aq, ar, t, D int32
	var e, E, as, at, g, au, av, d, n, F, G, H, aw, ax, u, ay int32
	var az, aA, I, J, o, p, K, L, z, A, N, O, v, h, k, w int32
	var aB, c, P, Q, R, S, aC, aD, aE, aF, T, U, l, V, aG, aH int32
	var W, aI, aJ, q, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag, ah int32
	var i, ai, aj, ak, r int32
	var aK int64
	_, _ = ar, aA
	B = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	am = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == B {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 56359
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 100125
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+99579, b)
	a = m.M
b:
	ak = m.G1
	Fn1341(m, ak+56340, 457, ak+2240)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if e == 0 {
		r = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		r = i
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto d
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto a
l:
	af = m.G1
	Fn1341(m, af+56340, 464, af+2240)
	a = m.M
	goto k
u:
	ae = m.G1
	Fn1341(m, ae+56340, 462, ae+2240)
	a = m.M
	i = 0
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ad = m.G1
	Fn1341(m, ad+56340, 464, ad+2240)
	a = m.M
	goto k
w:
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
	aa = m.G1
	Fn1341(m, aa+56340, 462, aa+2240)
	a = m.M
	i = 0
	goto c
e:
	aB = m.G32
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn1347(m, k, v, w)
	a = m.M
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	aC = m.G9
	if c == aC {
		goto p
	}
	aD = m.G10
	if c == aD {
		goto p
	}
	aE = m.G5
	if c != aE {
		goto x
	}
p:
	aF = m.G9
	U = base.B2i32(c == aF)
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto z
	}
	if 1073741823 < l {
		goto q
	}
	V = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	W = m.Env.PyObject_HasAttrWithError(m, e, aH)
	a = m.M
	if W == -1 {
		goto l
	}
	aI = m.G10
	aJ = m.G9
	if W != 0 {
		goto A
	}
	q = aI
B:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	f = q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
E:
	z = 3
	A = b + 64
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = A
	h = p
	k = o
	w = z
	goto e
F:
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	g = Fn1337(m, at, b+64, 1)
	a = m.M
	if g == 0 {
		goto u
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	d = Fn1338(m, g, av)
	a = m.M
	if d == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto r
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G23
	if aw == ax {
		goto C
	}
	v = b + 68
	h = 0
	k = d
	w = -2147483646
	goto e
i:
	if l2 != 1 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		e = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	e = t
	goto f
j:
	an = m.G1
	ao = Fn1439(m, l3, l1+l2<<2, b+64, b+60, l2, x, an+56359)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto F
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 56359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, s+99579, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto v
	}
	U = T
	goto y
z:
	if 1073741823 < l {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
A:
	q = aJ
	goto B
}
func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, al, b, am, x, y, C, an, ao, j, s, ap, aq, ar, t, D int32
	var e, E, as, at, g, au, av, d, n, F, G, H, aw, ax, u, ay int32
	var az, aA, I, J, o, p, K, L, z, A, N, O, v, h, k, w int32
	var aB, c, P, Q, R, S, aC, aD, aE, aF, T, U, l, V, aG, aH int32
	var W, aI, aJ, q, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag, ah int32
	var i, ai, aj, ak, r int32
	var aK int64
	_, _ = ar, aA
	B = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	am = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == B {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 9754
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 100125
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+99579, b)
	a = m.M
b:
	ak = m.G1
	Fn1341(m, ak+9735, 467, ak+2240)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if e == 0 {
		r = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		r = i
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto d
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto a
l:
	af = m.G1
	Fn1341(m, af+9735, 474, af+2240)
	a = m.M
	goto k
u:
	ae = m.G1
	Fn1341(m, ae+9735, 472, ae+2240)
	a = m.M
	i = 0
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ad = m.G1
	Fn1341(m, ad+9735, 474, ad+2240)
	a = m.M
	goto k
w:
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
	aa = m.G1
	Fn1341(m, aa+9735, 472, aa+2240)
	a = m.M
	i = 0
	goto c
e:
	aB = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn1347(m, k, v, w)
	a = m.M
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	aC = m.G9
	if c == aC {
		goto p
	}
	aD = m.G10
	if c == aD {
		goto p
	}
	aE = m.G5
	if c != aE {
		goto x
	}
p:
	aF = m.G9
	U = base.B2i32(c == aF)
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto z
	}
	if 1073741823 < l {
		goto q
	}
	V = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[26])))
	W = m.Env.PyObject_HasAttrWithError(m, e, aH)
	a = m.M
	if W == -1 {
		goto l
	}
	aI = m.G10
	aJ = m.G9
	if W != 0 {
		goto A
	}
	q = aI
B:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	f = q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
E:
	z = 3
	A = b + 64
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = A
	h = p
	k = o
	w = z
	goto e
F:
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	g = Fn1337(m, at, b+64, 1)
	a = m.M
	if g == 0 {
		goto u
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	d = Fn1338(m, g, av)
	a = m.M
	if d == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto r
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G23
	if aw == ax {
		goto C
	}
	v = b + 68
	h = 0
	k = d
	w = -2147483646
	goto e
i:
	if l2 != 1 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		e = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	e = t
	goto f
j:
	an = m.G1
	ao = Fn1439(m, l3, l1+l2<<2, b+64, b+60, l2, x, an+9754)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto F
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9754
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, s+99579, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto v
	}
	U = T
	goto y
z:
	if 1073741823 < l {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
A:
	q = aJ
	goto B
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, J, aw, p, K, x, L, y, N, z, ax, ay, A, O, B int32
	var P, q, az, aA, aB, C, aC, aD, Q, D, E, R, aE, S, T, F int32
	var i, j, aF, aG, aH, aI, U, k, l, d, aJ, G, e, aK, V, H int32
	var W, I, X, aL, r, f, g, Y, aM, aN, h, Z, aa, s, ab, ac int32
	var ad, ae, af, ag, aO, aP, aQ, t, ah, ai, aj, aR, ak, aS, aT, al int32
	var c, am, an, ao, ap, n, u, aU, aV, aW, v, aq, ar, w, as, at int32
	var au, o int32
	var aX int64
	_, _ = aB, aW
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto m
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+99579, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	au = m.G1
	Fn1535(m, au+60220, 174, au+1545)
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
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+99579, b+32)
	a = m.M
	goto c
r:
	n = i + 2
	goto a
s:
	n = i + 3
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+92))
	G = aJ
t:
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	if e == 0 {
		goto u
	}
	aK = m.G5
	if e != aK {
		goto v
	}
u:
	V = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if V != 0 {
		G = V
		goto t
	}
	H = 0
	r = H
	f = H
	g = H
w:
	Y = m.Env.PyObject_IsInstance(m, l, k)
	a = m.M
	if Y == -1 {
		goto x
	}
	aM = m.G10
	aN = m.G9
	if Y != 0 {
		goto y
	}
	h = aM
z:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+92))
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	if s == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	if f == 0 {
		goto i
	}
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
	if g == 0 {
		c = h
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		c = h
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		c = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
b:
	if l == 0 {
		goto j
	}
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
	if k == 0 {
		o = c
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		o = c
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		o = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = c
	goto e
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto B
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
C:
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if aE == 0 {
		n = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto C
	}
	F = S
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
D:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if aF == 0 {
		n = i
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aG != 0 {
		goto E
	}
	n = i + 1
	goto a
o:
	C = 0
	aC = m.G1
	aD = Fn1673(m, l3, K, b+56, C, b+72, l2, p, aC+60238, C)
	a = m.M
	if aD < C {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	ax = m.G1
	ay = Fn1673(m, l3, K, b+56, z, b+72, l2, p, ax+60238, z)
	a = m.M
	if ay < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
E:
	aH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aH == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aI == 0 {
		goto s
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto D
	}
	goto f
v:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
J:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
K:
	aL = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	r = e
	f = I
	g = aL
	goto w
x:
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn1675(m, d, aP)
	a = m.M
	if aQ == 0 {
		goto L
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ah
	if t == ah {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aR = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ak {
		goto M
	}
	aS = m.G10
	*(*int32)(unsafe.Add(a, uint32(aS))) = ak + 1
M:
	Fn1679(m, d, f, r, g)
	a = m.M
	aT = m.G10
	c = aT
	goto b
y:
	h = aN
	goto z
L:
	Fn1679(m, d, f, r, g)
	a = m.M
	al = m.G1
	Fn1535(m, al+60220, 176, al+1545)
	a = m.M
	c = 0
	goto b
}
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ay, b, az, v, w, H, aA, aB, h, p, aC, aD, aE, q, I int32
	var e, aF, aG, J, aH, x, aI, k, K, r, aJ, aK, aL, L, N, O int32
	var aM, aN, aO, P, Q, g, R, s, S, T, U, V, aP, y, aQ, l int32
	var W, X, aR, aS, aT, Y, Z, aa, d, aU, ab, aV, ac, aW, aX, f int32
	var t, ad, aY, aZ, z, A, ae, af, ag, ah, n, i, ai, aj, ak, o int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, B, C, c, aw, D int32
	var a0, u, E, F, ax, j int32
	var a1 int64
	_, _ = aE, aL
	G = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	az = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == G {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 27136
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 100125
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+99579, b)
	a = m.M
b:
	Q = m.G1
	Fn1806(m, Q+27113, 75, Q+1136)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
k:
	if 1073741823 < E {
		j = u
		goto c
	}
	ax = E + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	j = u
	goto c
a:
	aw = m.G1
	Fn1806(m, aw+27113, c, aw+1136)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D != 0 {
		goto u
	}
	j = 0
	goto c
d:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = B
	goto a
e:
	aU = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ac == 0 {
		goto v
	}
	aW = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	f = aW
w:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto x
	}
	if 1073741823 < t {
		goto l
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = m.G23
	if aY == aZ {
		goto y
	}
	n = f
	i = 0
	ai = b + 60
	aj = -2147483648
z:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn1802(m, n, ai, aj)
	a = m.M
	if i == ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	ap = 78
	if o == 0 {
		c = ap
		goto a
	}
	aq = 0
	Fn1843(m, o, aq, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = ap
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	at = 78
	if as == 0 {
		B = at
		C = o
		goto d
	}
	c = at
	goto a
A:
	if s <= 1073741823 {
		goto B
	}
	c = 76
	goto a
n:
	V = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[30])))
	y = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[31])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if l == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		d = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	d = l
	goto e
g:
	R = m.Env.PyObject_IsInstance(m, e, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == -1 {
		goto A
	}
	if 1073741823 < s {
		goto o
	}
	S = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if R != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		j = e
		goto c
	}
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	u = e
	E = U
	F = e
	goto k
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto p
	}
	aM = m.G18
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, O, aN)
	a = m.M
	if aO != 0 {
		goto E
	}
	c = 76
	goto a
F:
	if h == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&16 == 0 {
		goto n
	}
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[30])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aH, x, aI)
	a = m.M
	if k == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		g = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	g = k
	goto g
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto h
j:
	aA = m.G1
	aB = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, v, aA+27136)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto F
	}
	if l2 != 0 {
		e = h
		goto h
	}
	if h != 0 {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 27136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 100125
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+99579, b+32)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
p:
	P = Fn1809(m, x)
	a = m.M
	if P != 0 {
		g = P
		goto g
	}
	c = 76
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	aR = m.G18
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, X, aS)
	a = m.M
	if aT != 0 {
		goto I
	}
	c = 78
	goto a
q:
	Y = Fn1809(m, y)
	a = m.M
	if Y != 0 {
		d = Y
		goto e
	}
	c = 78
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
B:
	Z = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	aa = 76
	if Z == 0 {
		B = aa
		C = g
		goto d
	}
	c = aa
	goto a
v:
	aX = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	f = aX
	goto w
x:
	if t <= 1073741823 {
		goto J
	}
	c = 78
	goto a
y:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
K:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
L:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = z
	i = A
	ai = b + 56
	aj = 1
	goto z
J:
	au = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 78
	if au != 0 {
		c = av
		goto a
	}
	B = av
	C = d
	goto d
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	u = 0
	E = a0
	F = D
	goto k
}
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, E, aC, t, u, F, v, G, w, aD, aE, g, aF, H, aG int32
	var I, n, J, aH, K, aI, o, L, x, h, N, aJ, O, aK, P, y int32
	var aL, Q, aM, i, aN, R, S, aO, aP, aQ, T, U, p, V, W, X int32
	var q, Y, z, A, Z, aR, B, aS, j, aa, ab, aT, aU, aV, ac, d int32
	var aW, aX, C, D, ad, ae, af, ag, c, e, ah, ai, aj, aY, f, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, k, r, ax, ay int32
	var s, az, aA, l int32
	var aZ int64
	_, _ = aN, aQ
	aB = m.G0
	b = aB - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= -1 {
		goto b
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 69718
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 20997
	aN = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto u
	}
	R = i + 4790
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 0 {
		goto w
	}
	S = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, i+99579, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	X = m.G1
	Fn2362(m, X+69692, 503, X+2486)
	a = m.M
	l = 0
c:
	m.G0 = b + 48
	return l
f:
	Z = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	B = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[37])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if j == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G23
	if aW == aX {
		goto z
	}
	c = 0
	e = d
	ah = b + 32 | 4
	ai = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[39])))
	if f == 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
C:
	al = m.Env.PyObject_Vectorcall(m, e, ah, ai, f)
	a = m.M
	if c == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if al == 0 {
		goto a
	}
	k = al
D:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		l = k
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		l = k
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto c
d:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	z = Y
	A = q
	goto f
E:
	if g == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto F
	case 1:
		x = 0
		goto p
	case 2:
		goto G
	default:
		goto t
	}
k:
	w = 0
	aD = m.G1
	aE = Fn2467(m, l3, l1+l2<<2, b+32, w, b+24, l2, t, aD+69718, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE < w {
		goto E
	}
	if g != 0 {
		n = g
		goto H
	}
	aF = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < H {
		goto I
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = H + 1
I:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	n = I
H:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J != 0 {
		z = J
		A = n
		goto f
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		q = n
		goto d
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
	q = n
	goto d
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	goto k
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	goto l
q:
	aL = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Q {
		q = y
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q + 1
	q = y
	goto d
F:
	aJ = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < O {
		goto L
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = O + 1
L:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	y = P
	goto q
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if x != 0 {
		z = x
		A = h
		goto f
	}
	y = h
	goto q
G:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	x = o
	goto p
u:
	R = i + 5543
	goto v
w:
	S = 0
	goto x
a:
	aw = m.G1
	Fn2362(m, aw+69692, 512, aw+2486)
	a = m.M
	k = 0
	goto D
y:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto O
	}
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ab, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ac = Fn2378(m, B)
	a = m.M
	if ac == 0 {
		goto a
	}
	d = ac
	goto m
z:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	c = D
	e = C
	ah = b + 32
	ai = 1
	goto A
B:
	if c == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, u, l, aC, aD, g, aE, F, aF, G, v, H, aG int32
	var I, aH, J, w, K, aI, L, aJ, N, aK, h, aL, O, aM, P, aN int32
	var n, o, aO, aP, aQ, Q, R, p, S, T, q, U, V, W, x, y int32
	var z, X, aR, A, aS, i, Y, Z, aT, aU, aV, aa, d, aW, aX, B int32
	var C, ab, ac, ad, ae, e, c, af, ag, ah, aY, f, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, j, r, av, aw, s, ax, ay int32
	var t, az, aA, k int32
	var aZ, a0 int64
	_ = aQ
	D = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	E = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	if l3 == D {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	l = 0
	aC = m.G1
	aD = Fn2467(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+66528, l)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD < l {
		goto r
	}
	if g != 0 {
		v = g
		goto s
	}
	aE = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < F {
		goto t
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = F + 1
t:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	v = G
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		w = H
		goto u
	}
	aG = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < I {
		goto v
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	w = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 0 {
		x = v
		y = K
		z = w
		goto l
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto w
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	x = v
	y = N
	z = w
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G23
	if aW == aX {
		goto y
	}
	e = d
	c = 0
	af = b + 48 | 4
	ag = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	if f == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
B:
	aj = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	j = aj
C:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		k = j
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		k = j
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
c:
	m.G0 = b + 80
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	W = m.G1
	Fn2362(m, W+66502, 558, W+2486)
	a = m.M
	k = 0
	goto c
r:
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
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66528
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+99579, b)
	a = m.M
	goto a
j:
	if l2 != 0 {
		goto k
	}
	aK = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if h < 1073741824 {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
E:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
p:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	x = n
	y = n
	z = n
	goto l
F:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if 1073741821 < h {
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = h + 3
	goto p
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if h != 1073741823 {
		goto F
	}
	goto E
b:
	au = m.G1
	Fn2362(m, au+66502, 577, au+2486)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2378(m, A)
	a = m.M
	if aa == 0 {
		goto b
	}
	d = aa
	goto m
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	e = B
	c = C
	af = b + 48
	ag = 1
	goto z
A:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn2504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, u, l, aC, aD, g, aE, F, aF, G, v, H, aG int32
	var I, aH, J, w, K, aI, L, aJ, N, aK, h, aL, O, aM, P, aN int32
	var n, o, aO, aP, aQ, Q, R, p, S, T, q, U, V, W, x, y int32
	var z, X, aR, A, aS, i, Y, Z, aT, aU, aV, aa, d, aW, aX, B int32
	var C, ab, ac, ad, ae, e, c, af, ag, ah, aY, f, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, j, r, av, aw, s, ax, ay int32
	var t, az, aA, k int32
	var aZ, a0 int64
	_ = aQ
	D = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	E = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	if l3 == D {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	l = 0
	aC = m.G1
	aD = Fn2467(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+69215, l)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD < l {
		goto r
	}
	if g != 0 {
		v = g
		goto s
	}
	aE = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < F {
		goto t
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = F + 1
t:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	v = G
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		w = H
		goto u
	}
	aG = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < I {
		goto v
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	w = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 0 {
		x = v
		y = K
		z = w
		goto l
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto w
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	x = v
	y = N
	z = w
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G23
	if aW == aX {
		goto y
	}
	e = d
	c = 0
	af = b + 48 | 4
	ag = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	if f == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
B:
	aj = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	j = aj
C:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		k = j
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		k = j
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
c:
	m.G0 = b + 80
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	W = m.G1
	Fn2362(m, W+69189, 587, W+2486)
	a = m.M
	k = 0
	goto c
r:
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
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+99579, b)
	a = m.M
	goto a
j:
	if l2 != 0 {
		goto k
	}
	aK = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if h < 1073741824 {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
E:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
p:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	x = n
	y = n
	z = n
	goto l
F:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if 1073741821 < h {
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = h + 3
	goto p
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if h != 1073741823 {
		goto F
	}
	goto E
b:
	au = m.G1
	Fn2362(m, au+69189, 606, au+2486)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2378(m, A)
	a = m.M
	if aa == 0 {
		goto b
	}
	d = aa
	goto m
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	e = B
	c = C
	af = b + 48
	ag = 1
	goto z
A:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, E, aC, t, u, F, v, G, w, aD, aE, g, aF, H, aG int32
	var I, n, J, aH, K, aI, o, L, x, h, N, aJ, O, aK, P, y int32
	var aL, Q, aM, i, aN, R, S, aO, aP, aQ, T, U, p, V, W, X int32
	var q, Y, z, A, Z, aR, B, aS, j, aa, ab, aT, aU, aV, ac, d int32
	var aW, aX, C, D, ad, ae, af, ag, c, e, ah, ai, aj, aY, f, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, k, r, ax, ay int32
	var s, az, aA, l int32
	var aZ int64
	_, _ = aN, aQ
	aB = m.G0
	b = aB - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= -1 {
		goto b
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 67405
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 20997
	aN = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto u
	}
	R = i + 4790
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 0 {
		goto w
	}
	S = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, i+99579, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	X = m.G1
	Fn2362(m, X+67379, 1536, X+2486)
	a = m.M
	l = 0
c:
	m.G0 = b + 48
	return l
f:
	Z = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	B = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[37])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if j == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G23
	if aW == aX {
		goto z
	}
	c = 0
	e = d
	ah = b + 32 | 4
	ai = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[48])))
	if f == 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
C:
	al = m.Env.PyObject_Vectorcall(m, e, ah, ai, f)
	a = m.M
	if c == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if al == 0 {
		goto a
	}
	k = al
D:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		l = k
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		l = k
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto c
d:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	z = Y
	A = q
	goto f
E:
	if g == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto F
	case 1:
		x = 0
		goto p
	case 2:
		goto G
	default:
		goto t
	}
k:
	w = 0
	aD = m.G1
	aE = Fn2467(m, l3, l1+l2<<2, b+32, w, b+24, l2, t, aD+67405, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE < w {
		goto E
	}
	if g != 0 {
		n = g
		goto H
	}
	aF = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < H {
		goto I
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = H + 1
I:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	n = I
H:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J != 0 {
		z = J
		A = n
		goto f
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		q = n
		goto d
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
	q = n
	goto d
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	goto k
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	goto l
q:
	aL = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Q {
		q = y
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q + 1
	q = y
	goto d
F:
	aJ = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < O {
		goto L
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = O + 1
L:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	y = P
	goto q
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if x != 0 {
		z = x
		A = h
		goto f
	}
	y = h
	goto q
G:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	x = o
	goto p
u:
	R = i + 5543
	goto v
w:
	S = 0
	goto x
a:
	aw = m.G1
	Fn2362(m, aw+67379, 1542, aw+2486)
	a = m.M
	k = 0
	goto D
y:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto O
	}
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ab, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ac = Fn2378(m, B)
	a = m.M
	if ac == 0 {
		goto a
	}
	d = ac
	goto m
z:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	c = D
	e = C
	ah = b + 32
	ai = 1
	goto A
B:
	if c == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, u, l, aC, aD, g, aE, F, aF, G, v, H, aG int32
	var I, aH, J, w, K, aI, L, aJ, N, aK, h, aL, O, aM, P, aN int32
	var n, o, aO, aP, aQ, Q, R, p, S, T, q, U, V, W, x, y int32
	var z, X, aR, A, aS, i, Y, Z, aT, aU, aV, aa, d, aW, aX, B int32
	var C, ab, ac, ad, ae, e, c, af, ag, ah, aY, f, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, j, r, av, aw, s, ax, ay int32
	var t, az, aA, k int32
	var aZ, a0 int64
	_ = aQ
	D = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	E = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	if l3 == D {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	l = 0
	aC = m.G1
	aD = Fn2467(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+69459, l)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD < l {
		goto r
	}
	if g != 0 {
		v = g
		goto s
	}
	aE = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < F {
		goto t
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = F + 1
t:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	v = G
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		w = H
		goto u
	}
	aG = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < I {
		goto v
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	w = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 0 {
		x = v
		y = K
		z = w
		goto l
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto w
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	x = v
	y = N
	z = w
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G23
	if aW == aX {
		goto y
	}
	e = d
	c = 0
	af = b + 48 | 4
	ag = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	if f == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
B:
	aj = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	j = aj
C:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		k = j
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		k = j
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
c:
	m.G0 = b + 80
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	W = m.G1
	Fn2362(m, W+69433, 1649, W+2486)
	a = m.M
	k = 0
	goto c
r:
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
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69459
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+99579, b)
	a = m.M
	goto a
j:
	if l2 != 0 {
		goto k
	}
	aK = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if h < 1073741824 {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
E:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
p:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	x = n
	y = n
	z = n
	goto l
F:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if 1073741821 < h {
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = h + 3
	goto p
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if h != 1073741823 {
		goto F
	}
	goto E
b:
	au = m.G1
	Fn2362(m, au+69433, 1668, au+2486)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2378(m, A)
	a = m.M
	if aa == 0 {
		goto b
	}
	d = aa
	goto m
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	e = B
	c = C
	af = b + 48
	ag = 1
	goto z
A:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn2866(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, aF, u, v, c, w, x, aG, y, z, d, A, B, aH int32
	var C, D, e, E, F, aI, G, H, f, I, J, aJ, K, L, g, N int32
	var O, aK, P, Q, h, R, S, aL, T, U, i, V, W, aM, X, Y int32
	var j, Z, aa, aN, ab, ac, k, ad, ae, aO, af, ag, l, ah, ai, aP int32
	var aj, ak, n, al, am, aQ, an, ao, o, ap, aq, aR, ar, as, p, at int32
	var au, aS, av, aw, q, ax, ay, aT, az, aA, r, aB, aC, aU, aD, aE int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		aF = m.G5
		*(*int32)(unsafe.Add(a, uint32(aF))) = t + 1
	}
	if b == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		aG = m.G5
		*(*int32)(unsafe.Add(a, uint32(aG))) = x + 1
	}
	if c == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		aH = m.G5
		*(*int32)(unsafe.Add(a, uint32(aH))) = B + 1
	}
	if d == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		aI = m.G5
		*(*int32)(unsafe.Add(a, uint32(aI))) = F + 1
	}
	if e == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		aJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(aJ))) = J + 1
	}
	if f == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		aK = m.G5
		*(*int32)(unsafe.Add(a, uint32(aK))) = O + 1
	}
	if g == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
	} else {
		aL = m.G5
		*(*int32)(unsafe.Add(a, uint32(aL))) = S + 1
	}
	if h == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = U
			if U != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
	} else {
		aM = m.G5
		*(*int32)(unsafe.Add(a, uint32(aM))) = W + 1
	}
	if i == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = Y
			if Y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
	} else {
		aN = m.G5
		*(*int32)(unsafe.Add(a, uint32(aN))) = aa + 1
	}
	if j == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ac
			if ac != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
	} else {
		aO = m.G5
		*(*int32)(unsafe.Add(a, uint32(aO))) = ae + 1
	}
	if k == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ag
			if ag != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
	} else {
		aP = m.G5
		*(*int32)(unsafe.Add(a, uint32(aP))) = ai + 1
	}
	if l == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ak
			if ak != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
	} else {
		aQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(aQ))) = am + 1
	}
	if n == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ao
			if ao != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
	} else {
		aR = m.G5
		*(*int32)(unsafe.Add(a, uint32(aR))) = aq + 1
	}
	if o == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = as
			if as != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
	} else {
		aS = m.G5
		*(*int32)(unsafe.Add(a, uint32(aS))) = au + 1
	}
	if p == 0 {
	} else {
		av = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aw
			if aw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
	} else {
		aT = m.G5
		*(*int32)(unsafe.Add(a, uint32(aT))) = ay + 1
	}
	if q == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aA
			if aA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
	} else {
		aU = m.G5
		*(*int32)(unsafe.Add(a, uint32(aU))) = aC + 1
	}
	if r == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aD {
		} else {
			aE = aD + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aE
			if aE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, b, ar, f, e, as, v, at, au, av, aw, ax, ay, w, x, az int32
	var aA, aB, y, z, aC, aD, l, A, B, C, D, h, E, aE, aF, aG int32
	var aH, aI, aJ, aK, F, G, n, H, aL, aM, aN, I, aO, d, aP, aQ int32
	var aR, s, t, J, K, L, N, k, i, O, P, aS, Q, o, R, S int32
	var T, U, V, W, p, X, aT, aU, aV, aW, Y, aX, Z, aY, aZ, j int32
	var aa, ab, a0, g, ac, a1, a2, a3, ad, ae, a4, a5, q, af, ag, ah int32
	var ai, aj, ak, al, am, a6, a7, a8, r, an, ao, c, ap, u int32
	_, _, _, _, _, _, _ = av, aB, aG, aN, aV, a3, a8
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ar = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[50])))
	if as == 0 {
		goto e
	}
	if e != 0 {
		goto n
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v + 57365
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+54049, b+96)
	a = m.M
	c = 1900
a:
	ap = m.G1
	Fn2794(m, ap+62404, c, ap+779)
	a = m.M
	u = 0
f:
	m.G0 = b + 112
	return u
e:
	if e != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 57365
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, x+54049, b)
	a = m.M
	c = 1902
	goto a
n:
	aw = m.G5
	if e != aw {
		goto e
	}
	ax = m.G37
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = 0
	Fn2831(m, ay, w, w)
	a = m.M
	c = 1900
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
p:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	l = m.Env.PyObject_VectorcallMethod(m, aD, b+104, int32(-2147483647), z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if l == 0 {
		c = 1902
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	h = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if h == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 57009
		aE = m.G16
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, E+54049, b+16)
		a = m.M
		c = 1905
		goto a
	}
	aH = m.G9
	if h == aH {
		goto i
	}
	aI = m.G10
	if h == aI {
		goto i
	}
	aJ = m.G5
	if h != aJ {
		goto q
	}
i:
	aK = m.G9
	G = base.B2i32(h == aK)
r:
	if G == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if n != 0 {
		goto s
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H + 57009
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, H+54049, b+64)
	a = m.M
	c = 1906
	goto a
q:
	F = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= F {
		G = F
		goto r
	}
	c = 1905
	goto a
t:
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am + 57365
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, am+54049, b+80)
	a = m.M
	r = 1906
	if d == 0 {
		c = r
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		c = r
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = r
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if p != 0 {
		goto u
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 45245
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, X+54049, b+32)
	a = m.M
	c = 1909
	goto a
s:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	aO = *(*int32)(unsafe.Add(a, uint32(f)+64))
	d = aO
v:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aP == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G23
	if aQ == aR {
		goto w
	}
	k = d
	i = 0
	O = b + 108
	P = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	Q = 0
	o = Fn2784(m, k, O, P, Q)
	a = m.M
	if i == Q {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if o != 0 {
		goto y
	}
	c = 1906
	goto a
w:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
A:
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
	k = s
	i = t
	O = b + 104
	P = 2
	goto x
y:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto B
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, p, Y)
	a = m.M
	j = aY
C:
	if j != 0 {
		goto D
	}
	c = 1909
	goto a
B:
	aZ = m.Env.PyObject_GetAttr(m, p, Y)
	a = m.M
	j = aZ
	goto C
D:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a0 = m.G5
	if j == a0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if g != 0 {
		goto E
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 45245
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, ac+54049, b+48)
	a = m.M
	c = 1910
	goto a
c:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		u = aj
		goto f
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	u = al
	goto f
E:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
F:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	q = m.Env.PyObject_VectorcallMethod(m, a5, b+104, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if q == 0 {
		c = 1910
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, E, l, F, s, G, t, H, u, I, ap, aq, v, J int32
	var w, K, x, L, n, ar, as, at, au, av, N, O, y, z, aw, A int32
	var B, d, e, ax, ay, az, aA, P, c, Q, g, h, aB, R, aC, S int32
	var aD, aE, f, C, aF, aG, T, U, V, W, X, Y, Z, aa, i, ab int32
	var ac, ad, ae, af, ag, j, o, aH, aI, aJ, p, ah, ai, q, aj, ak int32
	var r, al, am, an, k int32
	var aK, aL, aM int64
	_, _ = at, aJ
	D = 0
	ao = m.G0
	b = ao - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	E = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	if l3 == D {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+99579, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	an = m.G1
	Fn3569(m, an+56373, 128, an+2468)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 56386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+99579, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + z
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[55])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if S == 0 {
		goto x
	}
	aD = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = aD
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	C = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aM
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aG, b+80, int32(-2147483641), int32(0))
	a = m.M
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
	if T == 0 {
		goto f
	}
	i = T
A:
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
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	N = 3
	O = l2 & N
	if O == N {
		B = l2
		goto B
	}
	y = b + 64 + l2<<2
	z = 0
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		goto v
	}
	A = z + 1
	if O^A != 3 {
		y = y + 4
		z = A
		goto C
	}
	B = l2 + A
B:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + B<<2
	e = B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == 0 {
		j = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto E
	}
	j = e + 1
	goto a
q:
	au = m.G1
	av = Fn3624(m, l3, F, b+80, b+64, l2, l, au+56386)
	a = m.M
	if av < 0 {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.G1
	aq = Fn3624(m, l3, F, b+80, b+64, l2, l, ap+56386)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
E:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		goto u
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto D
	}
	goto e
x:
	aE = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = aE
	goto y
f:
	aa = m.G1
	Fn3569(m, aa+56373, 129, aa+2468)
	a = m.M
	i = 0
	goto A
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ao, b, D, l, E, s, F, t, G, u, H, ap, aq, v, I int32
	var w, J, x, K, n, ar, as, at, au, av, L, N, y, z, aw, A int32
	var B, d, e, ax, ay, az, aA, O, c, P, g, h, aB, Q, aC, R int32
	var aD, aE, f, S, aF, T, U, V, W, X, Y, Z, aa, i, ab, ac int32
	var ad, ae, af, ag, j, o, aG, aH, aI, p, ah, ai, q, aj, ak, r int32
	var al, am, an, k int32
	var aJ, aK, aL int64
	_, _ = at, aI
	C = 0
	ao = m.G0
	b = ao - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	D = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	if l3 == C {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 5449
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+99579, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	an = m.G1
	Fn3569(m, an+5436, 131, an+2468)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 5449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+99579, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + z
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[59])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto x
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	f = aD
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	S = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aL
	aF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aF, b+80, int32(-2147483642), int32(0))
	a = m.M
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
	if T == 0 {
		goto f
	}
	i = T
A:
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
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto B
	}
	y = b + 64 + l2<<2
	z = 0
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		goto v
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto C
	}
	B = l2 + A
B:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + B<<2
	e = B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == 0 {
		j = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto E
	}
	j = e + 1
	goto a
q:
	au = m.G1
	av = Fn3624(m, l3, E, b+80, b+64, l2, l, au+5449)
	a = m.M
	if av < 0 {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.G1
	aq = Fn3624(m, l3, E, b+80, b+64, l2, l, ap+5449)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
E:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		goto u
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto D
	}
	goto e
x:
	aE = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	f = aE
	goto y
f:
	aa = m.G1
	Fn3569(m, aa+5436, 132, aa+2468)
	a = m.M
	i = 0
	goto A
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, E, l, F, s, G, t, H, u, I, ap, aq, v, J int32
	var w, K, x, L, n, ar, as, at, au, av, N, O, y, z, aw, A int32
	var B, d, e, ax, ay, az, aA, P, c, Q, g, h, aB, R, aC, S int32
	var aD, aE, f, C, aF, aG, aH, T, U, V, W, X, Y, Z, aa, i int32
	var ab, ac, ad, ae, af, ag, j, o, aI, aJ, aK, p, ah, ai, q, aj int32
	var ak, r, al, am, an, k int32
	var aL, aM int64
	_, _ = at, aK
	D = 0
	ao = m.G0
	b = ao - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	E = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	if l3 == D {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+99579, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	an = m.G1
	Fn3569(m, an+46759, 153, an+2468)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 46772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+99579, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + z
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if S == 0 {
		goto x
	}
	aD = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = aD
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	C = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aH, b+80, int32(-2147483642), int32(0))
	a = m.M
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
	if T == 0 {
		goto f
	}
	i = T
A:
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
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	N = 3
	O = l2 & N
	if O == N {
		B = l2
		goto B
	}
	y = b + 64 + l2<<2
	z = 0
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		goto v
	}
	A = z + 1
	if O^A != 3 {
		y = y + 4
		z = A
		goto C
	}
	B = l2 + A
B:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + B<<2
	e = B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == 0 {
		j = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto E
	}
	j = e + 1
	goto a
q:
	au = m.G1
	av = Fn3624(m, l3, F, b+80, b+64, l2, l, au+46772)
	a = m.M
	if av < 0 {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.G1
	aq = Fn3624(m, l3, F, b+80, b+64, l2, l, ap+46772)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
E:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		goto u
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto D
	}
	goto e
x:
	aE = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = aE
	goto y
f:
	aa = m.G1
	Fn3569(m, aa+46759, 154, aa+2468)
	a = m.M
	i = 0
	goto A
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, as, b, at, v, w, E, au, F, av, i, n, aw, ax, ay, o int32
	var G, c, H, az, x, aA, j, I, p, aB, aC, aD, J, K, L, aE int32
	var aF, aG, N, f, aH, O, aI, P, aJ, aK, h, q, Q, R, r, S int32
	var T, U, aL, aM, V, W, X, Y, aN, y, aO, k, Z, aa, aP, aQ int32
	var aR, ab, g, aS, ac, aT, ad, aU, aV, e, s, ae, af, aW, aX, ag int32
	var ah, z, ai, aj, ak, al, am, an, A, aY, d, ao, B, C, t, u int32
	var ap, aq, ar, l int32
	var aZ int64
	_, _ = ay, aD
	D = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	at = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == D {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 42285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 100125
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+99579, b)
	a = m.M
b:
	ar = m.G1
	Fn4056(m, ar+42278, 280, ar+2134)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		l = t
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto c
k:
	if C == 0 {
		l = B
		goto c
	}
	t = B
	u = C
	goto j
a:
	ao = m.G1
	Fn4056(m, ao+42278, 281, ao+2134)
	a = m.M
	B = 0
	C = d
	goto k
d:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[67])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto s
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	h = aJ
t:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto u
	}
	if 1073741823 < q {
		goto l
	}
	Q = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	R = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if R == -1 {
		goto v
	}
	if 1073741823 < r {
		goto m
	}
	S = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if R == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
x:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if V == 0 {
		d = c
		goto a
	}
	t = V
	u = c
	goto j
y:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	aE = m.G18
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, L, aF)
	a = m.M
	if aG == 0 {
		d = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	N = Fn4080(m, x)
	a = m.M
	if N == 0 {
		d = c
		goto a
	}
	f = N
	goto d
A:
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
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[66])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, az, x, aA)
	a = m.M
	if j == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	f = j
	goto d
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto e
i:
	au = m.G1
	F = 0
	av = Fn4199(m, l3, l1+l2<<2, b+56, b+52, l2, v, au+42285, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < F {
		goto A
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 42285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+99579, b+32)
	a = m.M
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
s:
	aK = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	h = aK
	goto t
f:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = aY
	goto a
D:
	if 1073741823 < s {
		d = c
		goto a
	}
	an = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		d = c
		goto a
	}
	A = g
	goto f
v:
	if 1073741823 < r {
		d = c
		goto a
	}
	am = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am == 0 {
		A = h
		goto f
	}
	d = c
	goto a
u:
	if 1073741823 < q {
		d = c
		goto a
	}
	al = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al == 0 {
		A = f
		goto f
	}
	d = c
	goto a
w:
	Y = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[65])))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[66])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if k == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		g = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	g = k
o:
	aS = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[69])))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ad == 0 {
		goto F
	}
	aU = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	e = aU
G:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto D
	}
	if 1073741823 < s {
		goto p
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ag = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto g
	}
	z = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		aj = z
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai
I:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if ag == 0 {
		d = c
		goto a
	}
	B = ag
	C = c
	goto k
E:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto J
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, aa, aQ)
	a = m.M
	if aR == 0 {
		d = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ab = Fn4080(m, y)
	a = m.M
	if ab == 0 {
		d = c
		goto a
	}
	g = ab
	goto o
F:
	aV = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	e = aV
	goto G
}
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, aF, A, B, N, aG, O, aH, h, s, aI, aJ, aK, t int32
	var P, C, Q, D, aL, E, aM, p, R, u, aN, aO, aP, S, T, U int32
	var aQ, aR, aS, V, f, d, W, aT, X, Y, Z, c, aa, ab, ac, ad int32
	var ae, aU, F, aV, q, af, ag, aW, aX, aY, ah, e, aZ, ai, a0, aj int32
	var a1, a2, i, ak, al, am, an, ao, ap, aq, ar, as, at, v, au, a3 int32
	var G, av, aw, ax, ay, a4, a5, a6, w, j, k, l, n, o, az, H int32
	var x, I, a7, J, K, y, aA, g, z, aB, aC, aD, r int32
	var a8 int64
	_, _, _ = aK, aP, a6
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	aF = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	if l3 == L {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 32833
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 100125
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+99579, b+16)
	a = m.M
a:
	aD = m.G1
	Fn4056(m, aD+32817, 435, aD+2134)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if z == 0 {
		r = g
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		r = g
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		r = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = g
	goto d
j:
	if 1073741823 < K {
		g = y
		goto c
	}
	aA = K + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	if aA != 0 {
		g = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = y
	goto c
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	J = x
	K = a7
	y = I
	goto j
b:
	Fn4038(m, k)
	a = m.M
	Fn4038(m, l)
	a = m.M
	Fn4038(m, n)
	a = m.M
	az = m.G1
	Fn4056(m, az+32817, o, az+2134)
	a = m.M
	H = 0
	if j == H {
		g = H
		goto c
	}
	x = j
	I = H
	goto e
k:
	w = 0
	j = w
	k = w
	l = w
	n = w
	o = 436
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if d != 0 {
		goto t
	}
	av = 0
	aw = f
	ax = 436
u:
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 33618
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, ay+54049, b)
	a = m.M
	j = av
	k = aw
	l = 0
	n = 0
	o = ax
	goto b
v:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto w
	}
	aQ = m.G18
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, U, aR)
	a = m.M
	if aS == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	V = Fn4080(m, E)
	a = m.M
	if V == 0 {
		goto k
	}
	f = V
	goto f
x:
	if h == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
g:
	Q = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aL, E, aM)
	a = m.M
	if p == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		f = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	f = p
	goto f
h:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	C = t
	goto g
i:
	aG = m.G1
	O = 0
	aH = Fn4199(m, l3, l1+l2<<2, b+80, b+92, l2, A, aG+32833, O)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH < O {
		goto x
	}
	if l2 != 0 {
		C = h
		goto g
	}
	if h != 0 {
		C = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 32833
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 100125
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+99579, b+48)
	a = m.M
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	goto i
t:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
A:
	aT = m.Env.PyObject_GetOptionalAttr(m, f, C, b+80)
	a = m.M
	if aT != 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
C:
	c = d
D:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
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
	ae = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65])))
	F = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if q == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		e = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = af + 1
	e = q
n:
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto F
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	i = a1
G:
	ak = 437
	if i != 0 {
		goto H
	}
	al = 0
	j = c
	k = al
	l = al
	n = e
	o = ak
	goto b
B:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y != 0 {
		c = Y
		goto D
	}
	Z = 0
	j = Z
	k = f
	l = d
	n = Z
	o = 436
	goto b
o:
	G = 0
	j = c
	k = G
	l = G
	n = G
	o = 437
	goto b
E:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto I
	}
	aW = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, ag, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ah = Fn4080(m, F)
	a = m.M
	if ah == 0 {
		goto o
	}
	e = ah
	goto n
F:
	a2 = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	i = a2
	goto G
H:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = 0
	ap = m.Env.PySequence_Contains(m, i, c)
	a = m.M
	if !(ao <= ap) {
		j = c
		k = ao
		l = i
		n = 0
		o = ak
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ap != 1 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= 1073741823 {
		goto K
	}
	g = c
	goto c
J:
	v = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if v != 0 {
		goto L
	}
	av = c
	aw = 0
	ax = 439
	goto u
K:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	J = c
	K = at
	y = c
	goto j
L:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		x = c
		I = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	x = c
	I = a3
	goto e
}
func Fn5592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, ar, b, as, y, z, J, A, at, au, g, o, av, aw, ax, p int32
	var K, i, L, ay, N, az, O, aA, q, aB, aC, aD, P, Q, aE, e int32
	var R, S, T, aF, U, aG, V, aH, aI, c, W, X, B, aJ, Y, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, j, d, aV, f, r, Z int32
	var s, aa, aW, aX, aY, aZ, a0, a1, a2, a3, C, a4, a5, ab, ac, ad int32
	var ae, a6, D, a7, a8, E, af, ag, a9, F, ah, G, k, ai, aj, H int32
	var ak, t, l, u, ba, al, v, w, am, an, h, x, ao, ap, aq, n int32
	var bb int64
	_, _ = ax, aD
	I = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	as = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == I {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 100125
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+99579, b)
	a = m.M
b:
	aq = m.G1
	Fn5423(m, aq+82351, 238, aq+1681)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
j:
	R = 239
	S = 0
	if e != 0 {
		goto t
	}
	T = 0
	t = T
	l = T
	u = R
d:
	Fn5398(m, t)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5398(m, ba)
	a = m.M
	al = m.G1
	Fn5423(m, al+82351, u, al+1681)
	a = m.M
	if l == 0 {
		h = S
		goto e
	}
	v = l
	w = S
u:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		h = w
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		h = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		n = h
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		n = h
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = h
	goto c
v:
	aE = m.Env.PyObject_GetAttr(m, i, N)
	a = m.M
	e = aE
	goto j
w:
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
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[74])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if O == L {
		goto v
	}
	aA = m.T0[O].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	e = aA
	goto j
h:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto f
i:
	A = 0
	at = m.G1
	au = Fn5541(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, at+84038, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < A {
		goto w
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 100125
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+99579, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto i
t:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[75])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto z
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	c = aH
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	if c != 0 {
		goto B
	}
	t = e
	l = 0
	u = R
	goto d
z:
	aI = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	c = aI
	goto A
B:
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
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G14
	if B != aJ {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = c
E:
	aV = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[77])))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
G:
	G = f
	k = d
l:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	H = G
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	v = c
	w = H
	goto u
o:
	t = 0
	l = c
	u = ak
	goto d
g:
	ak = 240
	goto o
C:
	aK = m.G12
	if B != aK {
		goto H
	}
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = aN
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	if j == 0 {
		goto g
	}
	d = j
	goto E
H:
	aO = m.G34
	if B == aO {
		aP = m.G34
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		j = aR
		goto p
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[76])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	j = aU
	goto p
F:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s != 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa <= 1073741823 {
		goto J
	}
	H = d
	goto n
I:
	if r <= s^2147483647 {
		goto K
	}
	aX = m.G1
	aY = m.G24
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+11009)
	a = m.M
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = d
	k = aW
	goto l
K:
	if d == f {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 != 1 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a1 != -1 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G14
	if a2 != a3 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C&3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = m.G14
	if a4 != a5 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ac = 2
	ad = 7
	if uint32(int32(uint32(C)>>(uint(ac)%32))&ad) < uint32(int32(uint32(ab)>>(uint(ac)%32))&ad) {
		goto a
	}
	if C&64 == 0 {
		goto L
	}
	if ab&64 == 0 {
		goto a
	}
L:
	ae = 240
	a6 = m.Env.PyUnicode_Resize(m, b+64, s+r)
	a = m.M
	if a6 != 0 {
		ak = ae
		goto o
	}
	D = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a8 = m.Env.PyUnicode_CopyCharacters(m, a7, r, f, D, s)
	a = m.M
	if a8 < D {
		t = D
		l = c
		u = ae
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af <= 1073741823 {
		goto M
	}
	H = E
	goto n
q:
	if F == 0 {
		goto g
	}
	G = F
	k = ah
	goto l
a:
	a9 = m.Env.PyUnicode_Concat(m, d, f)
	a = m.M
	F = a9
	ah = d
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = ag
	ah = ag
	goto q
}
func Fn5625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, at, b, G, l, H, t, I, u, J, v, K, w, au, av, x int32
	var L, y, N, z, O, n, aw, ax, ay, A, az, aA, P, Q, B, C int32
	var aB, D, E, e, f, aC, aD, aE, aF, R, c, S, d, i, g, T int32
	var aG, aH, aI, o, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var h, ag, ah, ai, aj, ak, al, j, p, aJ, aK, aL, q, am, an, r int32
	var ao, ap, s, aq, ar, as, k int32
	var aM, aN int64
	_, _ = ay, aL
	F = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == F {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 86813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+99579, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	as = m.G1
	Fn5423(m, as+86683, 347, as+1681)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 86813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 20997
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+99579, b+32)
	a = m.M
	goto b
v:
	j = f + 2
	goto a
w:
	j = f + 3
	goto a
x:
	j = l2 + C
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = m.Env.PyList_New(m, int32(1))
	a = m.M
	if g == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto p
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
p:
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
	if d == 0 {
		k = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		k = h
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = h
	goto d
r:
	P = 3
	Q = l2 & P
	if Q == P {
		E = l2
		goto B
	}
	B = b + 80 + l2<<2
	C = 0
C:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto x
	}
	D = C + 1
	if Q^D != 3 {
		B = B + 4
		C = D
		goto C
	}
	E = l2 + D
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + E<<2
	f = E
D:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aD != 0 {
		goto E
	}
	j = f + 1
	goto a
s:
	A = 0
	az = m.G1
	aA = Fn5541(m, l3, H, b+64, A, b+80, l2, l, az+86813, A)
	a = m.M
	if aA < A {
		goto b
	}
	goto r
j:
	if l2 != 3 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = 0
	au = m.G1
	av = Fn5541(m, l3, H, b+64, w, b+80, l2, l, au+86813, w)
	a = m.M
	if av < w {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
E:
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aF == 0 {
		goto w
	}
	R = f + 4
	if R != 3 {
		e = e + 16
		f = R
		goto D
	}
	goto e
f:
	af = m.G1
	Fn5423(m, af+86683, 348, af+1681)
	a = m.M
	h = 0
	goto p
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, az, b, aA, x, y, E, z, aB, aC, e, s, aD, aE, aF, t int32
	var F, l, G, aG, A, aH, n, H, u, aI, aJ, aK, I, J, K, aL int32
	var aM, aN, L, c, aO, N, aP, O, aQ, aR, d, B, P, Q, R, aS int32
	var aT, aU, aV, aW, aX, aY, f, S, T, aZ, a0, v, g, U, V, W int32
	var X, a1, Y, C, a2, Z, h, o, p, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, k, i, j, ap, aq, ar, as, at int32
	var au, av, q, w, aw, ax, ay, r int32
	var a3 int64
	_, _, _ = aF, aK, aW
	D = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	aA = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	if l3 == D {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 100125
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+99579, b+16)
	a = m.M
b:
	ay = m.G1
	Fn5423(m, ay+573, 565, ay+1681)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
a:
	av = m.G1
	Fn5423(m, av+573, 566, av+1681)
	a = m.M
	q = 0
	goto k
d:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[83])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto v
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l, N)
	a = m.M
	d = aQ
w:
	B = 0
	if d != 0 {
		goto x
	}
	k = c
	i = 0
	j = B
e:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if i == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
y:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto z
	}
	aL = m.G18
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, K, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	L = Fn5426(m, A)
	a = m.M
	if L == 0 {
		goto a
	}
	c = L
	goto d
A:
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
	aG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	A = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if n == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	c = n
	goto d
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	l = t
	goto g
j:
	z = 0
	aB = m.G1
	aC = Fn5541(m, l3, l1+l2<<2, b+72, z, b+68, l2, x, aB+606, z)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC < z {
		goto A
	}
	if l2 != 0 {
		l = e
		goto g
	}
	if e != 0 {
		l = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 606
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 100125
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+99579, b+48)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto j
v:
	aR = m.Env.PyObject_GetAttr(m, l, N)
	a = m.M
	d = aR
	goto w
x:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if Q == 0 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		goto E
	}
D:
	aS = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = m.G1
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+58385, b)
	a = m.M
	k = c
	i = d
	j = B
	goto e
E:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
	f = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	if f == 0 {
		k = c
		i = d
		j = B
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G23
	if aZ != a0 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
G:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = V + 1
H:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	a1 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[85])))
	if Y == 0 {
		goto I
	}
	h = Y
	o = v
	p = g
	aa = b + 72
	ab = 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
K:
	ad = m.Env.PyObject_Vectorcall(m, o, aa, ab, h)
	a = m.M
	if p == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if ad == 0 {
		goto a
	}
	q = ad
	goto k
r:
	k = ao
	i = 0
	j = f
	goto e
I:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ao = v
	goto r
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	a2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
	if Z == C {
		ao = c
		goto r
	}
	h = Z
	o = c
	p = C
	aa = b + 76
	ab = -2147483648
	goto J
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, az, b, g, aA, aB, A, aC, aD, aE, B, aF, s, aG, o, C int32
	var D, aH, aI, aJ, E, h, aK, F, aL, G, aM, aN, d, H, I, aO int32
	var J, t, aP, K, aQ, aR, e, aS, aT, u, v, L, N, O, P, i int32
	var f, Q, R, aU, aV, aW, j, S, T, U, V, W, X, Y, Z, aa int32
	var ab, w, ac, ad, l, ae, aX, aY, aZ, a0, a1, p, af, ag, ah, ai int32
	var aj, ak, x, al, am, an, ao, a2, q, ap, aq, ar, as, n, k, at int32
	var au, r, y, av, aw, c, a3, ax, a4, ay int32
	z = 0
	az = m.G0
	b = az - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aA {
	case 0:
		goto t
	case 1:
		goto u
	default:
		ay = z
	}
v:
	m.G0 = b + 32
	return ay
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = a4
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6206(m, l0)
	a = m.M
	goto h
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a3 == 0 {
		goto c
	}
	ax = m.G1
	Fn6309(m)
	a = m.M
	Fn6196(m, ax+52334, c, ax+1207)
	a = m.M
	goto c
i:
	y = 148
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		c = y
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = y
	goto a
b:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if n != 0 {
		r = n
		goto i
	}
	c = 148
	goto a
w:
	if f == 0 {
		n = i
		k = e
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		n = i
		k = e
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		n = i
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = i
	k = e
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
d:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		goto c
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ao + 1
	goto c
f:
	aK = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if G == 0 {
		goto y
	}
	aM = m.T0[G].(func(*base.Module, int32, int32) int32)(m, h, F)
	a = m.M
	d = aM
z:
	if d != 0 {
		goto A
	}
	n = 0
	k = h
	goto b
u:
	if l2 != 0 {
		goto d
	}
	c = 149
	goto a
t:
	aB = m.G5
	if l2 == aB {
		goto B
	}
	A = 147
	if l2 == 0 {
		c = A
		goto a
	}
	aC = m.G1
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+54604)
	a = m.M
	c = A
	goto a
B:
	B = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aF, s, aG)
	a = m.M
	if o == 0 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
	h = o
	goto f
C:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto k
	}
	aH = m.G18
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, D, aI)
	a = m.M
	if aJ != 0 {
		goto D
	}
	c = 148
	goto a
k:
	E = Fn6237(m, s)
	a = m.M
	if E != 0 {
		h = E
		goto f
	}
	c = 148
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
y:
	aN = m.Env.PyObject_GetAttr(m, h, F)
	a = m.M
	d = aN
	goto z
A:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aO = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[89])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if K == 0 {
		goto E
	}
	aQ = m.T0[K].(func(*base.Module, int32, int32) int32)(m, t, J)
	a = m.M
	e = aQ
F:
	if e == 0 {
		r = d
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G23
	if aS == aT {
		goto G
	}
	i = d
	f = 0
	Q = b | 4
	R = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	aW = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
	if j == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
I:
	T = m.Env.PyObject_Vectorcall(m, i, Q, R, j)
	a = m.M
	if f == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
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
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if T != 0 {
		goto J
	}
	c = 148
	goto a
E:
	aR = m.Env.PyObject_GetAttr(m, t, J)
	a = m.M
	e = aR
	goto F
G:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
K:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	i = u
	f = v
	Q = b
	R = 2
	goto H
J:
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	p = m.Env.PyObject_VectorcallMethod(m, a1, b, int32(-2147483644), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ah = 149
	if p == 0 {
		c = ah
		goto a
	}
	ai = Fn6307(m, l0, p, b+28)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if ai == 1 {
		goto x
	}
	if ai != 0 {
		c = ah
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
}
func Fn7608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, J, aw, s, K, B, L, C, N, ax, ay, D, O, E, P int32
	var t, az, aA, aB, aC, aD, Q, F, G, R, aE, S, T, H, h, i int32
	var aF, aG, aH, aI, U, V, u, I, W, aJ, X, Y, l, aK, aL, Z int32
	var aa, ab, ac, ad, c, ae, v, d, af, aM, aN, aO, ag, aP, aQ, aR int32
	var n, aS, aT, aU, aV, e, o, p, ah, ai, j, k, aj, g, f, ak int32
	var al, w, am, an, x, ao, ap, q, y, aW, aX, aY, z, aq, ar, A int32
	var as, at, au, r int32
	var aZ int64
	_, _, _ = aB, aK, aY
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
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
	K = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 61529
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, t+99579, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	au = m.G1
	Fn7374(m, au+61500, 159, au+1651)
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
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 61529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, y+99579, b+32)
	a = m.M
	goto c
t:
	q = h + 2
	goto b
u:
	q = h + 3
	goto b
f:
	V = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[95])))
	if W < 1 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aJ != 12 {
		goto n
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95]))) = Y
	l = *(*int32)(unsafe.Add(a, uint32(X+897476+Y<<2)+2296))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aK = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
w:
	v = 160
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = v
		k = c
		goto a
	}
	af = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[96])))
	aN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	aO = m.Env.PyDict_SetItem(m, d, aM, aN)
	a = m.M
	if aO < 0 {
		goto i
	}
	ag = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	aR = m.Env.PyDict_SetItem(m, d, aP, aQ)
	a = m.M
	if aR < 0 {
		goto i
	}
	n = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	e = Fn7364(m, n+768676, 8, aS, c, aT, aU, aV)
	a = m.M
	if e == 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		r = f
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto x
	}
	F = l2
	G = b + 72 + l2<<2
	R = Q
y:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if aE == 0 {
		q = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto y
	}
	H = S
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 72 + H<<2
z:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		q = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto A
	}
	q = h + 1
	goto b
q:
	aC = m.G1
	aD = Fn7584(m, l3, K, b+56, b+72, l2, s, aC+61529)
	a = m.M
	if aD < 0 {
		goto c
	}
	goto p
l:
	if l2 != 2 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	ax = m.G1
	ay = Fn7584(m, l3, K, b+56, b+72, l2, s, ax+61529)
	a = m.M
	if ay < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
A:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto u
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto z
	}
	goto f
a:
	aj = m.G1
	Fn7374(m, aj+61500, j, aj+1651)
	a = m.M
	g = k
	f = 0
	goto g
n:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+152))
	Z = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto v
	}
	aa = 159
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		j = aa
		k = ab
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	j = aa
	k = ad
	goto a
i:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		j = v
		k = c
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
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
func Fn8080(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, g, I, J, K, L, N, O, P, Q, R, S, T int32
	var s, d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, t, n int32
	var ag, ah, ai, aj, ak, al, u, k, am, an, ao, ap, aq, ar, as, at int32
	var v, h, au, av, aw, ax, ay, az, aA, aB, aC, aD, w, e, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, x, l, aQ, aR, aS, aT int32
	var aU, aV, aW, y, j, aX, aY, aZ, a0, a1, a2, a3, a4, a5, z, i int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, A, f, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, B, C, D, p, E, q, F, G, o int32
	var br int64
	H = m.G0
	b = H - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	s = Fn8096(m, b+44, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	t = Fn8096(m, b+40, b+48, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))) = t
	if t == 0 {
		goto a
	}
	n = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	u = Fn8096(m, b+36, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	v = Fn8096(m, b+32, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	w = Fn8096(m, b+28, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	x = Fn8096(m, b+24, b+48, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	y = Fn8096(m, b+20, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	z = Fn8096(m, b+16, b+48, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	br = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = br
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	A = Fn8096(m, b+12, b+48, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	B = Fn8096(m, b+8, b+48, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 80
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn8734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, H, ax, n, I, v, J, w, K, x, ay, az, y, L, z int32
	var N, o, aA, aB, aC, A, aD, aE, O, B, C, P, aF, Q, R, D int32
	var e, f, aG, aH, aI, aJ, S, T, aK, aL, E, aM, h, U, V, aN int32
	var aO, aP, W, c, aQ, X, aR, Y, aS, aT, d, p, Z, aU, aV, F int32
	var G, aa, ab, ac, ad, i, g, ae, af, ag, ah, ai, aj, ak, al, am int32
	var j, q, an, ao, r, ap, aq, k, s, aW, aX, aY, t, ar, as, u int32
	var at, au, av, l int32
	var aZ int64
	_, _ = aC, aY
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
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
	I = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+99579, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	av = m.G1
	Fn8629(m, av+50246, 296, av+2648)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 50387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+99579, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[181])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[182])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aL, E, aM)
	a = m.M
	if h == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	c = h
l:
	aQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[183])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if Y == 0 {
		goto w
	}
	aS = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = aS
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G23
	if aU == aV {
		goto z
	}
	i = d
	g = 0
	ae = b + 60
	af = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ag = Fn8624(m, i, ae, af)
	a = m.M
	if g == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ag == 0 {
		goto a
	}
	j = ag
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = j
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		l = j
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto C
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
D:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == 0 {
		k = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto D
	}
	D = Q
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
E:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		k = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	A = 0
	aD = m.G1
	aE = Fn8691(m, l3, I, b+56, A, b+72, l2, n, aD+50387, A)
	a = m.M
	if aE < A {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ay = m.G1
	az = Fn8691(m, l3, I, b+56, x, b+72, l2, n, ay+50387, x)
	a = m.M
	if az < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
F:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto u
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto E
	}
	goto f
a:
	am = m.G1
	Fn8629(m, am+50246, 305, am+2648)
	a = m.M
	j = 0
	goto B
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	aN = m.G18
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn8632(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto l
w:
	aT = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = aT
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	al = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
L:
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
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
	i = F
	g = G
	ae = b + 56
	af = 2
	goto A
}
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, A, ao, n, B, t, C, u, D, ap, aq, v, E, w, F int32
	var o, ar, as, at, au, av, G, x, y, H, aw, I, J, z, g, h int32
	var ax, ay, az, aA, K, aB, L, j, c, aC, N, aD, aE, d, O, aF int32
	var aG, e, P, Q, R, aH, aI, p, S, T, U, V, W, X, Y, Z int32
	var i, aa, ab, ac, ad, f, ae, af, ag, ah, k, q, aJ, aK, aL, r int32
	var ai, aj, s, ak, al, am, l int32
	var aM int64
	_, _ = at, aL
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aM = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	B = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+99579, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	am = m.G1
	Fn8917(m, am+48339, 919, am+2374)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 20997
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+99579, b+32)
	a = m.M
	goto b
t:
	k = g + 2
	goto a
u:
	k = g + 3
	goto a
e:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[186])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if N == 0 {
		goto v
	}
	aD = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aD
w:
	if d == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if e != 0 {
		goto z
	}
	Y = 921
A:
	Z = m.G1
	Fn8917(m, Z+48339, Y, Z+2374)
	a = m.M
	i = 0
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if e == 0 {
		f = i
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		f = i
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		f = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = i
f:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		l = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		l = f
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto B
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		k = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto C
	}
	z = I
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = z
	h = b + 72 + z<<2
D:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		k = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto E
	}
	k = g + 1
	goto a
q:
	au = m.G1
	av = Fn9042(m, l3, B, b+56, b+72, l2, n, au+48604)
	a = m.M
	if av < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ap = m.G1
	aq = Fn9042(m, l3, B, b+56, b+72, l2, n, ap+48604)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
E:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	K = g + 4
	if K != 2 {
		g = K
		h = h + 16
		goto D
	}
	goto e
v:
	aE = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aE
	goto w
x:
	X = m.G1
	Fn8917(m, X+48339, 920, X+2374)
	a = m.M
	f = 0
	goto f
z:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p == 0 {
		Y = 922
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		i = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	i = e
	goto k
}
func Fn9586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, f, T, A, U, aK, V, W, j, aL, G, aM, X, Y, Z, aa int32
	var ab, b, ac, aN, H, aO, q, ad, ae, aP, aQ, aR, af, I, ag, aS int32
	var J, aT, r, ah, ai, aU, aV, aW, aj, c, aX, ak, aY, al, aZ, a0 int32
	var B, am, an, a1, a2, K, a3, a4, C, a5, a6, s, D, ao, ap, a7 int32
	var L, a8, a9, E, ba, bb, t, F, aq, ar, as, bc, N, bd, u, at int32
	var au, be, bf, bg, av, d, bh, aw, bi, ax, bj, bk, O, ay, az, bl int32
	var P, aA, aB, bm, Q, bn, v, aC, aD, bo, bp, bq, aE, R, w, br int32
	var bs, bt, bu, e, x, y, aF, g, h, i, l, n, o, p, aG, k int32
	var z, aH, aI int32
	var S int64
	_ = aL
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	T = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[189])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[190])))
	if U < 1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aK != 28 {
		goto e
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[190]))) = W
	j = *(*int32)(unsafe.Add(a, uint32(V+915940+W<<2)+3224))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(j))) = S
	aL = m.Env.PyObject_Init(m, j, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	b = j
q:
	ac = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[191])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[192])))
	aO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aN, H, aO)
	a = m.M
	if q == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		I = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	I = q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[191])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[193])))
	aT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aS, J, aT)
	a = m.M
	if r == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		c = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
	c = r
g:
	aX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[192])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if al == 0 {
		goto t
	}
	aZ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	B = aZ
u:
	if B != 0 {
		goto v
	}
	l = b
	n = 0
	o = c
	p = 1451
b:
	Fn9327(m, o)
	a = m.M
	Fn9327(m, n)
	a = m.M
	aG = m.G1
	Fn9343(m, aG+42111, p, aG+2269)
	a = m.M
	k = l
	z = 0
d:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	m.G0 = f + 16
	return z
a:
	l = g
	n = 0
	o = h
	p = i
	goto b
e:
	G = 0
	aM = *(*int32)(unsafe.Add(a, uint32(A)+152))
	X = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, A, G)
	a = m.M
	if X != 0 {
		b = X
		goto q
	}
	Y = 1445
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		h = G
		i = Y
		goto a
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	g = ab
	h = G
	i = Y
	goto a
c:
	aF = 0
	l = b
	n = aF
	o = aF
	p = y
	goto b
i:
	y = 1450
	goto c
r:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto w
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, ae, aQ)
	a = m.M
	if aR == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	af = Fn9362(m, H)
	a = m.M
	if af == 0 {
		goto i
	}
	I = af
	goto f
j:
	y = 1451
	goto c
s:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto x
	}
	aU = m.G18
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	aj = Fn9362(m, J)
	a = m.M
	if aj == 0 {
		goto j
	}
	c = aj
	goto g
t:
	a0 = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	B = a0
	goto u
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = m.G5
	if a1 != a2 {
		goto y
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4
	C = 1453
	a5 = m.G6
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	s = Fn9355(m, a6, f+12, -2147483647)
	a = m.M
	if s == K {
		g = b
		h = K
		i = C
		goto a
	}
	D = 0
	Fn9469(m, s, D)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		g = b
		h = D
		i = C
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		g = b
		h = D
		i = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = b
	n = 0
	o = D
	p = C
	goto b
y:
	a7 = m.G5
	if B != a7 {
		goto z
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a9
	E = 1455
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	t = Fn9355(m, bb, f+12, -2147483647)
	a = m.M
	if t == L {
		g = b
		h = L
		i = E
		goto a
	}
	F = 0
	Fn9469(m, t, F)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		g = b
		h = F
		i = E
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		g = b
		h = F
		i = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = b
	n = 0
	o = F
	p = E
	goto b
z:
	as = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[191])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[193])))
	bd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bc, N, bd)
	a = m.M
	if u == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		d = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	d = u
l:
	bh = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[196])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ax == 0 {
		goto B
	}
	bj = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	O = bj
C:
	if O != 0 {
		goto D
	}
	l = b
	n = d
	o = 0
	p = 1457
	goto b
m:
	y = 1457
	goto c
A:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto E
	}
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, au, bf)
	a = m.M
	if bg == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	av = Fn9362(m, N)
	a = m.M
	if av == 0 {
		goto m
	}
	d = av
	goto l
B:
	bk = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	O = bk
	goto C
D:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	bl = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[197])))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aB = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[191])))
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[193])))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bm, Q, bn)
	a = m.M
	if v == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		R = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	R = v
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	w = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[199])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200])))
	e = Fn9349(m, w+799928, br, b, bs, bt, bu)
	a = m.M
	if e != 0 {
		goto H
	}
	y = 1461
	goto c
p:
	y = 1459
	goto c
G:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto I
	}
	bo = m.G18
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aD, bp)
	a = m.M
	if bq == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aE = Fn9362(m, Q)
	a = m.M
	if aE == 0 {
		goto p
	}
	R = aE
	goto o
H:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= x {
		k = b
		z = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	if x == 1073741823 {
		k = b
		z = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		k = b
		z = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = b
	z = e
	goto d
}
func Fn9595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aw, b, ax, t, u, A, v, ay, az, i, p, aA, aB, aC, q int32
	var B, c, aD, C, aE, D, aF, r, aG, aH, aI, E, F, aJ, d, l int32
	var G, H, aK, aL, f, I, w, J, K, L, aM, aN, aO, aP, N, O int32
	var P, Q, aQ, R, aR, S, aS, aT, e, T, U, aU, aV, g, V, x int32
	var W, X, Y, aW, aX, aY, aZ, Z, aa, ab, ac, ad, ae, af, ag, a0 int32
	var a1, ah, a2, a3, n, ai, aj, ak, s, al, am, an, h, ao, ap, aq int32
	var ar, as, y, j, k, at, au, av, o int32
	var a4 int64
	_, _ = aC, aI
	z = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ax = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 46279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 100125
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+99579, b)
	a = m.M
b:
	av = m.G1
	Fn9343(m, av+46230, 1589, av+2269)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	l = 1590
	if d == 0 {
		h = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
t:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	w = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		K = w
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto d
	}
	K = J
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if f == 0 {
		h = l
		goto a
	}
	aM = m.G9
	if f == aM {
		goto k
	}
	aN = m.G10
	if f == aN {
		goto k
	}
	aO = m.G5
	if f != aO {
		goto v
	}
k:
	aP = m.G9
	O = base.B2i32(f == aP)
w:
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
	if O != 0 {
		goto m
	}
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[204])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto x
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aS
y:
	if e == 0 {
		h = l
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
z:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto e
	}
	x = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		X = x
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto e
	}
	X = W
A:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if g == 0 {
		h = l
		goto a
	}
	aW = m.G9
	if g == aW {
		goto n
	}
	aX = m.G10
	if g == aX {
		goto n
	}
	aY = m.G5
	if g != aY {
		goto B
	}
n:
	aZ = m.G9
	aa = base.B2i32(g == aZ)
C:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if aa == 0 {
		goto m
	}
	ad = m.G9
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = c
		k = ad
		goto f
	}
	af = m.G9
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = c
	k = af
f:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		o = k
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		o = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	goto c
D:
	aJ = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aJ
	goto j
E:
	if i == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	aD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[202])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if D == 0 {
		goto D
	}
	aF = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = aF
	goto j
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
i:
	v = 0
	ay = m.G1
	az = Fn9435(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ay+46279, v)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < v {
		goto E
	}
	if l2 != 0 {
		c = i
		goto g
	}
	if i != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 46279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 100125
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+99579, b+32)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9343(m, ar+46230, aq, ar+2269)
	a = m.M
	y = 0
	if as == y {
		o = y
		goto c
	}
	j = as
	k = y
	goto f
a:
	ao = m.G1
	Fn9343(m, ao+46230, h, ao+2269)
	a = m.M
	j = c
	k = 0
	goto f
q:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		h = l
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	an = 1590
	if am == 0 {
		ap = s
		aq = an
		goto p
	}
	h = an
	goto a
v:
	N = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if N < 0 {
		s = f
		goto q
	}
	O = N
	goto w
m:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ah = 1592
	a2 = m.G6
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	n = Fn9355(m, a3, b+60, -2147483647)
	a = m.M
	if n == ag {
		h = ah
		goto a
	}
	Fn9469(m, n, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		h = ah
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	ak = 1592
	if aj != 0 {
		h = ak
		goto a
	}
	ap = n
	aq = ak
	goto p
x:
	aT = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aT
	goto y
B:
	Z = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if Z < 0 {
		s = g
		goto q
	}
	aa = Z
	goto C
}
func Fn9833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aV, c, d, aW, aX, aY, aZ, a0, o, P, a1, a2, a3, Q, R, E int32
	var F, a4, x, p, f, a5, a6, b, S, T, a7, a8, U, V, y, W int32
	var a9, X, G, Y, Z, q, ba, bb, bc, bd, H, aa, ab, be, bf, bg int32
	var z, ac, I, ad, ae, af, J, r, s, ag, ah, e, ai, aj, bh, K int32
	var g, t, ak, bi, bj, al, am, an, ao, ap, u, v, A, aq, ar, B int32
	var as, at, L, au, bk, av, C, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, bl, aH, aI, bm, bn, bo, h, i, aJ, j, w, k, l, n int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, N, bp, aU, D, O int32
	_, _, _, _ = a3, bd, bg, bo
	aV = m.G0
	c = aV - 64
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aW {
	case 0:
		goto w
	case 1:
		goto x
	default:
		O = 0
	}
m:
	m.G0 = c + 64
	return O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9724(m, l0)
	a = m.M
	O = D
	goto m
a:
	N = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bp == N {
		D = N
		goto c
	}
	aU = m.G1
	Fn9829(m)
	a = m.M
	Fn9711(m, aU+25400, 227, aU+1923)
	a = m.M
	D = N
	goto c
e:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if j == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a5 <= p {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = *(*int32)(unsafe.Add(a, uint32(a6+p<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = m.G32
	if T == a7 {
		goto A
	}
	a8 = m.G31
	if T != a8 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 2 {
		q = U
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		X = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = a9
C:
	G = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if Y <= 1073741823 {
		ae = Y
		af = y
		J = G
		goto p
	}
	r = y
	s = G
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		u = r
		v = s
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah == 0 {
		an = b
		ao = r
		ap = s
		goto r
	}
	u = r
	v = s
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	if A == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	if B == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		av = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = bk
D:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = av
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	if l2 == F {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	p = a4
	f = E
	goto i
w:
	aX = m.G5
	if l2 == aX {
		goto F
	}
	if l2 == 0 {
		goto a
	}
	aY = m.G1
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+25810)
	a = m.M
	goto a
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = P + 93017
		a1 = m.G39
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, P+7102, c)
		a = m.M
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		p = Q
		f = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
	p = Q
	f = o
	goto i
E:
	x = 0
	if E == x {
		goto a
	}
	j = F
	w = E
	k = x
	l = x
	n = x
	goto e
b:
	aJ = 0
	j = h
	w = f
	k = i
	l = aJ
	n = aJ
	goto e
s:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aG = 0
	bl = Fn9835(m)
	a = m.M
	if bl != 0 {
		h = aG
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aD
	aH = m.G1
	if g != 0 {
		goto G
	}
	aI = 20997
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH + aI
	bm = m.G26
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, aH+42843, c+48)
	a = m.M
	h = aG
	i = g
	goto b
y:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		D = aA
		goto c
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	D = aC
	goto c
r:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	u = ao
	v = ap
	goto d
B:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e != 0 {
		goto I
	}
	h = b
	i = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
	r = af
	s = J
	goto q
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 1
K:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741824 <= ad {
		r = z
		s = I
		goto q
	}
	ae = ad
	af = z
	J = I
	goto p
o:
	if q < 3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	ba = m.G1
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ba+99663, c+16)
	a = m.M
	h = b
	i = 0
	goto b
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 2 {
		goto J
	}
	q = Z
	goto o
L:
	H = 0
	if q < H {
		h = b
		i = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	aa = m.G1
	if q != 0 {
		goto M
	}
	ab = 20997
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa + ab
	be = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, aa+42843, c+32)
	a = m.M
	h = b
	i = H
	goto b
M:
	ab = 100125
	goto N
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	g = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g == 0 {
		aD = 0
		goto s
	}
	t = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if t == 0 {
		aD = 1
		goto s
	}
	ak = 0
	bi = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bj = Fn9834(m, bi)
	a = m.M
	if bj < ak {
		j = ak
		w = f
		k = g
		l = e
		n = t
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		u = g
		v = t
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		u = g
		v = t
		goto d
	}
	an = e
	ao = g
	ap = t
	goto r
G:
	aI = 100125
	goto H
}
func Fn10454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aA, b, aB, w, x, J, aC, aD, h, p, aE, aF, aG, q, K int32
	var n, aH, L, aI, N, aJ, r, aK, aL, aM, O, P, aN, c, aO, y int32
	var Q, R, S, T, aP, aQ, aR, aS, d, k, aT, z, U, V, W, X int32
	var aU, aV, aW, aX, e, i, Y, Z, aa, ab, aY, A, ac, ad, ae, af int32
	var aZ, a0, a1, a2, f, ag, g, ah, ai, aj, ak, al, am, an, a3, a4 int32
	var a5, a6, a7, a8, a9, l, ao, ap, aq, ar, as, at, s, t, B, C int32
	var D, E, F, G, H, au, u, av, aw, j, v, ax, ay, az, o int32
	var ba int64
	_, _, _ = aG, aM, a7
	I = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aB = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	if l3 == I {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 58560
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 100125
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+99579, b+16)
	a = m.M
a:
	az = m.G1
	Fn10278(m, az+58550, 339, az+2424)
	a = m.M
	o = 0
b:
	m.G0 = b + 96
	return o
h:
	if c == 0 {
		goto y
	}
	aO = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[209])))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if S == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		goto i
	}
	aP = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	d = aP
j:
	k = 342
	if d != 0 {
		goto z
	}
	s = 0
	t = k
c:
	B = s
	C = 0
	D = t
k:
	E = B
	F = C
	G = 0
	H = D
l:
	Fn10253(m, E)
	a = m.M
	Fn10253(m, F)
	a = m.M
	Fn10253(m, G)
	a = m.M
	au = m.G1
	Fn10278(m, au+58550, H, au+2424)
	a = m.M
	u = 0
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		j = u
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		j = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		o = j
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		o = j
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		o = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = j
	goto b
B:
	aN = m.Env.PyObject_GetAttr(m, n, L)
	a = m.M
	c = aN
	goto h
C:
	if h == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	aH = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[208])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if N == 0 {
		goto B
	}
	aJ = m.T0[N].(func(*base.Module, int32, int32) int32)(m, n, L)
	a = m.M
	c = aJ
	goto h
f:
	if l2 != 1 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	n = q
	goto e
g:
	aC = m.G1
	aD = Fn10378(m, l3, l1+l2<<2, b+80, b+92, l2, w, aC+58560)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD < 0 {
		goto C
	}
	if l2 != 0 {
		n = h
		goto e
	}
	if h != 0 {
		n = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 58560
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 100125
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+99579, b+48)
	a = m.M
	goto a
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	goto g
y:
	at = m.G1
	Fn10278(m, at+58550, 341, at+2424)
	a = m.M
	j = 0
	goto d
i:
	if R == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aQ != 0 {
		aR = Fn10383(m, c, y)
		a = m.M
		d = aR
		goto j
	}
F:
	aS = Fn10384(m, c, y)
	a = m.M
	d = aS
	goto j
z:
	aT = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[210])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+52))
	W = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if W == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		goto m
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	e = aU
n:
	if e == 0 {
		s = d
		t = k
		goto c
	}
	i = Fn10385(m, d, e)
	a = m.M
	if i == 0 {
		B = d
		C = e
		D = k
		goto k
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
	aY = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[211])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ae == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto q
	}
	aZ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = aZ
r:
	if f != 0 {
		goto G
	}
	ag = 0
	E = ag
	F = ag
	G = i
	H = k
	goto l
m:
	if V == 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aV != 0 {
		aW = Fn10383(m, c, z)
		a = m.M
		e = aW
		goto n
	}
H:
	aX = Fn10384(m, c, z)
	a = m.M
	e = aX
	goto n
q:
	if ad == 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if a0 != 0 {
		a1 = Fn10383(m, c, A)
		a = m.M
		f = a1
		goto r
	}
I:
	a2 = Fn10384(m, c, A)
	a = m.M
	f = a2
	goto r
G:
	g = Fn10385(m, i, f)
	a = m.M
	if g == 0 {
		E = 0
		F = f
		G = i
		H = k
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if am == 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 0 {
		goto K
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = m.G1
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+58385, b)
	a = m.M
	s = g
	t = 343
	goto c
K:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[212])))
	l = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	if l == 0 {
		s = g
		t = 343
		goto c
	}
	ao = Fn10385(m, g, l)
	a = m.M
	if ao == 0 {
		B = g
		C = l
		D = k
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	u = ao
	goto A
}
func Fn10482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, c, aJ, x, C, aK, aL, j, aM, d, D, E, F, k, y, g int32
	var e, G, H, aN, aO, I, aP, aQ, aR, aS, J, K, L, aT, z, aU int32
	var n, N, O, aV, aW, aX, P, f, Q, R, o, aY, aZ, a0, a1, p int32
	var a2, a3, A, B, S, T, U, V, q, l, W, X, a4, a5, b, Y int32
	var Z, aa, ab, ac, ad, ae, af, a6, a7, a8, a9, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, t, as, at, h, u, v, w, i, au int32
	var av, aw, ax, ay, az, aA, aB, r, s, aC, aD, aE, aF, aG, aH int32
	_ = aS
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[213])))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		j = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[213])))
	j = aL
w:
	aM = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[214])))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
x:
	E = 16
	F = 0
	k = F
	y = E
	g = F
y:
	e = *(*int32)(unsafe.Add(a, uint32(d+y)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = m.G14
	if H == aN {
		goto k
	}
	aO = m.G5
	if e == aO {
		goto k
	}
	I = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 21140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, I+20768, c)
	a = m.M
	h = 0
	u = k
	v = g
	w = 579
	i = e
b:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if i == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	if h == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	aA = m.G1
	Fn10278(m, aA+59601, w, aA+2424)
	a = m.M
	aB = 0
	r = u
	s = v
A:
	if j == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if s == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	m.G0 = c + 48
	return aB
m:
	at = 0
	h = at
	u = e
	v = g
	w = as
	i = at
	goto b
n:
	as = 580
	goto m
a:
	aB = t
	r = e
	s = b
	goto A
o:
	t = b
	goto a
B:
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
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		t = ap
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	goto a
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = b
	goto a
k:
	if k == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	L = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[215])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[216])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aT, z, aU)
	a = m.M
	if n == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		f = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	f = n
r:
	Q = 580
	R = 0
	o = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	p = Fn10272(m, o+812352, R, aY, aZ, a0, a1)
	a = m.M
	if p != 0 {
		goto E
	}
	h = f
	u = e
	v = g
	w = Q
	i = R
	goto b
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	aV = m.G18
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, O, aW)
	a = m.M
	if aX == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn10284(m, z)
	a = m.M
	if P == 0 {
		goto n
	}
	f = P
	goto r
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = m.G23
	if a2 == a3 {
		goto G
	}
	q = f
	l = 0
	W = -2147483644
	X = c + E | 4
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	b = Fn10268(m, q, X, W)
	a = m.M
	if l == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if b == 0 {
		as = Q
		goto m
	}
	if g == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	a6 = m.G9
	if b == a6 {
		goto u
	}
	a7 = m.G10
	if b == a7 {
		goto u
	}
	a8 = m.G5
	if b != a8 {
		goto I
	}
u:
	a9 = m.G9
	ai = base.B2i32(b == a9)
J:
	if ai != 0 {
		goto q
	}
	aj = y + 4
	if aj == 28 {
		goto B
	}
	k = e
	y = aj
	g = b
	goto y
G:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
K:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
L:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto v
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = A
	l = B
	W = 5
	X = c + 16
	goto H
I:
	ag = 0
	ah = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if ag <= ah {
		ai = ah
		goto J
	}
	h = ag
	u = e
	v = b
	w = 581
	i = 0
	goto b
	goto q
}
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, V, b, W, r, s, y, t, X, Y, f, k, Z, aa, ab, l int32
	var z, c, ac, A, ad, B, ae, n, af, ag, ah, C, D, ai, d, aj int32
	var E, ak, F, al, am, g, G, H, u, an, ao, v, e, ap, aq, o int32
	var p, I, q, J, K, L, N, O, P, Q, w, R, h, i, S, T int32
	var U, j int32
	var ar int64
	_, _ = ab, ah
	x = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	W = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == x {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 100125
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+99579, b)
	a = m.M
b:
	U = m.G1
	Fn10624(m, U+82224, 135, U+2289)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
i:
	if d == 0 {
		goto a
	}
	aj = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[223])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if F == 0 {
		goto p
	}
	al = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	g = al
q:
	if g == 0 {
		q = d
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[224])))
	v = Fn10622(m, ao, b+60, -2147483647, u)
	a = m.M
	if v == u {
		goto d
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		q = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[225])))
	o = m.Env.PyUnicode_Format(m, aq, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto r
	}
	if 1073741823 < p {
		h = o
		i = c
		goto e
	}
	I = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		h = o
		i = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = o
	i = c
e:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		j = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	goto c
s:
	ai = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	d = ai
	goto i
t:
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	ac = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[222])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if B == 0 {
		goto s
	}
	ae = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	d = ae
	goto i
g:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto f
h:
	t = 0
	X = m.G1
	Y = Fn10751(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, X+84038, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < t {
		goto t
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+99579, b+32)
	a = m.M
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
a:
	Q = m.G1
	Fn10624(m, Q+82224, 136, Q+2289)
	a = m.M
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == w {
		j = w
		goto c
	}
	h = w
	i = R
	goto e
p:
	am = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	g = am
	goto q
l:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
r:
	if 1073741823 < p {
		goto a
	}
	O = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	P = e
	goto l
d:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N == 0 {
		P = g
		goto l
	}
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if g == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, f, b, aT, aU, Q, aV, aW, aX, aY, R, A, aZ, S, a0, a1 int32
	var e, T, U, V, a2, a3, d, W, B, X, Y, Z, aa, a4, a5, ab int32
	var ac, ad, n, a6, ae, a7, C, s, t, u, af, ag, ah, a8, a9, D int32
	var ai, aj, q, k, c, l, ba, bb, ak, bc, E, al, F, am, an, G int32
	var H, ao, ap, bd, be, bf, aq, ar, as, at, au, av, I, v, aw, ax int32
	var J, ay, bg, i, bh, bi, K, L, az, aA, aB, aC, r, aD, o, aE int32
	var N, w, aF, aG, aH, aI, x, aJ, aK, bj, p, bk, aL, bl, aM, y int32
	var aN, aO, g, h, aP, aQ, j, O, bm, aR, z, P int32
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
		P = 0
	}
j:
	m.G0 = f + 16
	return P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10635(m, l0)
	a = m.M
	P = z
	goto j
a:
	O = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == O {
		z = O
		goto d
	}
	aR = m.G1
	Fn10800(m)
	a = m.M
	Fn10624(m, aR+11397, j, aR+2289)
	a = m.M
	z = O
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
	bb = m.G31
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != bb {
		goto x
	}
	if ak <= l {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bc+l<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al < 1073741824 {
		an = al
		G = E
		goto k
	}
	H = E
l:
	av = H
	I = l + 1
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	if v == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		i = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = bg
z:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = m.G23
	if bh == bi {
		goto A
	}
	r = i
	aD = -2147483648
	o = 0
	aE = f + 12
B:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	w = Fn10622(m, r, aE, aD, N)
	a = m.M
	if o == N {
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
	g = 374
	h = c
	goto b
n:
	D = 373
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		g = D
		h = n
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	if l2 == ah {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = a9
	k = a8
	c = ag
	goto c
t:
	aU = m.G5
	if l2 == aU {
		goto E
	}
	Q = 372
	if l2 == 0 {
		j = Q
		goto a
	}
	aV = m.G1
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+25810)
	a = m.M
	j = Q
	goto a
E:
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[226])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if S == 0 {
		goto F
	}
	a0 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, A, R)
	a = m.M
	e = a0
G:
	T = 373
	if e == 0 {
		j = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
H:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a3, f+8, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto h
	}
	B = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		Y = B
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto h
	}
	Y = X
I:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		j = T
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G31
	if aa == a4 {
		goto J
	}
	a5 = m.G32
	if aa != a5 {
		goto K
	}
J:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab <= 1073741823 {
		goto L
	}
	q = 0
	k = 0
	c = d
	goto c
F:
	a1 = m.Env.PyObject_GetAttr(m, A, R)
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
	af = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ae == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = a7
	s = -1
	t = ae
	u = n
	goto o
L:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	ad = 0
	C = ac
	s = ad
	t = ad
	u = d
	goto o
D:
	g = 376
	h = ag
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
	P = aM
	goto j
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		z = as
		goto d
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	z = au
	goto d
w:
	ao = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ao != 0 {
		av = ao
		I = l
		goto y
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto e
	}
	bd = m.G27
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn10647(m, ap, be)
	a = m.M
	if bf != 0 {
		goto N
	}
	g = 373
	h = c
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
	H = G
	goto l
x:
	if ak <= l {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		H = F
		goto l
	}
	an = am
	G = F
	goto k
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
A:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
O:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
P:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	r = K
	aD = 1
	o = L
	aE = f + 8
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
func Fn11156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ap, b, aq, t, u, z, ar, as, h, o, at, au, av, p, A int32
	var c, aw, B, ax, C, ay, q, az, aA, aB, D, E, aC, j, F, G int32
	var aD, H, I, aE, aF, f, J, K, n, aG, L, aH, N, aI, aJ, d int32
	var O, v, aK, aL, k, P, w, Q, R, S, r, T, U, V, W, aM int32
	var X, aN, Y, aO, aP, e, Z, aa, ab, aQ, aR, ac, ad, x, ae, af int32
	var ag, l, ah, ai, aj, ak, g, al, i, am, an, ao, s int32
	var aS int64
	_, _ = av, aB
	y = 0
	ap = m.G0
	b = ap - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aq = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == y {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43814
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 100125
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+99579, b)
	a = m.M
b:
	ao = m.G1
	Fn10885(m, ao+43731, 776, ao+2805)
	a = m.M
	s = 0
e:
	m.G0 = b + 64
	return s
j:
	if j != 0 {
		goto r
	}
	g = 777
a:
	al = m.G1
	Fn10885(m, al+43731, g, al+2805)
	a = m.M
	i = 0
c:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		s = i
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = i
	goto e
s:
	aC = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	j = aC
	goto j
t:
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
d:
	aw = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[229])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if C == 0 {
		goto s
	}
	ay = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	j = ay
	goto j
h:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	c = p
	goto d
i:
	ar = m.G1
	as = Fn11038(m, l3, l1+l2<<2, b+56, b+52, l2, t, ar+43814)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as < 0 {
		goto t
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 43814
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 100125
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+99579, b+32)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
r:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aD = m.G5
	if j != aD {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
w:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	n = 778
	if f == 0 {
		g = n
		goto a
	}
	aG = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[229])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if N == 0 {
		goto x
	}
	aI = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aI
y:
	if d != 0 {
		goto z
	}
	l = 0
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
	if l == 0 {
		g = n
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		g = n
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		g = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	goto a
v:
	aM = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[229])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if Y == 0 {
		goto A
	}
	aO = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	e = aO
B:
	Z = 779
	if e == 0 {
		g = Z
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
C:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ac = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto f
	}
	x = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		af = x
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto f
	}
	af = ae
D:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ac != 0 {
		i = ac
		goto c
	}
	g = Z
	goto a
x:
	aJ = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aJ
	goto y
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
E:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), v)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		R = w
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
F:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if k == 0 {
		l = v
		goto m
	}
	r = Fn11085(m, f, k, 0)
	a = m.M
	if r == 0 {
		l = k
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		i = r
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		i = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = r
	goto c
A:
	aP = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	e = aP
	goto B
}
func Fn11393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, u, v, C, w, aq, ar, f, n, as, at, au, o int32
	var D, e, g, av, aw, ax, p, ay, az, aA, E, F, G, H, I, q int32
	var x, aB, aC, aD, J, K, aE, aF, d, L, N, O, P, aG, aH, j int32
	var Q, y, R, S, T, U, aI, aJ, c, V, W, aK, aL, aM, X, Y int32
	var Z, z, aa, A, ab, h, r, s, ac, ad, ae, af, ag, ah, k, ai int32
	var aj, ak, al, i, t, am, an, l int32
	var aN int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == B {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 5427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 100125
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+99579, b)
	a = m.M
a:
	ak = m.G1
	Fn11290(m, ak+5341, 118, ak+2615)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		l = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		l = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = i
	goto c
e:
	al = m.G1
	Fn11290(m, al+5341, 119, al+2615)
	a = m.M
	i = 0
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 68
	I = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[233])))
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[234])))
	if x != aB {
		goto v
	}
	J = 24
w:
	K = *(*int32)(unsafe.Add(a, uint32(q+J)))
	if K == 0 {
		goto k
	}
	aE = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, H, -2147483646, 0)
	a = m.M
	d = aE
x:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if d == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
y:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	y = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		S = y
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto f
	}
	S = R
z:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483646), int32(0))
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
	if c == 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G31
	if aK != aL {
		goto n
	}
	aM = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if aM == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		h = c
		goto C
	}
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aa = c
	A = Y
D:
	if 1073741823 < A {
		goto o
	}
	ab = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	h = aa
C:
	r = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto E
	}
	if 1073741823 < s {
		k = r
		goto g
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = r
g:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		i = k
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		i = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = k
	goto d
F:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto t
	}
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+41105)
	a = m.M
	goto e
i:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto h
j:
	w = 0
	aq = m.G1
	ar = Fn11373(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, aq+5427, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < w {
		goto F
	}
	if l2 != 0 {
		e = f
		goto h
	}
	if f != 0 {
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 5427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+99579, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
k:
	aF = m.Env.PyObject_VectorcallDict(m, q, H, int32(-2147483646), int32(0))
	a = m.M
	d = aF
	goto x
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aC&8 == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	J = aD
	goto w
p:
	k = 0
	goto g
B:
	ah = m.G1
	Fn11290(m, ah+5341, 120, ah+2615)
	a = m.M
	goto p
b:
	ag = m.G1
	Fn11290(m, ag+5341, 120, ag+2615)
	a = m.M
	goto p
q:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto b
E:
	if 1073741823 < s {
		goto b
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto b
	}
	af = h
	goto q
I:
	if 1073741823 < z {
		goto b
	}
	ad = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		af = c
		goto q
	}
	goto b
n:
	Z = m.Env.PySequence_List(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		goto I
	}
	aa = Z
	A = z
	goto D
}
func Fn11607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, D, ay, E, w, x, F, y, G, az, aA, H, o, I, z int32
	var aB, p, aC, aD, aE, q, J, K, r, L, A, B, N, s, O, c int32
	var aF, C, aG, aH, aI, aJ, aK, f, aL, P, Q, R, aM, aN, aO, t int32
	var S, T, U, V, W, l, d, X, aP, aQ, g, h, Y, Z, aa, aR int32
	var ab, ac, ad, ae, af, aS, aT, aU, aV, aW, ag, aX, ah, aY, aZ, ai int32
	var aj, ak, al, i, j, am, an, ao, ap, aq, ar, e, as, k, u, at int32
	var au, v, av, aw, n int32
	var a0 int64
	_, _, _ = aE, aL, aO
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 76841
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	P = f + 4790
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if l2 < 1 {
		goto A
	}
	Q = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	if l2 < 1 {
		goto C
	}
	R = f + 20997
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, f+99579, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	U = m.G1
	Fn11523(m, U+72369, 22, U+2439)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = k
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		n = k
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = k
	goto c
a:
	as = m.G1
	Fn11523(m, as+72369, e, as+2439)
	a = m.M
	k = 0
	goto g
i:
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
	if i == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if j == 0 {
		e = l
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		e = l
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = l
	goto a
o:
	aW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[240])))
	aX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if ah == 0 {
		goto E
	}
	aY = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, C, ag, c)
	a = m.M
	ai = aY
F:
	if 0 <= ai {
		goto G
	}
	e = 24
	goto a
p:
	if W == 0 {
		goto q
	}
	l = 23
	d = m.Env.PySet_New(m, c)
	a = m.M
	if d == 0 {
		e = l
		goto a
	}
	X = 0
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[242])))
	g = Fn11518(m, aQ)
	a = m.M
	if g != 0 {
		goto H
	}
	i = 0
	j = X
	goto i
I:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= V {
		W = V
		goto p
	}
	e = 23
	goto a
d:
	aF = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[239])))
	if aG == 0 {
		goto o
	}
	aH = m.G9
	if c == aH {
		goto r
	}
	aI = m.G10
	if c == aI {
		goto r
	}
	aJ = m.G5
	if c != aJ {
		goto I
	}
r:
	aK = m.G9
	W = base.B2i32(c == aK)
	goto p
k:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto J
	default:
		goto x
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	az = m.G1
	aA = Fn11608(m, l3, l1+l2<<2, b+56, b+72, l2, w, az+76841)
	a = m.M
	if aA < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		z = H
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(E)+8))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
K:
	if l2 != 0 {
		c = z
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB != 0 {
		c = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 100125
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+99579, b+32)
	a = m.M
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto l
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		c = A
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(E)+8))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto d
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	A = r
	goto s
y:
	P = f + 5543
	goto z
A:
	Q = 1
	goto B
C:
	R = f + 100125
	goto D
q:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[241])))
	aU = m.G37
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn11557(m, aV, aT, 0)
	a = m.M
	e = 23
	goto a
H:
	h = m.Env.PySet_New(m, g)
	a = m.M
	if h == 0 {
		i = g
		j = X
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aa = 0
	aR = m.Env.PyObject_RichCompare(m, d, h, int32(1))
	a = m.M
	ab = Fn11609(m, aR)
	a = m.M
	if !(aa <= ab) {
		i = aa
		j = h
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if ab != 0 {
		goto o
	}
	goto q
E:
	aZ = m.Env.PyObject_SetAttr(m, C, ag, c)
	a = m.M
	ai = aZ
	goto F
G:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		k = aj
		goto g
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	k = al
	goto g
}
func Fn11614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, A, am, o, B, t, C, u, D, an, ao, v, E, w, F int32
	var p, ap, aq, ar, as, at, G, x, y, H, au, I, J, z, d, e int32
	var av, aw, ax, ay, K, g, c, f, az, aA, h, L, N, aB, aC, i int32
	var O, P, Q, R, j, S, T, U, V, aD, aE, W, X, Y, Z, aa int32
	var ab, k, ac, ad, ae, af, l, q, aF, aG, aH, r, ag, ah, s, ai int32
	var aj, ak, n int32
	var aI int64
	_, _ = ar, aH
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aI = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto i
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 48844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+99579, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn11523(m, ak+48814, 26, ak+2439)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 48844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 20997
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+99579, b+32)
	a = m.M
	goto c
v:
	l = d + 2
	goto a
w:
	l = d + 3
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 2
	if 1073741821 < f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 3
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if h == 0 {
		j = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	if i != 0 {
		goto y
	}
	j = 0
x:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b:
	ab = m.G1
	Fn11523(m, ab+48814, 30, ab+2439)
	a = m.M
	k = 0
z:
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
	if g == 0 {
		n = k
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		n = k
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = k
	goto e
p:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
B:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		l = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto B
	}
	z = I
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = z
	e = b + 72 + z<<2
C:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av == 0 {
		l = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aw != 0 {
		goto D
	}
	l = d + 1
	goto a
s:
	as = m.G1
	at = Fn11608(m, l3, B, b+56, b+72, l2, o, as+48844)
	a = m.M
	if at < 0 {
		goto c
	}
	goto p
i:
	if l2 != 2 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	an = m.G1
	ao = Fn11608(m, l3, B, b+56, b+72, l2, o, an+48844)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
D:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ax == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ay == 0 {
		goto w
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto C
	}
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if W != 0 {
		k = W
		goto z
	}
	goto b
	goto b
}
