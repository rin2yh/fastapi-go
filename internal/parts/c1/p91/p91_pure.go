//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p90"
	"math"
	"unsafe"
)

func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aM, b, L, y, z, N, A, O, B, P, C, aN, aO, aP, aQ int32
	var Q, aR, aS, aT, D, aU, E, R, S, F, T, G, U, aV, V, aW int32
	var aX, h, aY, W, X, aZ, a0, a1, Y, a2, a3, a4, H, a5, i, Z int32
	var aa, a6, a7, a8, ab, d, a9, ac, ba, ad, bb, bc, f, o, ae, bd int32
	var be, j, k, af, ag, I, J, ah, ai, e, c, p, q, bf, bg, g int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, l int32
	var r, ay, az, s, aA, aB, t, aC, aD, aE, u, bh, bi, bj, v, aF int32
	var aG, w, aH, aI, x, aJ, aK, aL, n int32
	var bk, bl int64
	_, _, _ = aY, a1, bj
	K = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	if l3 == K {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 54232
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	aY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	W = h + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto B
	}
	X = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, h+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aL = m.G1
	Fn262(m, aL+54143, 123, aL+2556)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 54232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+94797, b+32)
	a = m.M
	goto e
b:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a4, H, a5)
	a = m.M
	if i == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		d = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	d = i
r:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto E
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	f = bb
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < o {
		goto s
	}
	ae = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = m.G21
	if bd == be {
		goto H
	}
	e = f
	c = 0
	p = b + 80 | 4
	q = -2147483646
h:
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bg = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	if g == 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
J:
	ak = m.Env.PyObject_Vectorcall(m, e, p, q, g)
	a = m.M
	if c == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ak == 0 {
		goto a
	}
	l = ak
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		n = l
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		n = l
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = l
	goto d
m:
	switch l2 + -2 {
	case 0:
		S = 1
		goto v
	case 1:
		goto L
	default:
		goto y
	}
n:
	C = 0
	aN = m.G1
	aO = Fn309(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+54232, C)
	a = m.M
	if aO < C {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		goto M
	}
	aQ = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto N
	}
	aR = m.G12
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
N:
	aS = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
M:
	if 1 < uint32(l2) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aT == 0 {
		aE = l2
		goto q
	}
	D = l2 + 1
	if D == 2 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aU == 0 {
		aE = D
		goto q
	}
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto o
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto p
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if S == 0 {
		goto b
	}
	aV = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto T
	}
	aW = m.G12
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
T:
	aX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	goto b
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	S = 0
	goto v
z:
	W = h + 7675
	goto A
B:
	X = 2
	goto C
a:
	ax = m.G1
	Fn262(m, ax+54143, 124, ax+2556)
	a = m.M
	l = 0
	goto K
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, aa, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn268(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	d = ab
	goto r
E:
	bc = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	f = bc
	goto F
w:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
G:
	if 1073741823 < o {
		goto a
	}
	av = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto a
	}
	aw = d
	goto w
H:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
X:
	I = 3
	J = b + 80
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	p = J
	q = I
	goto h
I:
	if c == 0 {
		goto l
	}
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
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		aw = e
		goto w
	}
	goto a
	goto a
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aM, b, L, y, z, N, A, O, B, P, C, aN, aO, aP, aQ int32
	var Q, aR, aS, aT, D, aU, E, R, S, F, T, G, U, aV, V, aW int32
	var aX, h, aY, W, X, aZ, a0, a1, Y, a2, a3, a4, H, a5, i, Z int32
	var aa, a6, a7, a8, ab, d, a9, ac, ba, ad, bb, bc, f, o, ae, bd int32
	var be, j, k, af, ag, I, J, ah, ai, e, c, p, q, bf, bg, g int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, l int32
	var r, ay, az, s, aA, aB, t, aC, aD, aE, u, bh, bi, bj, v, aF int32
	var aG, w, aH, aI, x, aJ, aK, aL, n int32
	var bk, bl int64
	_, _, _ = aY, a1, bj
	K = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	if l3 == K {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 20486
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	aY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	W = h + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto B
	}
	X = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, h+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aL = m.G1
	Fn262(m, aL+20455, 126, aL+2556)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 20486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+94797, b+32)
	a = m.M
	goto e
b:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a4, H, a5)
	a = m.M
	if i == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		d = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	d = i
r:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto E
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	f = bb
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < o {
		goto s
	}
	ae = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = m.G21
	if bd == be {
		goto H
	}
	e = f
	c = 0
	p = b + 80 | 4
	q = -2147483646
h:
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bg = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	if g == 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
J:
	ak = m.Env.PyObject_Vectorcall(m, e, p, q, g)
	a = m.M
	if c == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ak == 0 {
		goto a
	}
	l = ak
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		n = l
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		n = l
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = l
	goto d
m:
	switch l2 + -2 {
	case 0:
		S = 1
		goto v
	case 1:
		goto L
	default:
		goto y
	}
n:
	C = 0
	aN = m.G1
	aO = Fn309(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+20486, C)
	a = m.M
	if aO < C {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		goto M
	}
	aQ = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto N
	}
	aR = m.G12
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
N:
	aS = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
M:
	if 1 < uint32(l2) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aT == 0 {
		aE = l2
		goto q
	}
	D = l2 + 1
	if D == 2 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aU == 0 {
		aE = D
		goto q
	}
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto o
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto p
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if S == 0 {
		goto b
	}
	aV = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto T
	}
	aW = m.G12
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
T:
	aX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	goto b
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	S = 0
	goto v
z:
	W = h + 7675
	goto A
B:
	X = 2
	goto C
a:
	ax = m.G1
	Fn262(m, ax+20455, 127, ax+2556)
	a = m.M
	l = 0
	goto K
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, aa, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn268(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	d = ab
	goto r
E:
	bc = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	f = bc
	goto F
w:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
G:
	if 1073741823 < o {
		goto a
	}
	av = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto a
	}
	aw = d
	goto w
H:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
X:
	I = 3
	J = b + 80
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	p = J
	q = I
	goto h
I:
	if c == 0 {
		goto l
	}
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
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		aw = e
		goto w
	}
	goto a
	goto a
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, n, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, o, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var p, N, O, P, Q, ai, a7, aj, ak, d, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, q, at, au, i int32
	var av, aw, ax, ay, az, aA, e, r, aB, aC, s, aD, aE, t, aF, aG int32
	var u, aH, aI, j, v, bg, bh, bi, w, aJ, aK, x, aL, aM, y, aN int32
	var aO, z, aP, aQ, aR, k int32
	var aS, bj, bk, l int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+94797, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aR = m.G1
	Fn649(m, aR+82090, 65, aR+1288)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+94797, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 44 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+817908+ak<<2)+636))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a8 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	q = Fn654(m, bb, ba+218, bc, c, bd, be, bf)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = q
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		k = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn761(m, l3, R, b+64, b+96, l2, n, a0+82336)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn761(m, l3, R, b+64, b+96, l2, n, aV+82336)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = aA
	goto f
j:
	av = m.G1
	Fn649(m, av+82090, 65, av+1288)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		e = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		e = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, c, a8, q, r, L, a9, ba, bb, N, bc, bd, O, P, w, be int32
	var Q, b, C, R, l, bf, bg, S, bh, D, T, E, U, F, V, G int32
	var W, X, bi, bj, bk, Y, Z, aa, ab, ac, ad, ae, x, af, ag, ah int32
	var bl, H, bm, u, ai, aj, bn, bo, bp, ak, e, bq, br, I, J, al int32
	var am, an, ao, v, ap, aq, s, bs, ar, d, as, at, au, av, aw, bt int32
	var bu, bv, bw, ax, ay, az, aA, aB, bx, aC, K, by, aD, bz, bA, f int32
	var y, bB, aE, bC, aF, bD, bE, h, aG, aH, bF, z, aI, bG, bH, bI int32
	var bJ, aJ, bK, aK, bL, bM, g, bN, aL, bO, aM, bP, bQ, t, aN, aO int32
	var aP, aQ, aR, aS, bR, aT, bS, aU, bT, aV, bU, bV, aW, A, B, aX int32
	var i, j, k, n, aY, aZ, a0, a1, a2, a3, o, bW, a4, a5, p, a6 int32
	_, _ = bb, bI
	a7 = m.G0
	c = a7 - 32
	m.G0 = c
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a8 != 0 {
		a6 = 0
		goto z
	}
	if l2 != 0 {
		goto A
	}
	o = 1198
a:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW != 0 {
		goto B
	}
	p = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	a6 = p
z:
	m.G0 = c + 32
	return a6
A:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = L + 85806
		a9 = m.G37
		ba = *(*int32)(unsafe.Add(a, uint32(a9)))
		bb = m.Env.PyErr_Format(m, ba, L+9457, c)
		a = m.M
		o = 1199
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = m.G30
	if N == bc {
		goto C
	}
	bd = m.G31
	if N != bd {
		goto D
	}
C:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		P = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	P = 0
E:
	b = r
	C = P
	R = 0
F:
	l = R
G:
	if C != 0 {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G30
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf != bg {
		goto I
	}
	if S <= l {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(bh+l<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T < 1073741824 {
		F = D
		V = T
		goto i
	}
	G = D
j:
	ad = G
	ae = l + 1
J:
	x = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ad
	if x == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	ah = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if u == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		e = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	e = u
k:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G21
	if bq == br {
		goto L
	}
	v = e
	ap = -2147483647
	aq = c + 28
	s = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	bs = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bs
	ar = 0
	d = Fn1802(m, v, aq, ap, ar)
	a = m.M
	if s == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aw = 1197
	if d == 0 {
		A = aw
		B = b
		goto d
	}
	bt = m.G12
	if d == bt {
		goto m
	}
	bu = m.G11
	if d == bu {
		goto m
	}
	bv = m.G5
	if d != bv {
		goto N
	}
m:
	bw = m.G12
	az = base.B2i32(d == bw)
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if az == 0 {
		goto o
	}
	bx = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aD == 0 {
		goto P
	}
	bz = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, K, aC)
	a = m.M
	f = bz
Q:
	y = 1198
	if f == 0 {
		A = y
		B = b
		goto d
	}
	bB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[22])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aF == 0 {
		goto R
	}
	bD = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	h = bD
S:
	if h != 0 {
		goto T
	}
	i = 0
	j = f
	k = y
	n = b
e:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if j == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		o = k
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		o = k
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		o = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = k
	goto a
d:
	aX = 0
	i = aX
	j = aX
	k = A
	n = B
	goto e
q:
	A = 1199
	B = aW
	goto d
D:
	w = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if w == 0 {
		o = 1199
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+112))
	if Q == 0 {
		aW = w
		goto q
	}
	b = w
	C = Q
	R = -1
	goto F
r:
	A = 1197
	B = b
	goto d
s:
	i = h
	j = 0
	k = y
	n = b
	goto e
U:
	bR = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aT {
		goto V
	}
	bS = m.G12
	*(*int32)(unsafe.Add(a, uint32(bS))) = aT + 1
V:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = m.G12
	if 1073741823 < aU {
		p = bT
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	bU = m.G12
	if aV != 0 {
		p = bU
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bV = m.G12
	p = bV
	goto b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	aa = m.G11
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		p = aa
		goto b
	}
	ac = m.G11
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	p = ac
	goto b
H:
	W = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		ae = l
		goto J
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto c
	}
	bi = m.G25
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn1841(m, X, bj)
	a = m.M
	if bk == 0 {
		aW = b
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
	G = F
	goto j
I:
	if S <= l {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+16+l<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		G = E
		goto j
	}
	F = E
	V = U
	goto i
K:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto W
	}
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, aj, bo)
	a = m.M
	if bp == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ak = Fn1813(m, H)
	a = m.M
	if ak == 0 {
		goto r
	}
	e = ak
	goto k
L:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
X:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
Y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	v = I
	ap = 2
	aq = c + 24
	s = J
	goto M
N:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ay < ax {
		i = ax
		j = d
		k = aw
		n = b
		goto e
	}
	az = ay
	goto O
o:
	goto U
P:
	bA = m.Env.PyObject_GetAttr(m, K, aC)
	a = m.M
	f = bA
	goto Q
R:
	bE = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	h = bE
	goto S
T:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	z = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if z == 0 {
		aI = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI + 62764
		bG = m.G16
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, aI+55760, c+16)
		a = m.M
		goto s
	}
	bJ = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[21])))
	bK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aK == 0 {
		goto Z
	}
	bL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, z, aJ)
	a = m.M
	g = bL
aa:
	if g == 0 {
		goto s
	}
	bN = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[22])))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aM == 0 {
		goto ab
	}
	bP = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, g, aL)
	a = m.M
	t = bP
ac:
	if t == 0 {
		i = h
		j = g
		k = y
		n = b
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if h == t {
		l = ae
		goto G
	}
	goto o
Z:
	bM = m.Env.PyObject_GetAttr(m, z, aJ)
	a = m.M
	g = bM
	goto aa
ab:
	bQ = m.Env.PyObject_GetAttr(m, g, aL)
	a = m.M
	t = bQ
	goto ac
B:
	a4 = 0
	Fn2095(m, a4)
	a = m.M
	a5 = m.G1
	Fn1806(m, a5+31976, o, a5+2056)
	a = m.M
	p = a4
	goto b
}
func Fn2277(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G57
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G57
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn2836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aM, b, Q, p, R, A, S, B, T, C, U, aN, aO, D, V int32
	var E, W, F, X, q, aP, aQ, aR, aS, aT, Y, Z, G, H, aU, I int32
	var J, g, h, aV, aW, aX, aY, aa, ab, i, aZ, K, a0, k, ac, ad int32
	var a1, a2, a3, ae, c, a4, af, a5, ag, a6, a7, d, r, ah, a8, a9 int32
	var L, N, ai, aj, ak, al, j, l, am, an, ba, bb, ao, s, ap, aq int32
	var ar, as, at, au, bc, bd, av, aw, O, ax, e, ay, f, t, az, aA int32
	var u, aB, aC, v, aD, aE, n, w, be, bf, bg, x, aF, aG, y, aH int32
	var aI, z, aJ, aK, aL, o int32
	var bh, bi int64
	_, _ = aR, bg
	P = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == P {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 53734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+94797, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aL = m.G1
	Fn2738(m, aL+53658, 34, aL+2209)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 53734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+94797, b+32)
	a = m.M
	goto c
z:
	n = h + 2
	goto b
A:
	n = h + 3
	goto b
B:
	n = l2 + H
	goto b
f:
	ab = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, K, a0)
	a = m.M
	if k == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
p:
	a4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[27])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ag == 0 {
		goto D
	}
	a6 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = a6
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < r {
		goto q
	}
	ah = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G21
	if a8 == a9 {
		goto G
	}
	j = 0
	l = d
	am = b + 68
	an = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	ao = 0
	s = Fn2751(m, l, am, an, ao)
	a = m.M
	if j == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if s != 0 {
		goto I
	}
	e = 36
a:
	ay = m.G1
	Fn2738(m, ay+53658, e, ay+2209)
	a = m.M
	f = 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		o = f
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		o = f
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = f
	goto e
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto J
	}
	G = b + 80 + l2<<2
	H = 0
K:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		goto B
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto K
	}
	J = l2 + I
J:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + J<<2
	h = J
L:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV == 0 {
		n = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aW != 0 {
		goto M
	}
	n = h + 1
	goto b
w:
	aS = m.G1
	aT = Fn2828(m, l3, R, b+64, b+80, l2, p, aS+53734)
	a = m.M
	if aT < 0 {
		goto c
	}
	goto s
m:
	if l2 != 3 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aN = m.G1
	aO = Fn2828(m, l3, R, b+64, b+80, l2, p, aN+53734)
	a = m.M
	if aO < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aX == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aY == 0 {
		goto A
	}
	aa = h + 4
	if aa != 3 {
		g = g + 16
		h = aa
		goto L
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ad, a2)
	a = m.M
	if a3 != 0 {
		goto T
	}
	e = 36
	goto a
t:
	ae = Fn2759(m, K)
	a = m.M
	if ae != 0 {
		c = ae
		goto p
	}
	e = 36
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	a7 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = a7
	goto E
F:
	O = 36
	if 1073741823 < r {
		e = O
		goto a
	}
	ax = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = O
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
V:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	j = N
	l = L
	am = b + 64
	an = 2
	goto H
I:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = m.G20
	if bc != bd {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		f = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	f = i
	goto j
W:
	aw = m.Env.PyObject_Str(m, i)
	a = m.M
	if aw != 0 {
		f = aw
		goto j
	}
	e = 40
	goto a
}
func Fn3036(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, x, aZ, y, z, c, A, B, a0, C, D, d, E, F, a1 int32
	var G, H, e, I, J, a2, K, L, f, N, O, a3, P, Q, g, R int32
	var S, a4, T, U, h, V, W, a5, X, Y, i, Z, aa, a6, ab, ac int32
	var j, ad, ae, a7, af, ag, k, ah, ai, a8, aj, ak, l, al, am, a9 int32
	var an, ao, n, ap, aq, ba, ar, as, o, at, au, bb, av, aw, p, ax int32
	var ay, bc, az, aA, q, aB, aC, bd, aD, aE, r, aF, aG, be, aH, aI int32
	var s, aJ, aK, bf, aL, aM, t, aN, aO, bg, aP, aQ, u, aR, aS, bh int32
	var aT, aU, v, aV, aW, bi, aX, aY int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		aZ = m.G5
		*(*int32)(unsafe.Add(a, uint32(aZ))) = x + 1
	}
	if b == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		a0 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a0))) = B + 1
	}
	if c == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		a1 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a1))) = F + 1
	}
	if d == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		a2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a2))) = J + 1
	}
	if e == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		a3 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a3))) = O + 1
	}
	if f == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
	} else {
		a4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a4))) = S + 1
	}
	if g == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = U
			if U != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
	} else {
		a5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
	}
	if h == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Y
			if Y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
	} else {
		a6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a6))) = aa + 1
	}
	if i == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ac
			if ac != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
	} else {
		a7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a7))) = ae + 1
	}
	if j == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ag
			if ag != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
	} else {
		a8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a8))) = ai + 1
	}
	if k == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ak
			if ak != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
	} else {
		a9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a9))) = am + 1
	}
	if l == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ao
			if ao != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
	} else {
		ba = m.G5
		*(*int32)(unsafe.Add(a, uint32(ba))) = aq + 1
	}
	if n == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = as
			if as != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
	} else {
		bb = m.G5
		*(*int32)(unsafe.Add(a, uint32(bb))) = au + 1
	}
	if o == 0 {
	} else {
		av = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aw
			if aw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
	} else {
		bc = m.G5
		*(*int32)(unsafe.Add(a, uint32(bc))) = ay + 1
	}
	if p == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aA
			if aA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
	} else {
		bd = m.G5
		*(*int32)(unsafe.Add(a, uint32(bd))) = aC + 1
	}
	if q == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aD {
		} else {
			aE = aD + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aE
			if aE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
	} else {
		be = m.G5
		*(*int32)(unsafe.Add(a, uint32(be))) = aG + 1
	}
	if r == 0 {
	} else {
		aH = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aH {
		} else {
			aI = aH + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aI
			if aI != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
	} else {
		bf = m.G5
		*(*int32)(unsafe.Add(a, uint32(bf))) = aK + 1
	}
	if s == 0 {
	} else {
		aL = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aL {
		} else {
			aM = aL + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aM
			if aM != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
	} else {
		bg = m.G5
		*(*int32)(unsafe.Add(a, uint32(bg))) = aO + 1
	}
	if t == 0 {
	} else {
		aP = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aP {
		} else {
			aQ = aP + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aQ
			if aQ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
	} else {
		bh = m.G5
		*(*int32)(unsafe.Add(a, uint32(bh))) = aS + 1
	}
	if u == 0 {
	} else {
		aT = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aT {
		} else {
			aU = aT + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aU
			if aU != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
	} else {
		bi = m.G5
		*(*int32)(unsafe.Add(a, uint32(bi))) = aW + 1
	}
	if v == 0 {
	} else {
		aX = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aX {
		} else {
			aY = aX + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aY
			if aY != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3145(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, x, aZ, y, z, c, A, B, a0, C, D, d, E, F, a1 int32
	var G, H, e, I, J, a2, K, L, f, N, O, a3, P, Q, g, R int32
	var S, a4, T, U, h, V, W, a5, X, Y, i, Z, aa, a6, ab, ac int32
	var j, ad, ae, a7, af, ag, k, ah, ai, a8, aj, ak, l, al, am, a9 int32
	var an, ao, n, ap, aq, ba, ar, as, o, at, au, bb, av, aw, p, ax int32
	var ay, bc, az, aA, q, aB, aC, bd, aD, aE, r, aF, aG, be, aH, aI int32
	var s, aJ, aK, bf, aL, aM, t, aN, aO, bg, aP, aQ, u, aR, aS, bh int32
	var aT, aU, v, aV, aW, bi, aX, aY int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		aZ = m.G5
		*(*int32)(unsafe.Add(a, uint32(aZ))) = x + 1
	}
	if b == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		a0 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a0))) = B + 1
	}
	if c == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		a1 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a1))) = F + 1
	}
	if d == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		a2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a2))) = J + 1
	}
	if e == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		a3 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a3))) = O + 1
	}
	if f == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
	} else {
		a4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a4))) = S + 1
	}
	if g == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = U
			if U != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
	} else {
		a5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
	}
	if h == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Y
			if Y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
	} else {
		a6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a6))) = aa + 1
	}
	if i == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ac
			if ac != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
	} else {
		a7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a7))) = ae + 1
	}
	if j == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ag
			if ag != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
	} else {
		a8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a8))) = ai + 1
	}
	if k == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ak
			if ak != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
	} else {
		a9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a9))) = am + 1
	}
	if l == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ao
			if ao != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
	} else {
		ba = m.G5
		*(*int32)(unsafe.Add(a, uint32(ba))) = aq + 1
	}
	if n == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = as
			if as != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
	} else {
		bb = m.G5
		*(*int32)(unsafe.Add(a, uint32(bb))) = au + 1
	}
	if o == 0 {
	} else {
		av = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aw
			if aw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
	} else {
		bc = m.G5
		*(*int32)(unsafe.Add(a, uint32(bc))) = ay + 1
	}
	if p == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aA
			if aA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
	} else {
		bd = m.G5
		*(*int32)(unsafe.Add(a, uint32(bd))) = aC + 1
	}
	if q == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aD {
		} else {
			aE = aD + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aE
			if aE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
	} else {
		be = m.G5
		*(*int32)(unsafe.Add(a, uint32(be))) = aG + 1
	}
	if r == 0 {
	} else {
		aH = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aH {
		} else {
			aI = aH + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aI
			if aI != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
	} else {
		bf = m.G5
		*(*int32)(unsafe.Add(a, uint32(bf))) = aK + 1
	}
	if s == 0 {
	} else {
		aL = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aL {
		} else {
			aM = aL + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aM
			if aM != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
	} else {
		bg = m.G5
		*(*int32)(unsafe.Add(a, uint32(bg))) = aO + 1
	}
	if t == 0 {
	} else {
		aP = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aP {
		} else {
			aQ = aP + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aQ
			if aQ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
	} else {
		bh = m.G5
		*(*int32)(unsafe.Add(a, uint32(bh))) = aS + 1
	}
	if u == 0 {
	} else {
		aT = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aT {
		} else {
			aU = aT + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aU
			if aU != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
	} else {
		bi = m.G5
		*(*int32)(unsafe.Add(a, uint32(bi))) = aW + 1
	}
	if v == 0 {
	} else {
		aX = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aX {
		} else {
			aY = aX + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aY
			if aY != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aK, b, aL, F, G, T, aM, aN, k, u, aO, aP, aQ, v, U int32
	var w, H, V, aR, c, aS, W, aT, X, aU, x, aV, aW, aX, Y, Z int32
	var aY, f, aa, I, aZ, l, a0, a1, J, a2, a3, a4, i, a5, a6, a7 int32
	var a8, a9, K, ab, ac, ad, ae, ba, n, af, ag, bb, y, bc, ah, bd int32
	var be, d, o, L, bf, ai, aj, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, z, ak, br, A, N, al, g, bs, am, bt, an, bu, bv, e int32
	var O, bw, ao, ap, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, B int32
	var bI, C, P, aq, h, bJ, bK, ar, bL, bM, as, at, au, av, aw, D int32
	var ax, ay, az, aA, bN, aB, bO, bP, Q, R, aC, aD, p, q, r, s int32
	var aE, j, aF, aG, E, aH, aI, aJ, t int32
	var bQ int64
	_, _ = aQ, aX
	S = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aL = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == S {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 55071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 95378
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, x+94797, b)
	a = m.M
a:
	aJ = m.G1
	Fn4018(m, aJ+55048, 184, aJ+2956)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
m:
	aa = 188
	I = 0
	if f == I {
		R = aa
		goto g
	}
	aZ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	a0 = m.G5
	if l != a0 {
		goto z
	}
	a1 = m.G5
	if f != a1 {
		goto d
	}
	n = 0
e:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if n == 0 {
		goto A
	}
	bc = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[30])))
	if y == 0 {
		goto B
	}
	bd = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bd
C:
	o = 187
	if d == 0 {
		R = o
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G20
	if L != bf {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto E
	}
	g = d
h:
	bs = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[32])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if an == 0 {
		goto F
	}
	bu = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	e = bu
G:
	if e == 0 {
		aC = g
		aD = o
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G20
	if O != bw {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao <= 1073741823 {
		goto I
	}
	h = e
i:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = 25
	au = 31
	av = 2
	aw = 7
	D = Fn4102(m, b+64, bL+bM+1, as<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(as)>>(uint(av)%32))&aw|(ar<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(ar)>>(uint(av)%32))&aw))
	a = m.M
	if D == 0 {
		p = g
		q = h
		r = o
		s = I
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		j = D
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		j = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = D
f:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		t = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		t = j
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = j
	goto c
J:
	aY = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	f = aY
	goto m
K:
	if k == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		c = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aR
L:
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[30])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto J
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	f = aU
	goto m
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	w = v
	goto j
l:
	aM = m.G1
	aN = Fn4094(m, l3, l1+l2<<2, b+64, b+60, l2, F, aM+55071)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto K
	}
	if l2 != 0 {
		w = k
		goto j
	}
	if k != 0 {
		w = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 55071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+94797, b+32)
	a = m.M
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto l
b:
	Fn4002(m, s)
	a = m.M
	Fn4002(m, p)
	a = m.M
	Fn4002(m, q)
	a = m.M
	aE = m.G1
	Fn4018(m, aE+55048, r, aE+2956)
	a = m.M
	j = 0
	goto f
o:
	p = aC
	q = 0
	r = aD
	s = I
	goto b
g:
	aC = 0
	aD = R
	goto o
O:
	ba = m.Env.PyUnicode_Equal(m, f, l)
	a = m.M
	n = base.B2i32(ba == 0)
	goto e
d:
	i = m.Env.PyObject_RichCompare(m, f, l, int32(3))
	a = m.M
	if i != 0 {
		goto P
	}
	ae = 0
Q:
	p = ae
	q = 0
	r = aa
	s = f
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = m.G33
	if J == a2 {
		goto d
	}
	a3 = m.G34
	if J != a3 {
		goto R
	}
	if f != l {
		goto d
	}
	n = 0
	goto e
R:
	a4 = m.G20
	if J != a4 {
		goto d
	}
	if f != l {
		goto O
	}
	n = 0
	goto e
P:
	a5 = m.G12
	if i == a5 {
		goto r
	}
	a6 = m.G11
	if i == a6 {
		goto r
	}
	a7 = m.G5
	if i != a7 {
		goto S
	}
r:
	a8 = m.G12
	K = base.B2i32(i == a8)
T:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ad = 0
	if ad <= K {
		n = K
		goto e
	}
	ae = ad
	goto Q
S:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	K = a9
	goto T
A:
	bN = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[32])))
	if y == 0 {
		goto U
	}
	bO = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	Q = bO
V:
	if Q != 0 {
		j = Q
		goto f
	}
	R = 189
	goto g
B:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = be
	goto C
t:
	if 1073741823 < N {
		g = A
		goto h
	}
	al = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		g = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = A
	goto h
D:
	bg = m.G34
	if L != bg {
		goto W
	}
	bh = m.G34
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bj
u:
	if z != 0 {
		goto X
	}
	ak = 0
	p = ak
	q = ak
	r = o
	s = d
	goto b
E:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	A = d
	N = aj
	goto t
W:
	bk = m.G33
	if L == bk {
		bl = m.G33
		bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
		bn = m.T0[bm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bn
		goto u
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[34])))
	bq = m.Env.PyObject_Format(m, d, bp)
	a = m.M
	z = bq
	goto u
X:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z
	N = br
	goto t
F:
	bv = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	e = bv
	goto G
v:
	if 1073741823 < P {
		h = C
		goto i
	}
	aq = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		h = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = C
	goto i
H:
	bx = m.G34
	if O != bx {
		goto Y
	}
	by = m.G34
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = bA
w:
	if B != 0 {
		goto Z
	}
	p = g
	q = 0
	r = o
	s = e
	goto b
I:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	C = e
	P = ap
	goto v
Y:
	bB = m.G33
	if O == bB {
		bC = m.G33
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		B = bE
		goto w
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[34])))
	bH = m.Env.PyObject_Format(m, e, bG)
	a = m.M
	B = bH
	goto w
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	C = B
	P = bI
	goto v
U:
	bP = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	Q = bP
	goto V
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, h, aN, G, H, L, aO, aP, N, aQ, O, aR, P, i, aS int32
	var j, k, l, n, Q, o, I, R, aT, S, T, p, aU, J, aV, aW int32
	var aX, aY, q, aZ, a0, a1, r, a2, a3, a4, a5, U, V, W, X, c int32
	var Y, Z, aa, ab, ac, ad, a6, e, a7, a8, a9, ba, bb, s, ae, af int32
	var f, ag, ah, ai, aj, ak, al, d, t, am, an, u, ao, ap, v, aq int32
	var ar, w, as, at, x, au, av, y, aw, ax, z, ay, bc, bd, be, bf int32
	var bg, A, az, aA, B, aB, aC, C, aD, aE, D, aF, aG, E, aH, aI int32
	var F, aJ, aK, aL, g int32
	var K, bh, bi, bj int64
	_, _, _, _, _ = aU, aY, a1, a4, bg
	aM = m.G0
	b = aM - 160
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	h = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	bh = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	if l3 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 95378
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+94797, b+16)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if D == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if F == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aL = m.G1
	Fn4144(m, aL+81265, 241, aL+2989)
	a = m.M
	g = 0
d:
	m.G0 = b + 160
	return g
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
e:
	ay = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ay+84514, b+80)
	a = m.M
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		g = d
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		g = d
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		g = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = d
	goto d
s:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = ak
	goto b
p:
	ag = m.G1
	Fn4144(m, ag+81265, 241, ag+2989)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		d = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto b
	}
	ak = aj
	al = f
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = I
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
C:
	a6 = m.G2
	e = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	s = Fn4288(m, a7, a6+2228, a8, c, a9, ba, bb)
	a = m.M
	if s == 0 {
		f = c
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = s
		al = c
		goto s
	}
	d = s
	goto b
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		goto p
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	goto p
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 95378
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, r+94797, b+48)
	a = m.M
	goto a
q:
	if l2 != 1 {
		goto w
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 82336
	aV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, J+84514, b)
	a = m.M
	goto a
r:
	aO = m.G1
	aP = Fn4275(m, l3, l1+l2<<2, b+96, b+128, l2, G, aO+82336)
	a = m.M
	if aP < 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N != 0 {
		i = N
		goto E
	}
	aQ = m.G11
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < O {
		goto F
	}
	aR = m.G11
	*(*int32)(unsafe.Add(a, uint32(aR))) = O + 1
F:
	P = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	i = P
E:
	if l2 != 0 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aS == 0 {
		goto D
	}
G:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j != 0 {
		goto H
	}
	z = b + 96 | 4
	goto e
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	goto r
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k == 0 {
		z = b + 96 | 8
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if l == 0 {
		z = b + 96 | 12
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if n == 0 {
		z = b + 112
		goto e
	}
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	if R < 1 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aT != 196 {
		goto u
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[46]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+847380+T<<2)+1912))
	base.MemoryFill(m, p, int32(0), int32(196))
	aU = m.Env.PyObject_Init(m, p, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto t
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, Q, aP, u, R, D, S, E, T, aQ, aR, F, U, G, V int32
	var v, aS, aT, aU, aV, aW, W, H, I, X, aX, Y, Z, J, h, i int32
	var aY, aZ, a0, a1, aa, ab, a2, a3, a4, K, a5, k, ac, ad, a6, a7 int32
	var a8, ae, d, a9, ba, L, N, af, ag, ah, ai, aj, l, j, ak, c int32
	var al, am, an, ao, ap, bb, bc, n, o, aq, ar, O, P, as, at, w int32
	var e, f, x, p, au, av, aw, ax, ay, az, bd, be, bf, q, aA, aB int32
	var aC, r, aD, aE, g, y, aF, aG, z, aH, aI, s, A, bg, bh, bi int32
	var B, aJ, aK, C, aL, aM, aN, t int32
	var bj int64
	_, _ = aU, bi
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 54661
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+94797, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aN = m.G1
	Fn4721(m, aN+54653, 85, aN+3023)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 54661
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+94797, b+32)
	a = m.M
	goto b
y:
	s = h + 2
	goto a
z:
	s = h + 3
	goto a
e:
	ab = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a4, K, a5)
	a = m.M
	if k == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	d = k
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G21
	if a9 == ba {
		goto B
	}
	aj = b + 60
	l = d
	j = 0
	ak = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn4720(m, l, aj, ak)
	a = m.M
	if j == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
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
	if c == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
D:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G21
	if bb == bc {
		goto E
	}
	w = b + 60
	e = 0
	f = c
	x = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	p = Fn4720(m, f, w, x)
	a = m.M
	if e == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if p == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bd = m.G5
	be = m.G12
	bf = m.G11
	if p == bd {
		goto G
	}
	q = be
H:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		r = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
	r = q
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		g = r
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		g = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		t = g
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		t = g
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = g
	goto d
t:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
J:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if aX == 0 {
		s = H
		goto a
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto J
	}
	J = Y
I:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = J
	i = b + 72 + J<<2
K:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if aY == 0 {
		s = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aZ != 0 {
		goto L
	}
	s = h + 1
	goto a
v:
	aV = m.G1
	aW = Fn4796(m, l3, R, b+56, b+72, l2, u, aV+54661)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto t
m:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto e
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aQ = m.G1
	aR = Fn4796(m, l3, R, b+56, b+72, l2, u, aQ+54661)
	a = m.M
	if aR < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto n
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a1 == 0 {
		goto z
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto K
	}
	goto e
F:
	aC = m.G1
	Fn4721(m, aC+54653, 92, aC+3023)
	a = m.M
	r = 0
	goto s
h:
	aB = m.G1
	Fn4721(m, aB+54653, 91, aB+3023)
	a = m.M
	g = 0
	goto k
A:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto Q
	}
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ad, a7)
	a = m.M
	if a8 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ae = Fn4727(m, K)
	a = m.M
	if ae == 0 {
		goto h
	}
	d = ae
	goto o
B:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aj = b + 56
	l = L
	j = N
	ak = 2
	goto C
E:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
U:
	O = 2
	P = b + 56
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		w = P
		e = o
		f = n
		x = O
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		w = P
		e = o
		f = n
		x = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = P
	e = o
	f = n
	x = O
	goto i
G:
	q = bf
	goto H
}
func Fn5048(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G57
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G57
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, K, aP, p, L, x, N, y, O, z, aQ, aR, A, P, B int32
	var Q, q, aS, aT, aU, C, aV, aW, R, D, E, S, aX, T, U, F int32
	var g, h, aY, aZ, a0, a1, V, W, r, X, a2, a3, a4, G, Y, a5 int32
	var c, H, a6, Z, a7, aa, a8, a9, e, ba, ab, bb, ac, bc, bd, i int32
	var be, bf, I, J, ad, ae, af, ag, j, ah, l, ai, d, aj, ak, al int32
	var am, an, ao, ap, aq, bg, ar, bh, as, bi, bj, bk, bl, at, bm, bn int32
	var bo, au, av, k, aw, ax, ay, az, aA, aB, aC, aD, aE, f, s, aF int32
	var aG, t, aH, aI, n, u, bp, bq, br, v, aJ, aK, w, aL, aM, aN int32
	var o int32
	var bs int64
	var bt float64
	_, _, _ = aU, a4, br
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	bs = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	if l3 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto m
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 24961
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+94797, b+16)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aN = m.G1
	Fn5134(m, aN+79244, 216, aN+2003)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 24961
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+94797, b+48)
	a = m.M
	goto c
x:
	n = g + 2
	goto b
y:
	n = g + 3
	goto b
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if r != 0 {
		goto z
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 39824
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, X+55760, b)
	a = m.M
a:
	aE = m.G1
	Fn5134(m, aE+79244, 217, aE+2003)
	a = m.M
	f = 0
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = f
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		o = f
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto e
o:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto A
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
B:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX == 0 {
		n = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto B
	}
	F = T
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 72 + F<<2
C:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		n = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aZ != 0 {
		goto D
	}
	n = g + 1
	goto b
u:
	C = 0
	aV = m.G1
	aW = Fn5294(m, l3, L, b+80, C, b+72, l2, p, aV+79267, C)
	a = m.M
	if aW < C {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aQ = m.G1
	aR = Fn5294(m, l3, L, b+80, z, b+72, l2, p, aQ+79267, z)
	a = m.M
	if aR < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a0 == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a1 == 0 {
		goto y
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto C
	}
	goto f
z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		c = r
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c = a5
I:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[53])))
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if aa == 0 {
		goto J
	}
	a8 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, G, Z)
	a = m.M
	e = a8
K:
	if e == 0 {
		goto p
	}
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[53])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto L
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, H, ab)
	a = m.M
	i = bc
M:
	if i == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G21
	if be == bf {
		goto N
	}
	j = 0
	ah = b + 84
	l = c
	ai = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	d = Fn5122(m, l, ah, ai)
	a = m.M
	if j == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	bg = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[54])))
	bh = m.G12
	if d == ar {
		k = bh
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G34
	if as != bi {
		goto P
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bk = m.G11
	bl = m.G12
	if bj&1 != 0 {
		goto Q
	}
	at = bk
R:
	k = at
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		f = k
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		f = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = k
	goto h
J:
	a9 = m.Env.PyObject_GetAttr(m, G, Z)
	a = m.M
	e = a9
	goto K
p:
	if c == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
L:
	bd = m.Env.PyObject_GetAttr(m, H, ab)
	a = m.M
	i = bd
	goto M
N:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = J
	ah = b + 80
	l = I
	ai = 3
	goto O
U:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
P:
	bm = m.G33
	if as != bm {
		goto V
	}
	bt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bn = m.G11
	bo = m.G12
	if base.F64_eq(bt, float64(0)) != 0 {
		goto W
	}
	au = bn
X:
	k = au
	goto k
Q:
	at = bl
	goto R
V:
	av = m.Env.PyObject_RichCompare(m, d, ar, int32(2))
	a = m.M
	if av == 0 {
		goto U
	}
	k = av
	goto k
W:
	au = bo
	goto X
}
func Fn5660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, A, B, Q, C, R, D, S, E, T, aU, aV, U int32
	var aW, V, aX, W, h, aY, F, aZ, G, a0, l, X, H, I, Y, J int32
	var Z, K, aa, a1, ab, a2, ac, i, a3, ad, ae, a4, a5, a6, e, af int32
	var n, L, N, O, ag, a7, ah, ai, c, a8, a9, aj, ak, al, am, d int32
	var an, ao, ap, aq, ba, o, bb, bc, ar, bd, p, as, at, j, au, av int32
	var aw, ax, ay, az, f, q, aA, aB, r, aC, aD, s, aE, aF, t, aG int32
	var aH, P, u, be, bf, bg, v, aI, aJ, w, aK, aL, x, aM, aN, y int32
	var aO, aP, aQ, k int32
	var aR, bh, bi, g int64
	_, _, _, _ = a3, a6, a8, bg
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 33898
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	a3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = i + 7248
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 3 {
		goto z
	}
	ae = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+94797, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aQ = m.G1
	Fn5477(m, aQ+33893, 203, aQ+3391)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 33898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+94797, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[58])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	if ag < 1 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a7 != 64 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59]))) = ai
	c = *(*int32)(unsafe.Add(a, uint32(ah+858884+ai<<2)+1664))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	a8 = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
F:
	ba = m.G2
	o = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	p = Fn5639(m, bb, ba+2982, bc, d, ar, ar, bd)
	a = m.M
	if p == 0 {
		j = d
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		f = p
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		ay = d
		az = p
		goto t
	}
	f = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		k = f
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = f
	goto c
n:
	switch l2 + -3 {
	case 0:
		H = 0
		goto u
	case 1:
		goto G
	default:
		goto w
	}
o:
	aU = m.G1
	aV = Fn5627(m, l3, l1+l2<<2, b+64, b+96, l2, A, aU+33898)
	a = m.M
	if aV < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		h = U
		goto H
	}
	aW = m.G11
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < V {
		goto I
	}
	aX = m.G11
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
I:
	W = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	h = W
H:
	if 2 < uint32(l2) {
		e = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aY != 0 {
		goto J
	}
	P = l2
	goto i
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto o
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto q
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto r
J:
	F = l2 + 1
	if F == 3 {
		e = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if aZ == 0 {
		P = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		e = h
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a0 == 0 {
		P = G
		goto i
	}
	e = h
	goto a
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		e = H
		goto a
	}
	a1 = m.G11
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ab {
		goto R
	}
	a2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab + 1
R:
	ac = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	e = ac
	goto a
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	H = l
	goto u
x:
	ad = i + 7675
	goto y
z:
	ae = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = az
	goto d
j:
	au = m.G1
	Fn5477(m, au+33893, 203, au+3391)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		f = 0
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	ax = 0
	if aw != 0 {
		f = ax
		goto d
	}
	ay = j
	az = ax
	goto t
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aj = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aj != 0 {
		d = aj
		goto B
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto j
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, w, aN, x, y, N, z, O, A, P, B, Q, aO, aP, R int32
	var aQ, i, S, f, aR, C, aS, D, aT, j, T, E, F, U, G, V int32
	var H, W, aU, k, X, g, aV, Y, Z, aW, aX, aY, e, aZ, aa, I int32
	var a0, ab, a1, a2, a3, ac, c, ad, a4, ae, a5, a6, af, a7, ag, a8 int32
	var a9, ah, ai, ba, aj, bb, ak, bc, bd, al, be, am, bf, an, bg, bh int32
	var ao, ap, aq, ar, J, as, bi, l, K, at, d, n, au, av, o, aw int32
	var ax, p, ay, az, q, aA, aB, L, r, bj, bk, bl, s, aC, aD, t int32
	var aE, aF, u, aG, aH, v, aI, aJ, aK, h int32
	var aL, bm, bn int64
	_, _, _ = aV, aY, bl
	aM = m.G0
	b = aM - 112
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	w = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
		goto q
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	aV = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto w
	}
	Y = g + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 3 {
		goto y
	}
	Z = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+94797, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aK = m.G1
	Fn6207(m, aK+68347, 26, aK+3786)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, r+94797, b+32)
	a = m.M
	goto e
a:
	aZ = m.G34
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ab {
		goto A
	}
	a1 = m.G34
	*(*int32)(unsafe.Add(a, uint32(a1))) = ab + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[68])))
	ac = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	c = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483645), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		goto r
	}
	a4 = m.G34
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ae
	if ae != 0 {
		goto r
	}
	a5 = m.G34
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	if c == 0 {
		goto B
	}
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[69])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ag == 0 {
		goto C
	}
	a8 = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, I)
	a = m.M
	ah = a8
D:
	ai = 0
	if ai <= ah {
		goto E
	}
	J = 28
s:
	as = m.G1
	Fn6207(m, as+68347, J, as+3786)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	l = ai
	K = bi
F:
	if 1073741823 < K {
		d = l
		goto d
	}
	at = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		d = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = l
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = d
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		h = d
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = d
	goto c
m:
	switch l2 + -3 {
	case 0:
		E = 0
		goto t
	case 1:
		goto G
	default:
		goto v
	}
n:
	aO = m.G1
	aP = Fn6247(m, l3, l1+l2<<2, b+64, b+96, l2, x, aO+68530)
	a = m.M
	if aP < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		f = R
		goto H
	}
	aQ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[67])))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	f = i
H:
	if 2 < uint32(l2) {
		e = f
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aR != 0 {
		goto J
	}
	L = l2
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto p
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto q
J:
	C = l2 + 1
	if C == 3 {
		e = f
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aS == 0 {
		L = C
		goto i
	}
	D = l2 + 2
	if D == 3 {
		e = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aT == 0 {
		L = D
		goto i
	}
	e = f
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if E != 0 {
		e = E
		goto a
	}
	aU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[67])))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = k
	goto a
G:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	E = j
	goto t
w:
	Y = g + 7675
	goto x
y:
	Z = 3
	goto z
T:
	ar = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	l = c
	K = ar
	goto F
B:
	aq = m.G1
	Fn6207(m, aq+68347, 27, aq+3786)
	a = m.M
	d = 0
	goto d
C:
	a9 = m.Env.PyObject_SetAttr(m, c, af, I)
	a = m.M
	ah = a9
	goto D
E:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[70])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if ak == 0 {
		goto U
	}
	bc = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, aa)
	a = m.M
	al = bc
V:
	if 0 <= al {
		goto W
	}
	J = 29
	goto s
U:
	bd = m.Env.PyObject_SetAttr(m, c, aj, aa)
	a = m.M
	al = bd
	goto V
W:
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[71])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if an == 0 {
		goto X
	}
	bg = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, e)
	a = m.M
	ao = bg
Y:
	if 0 <= ao {
		goto Z
	}
	J = 30
	goto s
X:
	bh = m.Env.PyObject_SetAttr(m, c, am, e)
	a = m.M
	ao = bh
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto T
	}
	d = c
	goto d
}
func Fn6526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c, d, aM, aN, D, aO, aP, aQ, aR, E, v, aS, F, aT, aU int32
	var g, aV, aW, G, H, I, J, K, aX, aY, q, L, N, j, O, aZ int32
	var a0, a1, h, P, Q, a2, a3, a4, a5, R, S, a6, T, w, a7, U int32
	var a8, a9, i, ba, bb, V, W, X, Y, Z, bc, bd, r, aa, ab, f int32
	var ac, be, ad, x, bf, ae, bg, bh, k, bi, bj, e, af, ag, ah, ai int32
	var aj, s, ak, al, bk, bl, bm, bn, am, y, an, ao, ap, aq, ar, n int32
	var bo, bp, bq, br, as, at, au, av, aw, l, ax, ay, bs, bt, az, aA int32
	var aB, z, aC, aD, A, aE, bu, aF, t, aG, aH, o, p, aI, aJ, b int32
	var B, bv, aK, u, C int32
	aL = m.G0
	c = aL - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto v
	case 1:
		goto w
	default:
		C = 0
	}
i:
	m.G0 = c + 16
	return C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6315(m, l0)
	a = m.M
	C = u
	goto i
a:
	B = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bv == B {
		u = B
		goto c
	}
	aK = m.G1
	Fn6510(m)
	a = m.M
	Fn6298(m, aK+58485, b, aK+1266)
	a = m.M
	u = B
	goto c
f:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		b = p
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b = p
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
x:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ae == 0 {
		goto y
	}
	bg = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, x, ad)
	a = m.M
	k = bg
z:
	if k == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	e = m.Env.PyObject_VectorcallMethod(m, bj, c+8, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if e != 0 {
		goto B
	}
	b = 1139
	goto a
l:
	if S == 0 {
		goto b
	}
	a6 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if U == 0 {
		goto C
	}
	a8 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, w, T)
	a = m.M
	i = a8
D:
	if i != 0 {
		goto E
	}
	b = 1137
	goto a
w:
	if l2 != 0 {
		goto b
	}
	b = 1142
	goto a
v:
	aN = m.G5
	if l2 == aN {
		goto F
	}
	D = 1133
	if l2 == 0 {
		b = D
		goto a
	}
	aO = m.G1
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+32934)
	a = m.M
	b = D
	goto a
F:
	aR = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[72])))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if F == 0 {
		goto G
	}
	aT = m.T0[F].(func(*base.Module, int32, int32) int32)(m, v, E)
	a = m.M
	g = aT
H:
	if g != 0 {
		goto I
	}
	b = 1134
	goto a
G:
	aU = m.Env.PyObject_GetAttr(m, v, E)
	a = m.M
	g = aU
	goto H
I:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[73])))
	G = Fn6427(m, g, aW)
	a = m.M
	if !(0 <= G) {
		o = g
		p = 1134
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if G == 0 {
		goto d
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	K = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[78])))
	q = Fn6282(m, aY, c+12, -2147483647, J)
	a = m.M
	if q != 0 {
		goto J
	}
	b = 1135
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	h = m.Env.PyObject_VectorcallMethod(m, a1, c+8, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if h != 0 {
		goto L
	}
	b = 1136
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	a2 = m.G12
	if h == a2 {
		goto o
	}
	a3 = m.G11
	if h == a3 {
		goto o
	}
	a4 = m.G5
	if h != a4 {
		goto M
	}
o:
	a5 = m.G12
	S = base.B2i32(h == a5)
	goto l
M:
	R = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= R {
		S = R
		goto l
	}
	b = 1137
	goto a
C:
	a9 = m.Env.PyObject_GetAttr(m, w, T)
	a = m.M
	i = a9
	goto D
E:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[73])))
	V = Fn6427(m, i, bb)
	a = m.M
	if !(0 <= V) {
		o = i
		p = 1137
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if V == 0 {
		goto b
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	Z = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	r = Fn6282(m, bd, c+12, -2147483647, Y)
	a = m.M
	if r == 0 {
		b = 1138
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
y:
	bh = m.Env.PyObject_GetAttr(m, x, ad)
	a = m.M
	k = bh
	goto z
q:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if ap == 0 {
		goto N
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = m.G12
	if n == bo {
		goto s
	}
	bp = m.G11
	if n == bp {
		goto s
	}
	bq = m.G5
	if n != bq {
		goto O
	}
s:
	br = m.G12
	aw = base.B2i32(n == br)
P:
	if aw == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
Q:
	ay = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	az = m.Env.PyObject_VectorcallMethod(m, bt, c+8, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if az != 0 {
		goto R
	}
	b = 1141
	goto a
A:
	y = 1139
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		b = y
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = y
	goto a
B:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
S:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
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
	bk = m.G12
	if e == bk {
		goto u
	}
	bl = m.G11
	if e == bl {
		goto u
	}
	bm = m.G5
	if e != bm {
		goto T
	}
u:
	bn = m.G12
	ap = base.B2i32(e == bn)
	goto q
T:
	am = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= am {
		ap = am
		goto q
	}
	o = e
	p = 1139
	goto f
N:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		u = at
		goto c
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	u = av
	goto c
O:
	as = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= as {
		aw = as
		goto P
	}
	b = 1140
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		aF = A
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = bu
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = aF
	goto i
R:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn7205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, t, O, B, P, C, Q, D, aX, aY, E, R, F int32
	var S, u, aZ, a0, a1, G, a2, a3, T, H, I, U, a4, V, W, J int32
	var k, l, a5, a6, a7, a8, X, c, Y, a9, ba, Z, bb, aa, bc, bd int32
	var d, be, f, ab, bf, bg, e, ac, ad, ae, af, ag, ah, ai, v, aj int32
	var bh, ak, al, g, bi, bj, am, an, ao, ap, aq, ar, as, at, au, av int32
	var h, aw, bk, p, bl, bm, bn, bo, bp, w, ax, ay, az, aA, q, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, i, aK, K, aL, n, o, aM, aN int32
	var j, x, aO, aP, r, y, bq, br, bs, z, aQ, aR, A, aS, aT, aU int32
	var s int32
	var bt, L int64
	_, _, _ = a1, bi, bs
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	bt = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 16349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+94797, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aU = m.G1
	Fn7008(m, aU+16320, 116, aU+4278)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 16349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+94797, b+32)
	a = m.M
	goto c
z:
	r = k + 2
	goto b
A:
	r = k + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ba = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[84])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if aa == 0 {
		goto C
	}
	bc = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = bc
D:
	if d == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	be = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[85])))
	if f == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
E:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[86])))
	e = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483646), f)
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
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if e != 0 {
		goto F
	}
	i = 120
a:
	aK = m.G1
	Fn7008(m, aK+16320, i, aK+4278)
	a = m.M
	K = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL == K {
		j = K
		goto h
	}
	n = aL
	o = K
i:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		j = o
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = o
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = j
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		s = j
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		s = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = j
	goto e
q:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 56 + l2<<2
	U = T
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a4 == 0 {
		r = H
		goto b
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto H
	}
	J = V
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 56 + J<<2
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a5 == 0 {
		r = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a6 != 0 {
		goto J
	}
	r = k + 1
	goto b
w:
	G = 0
	a2 = m.G1
	a3 = Fn7196(m, l3, O, b+64, G, b+56, l2, t, a2+16349, G)
	a = m.M
	if a3 < G {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = 0
	aX = m.G1
	aY = Fn7196(m, l3, O, b+64, D, b+56, l2, t, aX+16349, D)
	a = m.M
	if aY < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a7 == 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a8 == 0 {
		goto A
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto I
	}
	goto f
C:
	bd = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = bd
	goto D
r:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	i = aI
	goto a
j:
	aB = 119
	aC = m.G1
	Fn7008(m, aC+29430, aB, aC+4278)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		i = aB
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 119
	if aG != 0 {
		i = aH
		goto a
	}
	aI = aH
	aJ = e
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
O:
	bk = m.G2
	p = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	w = Fn7207(m, bl, bk+3793, bm, h, bn, bo, bp)
	a = m.M
	if w == 0 {
		q = h
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		n = c
		o = w
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		n = c
		o = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = c
	o = w
	goto i
m:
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
	as = 120
	if d == 0 {
		i = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		i = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 120
	if au != 0 {
		i = av
		goto a
	}
	aI = av
	aJ = d
	goto r
F:
	ai = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[92])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[93])))
	if aj < 1 {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bh == 28 {
		ak = m.G1
		al = aj + -1
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[93]))) = al
		g = *(*int32)(unsafe.Add(a, uint32(ak+889188+al<<2)+3400))
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
		L = 0
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(g))) = L
		bi = m.Env.PyObject_Init(m, g, v)
		a = m.M
		m.Env.PyObject_GC_Track(m, g)
		a = m.M
		h = g
		goto t
	}
P:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+152))
	am = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if am != 0 {
		h = am
		goto t
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		q = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	q = ap
	goto j
}
func Fn7327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aR, b, aS, y, z, J, A, aT, aU, n, r, aV, aW, aX, s int32
	var K, i, L, N, aY, aZ, j, O, P, t, a0, a1, a2, Q, R, a3 int32
	var S, a4, T, a5, a6, d, B, U, V, W, a7, X, a8, Y, a9, ba int32
	var Z, bb, aa, ab, k, ac, ad, bc, ae, bd, af, be, bf, e, ag, ah int32
	var bg, ai, bh, aj, bi, bj, ak, bk, al, am, u, an, ao, ap, bl, bm int32
	var aq, c, ar, bn, as, bo, at, bp, bq, f, br, au, bs, av, C, bt int32
	var bu, aw, bv, bw, bx, by, ax, v, ay, az, aA, aB, bz, bA, aC, aD int32
	var aE, o, l, p, aF, aG, aH, D, E, aI, F, bB, G, H, w, aJ int32
	var aK, bC, bD, bE, g, aL, aM, aN, aO, h, x, aP, aQ, q int32
	var bF int64
	_, _ = aX, a2
	I = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aS = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == I {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 51366
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 95378
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+94797, b)
	a = m.M
a:
	aN = m.G1
	Fn7008(m, aN+51338, 957, aN+4278)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		q = h
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		q = h
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
f:
	aO = m.G1
	Fn7008(m, aO+51338, 965, aO+4278)
	a = m.M
	h = 0
	goto b
z:
	a3 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[95])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if T == 0 {
		goto A
	}
	a5 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, j, S)
	a = m.M
	d = a5
B:
	B = 0
	U = 965
	if d == B {
		o = B
		l = j
		p = U
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	a7 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[96])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+64))
	if Y == 0 {
		goto C
	}
	a9 = m.G1
	ba = m.Env.Py_EnterRecursiveCall(m, a9+12646)
	a = m.M
	if ba != 0 {
		g = d
		goto d
	}
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, d, X, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Z != 0 {
		k = Z
		goto l
	}
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb != 0 {
		g = d
		goto d
	}
	aK = d
D:
	bC = m.G1
	bD = m.G14
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+45831)
	a = m.M
	g = aK
d:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
E:
	if n == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
F:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j != 0 {
		goto z
	}
	goto f
i:
	if l2 != 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	i = s
	goto g
j:
	A = 0
	aT = m.G1
	aU = Fn7196(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aT+51366, A)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < A {
		goto E
	}
	if l2 != 0 {
		i = n
		goto g
	}
	if n != 0 {
		i = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 51366
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 95378
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+94797, b+32)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
A:
	a6 = m.Env.PyObject_GetAttr(m, j, S)
	a = m.M
	d = a6
	goto B
n:
	if 1073741823 < H {
		h = w
		goto b
	}
	aJ = H + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	if aJ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	h = w
	goto b
o:
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	G = F
	H = bB
	w = 0
	goto n
h:
	aI = m.G1
	Fn7008(m, aI+51338, E, aI+4278)
	a = m.M
	F = D
	goto o
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aH = m.G1
	Fn7008(m, aH+51338, p, aH+4278)
	a = m.M
	if o != 0 {
		F = o
		goto o
	}
	h = 0
	goto b
l:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bc = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[95])))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if af == 0 {
		goto I
	}
	be = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	e = be
J:
	if e == 0 {
		o = B
		l = k
		p = U
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bg = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[98])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+64))
	if aj == 0 {
		goto K
	}
	bi = m.G1
	bj = m.Env.Py_EnterRecursiveCall(m, bi+12646)
	a = m.M
	if bj != 0 {
		g = e
		goto d
	}
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, e, ai, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ak != 0 {
		u = ak
		goto s
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		aK = e
		goto D
	}
	g = e
	goto d
C:
	aa = 0
	ab = m.Env.PyObject_Call(m, d, X, aa)
	a = m.M
	if ab == aa {
		g = d
		goto d
	}
	k = ab
	goto l
I:
	bf = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	e = bf
	goto J
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ap = 967
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[99])))
	aq = m.Env.PySequence_Contains(m, u, bm)
	a = m.M
	if 0 <= aq {
		goto L
	}
	D = u
	E = ap
	goto h
K:
	al = 0
	am = m.Env.PyObject_Call(m, e, ai, al)
	a = m.M
	if am == al {
		g = e
		goto d
	}
	u = am
	goto s
L:
	c = u
	ar = aq
M:
	if ar != 1 {
		goto N
	}
	bn = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[95])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if at == 0 {
		goto O
	}
	bp = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	f = bp
P:
	if f != 0 {
		goto Q
	}
	D = c
	E = 968
	goto h
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto R
	}
	h = c
	goto b
S:
	D = v
	E = ap
	goto h
O:
	bq = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	f = bq
	goto P
Q:
	br = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[100])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bs)+64))
	if av == 0 {
		goto T
	}
	C = 968
	bt = m.G1
	bu = m.Env.Py_EnterRecursiveCall(m, bt+12646)
	a = m.M
	if bu != 0 {
		o = c
		l = f
		p = C
		goto c
	}
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, f, au, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		v = aw
		goto u
	}
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv != 0 {
		o = c
		l = f
		p = C
		goto c
	}
	bw = m.G1
	bx = m.G14
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.Env.PyErr_SetString(m, by, bw+45831)
	a = m.M
	o = c
	l = f
	p = C
	goto c
u:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[99])))
	aC = m.Env.PySequence_Contains(m, v, bA)
	a = m.M
	if 0 <= aC {
		c = v
		ar = aC
		goto M
	}
	goto S
T:
	ax = m.Env.PyObject_Call(m, f, au, int32(0))
	a = m.M
	if ax != 0 {
		v = ax
		goto u
	}
	o = c
	l = f
	p = 968
	goto c
R:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	G = c
	H = aE
	w = c
	goto n
}
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aQ, b, aR, F, G, Q, H, aS, aT, k, z, aU, aV, aW, A int32
	var R, p, S, B, T, aX, U, V, q, aY, C, aZ, a0, a1, W, X int32
	var a2, Y, Z, aa, ab, ac, ad, c, ae, af, a3, I, a4, r, ag, ah int32
	var a5, a6, a7, ai, g, a8, aj, a9, ak, ba, bb, h, D, al, bc, bd int32
	var J, K, am, an, ao, ap, aq, s, n, ar, be, f, as, at, au, av int32
	var t, u, bf, bg, bh, bi, v, bj, bk, L, N, aw, ax, ay, az, w int32
	var aA, o, aB, i, aC, aD, aE, aF, aG, aH, x, aI, aJ, O, aK, d int32
	var e, aL, j, l, aM, aN, E, aO, aP, y int32
	var bl int64
	_, _, _ = aW, aY, a1
	P = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aR = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == P {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 56016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 95378
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, C+94797, b)
	a = m.M
b:
	ad = m.G1
	Fn7631(m, ad+55986, 91, ad+1963)
	a = m.M
	y = 0
d:
	m.G0 = b + 64
	return y
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		y = j
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		y = j
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = j
	goto d
a:
	aL = m.G1
	Fn7631(m, aL+55986, e, aL+1963)
	a = m.M
	j = 0
	l = d
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
w:
	af = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[104])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[105])))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a3, I, a4)
	a = m.M
	if r == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		g = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	g = r
l:
	a8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[106])))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ak == 0 {
		goto y
	}
	ba = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	h = ba
z:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto A
	}
	if 1073741823 < D {
		goto m
	}
	al = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = m.G21
	if bc == bd {
		goto B
	}
	aq = b + 60
	s = h
	n = 0
	ar = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	f = Fn7630(m, s, aq, ar)
	a = m.M
	if n == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = 101
	if f == 0 {
		d = c
		e = t
		goto a
	}
	u = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	v = Fn7628(m, u+751552, bf, c, bg, bh, bi)
	a = m.M
	if v == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = m.G21
	if bj == bk {
		goto E
	}
	w = f
	aA = b + 60
	o = 0
	aB = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	i = Fn7630(m, w, aA, aB)
	a = m.M
	if o == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if i == 0 {
		d = c
		e = t
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= x {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	if x == 1073741823 {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		j = i
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	l = c
	goto c
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+152))
	Y = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto k
	}
	Z = 91
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = aa
		e = Z
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = ac
	e = Z
	goto a
G:
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
g:
	S = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[103])))
	if T < 1 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if aX != 12 {
		goto q
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103]))) = V
	q = *(*int32)(unsafe.Add(a, uint32(U+895124+V<<2)+480))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	aY = m.Env.PyObject_Init(m, q, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
	goto k
h:
	if l2 != 1 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	p = A
	goto g
i:
	H = 0
	aS = m.G1
	aT = Fn7692(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aS+56016, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < H {
		goto G
	}
	if l2 != 0 {
		p = k
		goto g
	}
	if k != 0 {
		p = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 56016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 95378
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, z+94797, b+32)
	a = m.M
	goto b
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto i
x:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto r
	}
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ah, a6)
	a = m.M
	if a7 != 0 {
		goto J
	}
	d = c
	e = 101
	goto a
r:
	ai = Fn7638(m, I)
	a = m.M
	if ai != 0 {
		g = ai
		goto l
	}
	d = c
	e = 101
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
y:
	bb = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	h = bb
	goto z
A:
	O = 101
	if 1073741823 < D {
		d = c
		e = O
		goto a
	}
	aK = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		d = c
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = O
	goto a
B:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
K:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aq = b + 56
	s = J
	n = K
	ar = 2
	goto C
D:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		d = c
		e = t
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		d = c
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = t
	goto a
E:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
M:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
N:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	w = L
	aA = b + 56
	o = N
	aB = 2
	goto F
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67945
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+94797, b)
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
	Fn7941(m, at+67909, 85, at+1111)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 67945
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+94797, b+32)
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
	aK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[113])))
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
	aQ = m.G21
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
	d = Fn7938(m, j, aa, ab)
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
	aR = m.G11
	aS = m.G12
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
	aC = Fn7981(m, l3, H, b+56, b+72, l2, o, aB+67945)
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
	ax = Fn7981(m, l3, H, b+56, b+72, l2, o, aw+67945)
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
	Fn7941(m, ak+67909, 87, ak+1111)
	a = m.M
	h = 0
	goto o
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, U, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn7947(m, D)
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
func Fn8387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aH, b, aI, x, y, C, aJ, aK, i, r, aL, aM, aN, s, D int32
	var e, E, aO, F, aP, G, aQ, t, aR, aS, aT, H, I, aU, g, J int32
	var aV, aW, K, L, N, O, P, aX, u, z, Q, c, aY, R, aZ, S int32
	var a0, a1, h, a2, a3, T, U, V, W, a4, v, A, X, d, a5, a6 int32
	var Y, a7, Z, aa, ab, a8, ac, ad, a9, ba, ae, bb, af, ag, bc, bd int32
	var ah, ai, be, aj, bf, ak, bg, al, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, f, am, an, ao, ap, bs, bt, aq, ar, as, at, au, j int32
	var k, l, n, av, aw, ax, ay, az, aA, aB, aC, o, aD, p, w, aE int32
	var aF, aG, q int32
	var bu int64
	_, _, _ = aN, aT, bp
	B = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aI = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	if l3 == B {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 15862
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 95378
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+94797, b+16)
	a = m.M
b:
	aG = m.G1
	Fn8063(m, aG+15839, 750, aG+1558)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
n:
	J = 752
	if g != 0 {
		goto A
	}
	O = 0
B:
	P = 0
	j = P
	k = O
	l = P
	n = J
o:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if k == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if l == 0 {
		o = n
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		o = n
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
d:
	aD = m.G1
	Fn8063(m, aD+15839, o, aD+1558)
	a = m.M
	p = 0
C:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		q = p
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		q = p
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
D:
	aU = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	g = aU
	goto n
E:
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
F:
	aO = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[115])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if G == 0 {
		goto D
	}
	aQ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	g = aQ
	goto n
l:
	if l2 != 1 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	e = s
	goto j
m:
	aJ = m.G1
	aK = Fn8248(m, l3, l1+l2<<2, b+72, b+68, l2, x, aJ+15862)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK < 0 {
		goto E
	}
	if l2 != 0 {
		e = i
		goto j
	}
	if i != 0 {
		e = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 15862
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+94797, b+48)
	a = m.M
	goto b
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto m
e:
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[116])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if S == 0 {
		goto I
	}
	a0 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	h = a0
J:
	if h != 0 {
		goto K
	}
	W = 0
L:
	j = c
	k = W
	l = 0
	n = 753
	goto o
q:
	if 1073741823 < z {
		c = u
		goto e
	}
	Q = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		c = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = u
	goto e
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	u = N
	z = aX
	goto q
A:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G34
	if aV != aW {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K <= 1073741823 {
		goto O
	}
	c = g
	goto e
N:
	N = m.Env.PyNumber_Long(m, g)
	a = m.M
	if N != 0 {
		goto M
	}
	O = g
	goto B
O:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	u = g
	z = L
	goto q
I:
	a1 = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	h = a1
	goto J
f:
	a5 = m.G5
	if c == a5 {
		goto P
	}
	a6 = m.G5
	if d == a6 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto Q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = a7 * (1 - Y&3)
	if Z != 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	f = d
a:
	if f == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, bt, b+72, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if aq != 0 {
		p = aq
		goto C
	}
	o = 752
	goto d
w:
	if 1073741823 < A {
		d = v
		goto f
	}
	X = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		d = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = v
	goto f
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	v = V
	A = a4
	goto w
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = m.G34
	if a2 != a3 {
		goto T
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T <= 1073741823 {
		goto U
	}
	d = h
	goto f
T:
	V = m.Env.PyNumber_Long(m, h)
	a = m.M
	if V != 0 {
		goto S
	}
	W = h
	goto L
U:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	v = h
	A = U
	goto w
r:
	j = c
	k = 0
	l = d
	n = J
	goto o
P:
	bq = m.G5
	br = m.Env.PyNumber_Or(m, bq, d)
	a = m.M
	f = br
	goto a
k:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	if ah == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	if ai == 0 {
		goto g
	}
	be = m.G38
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if be != aj {
		f = aj
		goto a
	}
	bf = m.G38
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto g
	}
	bg = m.G38
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = al
	if al != 0 {
		goto g
	}
	bh = m.G38
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 124
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+95158, b)
	a = m.M
	goto r
x:
	bb = m.G34
	af = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	if af == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+60))
	if ag == 0 {
		goto k
	}
	bc = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	f = bc
	goto a
Q:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ba&1 == 0 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	f = c
	goto a
R:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = a8 * (1 - ab&3)
	if ac != 0 {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	f = c
	goto a
V:
	a9 = m.Env.PyLong_FromSsize_t(m, ac|Z)
	a = m.M
	f = a9
	goto a
}
func Fn8392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, C, D, J, aN, aO, i, s, aP, aQ, aR, t, K int32
	var h, aS, L, aT, N, aU, u, aV, aW, aX, O, P, aY, f, aZ, a0 int32
	var Q, R, S, a1, v, E, T, c, a2, U, a3, V, a4, a5, g, a6 int32
	var a7, W, X, Y, a8, w, F, Z, e, a9, ba, aa, ab, bb, ac, ad int32
	var bc, bd, be, ae, bf, af, ag, bg, bh, ah, ai, bi, aj, bj, ak, bk int32
	var al, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, d, am, an, ao int32
	var ap, aq, bw, bx, l, G, ar, as, at, by, bz, bA, bB, bC, bD, bE int32
	var bF, au, av, bG, n, aw, x, y, H, ax, ay, o, p, z, A, az int32
	var aA, j, aB, aC, aD, q, aE, aF, k, B, aG, aH, aI, r int32
	var bH, bI, bJ, aJ, aK int64
	var bK float64
	_, _, _ = aR, aX, bt
	I = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aM = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == I {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 21163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 95378
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+94797, b+16)
	a = m.M
b:
	aI = m.G1
	Fn8063(m, aI+21140, 771, aI+1558)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
q:
	if f == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = m.G34
	if aZ != a0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q <= 1073741823 {
		goto B
	}
	c = f
h:
	a2 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[115])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if V == 0 {
		goto C
	}
	a4 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, h, U)
	a = m.M
	g = a4
D:
	if g != 0 {
		goto E
	}
	z = 0
	A = c
F:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		j = z
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		j = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = z
i:
	if j == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aD = m.G1
	Fn8063(m, aD+21140, 774, aD+1558)
	a = m.M
	k = 0
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		r = k
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		r = k
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = k
	goto e
G:
	aY = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	f = aY
	goto q
H:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
k:
	aS = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if N == 0 {
		goto G
	}
	aU = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	f = aU
	goto q
o:
	if l2 != 1 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	h = t
	goto k
p:
	aN = m.G1
	aO = Fn8248(m, l3, l1+l2<<2, b+80, b+92, l2, C, aN+21163)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO < 0 {
		goto H
	}
	if l2 != 0 {
		h = i
		goto k
	}
	if i != 0 {
		h = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 21163
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 95378
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+94797, b+48)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto p
l:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		k = q
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		k = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = q
	goto j
c:
	if p == 0 {
		j = o
		goto i
	}
	z = o
	A = p
	goto F
r:
	H = 0
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		o = H
		p = x
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		o = H
		p = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = H
	p = x
	goto c
s:
	x = 0
	y = aw
	goto r
t:
	if 1073741823 < E {
		c = v
		goto h
	}
	T = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		c = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = v
	goto h
A:
	S = m.Env.PyNumber_Long(m, f)
	a = m.M
	if S == 0 {
		aw = f
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	v = S
	E = a1
	goto t
B:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	v = f
	E = R
	goto t
C:
	a5 = m.Env.PyObject_GetAttr(m, h, U)
	a = m.M
	g = a5
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G34
	if a6 != a7 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W <= 1073741823 {
		goto L
	}
	e = g
m:
	a9 = m.G5
	if c == a9 {
		goto M
	}
	ba = m.G5
	if e == ba {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ab) {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = bb * (1 - ab&3)
	if ac != 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	d = c
a:
	if d == 0 {
		o = e
		p = c
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G34
	bx = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119])))
	if aq != bw {
		goto P
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G&1 == 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		q = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
	q = l
	goto l
x:
	if 1073741823 < F {
		e = w
		goto m
	}
	Z = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		e = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = w
	goto m
K:
	Y = m.Env.PyNumber_Long(m, g)
	a = m.M
	if Y == 0 {
		x = c
		y = g
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	w = Y
	F = a8
	goto x
L:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	w = g
	F = X
	goto x
M:
	bu = m.G5
	bv = m.Env.PyNumber_Subtract(m, bu, e)
	a = m.M
	d = bv
	goto a
n:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	if ah == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai == 0 {
		goto g
	}
	bi = m.G38
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if bi != aj {
		d = aj
		goto a
	}
	bj = m.G38
	ak = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ak {
		goto g
	}
	bk = m.G38
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = al
	if al != 0 {
		goto g
	}
	bl = m.G38
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+95158, b)
	a = m.M
	o = e
	p = c
	goto c
u:
	bf = m.G34
	af = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto n
	}
	bg = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	d = bg
	goto a
N:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if be&1 == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	d = c
	goto a
O:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = m.Env.PyLong_FromSsize_t(m, bc*(1-aa&3)-ac)
	a = m.M
	d = bd
	goto a
d:
	if n != 0 {
		q = n
		goto l
	}
	aw = d
	goto s
R:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as != 0 {
		goto S
	}
	av = au
T:
	bG = m.Env.PyLong_FromLong(m, av+1)
	a = m.M
	n = bG
	goto d
P:
	bD = m.G33
	if aq != bD {
		goto U
	}
	bK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bE = m.Env.PyFloat_FromDouble(m, base.F64_add(bK, float64(1)))
	a = m.M
	n = bE
	goto d
Q:
	as = G & 2
	at = int32(uint32(G) >> 3)
	if at == 1 {
		goto R
	}
	if at != 2 {
		goto V
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aJ = bI<<30 | bJ
	if as != 0 {
		goto W
	}
	aK = aJ
X:
	by = m.Env.PyLong_FromLongLong(m, aK+1)
	a = m.M
	n = by
	goto d
V:
	bz = m.G34
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = bC
	goto d
W:
	aK = 0 - aJ
	goto X
U:
	bF = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = bF
	goto d
S:
	av = 0 - au
	goto T
}
func Fn8477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aG, b, aH, y, z, F, aI, aJ, j, t, aK, aL, aM, u, G int32
	var c, aN, H, aO, I, aP, v, aQ, aR, aS, J, K, aT, n, aU, k int32
	var aV, aW, aX, L, N, O, w, A, aY, aZ, a0, P, Q, a1, a2, d int32
	var R, S, T, U, B, a3, a4, V, W, C, X, Y, Z, aa, D, a5 int32
	var a6, ab, ac, ad, ae, h, a7, af, a8, ag, a9, ba, e, bb, bc, bd int32
	var be, ah, ai, aj, ak, bf, bg, f, bh, al, bi, am, bj, bk, g, an int32
	var ao, ap, aq, ar, as, at, au, av, l, aw, ax, q, r, ay, o, p int32
	var az, aA, aB, aC, i, x, aD, aE, aF, s int32
	var bl int64
	_, _ = aM, aS
	E = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aH = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == E {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 95378
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+94797, b)
	a = m.M
a:
	aF = m.G1
	Fn8063(m, aF+76862, 1998, aF+1558)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
k:
	if n == 0 {
		goto y
	}
	aU = m.G5
	if n != aU {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto A
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+45664)
	a = m.M
	q = 2001
	r = 0
e:
	ay = m.G1
	Fn8063(m, ay+76862, q, ay+1558)
	a = m.M
	o = r
	p = 0
l:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		i = p
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		i = p
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = i
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		s = i
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = i
	goto d
B:
	aT = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	n = aT
	goto k
C:
	if j == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	aN = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if I == 0 {
		goto B
	}
	aP = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	n = aP
	goto k
i:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	c = u
	goto g
j:
	aI = m.G1
	aJ = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, y, aI+77101)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < 0 {
		goto C
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+94797, b+32)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto j
n:
	o = h
	p = h
	goto l
o:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[122])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ag == 0 {
		goto F
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	e = a9
G:
	if e == 0 {
		goto b
	}
	bb = m.G12
	if e == bb {
		goto p
	}
	bc = m.G11
	if e == bc {
		goto p
	}
	bd = m.G5
	if e != bd {
		goto H
	}
p:
	be = m.G12
	ai = base.B2i32(e == be)
I:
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
	if ai == 0 {
		goto J
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	f = m.Env.PyNumber_Add(m, h, bg)
	a = m.M
	if f == 0 {
		goto b
	}
	bh = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[122])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if am == 0 {
		goto K
	}
	bj = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = bj
L:
	if g == 0 {
		l = f
		goto c
	}
	an = 0
	ao = Fn8290(m, f, g, an)
	a = m.M
	if ao == an {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	o = h
	p = ao
	goto l
y:
	ae = m.G1
	Fn8063(m, ae+76862, 1999, ae+1558)
	a = m.M
	i = 0
	goto f
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
N:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), D)
	a = m.M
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
	if ab != 0 {
		h = ab
		goto o
	}
	q = 2003
	r = D
	goto e
A:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	N = b + 68
	O = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	A = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[125])))
	if A != aY {
		goto P
	}
	P = 24
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(w+P)))
	if Q == 0 {
		goto u
	}
	a1 = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, N, -2147483646, 0)
	a = m.M
	d = a1
R:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto v
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	T = 2001
	if d != 0 {
		goto S
	}
	q = T
	r = 0
	goto e
u:
	a2 = m.Env.PyObject_VectorcallDict(m, w, N, int32(-2147483646), int32(0))
	a = m.M
	d = a2
	goto R
P:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if aZ&8 == 0 {
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	P = a0
	goto Q
S:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
T:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	V = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483647), B)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto h
	}
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		Y = C
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto h
	}
	Y = X
U:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if V == 0 {
		q = T
		r = B
		goto e
	}
	h = V
	goto o
F:
	ba = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	e = ba
	goto G
b:
	q = 2004
	r = h
	goto e
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
H:
	ah = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ah < 0 {
		l = e
		goto c
	}
	ai = ah
	goto I
M:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		l = f
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	goto c
J:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
	goto n
K:
	bk = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = bk
	goto L
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aS, b, aT, w, x, J, aU, aV, i, s, aW, aX, aY, t, K int32
	var h, aZ, L, a0, N, a1, u, a2, a3, a4, O, P, a5, c, y, a6 int32
	var a7, a8, Q, z, R, S, T, U, a9, ba, bb, bc, bd, V, W, be int32
	var bf, l, A, X, B, Y, d, bg, Z, aa, bh, bi, bj, bk, bl, ab int32
	var n, ac, ad, ae, af, ag, ah, bm, C, bn, o, ai, aj, bo, bp, bq int32
	var ak, al, am, an, ao, ap, e, br, aq, bs, ar, bt, bu, g, bv, bw int32
	var p, as, at, bx, by, D, E, au, av, aw, ax, k, q, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, F, G, f, aN int32
	var j, v, aO, aP, aQ, r int32
	var bz, bA, bB, aR, H int64
	var bC float64
	_, _ = aY, a4
	I = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aT = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	if l3 == I {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 64196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+94797, b)
	a = m.M
b:
	aQ = m.G1
	Fn8063(m, aQ+64174, 2165, aQ+1558)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
n:
	y = 2174
	if c == 0 {
		f = y
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G34
	a8 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[128])))
	if a6 != a7 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&1 == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		d = c
		goto A
	}
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	X = c
	B = S
B:
	if 1073741823 < B {
		goto o
	}
	Y = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	d = X
A:
	bg = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[129])))
	if d != Z {
		goto C
	}
	n = 0
d:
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
	if n == 0 {
		goto D
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto g
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		r = j
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		r = j
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		r = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = j
	goto c
E:
	a5 = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = a5
	goto n
F:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	aZ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[127])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if N == 0 {
		goto E
	}
	a1 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = a1
	goto n
l:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	h = t
	goto h
m:
	aU = m.G1
	aV = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, w, aU+64196)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto F
	}
	if l2 != 0 {
		h = i
		goto h
	}
	if i != 0 {
		h = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 64196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+94797, b+32)
	a = m.M
	goto b
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto m
a:
	aN = m.G1
	Fn8063(m, aN+64174, f, aN+1558)
	a = m.M
	j = 0
	goto g
i:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = G
	goto a
j:
	br = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[127])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ar == 0 {
		goto I
	}
	bt = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	g = bt
J:
	if g == 0 {
		goto q
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[130])))
	p = Fn8495(m, g, bw)
	a = m.M
	if p == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G21
	if bx == by {
		goto K
	}
	k = 0
	q = e
	ay = b + 60
	az = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aA = Fn8056(m, q, ay, az)
	a = m.M
	if k == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aA != 0 {
		j = aA
		goto g
	}
	f = 2176
	goto a
M:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		f = y
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = 2174
	if ao == 0 {
		F = d
		G = ap
		goto i
	}
	f = ap
	goto a
N:
	if 1073741823 < A {
		f = y
		goto a
	}
	al = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = 2174
	if al == 0 {
		F = c
		G = am
		goto i
	}
	f = am
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto N
	}
	X = l
	B = A
	goto B
O:
	bf = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	l = bf
	goto e
f:
	be = m.Env.PyNumber_Rshift(m, c, Q)
	a = m.M
	l = be
	goto e
z:
	T = z & 2
	U = int32(uint32(z) >> 3)
	if U == 1 {
		goto P
	}
	if U != 2 {
		goto Q
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aR = bA<<30 | bB
	if T != 0 {
		goto R
	}
	H = aR
S:
	if H < 0 {
		goto f
	}
	a9 = m.Env.PyLong_FromLongLong(m, int64(uint64(H)>>32))
	a = m.M
	l = a9
	goto e
P:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 0 {
		goto T
	}
	W = V
U:
	if 0 <= W {
		goto O
	}
	goto f
Q:
	ba = m.G34
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	l = bd
	goto e
R:
	H = 0 - aR
	goto S
T:
	W = 0 - V
	goto U
C:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G34
	if aa != bh {
		goto V
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi&-6 == 8 {
		goto W
	}
	n = 1
	goto d
V:
	bk = m.G33
	if aa != bk {
		goto X
	}
	bC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	n = base.F64_ne(bC, float64(65535))
	goto d
W:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = base.B2i32(bj != 65535)
	goto d
X:
	bl = m.Env.PyObject_RichCompare(m, d, Z, int32(3))
	a = m.M
	ab = Fn8277(m, bl)
	a = m.M
	if ab < 0 {
		goto M
	}
	n = ab
	goto d
D:
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[131])))
	C = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[132])))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bm, C, bn)
	a = m.M
	if o == 0 {
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		e = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
	e = o
	goto j
Y:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aj, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	f = 2176
	goto a
u:
	ak = Fn8070(m, C)
	a = m.M
	if ak != 0 {
		e = ak
		goto j
	}
	f = 2176
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
I:
	bu = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	g = bu
	goto J
q:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aJ = 2176
	if g == 0 {
		f = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		f = aJ
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	aM = 2176
	if aL != 0 {
		f = aM
		goto a
	}
	F = g
	G = aM
	goto i
K:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	k = E
	q = D
	ay = b + 56
	az = 2
	goto L
}
func Fn8500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aQ, b, aR, E, F, K, aS, aT, p, x, aU, aV, aW, y, L int32
	var j, v, aX, aY, aZ, z, a0, a1, a2, N, O, P, e, Q, a3, G int32
	var a4, R, H, a5, a6, I, S, a7, a8, a9, ba, T, U, k, V, W int32
	var bb, X, bc, Y, bd, be, q, Z, aa, r, ab, ac, bf, ad, A, bg int32
	var bh, bi, ae, d, af, ag, bj, ah, bk, ai, bl, bm, c, aj, bn, ak int32
	var al, am, B, bo, bp, an, ao, bq, br, bs, bt, s, bu, bv, l, ap int32
	var aq, ar, as, bw, bx, at, by, bz, au, av, aw, ax, ay, C, az, aA int32
	var aB, aC, aD, n, h, o, aE, aF, aG, aH, f, i, g, aI, aJ, aK int32
	var aL, u, aM, t, D, aN, aO, aP, w int32
	var bA int64
	_, _ = aW, a2
	J = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aR = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == J {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 95378
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, z+94797, b)
	a = m.M
b:
	aP = m.G1
	Fn8063(m, aP+77045, 2221, aP+1558)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = t
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		w = t
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		w = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = t
	goto e
c:
	aM = m.G1
	Fn8063(m, aM+77045, u, aM+1558)
	a = m.M
	t = 0
	goto f
A:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
B:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		aD = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	a3 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[124])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if R == 0 {
		goto D
	}
	H = 2222
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+12646)
	a = m.M
	if a6 != 0 {
		aG = e
		aH = H
		goto m
	}
	I = 0
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, G, e, I)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		k = S
		goto n
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		f = I
		i = e
		g = H
		goto d
	}
	a8 = m.G1
	a9 = m.G14
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+45831)
	a = m.M
	f = I
	i = e
	g = H
d:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if f == 0 {
		u = g
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		u = g
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto c
E:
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
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto A
	}
	aX = m.G1
	aY = m.G6
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+45664)
	a = m.M
	u = 2222
	goto c
j:
	if l2 != 1 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	j = y
	goto g
k:
	aS = m.G1
	aT = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, E, aS+77101)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT < 0 {
		goto E
	}
	if l2 != 0 {
		j = p
		goto g
	}
	if p != 0 {
		j = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 95378
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+94797, b+32)
	a = m.M
	goto b
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto k
m:
	f = 0
	i = aG
	g = aH
	goto d
a:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if n == 0 {
		u = o
		goto c
	}
	aG = n
	aH = o
	goto m
l:
	n = 0
	h = aD
	o = 2222
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bb = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[126])))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if Y == 0 {
		goto H
	}
	bd = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, k, X)
	a = m.M
	q = bd
I:
	if q == 0 {
		aD = k
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	r = Fn8056(m, q, b+64|4, -2147483648)
	a = m.M
	if r != 0 {
		goto J
	}
	f = 0
	i = q
	g = 2222
	goto d
D:
	T = 0
	U = m.Env.PyObject_Call(m, G, e, T)
	a = m.M
	if U != 0 {
		k = U
		goto n
	}
	f = T
	i = e
	g = 2222
	goto d
H:
	be = m.Env.PyObject_GetAttr(m, k, X)
	a = m.M
	q = be
	goto I
J:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bf = m.G1
	ad = 2222
	A = m.Env.PyObject_Str(m, r)
	a = m.M
	if A == 0 {
		n = 0
		h = r
		o = ad
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[133])))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bi = m.G20
	if bh == bi {
		d = A
		goto t
	}
	ae = Fn8249(m, A, bg)
	a = m.M
	if ae != 0 {
		d = ae
		goto t
	}
	n = 0
	h = r
	o = ad
	goto a
t:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[134])))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto K
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, j, ah)
	a = m.M
	c = bl
L:
	if c != 0 {
		goto M
	}
	f = 0
	i = d
	g = 2223
	goto d
K:
	bm = m.Env.PyObject_GetAttr(m, j, ah)
	a = m.M
	c = bm
	goto L
M:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if bn&1 == 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		s = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	s = c
h:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[135])))
	l = m.Env.PyObject_Format(m, s, bv)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if l != 0 {
		goto O
	}
	n = d
	h = c
	o = 2223
	goto a
N:
	al = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	if al == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+64))
	if am == 0 {
		goto i
	}
	B = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if B == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = m.G34
	if bo == bp {
		s = B
		goto h
	}
	an = Fn8374(m, B)
	a = m.M
	if an != 0 {
		s = an
		goto h
	}
	n = d
	h = c
	o = 2223
	goto a
i:
	ao = 2223
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		n = d
		h = c
		o = ao
		goto a
	}
	br = m.G1
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+64035)
	a = m.M
	n = d
	h = c
	o = ao
	goto a
O:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	av = 25
	aw = 31
	ax = 2
	ay = 7
	C = Fn8292(m, b+64, 3, by+bz+1, au<<(uint(av)%32)>>(uint(aw)%32)+int32(uint32(au)>>(uint(ax)%32))&ay|(at<<(uint(av)%32)>>(uint(aw)%32)+int32(uint32(at)>>(uint(ax)%32))&ay))
	a = m.M
	if C == 0 {
		f = l
		i = d
		g = 2222
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		t = C
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		t = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = C
	goto f
}
func Fn8634(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G57
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G57
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn8996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, b, a0, Q, z, A, R, a1, a2, h, B, S, C, T, i int32
	var a3, U, V, a4, a5, a6, W, X, D, Y, E, v, n, F, Z, a7 int32
	var G, a8, o, aa, ab, a9, ba, bb, ac, d, bc, bd, H, I, ad, ae int32
	var af, ag, ah, j, p, ai, k, aj, ak, al, am, an, be, J, bf, q int32
	var ao, ap, bg, bh, bi, aq, ar, f, as, w, at, bj, bk, au, av, bl int32
	var bm, aw, bn, bo, r, K, ax, ay, az, aA, bp, L, bq, s, aB, aC int32
	var br, bs, bt, aD, aE, aF, aG, aH, e, bu, bv, N, O, aI, aJ, aK int32
	var aL, l, aM, t, aN, aO, aP, aQ, aR, aS, c, aT, x, aU, aV, g int32
	var y, aW, aX, aY, u int32
	var bw int64
	_ = a6
	P = 0
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	a0 = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == P {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z <= -1 {
		goto b
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 58607
	a3 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if -1 < l2 {
		goto A
	}
	U = i + 7675
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if -1 < l2 {
		goto C
	}
	V = i + 24961
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+94797, b)
	a = m.M
b:
	aY = m.G1
	Fn8838(m, aY+58600, 591, aY+3178)
	a = m.M
	u = 0
c:
	m.G0 = b + 32
	return u
m:
	Z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[139])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if o == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	d = o
n:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G21
	if bc == bd {
		goto F
	}
	ah = b + 28
	j = 0
	p = d
	ai = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn8842(m, p, ah, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if k == 0 {
		goto f
	}
	an = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[138])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[140])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if q == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
p:
	as = Fn8956(m, F, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if as < 0 {
		goto I
	}
	if 1073741823 < w {
		goto q
	}
	at = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if as == 0 {
		goto r
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[141])))
	au = m.Env.PySequence_Contains(m, k, bk)
	a = m.M
	if 0 <= au {
		goto J
	}
	c = 605
a:
	aT = m.G1
	Fn8838(m, aT+58600, c, aT+3178)
	a = m.M
	x = 0
K:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		g = x
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		g = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = x
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		u = g
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		u = g
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = g
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	F = n
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	n = v
	goto d
L:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= Y {
		n = D
		goto d
	}
	E = Y
	v = D
	goto h
M:
	if h == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	switch l2 {
	case 0:
		goto N
	case 1:
		goto L
	default:
		goto z
	}
l:
	a1 = m.G1
	a2 = Fn8934(m, l3, l1+l2<<2, b+24, b+20, l2, z, a1+58607)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a2 < 0 {
		goto M
	}
	if h != 0 {
		F = h
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if S < 1073741824 {
		E = S
		v = B
		goto h
	}
	n = B
	goto d
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	goto l
N:
	C = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if T < 1073741824 {
		E = T
		v = C
		goto h
	}
	n = C
	goto d
A:
	U = i + 7248
	goto B
C:
	V = i + 95378
	goto D
f:
	ar = m.G1
	Fn8838(m, ar+58600, 604, ar+3178)
	a = m.M
	g = 0
	goto g
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto P
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ac = Fn8858(m, G)
	a = m.M
	if ac == 0 {
		goto f
	}
	d = ac
	goto n
F:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ah = b + 24
	j = I
	p = H
	ai = 2
	goto G
H:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto t
	}
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ap, bh)
	a = m.M
	if bi != 0 {
		goto S
	}
	c = 605
	goto a
t:
	aq = Fn8858(m, J)
	a = m.M
	if aq != 0 {
		f = aq
		goto p
	}
	c = 605
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
i:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G21
	if bu == bv {
		goto T
	}
	l = 0
	aM = b + 28
	t = e
	aN = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	aO = Fn8842(m, t, aM, aN)
	a = m.M
	if l == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if aO != 0 {
		x = aO
		goto K
	}
	c = 607
	goto a
v:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aH
	goto a
I:
	if w <= 1073741823 {
		goto V
	}
	c = 605
	goto a
r:
	aA = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[138])))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[142])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if s == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		e = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	e = s
	goto i
J:
	if au != 1 {
		goto r
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	aw = 606
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = Fn8842(m, bo, b+28, -2147483647)
	a = m.M
	if r == av {
		c = aw
		goto a
	}
	K = 0
	Fn8883(m, r, K, K, K)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		c = aw
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	az = 606
	if ay == 0 {
		aG = r
		aH = az
		goto v
	}
	c = az
	goto a
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto w
	}
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, aC, bs)
	a = m.M
	if bt != 0 {
		goto X
	}
	c = 607
	goto a
w:
	aD = Fn8858(m, L)
	a = m.M
	if aD != 0 {
		e = aD
		goto i
	}
	c = 607
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
V:
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 605
	if aE != 0 {
		c = aF
		goto a
	}
	aG = f
	aH = aF
	goto v
T:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aI + 1
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	l = O
	aM = b + 24
	t = N
	aN = 2
	goto U
}
func Fn9276(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G57
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G57
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn9461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aM, b, t, u, v, H, w, I, x, J, y, K, z, L, aN int32
	var aO, N, aP, O, aQ, P, A, aR, aS, Q, aT, aU, aV, aW, R, aX int32
	var aY, aZ, a0, S, a1, a2, a3, g, a4, a5, a6, h, T, U, c, B int32
	var V, W, C, X, Y, Z, D, aa, ab, ac, ad, i, ae, af, E, ag int32
	var ah, F, ai, a7, aj, a8, ak, G, a9, al, ba, bb, bc, am, bd, be int32
	var bf, an, bg, bh, d, bi, ao, bj, j, ap, aq, ar, as, k, at, au int32
	var l, av, aw, bk, n, ax, bl, ay, bm, bn, e, bo, az, aA, aB, bp int32
	var bq, br, o, aC, aD, p, aE, aF, q, aG, aH, r, aI, aJ, aK, f int32
	var aL, bs, bt, bu int64
	_, _, _ = a6, bo, br
	s = 0
	aM = m.G0
	b = aM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	t = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == s {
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
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 74495
	bo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	az = e + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto A
	}
	aA = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto C
	}
	aB = e + 24961
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, e+94797, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aK = m.G1
	Fn9351(m, aK+70578, 116, aK+3646)
	a = m.M
	f = 0
b:
	m.G0 = b + 128
	return f
c:
	bi = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ao {
		goto E
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ao + 1
E:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto j
	}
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bk = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		f = bk
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = m.G5
	if 1073741823 < ax {
		f = bl
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	bm = m.G5
	if ay != 0 {
		f = bm
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bn = m.G5
	f = bn
	goto b
l:
	c = 1
	switch l2 + -1 {
	case 0:
		af = c
		E = s
		ag = c
		ah = c
		goto s
	case 1:
		ab = c
		ac = c
		ad = c
		goto t
	case 2:
		Y = c
		Z = c
		goto u
	case 3:
		W = c
		goto v
	case 4:
		goto F
	default:
		goto x
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
m:
	aN = m.G1
	aO = Fn9438(m, l3, l1+l2<<2, b+64, b+96, l2, u, aN+74495)
	a = m.M
	if aO < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N != 0 {
		A = N
		goto G
	}
	aP = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < O {
		goto H
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = O + 1
H:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR != 0 {
		goto I
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto J
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
J:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
I:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aV != 0 {
		goto K
	}
	aW = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < R {
		goto L
	}
	aX = m.G12
	*(*int32)(unsafe.Add(a, uint32(aX))) = R + 1
L:
	aY = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ != 0 {
		goto M
	}
	a0 = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < S {
		goto N
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = S + 1
N:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
M:
	if l2 != 0 {
		d = A
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 != 0 {
		d = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 95378
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, g+94797, b+32)
	a = m.M
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto o
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto p
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	if E != 0 {
		G = E
		goto U
	}
	a7 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aj {
		goto V
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = aj + 1
V:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	G = ak
U:
	if af == 0 {
		goto W
	}
	a9 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < al {
		goto X
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = al + 1
X:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
W:
	if ag == 0 {
		goto Y
	}
	bc = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < am {
		goto Z
	}
	bd = m.G12
	*(*int32)(unsafe.Add(a, uint32(bd))) = am + 1
Z:
	be = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
Y:
	if ah == 0 {
		d = G
		goto c
	}
	bf = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < an {
		goto aa
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = an + 1
aa:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	d = G
	goto c
t:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	af = ad
	E = i
	ag = ab
	ah = ac
	goto s
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	ab = Z
	ac = Y
	ad = 0
	goto t
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	Y = W
	Z = 0
	goto u
F:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	W = 0
	goto v
y:
	az = e + 7675
	goto z
A:
	aA = 1
	goto B
C:
	aB = e + 95378
	goto D
}
func Fn11416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, c, bd, q, k, N, be, bf, bg, O, bh, bi, P, Q, x, bj int32
	var R, b, z, S, T, i, bk, bl, U, bm, A, V, B, W, C, X int32
	var D, Y, Z, bn, bo, bp, aa, ab, ac, ad, ae, af, ag, y, ah, ai int32
	var aj, bq, E, br, r, ak, al, bs, bt, bu, am, g, bv, an, bw, ao int32
	var bx, by, d, ap, aq, s, bz, bA, bB, e, ar, bC, as, at, bD, bE int32
	var bF, bG, bH, t, au, F, av, aw, ax, bI, bJ, G, H, ay, az, aA int32
	var aB, aC, u, l, aD, f, aE, aF, aG, aH, aI, aJ, bK, bL, bM, bN int32
	var aK, aL, aM, aN, aO, bO, aP, bP, aQ, bQ, aR, bR, bS, I, J, aS int32
	var v, aT, aU, aV, aW, aX, n, o, w, p, h, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, K, a7, a8, a9, L, bT, ba, j, bb int32
	_, _ = bg, bF
	bc = m.G0
	c = bc - 32
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bd != 0 {
		bb = 0
		goto x
	}
	if l2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if k != 0 {
		goto y
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 85806
	be = m.G37
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, N+9457, c)
	a = m.M
a:
	L = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bT == L {
		j = L
		goto b
	}
	ba = m.G1
	Fn11412(m)
	a = m.M
	Fn11305(m, ba+31976, 100, ba+1361)
	a = m.M
	j = L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11316(m, l0)
	a = m.M
	bb = j
x:
	m.G0 = c + 32
	return bb
y:
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = m.G30
	if O == bh {
		goto z
	}
	bi = m.G31
	if O != bi {
		goto A
	}
z:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		Q = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	Q = 0
B:
	b = k
	z = Q
	S = 0
C:
	T = c + 28
	i = S
D:
	if z != 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bk != bl {
		goto F
	}
	if U <= i {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(bm+i<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V < 1073741824 {
		C = A
		X = V
		goto l
	}
	D = A
m:
	af = D
	ag = i + 1
G:
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = af
	if y == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	aj = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148])))
	br = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, E, br)
	a = m.M
	if r == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		g = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
	g = r
n:
	bv = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[149])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ao == 0 {
		goto I
	}
	bx = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	d = bx
J:
	if d != 0 {
		goto K
	}
	aU = g
	aV = 0
	aW = b
L:
	aX = 0
	n = aU
	o = aV
	w = aW
	p = aX
	h = aX
o:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if o == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if p == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if h == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto a
	}
	K = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		a8 = K
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7
M:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
c:
	aT = 0
	aU = aT
	aV = aT
	aW = v
	goto L
A:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = *(*int32)(unsafe.Add(a, uint32(bj)+112))
	if R == 0 {
		v = x
		goto c
	}
	b = x
	z = R
	S = -1
	goto C
i:
	aS = 0
	n = aS
	o = I
	w = b
	p = J
	h = aS
	goto o
N:
	bO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aP {
		goto O
	}
	bP = m.G12
	*(*int32)(unsafe.Add(a, uint32(bP))) = aP + 1
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = m.G12
	if 1073741823 < aQ {
		j = bQ
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	bR = m.G12
	if aR != 0 {
		j = bR
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bS = m.G12
	j = bS
	goto b
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	ac = m.G11
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		j = ac
		goto b
	}
	ae = m.G11
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	j = ae
	goto b
E:
	Y = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Y != 0 {
		af = Y
		ag = i
		goto G
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto d
	}
	bn = m.G25
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = Fn11327(m, Z, bo)
	a = m.M
	if bp == 0 {
		v = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
	D = C
	goto m
F:
	if U <= i {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		D = B
		goto m
	}
	C = B
	X = W
	goto l
H:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto P
	}
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, al, bt)
	a = m.M
	if bu == 0 {
		v = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	am = Fn11308(m, E)
	a = m.M
	if am == 0 {
		v = b
		goto c
	}
	g = am
	goto n
I:
	by = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	d = by
	goto J
K:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[150])))
	e = Fn11296(m, bB, T, -2147483647)
	a = m.M
	if e == s {
		I = s
		J = d
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if as == 0 {
		at = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = at + 57517
		bD = m.G16
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, at+55760, c+16)
		a = m.M
		n = 0
		o = s
		w = b
		p = d
		h = e
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	t = m.Env.PyObject_VectorcallMethod(m, bH, c+24, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto j
	}
	F = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		aw = F
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto j
	}
	aw = av
R:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if t == 0 {
		I = s
		J = d
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G21
	if bI == bJ {
		goto S
	}
	aC = -2147483647
	u = d
	l = 0
	aD = T
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	f = Fn11296(m, u, aD, aC)
	a = m.M
	if l == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if f == 0 {
		v = b
		goto c
	}
	bK = m.G12
	if f == bK {
		goto u
	}
	bL = m.G11
	if f == bL {
		goto u
	}
	bM = m.G5
	if f != bM {
		goto U
	}
u:
	bN = m.G12
	aM = base.B2i32(f == bN)
V:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if aM == 0 {
		i = ag
		goto D
	}
	goto N
S:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aC = 2
	u = G
	l = H
	aD = c + 24
	goto T
U:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aL < aK {
		I = f
		J = aK
		goto i
	}
	aM = aL
	goto V
}
func Fn11985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a0, g, G, H, e, I, a1, c, J, h, K, L, x, N, a2 int32
	var O, P, o, a3, y, a4, a5, a6, Q, a7, R, S, T, U, V, W int32
	var X, b, Y, Z, a8, k, a9, ba, bb, bc, aa, ab, d, B, ac, bd int32
	var ad, be, ae, bf, af, bg, bh, ag, ah, ai, p, bi, bj, bk, bl, q int32
	var bm, aj, bn, ak, bo, bp, al, C, am, bq, an, br, f, ao, ap, bs int32
	var aq, bt, ar, bu, bv, as, z, D, at, au, av, aw, r, bw, bx, by int32
	var bz, s, bA, ax, bB, ay, bC, bD, az, E, aA, aB, aC, aD, aE, aF int32
	var aG, aH, t, u, aI, aJ, A, aK, aL, aM, aN, v, aO, i, j, aP int32
	var aQ, l, n, aR, aS, aT, aU, aV, aW, aX, aY, w int32
	var aZ int64
	_, _ = a3, a6
	F = 0
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	G = 2
	if G < l2 {
		goto x
	}
	H = G
y:
	e = m.Env.PyTuple_FromArray(m, l1+8, H+-2)
	a = m.M
	if e == 0 {
		w = F
		goto c
	}
	if l3 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
	}
	if I == 0 {
		goto f
	}
	a1 = m.G1
	Fn11973(m, a1+74495, l3)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q < 1073741824 {
		goto z
	}
h:
	X = m.G1
	Fn11778(m, X+71073, 287, X+2537)
	a = m.M
	w = F
c:
	m.G0 = g + 32
	return w
x:
	H = l2
	goto y
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aX {
		w = n
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		w = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = n
	goto c
l:
	l = aQ
	n = 0
	goto d
a:
	aP = m.G1
	Fn11778(m, aP+71073, i, aP+2537)
	a = m.M
	aQ = j
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		k = e
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = a8
B:
	a9 = m.G12
	if k == a9 {
		goto n
	}
	ba = m.G11
	if k == ba {
		goto n
	}
	bb = m.G5
	if k != bb {
		goto C
	}
n:
	bc = m.G12
	ab = base.B2i32(k == bc)
D:
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ab != 0 {
		goto E
	}
	if d != 0 {
		goto F
	}
	i = 289
	j = b
	goto a
z:
	W = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	R = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if R != 0 {
		b = R
		goto m
	}
	S = 287
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		i = S
		j = T
		goto a
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	i = S
	j = V
	goto a
f:
	if l2 < 2 {
		goto G
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
H:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
I:
	L = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[152])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153])))
	if N < 1 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a2 != 16 {
		goto o
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153]))) = P
	o = *(*int32)(unsafe.Add(a, uint32(O+935412+P<<2)+1568))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(o))) = aZ
	a3 = m.Env.PyObject_Init(m, o, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	b = o
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 74495
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y + 7675
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y + 24961
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, y+94797, g)
	a = m.M
	goto g
C:
	aa = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto D
	}
	i = 288
	j = b
	goto a
b:
	aO = m.G1
	Fn11778(m, aO+71073, v, aO+2537)
	a = m.M
	aQ = b
	goto l
p:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	v = aN
	goto b
q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		v = A
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		v = A
		goto b
	}
	aM = d
	aN = A
	goto p
e:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		l = b
		n = u
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		l = b
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = b
	n = u
	goto d
r:
	aH = m.G1
	Fn11778(m, aH+71073, aG, aH+2537)
	a = m.M
	t = aF
	u = 0
	goto e
J:
	if 1073741823 < z {
		v = 294
		goto b
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	aE = 294
	if aD != 0 {
		v = aE
		goto b
	}
	aM = f
	aN = aE
	goto p
s:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		t = E
		u = aA
		goto e
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	t = E
	u = aC
	goto e
E:
	if d != 0 {
		goto K
	}
	i = 294
	j = b
	goto a
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		ad = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bd
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	be = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[154])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if af == 0 {
		goto M
	}
	bg = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, d)
	a = m.M
	ag = bg
N:
	if 0 <= ag {
		goto O
	}
	A = 289
	goto q
M:
	bh = m.Env.PyObject_SetAttr(m, c, ae, d)
	a = m.M
	ag = bh
	goto N
O:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	q = Fn11770(m, p+814604, bi, b, bj, bk, bl)
	a = m.M
	if q == 0 {
		i = 290
		j = b
		goto a
	}
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[159])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if ak == 0 {
		goto P
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, q)
	a = m.M
	al = bo
Q:
	if 0 <= al {
		E = q
		goto s
	}
	aF = q
	aG = 292
	goto r
P:
	bp = m.Env.PyObject_SetAttr(m, c, aj, q)
	a = m.M
	al = bp
	goto Q
K:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		an = C
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = bq
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = m.Env.PyNumber_Add(m, d, br)
	a = m.M
	if f == 0 {
		A = 294
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bs = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[154])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if ar == 0 {
		goto S
	}
	bu = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, f)
	a = m.M
	as = bu
T:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if as < 0 {
		goto J
	}
	if 1073741823 < z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
U:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	r = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	by = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	s = Fn11770(m, r+814620, bw, b, bx, by, bz)
	a = m.M
	if s != 0 {
		goto V
	}
	i = 295
	j = b
	goto a
S:
	bv = m.Env.PyObject_SetAttr(m, c, aq, f)
	a = m.M
	as = bv
	goto T
V:
	bA = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[159])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ay == 0 {
		goto W
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, s)
	a = m.M
	az = bC
X:
	if 0 <= az {
		E = s
		goto s
	}
	aF = s
	aG = 297
	goto r
W:
	bD = m.Env.PyObject_SetAttr(m, c, ax, s)
	a = m.M
	az = bD
	goto X
}
func Fn11995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, aV, b, d, aW, aX, x, aY, aZ, a0, R, g, S, a1, a2, a3 int32
	var a4, T, a5, a6, a7, U, a8, a9, V, ba, W, X, Y, Z, h, aa int32
	var ab, bb, bc, y, z, ac, ad, bd, o, p, k, A, B, ae, af, be int32
	var bf, bg, ag, ah, ai, c, C, D, bh, bi, bj, bk, bl, E, aj, bm int32
	var ak, F, al, bn, am, an, bo, G, bp, H, ao, bq, I, br, bs, J int32
	var ap, K, aq, ar, bt, q, as, at, au, av, aw, f, bu, bv, ax, L int32
	var ay, N, az, aA, aB, bw, r, bx, aC, aD, s, by, aE, aF, aG, bz int32
	var bA, l, bB, bC, bD, O, i, bE, bF, n, bG, bH, bI, P, j, bJ int32
	var bK, aH, bL, bM, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bN, t int32
	var aS, aT, e, bO, bP, u, bQ, aU, v, Q int32
	_, _ = a3, a7
	w = 0
	aV = m.G0
	b = aV - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aW {
	case 0:
		goto u
	case 1:
		goto v
	default:
		Q = w
	}
j:
	m.G0 = b + 48
	return Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11792(m, l0)
	a = m.M
	Q = v
	goto j
a:
	Fn11753(m, e)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11753(m, bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11753(m, bP)
	a = m.M
	u = 0
	Fn11753(m, u)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bQ == u {
		v = u
		goto b
	}
	aU = m.G1
	Fn11978(m)
	a = m.M
	Fn11778(m, aU+31976, 332, aU+2537)
	a = m.M
	v = u
	goto b
k:
	if D == 0 {
		goto w
	}
	bh = m.Env.PyDict_Size(m, c)
	a = m.M
	if C == bh {
		goto x
	}
	bi = m.G1
	bj = m.G6
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+42663)
	a = m.M
	q = -1
e:
	switch q + 1 {
	case 0:
		e = c
		goto a
	case 1:
		goto f
	default:
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bx
	if r == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	if s == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = m.Env.PyObject_Str(m, bA)
	a = m.M
	if l != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = c
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = ag
	C = ah
	D = ai
	goto k
n:
	ag = h
	ah = 0
	ai = Z
	goto m
v:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	if l2 == af {
		e = ae
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = ae
	C = bg
	D = bf
	goto k
u:
	aX = m.G5
	if l2 == aX {
		goto z
	}
	x = 0
	if l2 == x {
		e = x
		goto a
	}
	aY = m.G1
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+32934)
	a = m.M
	e = x
	goto a
z:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = S + 85806
		a1 = m.G37
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, S+9457, b)
		a = m.M
		e = R
		goto a
	}
	a4 = m.G5
	if g == a4 {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 18391
		a5 = m.G4
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
		a7 = m.Env.PyErr_Format(m, a6, T+95018, b+16)
		a = m.M
		e = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G9
	a9 = m.G1
	if U == a8 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	ba = m.G32
	if U != ba {
		goto B
	}
A:
	W = m.Env.PyDict_Size(m, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X <= 1073741823 {
		goto C
	}
	k = g
	A = W
	B = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k != 0 {
		ag = k
		ah = A
		ai = B
		goto m
	}
	e = 0
	goto a
B:
	if V == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Z = 0
	h = m.Env.PyObject_VectorcallMethod(m, V, b+20, int32(-2147483647), Z)
	a = m.M
	if h != 0 {
		goto E
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	e = aa
	goto a
C:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = X + Y
	k = g
	A = W
	B = Y
	goto o
c:
	k = o
	A = p
	B = 0
	goto o
D:
	bd = m.Env.PyObject_GetIter(m, g)
	a = m.M
	o = bd
	p = 0
	goto c
E:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = m.G31
	if ab == bb {
		goto n
	}
	bc = m.G30
	if ab == bc {
		goto n
	}
	y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	z = 0
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		o = y
		p = z
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		o = y
		p = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = y
	p = z
	goto c
d:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+87)))
	if bv&4 == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ax != 2 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
H:
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
I:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	goto l
f:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		v = au
		goto b
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	v = aw
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G31
	if an != bo {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp <= G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(c+G<<2+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if ao < 1073741824 {
		K = H
		aq = ao
		goto r
	}
	f = H
	goto d
x:
	bl = m.Env.PyDict_Next(m, c, b+40, b+20, b+44)
	a = m.M
	if bl == 0 {
		q = 0
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		ak = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = bm
K:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		am = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	am = bn
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	q = 1
	goto e
M:
	ar = m.Env.PyIter_Next(m, c)
	a = m.M
	if ar != 0 {
		f = ar
		goto d
	}
	bt = Fn11996(m)
	a = m.M
	q = bt
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	f = K
	goto d
J:
	bq = m.G30
	if an != bq {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bs+I<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741824 <= ap {
		f = J
		goto d
	}
	K = J
	aq = ap
	goto r
F:
	bw = Fn11998(m, f, b+36, b+32)
	a = m.M
	if bw != 0 {
		e = c
		goto a
	}
	goto l
G:
	if ax < 0 {
		e = c
		goto a
	}
	Fn11997(m, f)
	a = m.M
	e = c
	goto a
y:
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[161])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bD = m.G20
	if bC != bD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	i = l
O:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = m.Env.PyObject_Repr(m, bF)
	a = m.M
	if n != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	e = c
	goto a
N:
	O = Fn11982(m, l, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if O == 0 {
		e = c
		goto a
	}
	i = O
	goto O
P:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[161])))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = m.G20
	if bH != bI {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	j = n
R:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	aN = Fn11983(m, b+20, 3, bL+bM+1, aI<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aI)>>(uint(aL)%32))&aM|(aH<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aH)>>(uint(aL)%32))&aM))
	a = m.M
	if aN == 0 {
		e = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bN
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = aN
	goto j
Q:
	P = Fn11982(m, n, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if P == 0 {
		e = c
		goto a
	}
	j = P
	goto R
}
