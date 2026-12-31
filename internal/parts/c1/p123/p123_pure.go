//go:build !arm64 && !amd64

package p123

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p122"
	"unsafe"
)

func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, z, A, O, B, aR, aS, i, u, aT, aU, aV, v int32
	var P, j, Q, aW, aX, R, S, w, aY, aZ, a0, T, U, x, a1, V int32
	var W, X, Y, c, C, k, l, a2, a3, Z, a4, D, aa, E, ab, F int32
	var ac, G, ad, ae, a5, a6, a7, af, ag, ah, ai, aj, ak, d, al, am int32
	var an, a8, ao, a9, ap, ba, bb, e, H, I, aq, ar, bc, bd, f, as int32
	var J, at, au, av, be, bf, bg, bh, aw, ax, ay, az, bi, aA, bj, aB int32
	var bk, bl, s, aC, aD, o, h, p, g, aE, aF, aG, aH, aI, aJ, aK int32
	var K, L, q, r, aL, aM, n, y, aN, aO, t int32
	var bm int64
	_, _ = aV, a0
	N = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aQ = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == N {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 60677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107070
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+106450, b)
	a = m.M
a:
	X = m.G1
	Fn780(m, X+60640, 723, X+2244)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		t = n
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = n
	goto c
e:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		n = r
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		n = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto d
m:
	if K == 0 {
		n = L
		goto d
	}
	q = K
	r = L
	goto e
n:
	aK = m.G1
	Fn780(m, aK+60640, aJ, aK+2244)
	a = m.M
	K = aI
	L = 0
	goto m
b:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aI = o
	aJ = p
	goto n
p:
	k = 0
	l = Y
x:
	if C != 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a2 != a3 {
		goto z
	}
	if Z <= l {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(a4+l<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if aa < 1073741824 {
		F = D
		ac = aa
		goto q
	}
	G = D
r:
	d = G
	al = l + 1
A:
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
	a8 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ap == 0 {
		goto B
	}
	ba = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	e = ba
C:
	H = 0
	I = 726
	if e != 0 {
		goto D
	}
	o = d
	h = c
	p = I
	g = H
	goto b
E:
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if x != 0 {
		goto F
	}
	aI = 0
	aJ = 725
	goto n
G:
	if i == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = m.G11
	if Q == aW {
		goto H
	}
	aX = m.G13
	if Q != aX {
		goto E
	}
H:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		S = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	S = 0
I:
	Y = 0
	c = j
	C = S
	goto p
k:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	j = v
	goto i
l:
	B = 0
	aR = m.G1
	aS = Fn927(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aR+60677, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < B {
		goto G
	}
	if l2 != 0 {
		j = i
		goto i
	}
	if i != 0 {
		j = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+106450, b+32)
	a = m.M
	goto a
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto l
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	if V != 0 {
		Y = -1
		c = x
		C = V
		goto p
	}
	W = 0
	o = W
	h = x
	p = 725
	g = W
	goto b
L:
	bi = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aB == 0 {
		goto M
	}
	bk = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	s = bk
N:
	if s != 0 {
		goto O
	}
	o = d
	h = c
	p = 727
	g = H
	goto b
f:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		ak = ah
		goto P
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	ak = aj
P:
	K = k
	L = ak
	goto m
y:
	ad = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ad != 0 {
		d = ad
		al = l
		goto A
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto f
	}
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = Fn804(m, ae, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	o = k
	h = c
	p = 725
	g = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
	G = F
	goto r
z:
	if Z <= l {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		G = E
		goto r
	}
	F = E
	ac = ab
	goto q
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	bb = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	e = bb
	goto C
D:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
R:
	ar = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	J = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		au = J
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto j
	}
	au = at
S:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		o = d
		h = c
		p = I
		g = H
		goto b
	}
	be = m.G26
	if f == be {
		goto t
	}
	bf = m.G14
	if f == bf {
		goto t
	}
	bg = m.G5
	if f != bg {
		goto T
	}
t:
	bh = m.G26
	ax = base.B2i32(f == bh)
U:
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
	if ax == 0 {
		k = d
		l = al
		goto x
	}
	goto L
T:
	aw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto U
	}
	o = d
	h = c
	p = I
	g = f
	goto b
M:
	bl = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	s = bl
	goto N
O:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		r = s
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		r = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	r = s
	goto e
}
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, K, aF, n, L, x, N, y, O, z, aG, aH, A, P, B int32
	var Q, o, aI, aJ, aK, C, aL, aM, R, D, E, S, aN, T, U, F int32
	var h, i, aO, aP, aQ, aR, V, aS, W, G, H, aT, X, aU, aV, e int32
	var p, aW, Y, aX, Z, aY, aZ, c, I, a0, aa, a1, a2, a3, a4, q int32
	var ab, ac, J, a5, r, ad, ae, af, d, a6, ag, a7, ah, a8, a9, ai int32
	var ba, aj, bb, bc, ak, al, am, an, ao, ap, aq, ar, as, at, bd, f int32
	var g, au, j, s, av, aw, t, ax, ay, k, u, be, bf, bg, v, az int32
	var aA, w, aB, aC, aD, l int32
	var bh int64
	_, _ = aK, bg
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto j
	}
	L = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96136
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+106450, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn1332(m, aD+96106, 94, aD+2799)
	a = m.M
	l = 0
f:
	m.G0 = b + 80
	return l
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+106450, b+32)
	a = m.M
	goto d
u:
	k = h + 2
	goto b
v:
	k = h + 3
	goto b
g:
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto w
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, H, W)
	a = m.M
	e = aU
x:
	p = 0
	if e == p {
		f = p
		g = p
		goto a
	}
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto y
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, G, Y)
	a = m.M
	c = aY
z:
	I = 0
	if c == I {
		f = I
		g = I
		goto a
	}
	a0 = m.G1
	aa = m.G5
	a1 = m.G16
	if c != aa {
		goto A
	}
	aq = 0
	ar = aa
	as = a0 + 67162
	at = a1
B:
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	m.Env.PyErr_SetString(m, bd, as)
	a = m.M
	f = aq
	g = ar
a:
	Fn1314(m, e)
	a = m.M
	Fn1314(m, f)
	a = m.M
	Fn1314(m, g)
	a = m.M
	au = m.G1
	Fn1332(m, au+96106, 100, au+2799)
	a = m.M
	j = p
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = j
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		l = j
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		l = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = j
	goto f
l:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto D
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
E:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		k = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto E
	}
	F = T
D:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = F
	i = b + 72 + F<<2
F:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		k = h
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aP != 0 {
		goto G
	}
	k = h + 1
	goto b
r:
	C = 0
	aL = m.G1
	aM = Fn1408(m, l3, L, b+56, C, b+72, l2, n, aL+96136, C)
	a = m.M
	if aM < C {
		goto d
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto g
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aG = m.G1
	aH = Fn1408(m, l3, L, b+56, z, b+72, l2, n, aG+96136, z)
	a = m.M
	if aH < z {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto l
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aR == 0 {
		goto v
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto F
	}
	goto g
w:
	aV = m.Env.PyObject_GetAttr(m, H, W)
	a = m.M
	e = aV
	goto x
y:
	aZ = m.Env.PyObject_GetAttr(m, G, Y)
	a = m.M
	c = aZ
	goto z
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G9
	if a2 != a3 {
		goto L
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != 1 {
		goto M
	}
	d = c
c:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[9])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if ah == 0 {
		goto N
	}
	a8 = m.G1
	a9 = m.Env.Py_EnterRecursiveCall(m, a8+14230)
	a = m.M
	if a9 == 0 {
		goto O
	}
	f = d
	g = 0
	goto a
m:
	f = 0
	g = c
	goto a
n:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = af
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	a5 = m.G9
	r = Fn1326(m, a5, b+60, -2147483647, J)
	a = m.M
	if r == J {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = r
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		d = r
		goto c
	}
	af = r
	goto n
M:
	q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if q == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = q
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		af = q
		goto n
	}
	d = q
	goto c
o:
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
	j = al
	goto C
N:
	ak = m.Env.PyObject_Call(m, e, ag, d)
	a = m.M
	if ak != 0 {
		al = ak
		goto o
	}
	f = d
	g = 0
	goto a
O:
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, ag, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		al = ai
		goto o
	}
	ba = m.G1
	aj = 0
	bb = m.G24
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc != 0 {
		f = d
		g = aj
		goto a
	}
	aq = d
	ar = aj
	as = ba + 53042
	at = bb
	goto B
}
func Fn1433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, az, b, I, n, J, v, K, w, L, x, N, y, aA, aB, z int32
	var O, A, P, B, Q, o, aC, aD, aE, C, aF, aG, R, S, D, E int32
	var aH, F, G, e, f, aI, aJ, aK, aL, T, aM, U, g, j, d, aN int32
	var V, aO, aP, c, p, aQ, aR, aS, aT, W, X, Y, Z, aa, ab, aU int32
	var aV, q, ac, ad, ae, af, ag, ah, ai, aj, ak, h, al, i, am, an int32
	var ao, ap, aq, ar, k, r, aW, aX, aY, s, as, at, t, au, av, u int32
	var aw, ax, ay, l int32
	var aZ, a0 int64
	_, _ = aE, aY
	H = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == H {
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
		goto t
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 14555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+106450, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ay = m.G1
	Fn1332(m, ay+14530, 186, ay+2799)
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 14555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+106450, b+32)
	a = m.M
	goto c
w:
	k = f + 2
	goto a
x:
	k = f + 3
	goto a
y:
	k = l2 + E
	goto a
f:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if V == 0 {
		goto z
	}
	aO = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	c = aO
A:
	p = 201
	if c == 0 {
		h = p
		goto b
	}
	aQ = m.G26
	if c == aQ {
		goto m
	}
	aR = m.G14
	if c == aR {
		goto m
	}
	aS = m.G5
	if c != aS {
		goto B
	}
m:
	aT = m.G26
	X = base.B2i32(c == aT)
C:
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
	if X == 0 {
		goto D
	}
	aa = 0
	Fn1364(m, g, aa, aa)
	a = m.M
	h = 202
b:
	al = m.G1
	Fn1332(m, al+14530, h, al+2799)
	a = m.M
	i = 0
o:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if j == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if g == 0 {
		l = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		l = i
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = i
	goto e
q:
	R = 3
	S = l2 & R
	if S == R {
		G = l2
		goto E
	}
	D = b + 80 + l2<<2
	E = 0
F:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		goto y
	}
	F = E + 1
	if S^F != 3 {
		D = D + 4
		E = F
		goto F
	}
	G = l2 + F
E:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + G<<2
	f = G
G:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aJ != 0 {
		goto H
	}
	k = f + 1
	goto a
t:
	C = 0
	aF = m.G1
	aG = Fn1408(m, l3, J, b+64, C, b+80, l2, n, aF+14555, C)
	a = m.M
	if aG < C {
		goto c
	}
	goto q
j:
	if l2 != 3 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = 0
	aA = m.G1
	aB = Fn1408(m, l3, J, b+64, y, b+80, l2, n, aA+14555, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
H:
	aK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aL == 0 {
		goto x
	}
	T = f + 4
	if T != 3 {
		e = e + 16
		f = T
		goto G
	}
	goto f
z:
	aP = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	c = aP
	goto A
O:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		h = p
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
B:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto O
	}
	X = W
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	q = m.Env.PyObject_VectorcallMethod(m, aV, b+64, int32(-2147483645), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if q == 0 {
		h = 203
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto o
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto o
}
func Fn1888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, d, y, z, f, A, B, aG, v, w, C, D, E, aH int32
	var aI, g, F, G, H, I, J, K, L, N, O, P, q, Q, r, aJ int32
	var aK, aL, n, j, aM, aN, aO, R, S, T, s, x, aP, aQ, aR, U int32
	var V, aS, aT, h, W, X, aU, Y, aV, Z, aW, aX, c, aa, ab, e int32
	var aY, ac, aZ, a0, ad, a1, a2, a3, a4, ae, t, af, ag, ah, ai, aj int32
	var ak, al, am, an, k, ao, ap, aq, ar, as, a5, o, p, at, au, av int32
	var aw, ax, ay, az, u, a6, a7, a8, aA, aB, aC, aD, aE, l int32
	var a9 int64
	_, _ = aL, a8
	i = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		l = i
		goto b
	}
	y = 1
	if y < l2 {
		goto v
	}
	z = y
w:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		az = i
		goto g
	}
	l = i
b:
	m.G0 = b + 80
	return l
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aE = m.G1
	Fn1841(m, aE+83384, 88, aE+1324)
	a = m.M
	l = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107070
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+106450, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = az
	goto b
x:
	aG = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
y:
	D = 1
	if l2 < D {
		goto A
	}
	E = D
B:
	aH = m.G1
	aI = Fn1882(m, l3, l1+l2<<2, b+64, d, b+60, E, v, aH+86927, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto C
	}
	if 0 < l2 {
		n = g
		goto e
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto D
	}
	G = l2
	H = F
E:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto E
	}
	K = I
D:
	if uint32(l2+6) < 7 {
		n = g
		goto e
	}
	L = K + -1
F:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto F
	}
	n = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto G
	}
	aM = m.G1
	aN = m.G6
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+52889)
	a = m.M
c:
	as = m.G1
	Fn1841(m, as+83384, 89, as+1324)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = a5
	p = 0
l:
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		l = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		l = p
		goto b
	}
	az = p
	goto g
v:
	z = l2
	goto w
k:
	if l2 < 1 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	n = q
	goto e
A:
	E = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+106450, b)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	if x != aP {
		goto K
	}
	U = 24
L:
	V = *(*int32)(unsafe.Add(a, uint32(s+U)))
	if V == 0 {
		goto n
	}
	aS = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, S, -2147483646, 0)
	a = m.M
	h = aS
M:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if h == 0 {
		goto c
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[17])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto N
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	c = aW
O:
	if c == 0 {
		k = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ac == 0 {
		goto Q
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+14230)
	a = m.M
	if a0 != 0 {
		k = e
		goto d
	}
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ad != 0 {
		t = ad
		goto q
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		k = e
		goto d
	}
	a2 = m.G1
	a3 = m.G24
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+53042)
	a = m.M
	k = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if c == 0 {
		goto c
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
n:
	aT = m.Env.PyObject_VectorcallDict(m, s, S, int32(-2147483646), int32(0))
	a = m.M
	h = aT
	goto M
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aQ&8 == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	U = aR
	goto L
N:
	aX = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	c = aX
	goto O
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		o = n
		p = al
		goto l
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	o = n
	p = an
	goto l
Q:
	ae = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ae == 0 {
		k = e
		goto d
	}
	t = ae
	goto q
}
func Fn2032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aG, b, aH, y, z, I, aI, aJ, g, q, aK, aL, aM, r, J int32
	var e, h, aN, A, i, aO, K, B, s, aP, aQ, aR, L, N, O, C int32
	var P, aS, j, c, d, Q, R, aT, aU, l, S, T, aV, U, V, W int32
	var X, Y, Z, aa, ab, o, aW, k, f, aX, ac, aY, aZ, a0, a1, a2 int32
	var D, ad, ae, E, a3, af, F, ag, a4, a5, G, a6, t, ah, u, ai int32
	var aj, ak, v, al, am, an, ao, ap, aq, ar, w, as, at, au, av, aw int32
	var ax, ay, az, a7, aA, aB, aC, n, x, aD, aE, aF, p int32
	var a8 int64
	_, _ = aM, aR
	H = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aH = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == H {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 63798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b)
	a = m.M
a:
	aF = m.G1
	Fn1914(m, aF+63770, 178, aF+2217)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
y:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	l = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), R)
	a = m.M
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
	aV = m.G1
	if l == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if c == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if j == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if d == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto b
	}
A:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		n = aA
		goto t
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	n = aC
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		p = n
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		p = n
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		p = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = n
	goto c
B:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
C:
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	aS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	c = C
	d = aS
	goto q
E:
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
h:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)+92))
	A = aN
F:
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto G
	}
	aO = m.G5
	if i != aO {
		goto B
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if K != 0 {
		A = K
		goto F
	}
	B = 0
	j = B
	c = B
	d = B
	goto q
o:
	if l2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	e = r
	goto h
p:
	aI = m.G1
	aJ = Fn2001(m, l3, l1+l2<<2, b+56, b+52, l2, y, aI+63798)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < 0 {
		goto E
	}
	if l2 != 0 {
		e = g
		goto h
	}
	if g != 0 {
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 63798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106450, b+32)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto p
z:
	o = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aW = m.G15
	if o == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int32)(unsafe.Add(a, uint32(aW)))
	if k != f {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	u = o
K:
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
	ak = *(*int32)(unsafe.Add(a, uint32(h)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = j
	if v == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		goto A
	}
	goto b
d:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	if w == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l != 0 {
		goto L
	}
	aw = 180
M:
	if l != 0 {
		goto N
	}
	ax = aV + 2217
O:
	if d == 0 {
		goto n
	}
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
	a7 = m.G1
	Fn1914(m, a7+63770, aw, ax)
	a = m.M
	n = 0
	goto t
J:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if ac&67108864 == 0 {
		goto P
	}
	aY = Fn2028(m, k, f)
	a = m.M
	G = aY
u:
	if G == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	t = a6
v:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = ah
	if t == ah {
		goto i
	}
	u = t
	goto K
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto e
	}
	if -1 < ac {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if a1&1073741824 == 0 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a2&64 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if D == 0 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ad < 1 {
		goto d
	}
	ae = ad
	E = D + 16
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 == f {
		t = o
		goto v
	}
	af = ae + -1
	if af == 0 {
		goto d
	}
	ae = af
	E = E + 4
	goto R
e:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, k, f)
	a = m.M
	G = a5
	goto u
Q:
	F = k
S:
	if F == 0 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+128))
	if ag != f {
		F = ag
		goto S
	}
	t = o
	goto v
T:
	a4 = m.G23
	G = base.B2i32(f == a4)
	goto u
L:
	aw = 0
	goto M
N:
	ax = 0
	goto O
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aJ, b, I, w, x, J, y, K, z, L, A, aK, aL, N, aM int32
	var O, aN, P, B, Q, aO, R, aP, S, C, aQ, l, aR, aS, aT, n int32
	var T, U, o, V, W, p, X, D, E, F, Y, aU, Z, aV, aa, G int32
	var aW, ab, aX, ac, i, c, aY, ad, f, aZ, ae, a0, g, a1, af, ag int32
	var ah, a2, a3, a4, q, ai, aj, r, ak, al, am, a5, an, ao, a6, a7 int32
	var a8, a9, ap, aq, ba, bb, ar, as, bc, at, d, bd, au, be, av, bf int32
	var bg, aw, s, ax, ay, az, aA, H, aB, e, aC, h, t, aD, aE, u int32
	var aF, aG, v, aH, aI, j int32
	var bh, bi int64
	_, _, _ = aT, a1, a4
	k = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == k {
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
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86927
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	af = g + 7868
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto y
	}
	ag = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto A
	}
	ah = g + 29262
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, g+106450, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	am = m.G1
	Fn2266(m, am+84816, 104, am+777)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
o:
	ao = 0
	if ao <= an {
		goto C
	}
	e = 119
a:
	aC = m.G1
	Fn2266(m, aC+84816, e, aC+777)
	a = m.M
	h = ao
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = h
	goto c
D:
	a5 = m.Env.PyObject_SetAttr(m, f, ad, i)
	a = m.M
	an = a5
	goto o
d:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[22])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ae == 0 {
		goto D
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, ad, i)
	a = m.M
	an = a0
	goto o
k:
	switch l2 + -1 {
	case 0:
		D = 0
		E = k
		goto q
	case 1:
		W = k
		goto r
	case 2:
		goto E
	default:
		goto v
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
l:
	A = 0
	aK = m.G1
	aL = Fn2356(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, aK+86927, A)
	a = m.M
	if aL < A {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		B = N
		goto F
	}
	aM = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < O {
		goto G
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = O + 1
G:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	B = P
F:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		C = Q
		goto H
	}
	aO = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < R {
		goto I
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	C = S
H:
	if l2 != 0 {
		i = B
		c = C
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		i = B
		c = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, l+106450, b+32)
	a = m.M
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		G = D
		goto N
	}
	aU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Z {
		goto O
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	G = aa
N:
	if E != 0 {
		i = G
		c = E
		goto d
	}
	aW = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ab {
		goto P
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab + 1
P:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	i = G
	c = ac
	goto d
r:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	D = p
	E = W
	goto q
E:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	W = o
	goto r
w:
	af = g + 8549
	goto x
y:
	ag = 1
	goto z
A:
	ah = g + 107070
	goto B
C:
	a6 = m.G26
	if c == a6 {
		goto s
	}
	a7 = m.G14
	if c == a7 {
		goto s
	}
	a8 = m.G5
	if c != a8 {
		goto S
	}
s:
	a9 = m.G26
	aq = base.B2i32(c == a9)
T:
	if aq == 0 {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G13
	if ba != bb {
		goto V
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	d = c
j:
	bd = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if av == 0 {
		goto W
	}
	bf = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, f, au, d)
	a = m.M
	aw = bf
X:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw < 0 {
		goto Y
	}
	if 1073741823 < s {
		goto t
	}
	ax = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		h = ay
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	h = aA
	goto p
S:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ap {
		aq = ap
		goto T
	}
	e = 120
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G13
	at = Fn2257(m, bc, b+68, -2147483648, 0)
	a = m.M
	if at != 0 {
		d = at
		goto j
	}
	e = 120
	goto a
V:
	as = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if as != 0 {
		d = as
		goto j
	}
	e = 120
	goto a
W:
	bg = m.Env.PyObject_SetAttr(m, f, au, d)
	a = m.M
	aw = bg
	goto X
Y:
	H = 120
	if 1073741823 < s {
		e = H
		goto a
	}
	aB = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = H
	goto a
}
func Fn2557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aN, b, N, B, C, O, D, P, E, Q, aO, aP, R, aQ, l int32
	var S, F, T, aR, U, aS, V, G, aT, n, aU, aV, aW, o, W, X int32
	var p, Y, Z, q, aa, H, I, J, ab, aX, r, ac, K, aY, ad, aZ int32
	var ae, f, g, af, s, L, ag, a0, ah, ai, d, a1, h, a2, aj, ak int32
	var al, a3, a4, a5, t, am, an, u, ao, ap, aq, a6, ar, as, at, au int32
	var c, av, aw, ax, a7, v, a8, a9, ay, ba, w, az, aA, i, aB, aC int32
	var aD, aE, aF, aG, e, x, aH, aI, y, aJ, aK, z, aL, aM, j int32
	var bb, bc, A int64
	_, _, _, _ = aW, a1, a2, a5
	k = 0
	aN = m.G0
	b = aN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == k {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 38436
	a2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	aj = h + 7868
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto x
	}
	ak = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto z
	}
	al = h + 29262
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, h+106450, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn2454(m, aq+38420, 43, aq+1298)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		j = e
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		j = e
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	e = aG
	goto a
j:
	aB = m.G1
	Fn2454(m, aB+38420, 43, aB+1298)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		e = 0
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	aE = 0
	if aD != 0 {
		e = aE
		goto a
	}
	aF = i
	aG = aE
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
D:
	a7 = m.G2
	v = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	w = Fn2546(m, a8, a7+1231, a9, c, ay, ay, ba)
	a = m.M
	if w == 0 {
		i = c
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		e = w
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA == 0 {
		aF = c
		aG = w
		goto o
	}
	e = w
	goto a
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+152))
	ar = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto p
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		i = as
		goto j
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	i = au
	goto j
d:
	af = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[28])))
	if ag < 1 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a0 != 36 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28]))) = ai
	d = *(*int32)(unsafe.Add(a, uint32(ah+925940+ai<<2)+500))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	a1 = m.Env.PyObject_Init(m, d, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		I = k
		goto r
	case 1:
		Z = k
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aO = m.G1
	aP = Fn2544(m, l3, l1+l2<<2, b+64, b+80, l2, B, aO+38436)
	a = m.M
	if aP < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R != 0 {
		F = R
		goto F
	}
	aQ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[26])))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	F = l
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		G = T
		goto H
	}
	aR = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < U {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = U + 1
I:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	G = V
H:
	if l2 != 0 {
		f = F
		g = G
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		f = F
		g = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 38436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, n+106450, b+32)
	a = m.M
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto m
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto n
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if H != 0 {
		K = H
		goto N
	}
	aX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	K = r
N:
	if I != 0 {
		f = K
		g = I
		goto d
	}
	aY = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ad {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ad + 1
P:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = K
	g = ae
	goto d
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	H = q
	I = Z
	goto r
E:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	Z = p
	goto s
v:
	aj = h + 8549
	goto w
x:
	ak = 1
	goto y
z:
	al = h + 107070
	goto A
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aA, b, K, n, L, v, N, w, O, x, P, y, aB, aC, z int32
	var Q, A, R, B, S, o, aD, aE, aF, C, aG, aH, T, U, D, E int32
	var aI, F, G, g, h, aJ, aK, aL, aM, V, aN, W, e, f, i, aO int32
	var X, aP, aQ, c, H, Y, d, Z, aa, aR, aS, ab, p, ac, aT, aU int32
	var aV, aW, q, I, ad, ae, af, ag, ah, ai, aj, ak, al, am, j, an int32
	var ao, ap, aq, ar, as, k, r, aX, aY, aZ, s, at, au, t, av, aw int32
	var u, ax, ay, az, l int32
	var a0, a1 int64
	_, _ = aF, aZ
	J = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == J {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+106450, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	az = m.G1
	Fn2591(m, az+5551, 523, az+2886)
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
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 5573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+106450, b+32)
	a = m.M
	goto c
x:
	k = h + 2
	goto a
y:
	k = h + 3
	goto a
z:
	k = l2 + E
	goto a
f:
	aN = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[35])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if X == 0 {
		goto A
	}
	aP = m.T0[X].(func(*base.Module, int32, int32) int32)(m, i, W)
	a = m.M
	c = aP
B:
	H = 0
	if c == H {
		I = H
		goto i
	}
	Y = 0
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == Y {
		I = Y
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G11
	if aR != aS {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab <= p {
		goto n
	}
	if p <= ab>>1 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aT+p<<2))) = d
b:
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
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto q
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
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
	if f == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		l = j
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		l = j
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = j
	goto e
s:
	T = 3
	U = l2 & T
	if U == T {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		goto z
	}
	F = E + 1
	if U^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + G<<2
	h = G
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = h
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto J
	}
	k = h + 1
	goto a
u:
	C = 0
	aG = m.G1
	aH = Fn2694(m, l3, L, b+64, C, b+80, l2, n, aG+5573, C)
	a = m.M
	if aH < C {
		goto c
	}
	goto s
k:
	if l2 != 3 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = 0
	aB = m.G1
	aC = Fn2694(m, l3, L, b+64, y, b+80, l2, n, aB+5573, y)
	a = m.M
	if aC < y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto m
J:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto y
	}
	V = h + 4
	if V != 3 {
		g = g + 16
		h = V
		goto I
	}
	goto f
A:
	aQ = m.Env.PyObject_GetAttr(m, i, W)
	a = m.M
	c = aQ
	goto B
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	Fn2567(m, c)
	a = m.M
	Fn2567(m, I)
	a = m.M
	ad = m.G1
	Fn2591(m, ad+5551, 528, ad+2886)
	a = m.M
	j = H
	goto q
t:
	I = d
	goto i
E:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483646), int32(0))
	a = m.M
	if q != 0 {
		goto Q
	}
	goto t
n:
	aU = m.Env.PyList_Append(m, c, d)
	a = m.M
	if aU < 0 {
		goto t
	}
	goto b
	goto b
}
func Fn2795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, g, h, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, i int32
	var aX, aY, aZ, a0, a1, q, al, am, j, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, k, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, l int32
	var a5, a6, f int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4358
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+106450, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn2591(m, aF+4335, 1021, aF+2886)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 4358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+106450, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
w:
	k = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 56 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+926532+ad<<2)+2520))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	i = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	q = Fn2760(m, aX, aW+1305, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		j = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		l = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		l = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + J<<2
	h = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP == 0 {
		k = h
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aQ != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn2694(m, l3, Q, b+64, F, b+80, l2, n, aM+4358, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn2694(m, l3, Q, b+64, B, b+80, l2, n, aH+4358, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aS == 0 {
		goto v
	}
	Z = h + 4
	if Z != 3 {
		g = g + 16
		h = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn2591(m, an+4335, 1021, an+2886)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = j
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		j = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	j = ah
	goto i
}
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, p, J, y, K, z, L, aI, aJ, A, N, B, O int32
	var q, aK, aL, aM, aN, aO, P, C, D, Q, aP, R, S, E, f, g int32
	var aQ, aR, aS, aT, T, aU, U, V, h, aV, W, aW, aX, X, Y, Z int32
	var aY, F, aZ, k, aa, ab, a0, a1, a2, ac, c, a3, a4, G, H, ad int32
	var ae, af, ag, i, l, ah, ai, aj, d, ak, al, am, an, r, a5, ao int32
	var a6, ap, a7, a8, aq, s, ar, as, at, au, av, e, aw, j, t, ax int32
	var ay, u, az, aA, n, v, a9, ba, bb, w, aB, aC, x, aD, aE, aF int32
	var o int32
	var bc int64
	_, _ = aM, bb
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106450, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aF = m.G1
	Fn4167(m, aF+82784, 86, aF+843)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+106450, b+32)
	a = m.M
	goto c
v:
	n = f + 2
	goto b
w:
	n = f + 3
	goto b
f:
	aU = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[48])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if W == 0 {
		goto x
	}
	aW = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, h, U, V)
	a = m.M
	X = aW
y:
	Y = 0
	if Y <= X {
		goto z
	}
	e = 87
a:
	aw = m.G1
	Fn4167(m, aw+82784, e, aw+843)
	a = m.M
	j = Y
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = j
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		o = j
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
B:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto B
	}
	E = R
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		n = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 0 {
		goto D
	}
	n = f + 1
	goto b
s:
	aN = m.G1
	aO = Fn4296(m, l3, J, b+56, b+72, l2, p, aN+86927)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aI = m.G1
	aJ = Fn4296(m, l3, J, b+56, b+72, l2, p, aI+86927)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
D:
	aS = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aS == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aT == 0 {
		goto w
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto C
	}
	goto f
x:
	aX = m.Env.PyObject_SetAttr(m, h, U, V)
	a = m.M
	X = aX
	goto y
z:
	Z = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[49])))
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aY, F, aZ)
	a = m.M
	if k == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	c = k
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G32
	if a3 == a4 {
		goto J
	}
	i = 0
	l = c
	ah = b + 60
	ai = -2147483648
K:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = Fn4163(m, l, ah, ai)
	a = m.M
	if i == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	r = 88
	if d == 0 {
		e = r
		goto a
	}
	a5 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[51])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ap == 0 {
		goto L
	}
	a7 = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, h, ao, d)
	a = m.M
	aq = a7
M:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq < 0 {
		goto N
	}
	if 1073741823 < s {
		goto p
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		j = as
		goto l
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	j = au
	goto l
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto q
	}
	a0 = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ab, a1)
	a = m.M
	if a2 != 0 {
		goto O
	}
	e = 88
	goto a
q:
	ac = Fn4170(m, F)
	a = m.M
	if ac != 0 {
		c = ac
		goto n
	}
	e = 88
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
J:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	i = H
	l = G
	ah = b + 56
	ai = 1
	goto K
L:
	a8 = m.Env.PyObject_SetAttr(m, h, ao, d)
	a = m.M
	aq = a8
	goto M
N:
	if 1073741823 < s {
		e = r
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	goto a
}
func Fn4583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, aF, y, z, H, aG, aH, h, s, aI, aJ, aK, t, I int32
	var u, aL, J, K, L, v, aM, aN, aO, N, O, P, aP, A, aQ, k int32
	var Q, R, aR, aS, aT, S, d, aU, T, aV, U, aW, aX, c, w, V int32
	var W, aY, B, aZ, l, X, Y, a0, a1, a2, Z, f, a3, a4, C, D int32
	var aa, ab, ac, ad, n, i, ae, af, o, ag, ah, ai, aj, a5, a6, E int32
	var F, ak, al, am, an, p, j, ao, ap, g, aq, ar, as, at, au, av int32
	var q, aw, ax, ay, az, aA, e, x, aB, aC, aD, r int32
	var a7 int64
	_, _ = aK, aO
	G = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aF = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == G {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 52947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+106450, b)
	a = m.M
c:
	aD = m.G1
	Fn4497(m, aD+52919, 22, aD+1938)
	a = m.M
	r = 0
d:
	m.G0 = b + 64
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		r = e
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		r = e
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto d
v:
	P = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aP, A, aQ)
	a = m.M
	if k == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		d = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	d = k
k:
	aU = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[55])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if U == 0 {
		goto x
	}
	aW = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	c = aW
y:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto z
	}
	if 1073741823 < w {
		goto l
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	W = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
	B = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[56])))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, B, aZ)
	a = m.M
	if l == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	f = l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = m.G32
	if a3 == a4 {
		goto B
	}
	n = f
	i = 0
	ae = b + 60
	af = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn4495(m, n, ae, af)
	a = m.M
	if i == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if o == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G32
	if a5 == a6 {
		goto D
	}
	p = c
	j = 0
	ao = b + 60
	ap = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	g = Fn4495(m, p, ao, ap)
	a = m.M
	if j == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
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
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= q {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	if q == 1073741823 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	goto b
F:
	if h == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
h:
	aL = m.G5
	if u != aL {
		goto v
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		e = J
		goto b
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	e = L
	goto b
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = t
	goto h
j:
	aG = m.G1
	aH = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+52947)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto F
	}
	if l2 != 0 {
		u = h
		goto h
	}
	if h != 0 {
		u = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 52947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106450, b+32)
	a = m.M
	goto c
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
a:
	aA = m.G1
	Fn4497(m, aA+52919, 25, aA+1938)
	a = m.M
	e = 0
	goto b
w:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto I
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, R, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn4500(m, A)
	a = m.M
	if S == 0 {
		goto a
	}
	d = S
	goto k
x:
	aX = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	c = aX
	goto y
q:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
f:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	az = c
	goto q
z:
	if 1073741823 < w {
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto q
	}
	goto a
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto J
	}
	a0 = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, Y, a1)
	a = m.M
	if a2 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	Z = Fn4500(m, B)
	a = m.M
	if Z == 0 {
		goto f
	}
	f = Z
	goto m
B:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
K:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
L:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = C
	i = D
	ae = b + 56
	af = 2
	goto C
D:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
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
	p = E
	j = F
	ao = b + 56
	ap = 2
	goto E
}
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, az, b, aA, v, C, aB, aC, d, D, aD, aE, aF, aG, aH, w int32
	var aI, aJ, aK, aL, E, F, aM, G, aN, H, aO, aP, g, I, J, aQ int32
	var K, L, N, O, aR, x, aS, j, P, Q, aT, aU, aV, R, r, aW int32
	var aX, aY, c, aZ, S, a0, T, a1, a2, h, a3, a4, y, z, U, V int32
	var W, X, Y, k, i, Z, l, aa, ab, ac, ad, ae, af, ag, a5, A int32
	var a6, n, ah, ai, a7, a8, a9, aj, f, ak, s, al, ba, bb, o, am int32
	var an, ao, ap, aq, ar, as, p, at, au, t, av, e, u, aw, ax, ay int32
	var q int32
	var bc int64
	_, _, _ = aH, aL, aY
	B = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aA = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	if l3 == B {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	C = 0
	aB = m.G1
	aC = Fn4584(m, l3, l1+l2<<2, b+72, b+68, C, v, aB+68815)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC < C {
		goto u
	}
	if d != 0 {
		goto v
	}
	D = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 68815
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, D+96562, b+48)
	a = m.M
a:
	ay = m.G1
	Fn4497(m, ay+68787, 128, ay+1938)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		q = e
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		q = e
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = e
	goto c
d:
	av = m.G1
	Fn4497(m, av+68787, t, av+1938)
	a = m.M
	e = 0
	goto b
e:
	aZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[59])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if T == 0 {
		goto w
	}
	a1 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	h = a1
x:
	if h == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G32
	if a3 == a4 {
		goto z
	}
	Y = b + 76
	k = c
	i = 0
	Z = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	l = Fn4495(m, k, Y, Z)
	a = m.M
	if i == 0 {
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
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l != 0 {
		goto B
	}
	t = 131
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 68815
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 29262
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+106450, b+16)
	a = m.M
	goto a
v:
	aM = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[59])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if H == 0 {
		goto C
	}
	aO = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	g = aO
D:
	if g != 0 {
		goto E
	}
	t = 129
	goto d
u:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 68815
	aI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, w+96562, b)
	a = m.M
	goto a
C:
	aP = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	g = aP
	goto D
E:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aQ = m.G5
	if g != aQ {
		goto F
	}
	K = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = K
		goto b
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	e = N
	goto b
F:
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	x = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60])))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, x, aS)
	a = m.M
	if j == 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	c = j
	goto e
G:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto m
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Q, aU)
	a = m.M
	if aV != 0 {
		goto H
	}
	t = 131
	goto d
m:
	R = Fn4500(m, x)
	a = m.M
	if R != 0 {
		c = R
		goto e
	}
	t = 131
	goto d
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
w:
	a2 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	h = a2
	goto x
g:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		e = p
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		e = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = p
	goto b
n:
	p = 0
	goto g
o:
	as = m.G1
	Fn4497(m, as+68787, 132, as+1938)
	a = m.M
	goto n
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ar = m.G1
	Fn4497(m, ar+68787, 131, ar+1938)
	a = m.M
	e = 0
	goto b
z:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	Y = b + 72
	k = y
	i = z
	Z = 2
	goto A
B:
	ag = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[53])))
	A = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[61])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, A, a6)
	a = m.M
	if n == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		f = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	f = n
r:
	ak = m.Env.PyObject_IsInstance(m, l, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == -1 {
		goto L
	}
	if 1073741823 < s {
		goto s
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ba = m.G14
	bb = m.G26
	if ak != 0 {
		goto M
	}
	o = ba
N:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	p = o
	goto g
K:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto O
	}
	a7 = m.G20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ai, a8)
	a = m.M
	if a9 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aj = Fn4500(m, A)
	a = m.M
	if aj == 0 {
		goto o
	}
	f = aj
	goto r
L:
	if 1073741823 < s {
		goto t
	}
	an = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ao = m.G1
	Fn4497(m, ao+68787, 132, ao+1938)
	a = m.M
	goto n
M:
	o = bb
	goto N
}
func Fn5032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, J, aE, o, K, A, L, B, N, aF, aG, C, O, D, P int32
	var p, aH, aI, aJ, aK, aL, Q, E, F, R, aM, S, T, G, i, j int32
	var aN, aO, aP, aQ, U, V, q, H, I, W, aR, X, Y, d, aS, aT int32
	var Z, aa, ab, ac, e, ad, ae, r, s, g, t, aU, c, af, aV, ag int32
	var u, ah, ai, k, aj, ak, al, am, an, ao, ap, aq, ar, as, f, v int32
	var at, au, w, av, aw, l, x, aW, aX, aY, y, ax, ay, z, az, aA int32
	var aB, n int32
	var aZ, h, aC int64
	_, _, _ = aJ, aS, aY
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 4224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29262
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+106450, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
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
	aB = m.G1
	Fn4659(m, aB+4197, 1243, aB+1823)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 4224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29262
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+106450, b+32)
	a = m.M
	goto b
t:
	l = i + 2
	goto a
u:
	l = i + 3
	goto a
e:
	V = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[65])))
	if W < 1 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aR != 60 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[65]))) = Y
	d = *(*int32)(unsafe.Add(a, uint32(X+943364+Y<<2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	aS = m.Env.PyObject_Init(m, d, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
x:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	c = m.Env.X_PyObject_GC_New(m, aU)
	a = m.M
	if c == 0 {
		k = e
		goto h
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+67)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aV = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV + 2564
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
y:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if g == u {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if s == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if t == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		f = c
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		f = c
		goto f
	}
	ar = e
	as = c
B:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	f = as
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		n = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		n = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = f
	goto d
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
D:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		l = E
		goto a
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto D
	}
	G = S
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = G
	j = b + 72 + G<<2
E:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN == 0 {
		l = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aO != 0 {
		goto F
	}
	l = i + 1
	goto a
q:
	aK = m.G1
	aL = Fn4926(m, l3, K, b+56, b+72, l2, o, aK+4224)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto p
j:
	if l2 != 2 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aF = m.G1
	aG = Fn4926(m, l3, K, b+56, b+72, l2, o, aF+4224)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
F:
	aP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aP == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aQ == 0 {
		goto u
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto E
	}
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto m
h:
	aj = m.G1
	Fn4659(m, aj+4197, 1243, aj+1823)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		f = 0
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	am = 0
	if al != 0 {
		f = am
		goto f
	}
	ar = k
	as = am
	goto B
l:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		e = Z
		goto v
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		k = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	k = ac
	goto h
}
func Fn5045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, j, aH, t, o, I, aI, aJ, aK, J, aL, aM, K, L, u, aN int32
	var N, c, w, O, k, aO, aP, P, aQ, x, Q, y, R, z, S, A int32
	var T, U, aR, aS, aT, V, W, X, Y, Z, aa, ab, v, ac, ad, aU int32
	var ae, B, aV, af, aW, aX, d, p, C, ag, ah, aY, aZ, b, ai, D int32
	var aj, ak, al, a0, q, a1, a2, E, a3, a4, a5, a6, g, a7, a8, a9 int32
	var ba, bb, F, am, an, ao, bc, r, bd, be, G, bf, bg, bh, h, bi int32
	var bj, bk, bl, bm, H, ap, aq, bn, s, ar, as, at, au, bo, av, bp int32
	var aw, bq, ax, br, bs, ay, e, i, f, az, aA, aB, aC, l, bt, aD int32
	var aE, n, aF int32
	_ = aK
	aG = m.G0
	j = aG - 16
	m.G0 = j
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aH != 0 {
		aF = 0
		goto w
	}
	if l2 != 0 {
		goto x
	}
	l = 1450
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt != 0 {
		goto y
	}
	n = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	aF = n
w:
	m.G0 = j + 16
	return aF
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if o == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(j))) = I + 98260
		aI = m.G43
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
		aK = m.Env.PyErr_Format(m, aJ, I+10711, j)
		a = m.M
		l = 1451
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = m.G11
	if J == aL {
		goto z
	}
	aM = m.G13
	if J != aM {
		goto A
	}
z:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		L = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	L = 0
B:
	c = o
	w = L
	O = 0
C:
	k = O
D:
	if w != 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G11
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != aP {
		goto F
	}
	if P <= k {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aQ+k<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		z = x
		S = Q
		goto l
	}
	A = x
m:
	aa = A
	ab = k + 1
G:
	v = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aa
	if v == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aU = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[71])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if af == 0 {
		goto H
	}
	aW = m.T0[af].(func(*base.Module, int32, int32) int32)(m, B, ae)
	a = m.M
	d = aW
I:
	p = 1450
	C = 0
	if d == C {
		e = p
		i = c
		f = C
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
J:
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	b = m.Env.PyObject_VectorcallMethod(m, aZ, j+8, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto i
	}
	D = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ak = D
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if b == 0 {
		e = p
		i = c
		f = C
		goto a
	}
	a0 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[74])))
	a1 = m.G5
	if q != a1 {
		goto L
	}
	a2 = m.G5
	if b != a2 {
		goto e
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	bo = m.G26
	av = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < av {
		goto M
	}
	bp = m.G26
	*(*int32)(unsafe.Add(a, uint32(bp))) = av + 1
M:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = m.G26
	if 1073741823 < aw {
		n = bq
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	br = m.G26
	if ax != 0 {
		n = br
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bs = m.G26
	n = bs
	goto c
a:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f == 0 {
		l = e
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		l = e
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	goto b
o:
	e = 1451
	i = ay
	f = 0
	goto a
A:
	u = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if u == 0 {
		l = 1451
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	if N == 0 {
		ay = u
		goto o
	}
	c = u
	w = N
	O = -1
	goto C
d:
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
	X = m.G14
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		n = X
		goto c
	}
	Z = m.G14
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	n = Z
	goto c
E:
	T = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if T != 0 {
		aa = T
		ab = k
		goto G
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto d
	}
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = Fn4694(m, U, aS)
	a = m.M
	if aT == 0 {
		ay = c
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto m
F:
	if P <= k {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto m
	}
	z = y
	S = R
	goto l
H:
	aX = m.Env.PyObject_GetAttr(m, B, ae)
	a = m.M
	d = aX
	goto I
q:
	if ao != 0 {
		goto j
	}
	bc = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[75])))
	bd = m.G5
	if r != bd {
		goto N
	}
	be = m.G5
	if b != be {
		goto f
	}
	s = 1
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if s == 0 {
		k = ab
		goto D
	}
	goto k
e:
	g = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	if g != 0 {
		goto O
	}
	e = p
	i = c
	f = b
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = m.G25
	if E == a3 {
		goto e
	}
	a4 = m.G27
	if E != a4 {
		goto P
	}
	if b == q {
		goto j
	}
	goto e
P:
	a5 = m.G33
	if E != a5 {
		goto e
	}
	if b == q {
		goto j
	}
	a6 = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	ao = base.B2i32(a6 != 0)
	goto q
O:
	a7 = m.G26
	if g == a7 {
		goto s
	}
	a8 = m.G14
	if g == a8 {
		goto s
	}
	a9 = m.G5
	if g != a9 {
		goto Q
	}
s:
	ba = m.G26
	F = base.B2i32(g == ba)
R:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if 0 <= F {
		ao = F
		goto q
	}
	e = p
	i = c
	f = b
	goto a
Q:
	bb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	F = bb
	goto R
S:
	bn = m.Env.PyUnicode_Equal(m, b, r)
	a = m.M
	s = base.B2i32(bn != 0)
	goto g
f:
	h = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	if h != 0 {
		goto T
	}
	e = p
	i = c
	f = b
	goto a
N:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = m.G25
	if G == bf {
		goto f
	}
	bg = m.G27
	if G != bg {
		goto U
	}
	if b != r {
		goto f
	}
	s = 1
	goto g
U:
	bh = m.G33
	if G != bh {
		goto f
	}
	if b != r {
		goto S
	}
	s = 1
	goto g
T:
	bi = m.G26
	if h == bi {
		goto u
	}
	bj = m.G14
	if h == bj {
		goto u
	}
	bk = m.G5
	if h != bk {
		goto V
	}
u:
	bl = m.G26
	H = base.B2i32(h == bl)
W:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if 0 <= H {
		s = H
		goto g
	}
	e = p
	i = c
	f = b
	goto a
V:
	bm = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	H = bm
	goto W
y:
	aD = 0
	Fn4949(m, aD)
	a = m.M
	aE = m.G1
	Fn4659(m, aE+37198, l, aE+1823)
	a = m.M
	n = aD
	goto c
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, t, u, F, v, G, aC, aD, H, aE, I, aF, J int32
	var j, aG, w, aH, x, K, y, L, aI, N, aJ, O, k, aK, aL, aM int32
	var d, g, h, e, aN, aO, aP, P, Q, R, l, z, aQ, aR, aS, S int32
	var T, aT, aU, c, U, V, A, W, B, aV, f, X, aW, aX, n, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, C, aj, ak, al, am, i int32
	var an, ao, ap, aq, ar, as, at, o, aY, aZ, a0, p, au, av, q, aw int32
	var ax, r, ay, az, aA, s int32
	var a1, a2 int64
	_, _ = aM, a0
	D = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == D {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, k+106450, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aA = m.G1
	Fn5307(m, aA+83837, 225, aA+1509)
	a = m.M
	s = 0
g:
	m.G0 = b + 96
	return s
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+106450, b+32)
	a = m.M
	goto d
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto w
	}
	aN = m.G1
	aO = m.G6
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+52889)
	a = m.M
a:
	am = m.G1
	Fn5307(m, am+83837, 231, am+1509)
	a = m.M
	i = 0
n:
	if h == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		s = i
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		s = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = i
	goto g
j:
	if l2 != 2 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	aI = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < N {
		goto z
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N + 1
z:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	d = O
	goto c
k:
	aC = m.G1
	aD = Fn5347(m, l3, l1+l2<<2, b+64, b+80, l2, t, aC+86927)
	a = m.M
	if aD < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		j = H
		goto A
	}
	aE = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < I {
		goto B
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = I + 1
B:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	j = J
A:
	if 1 < uint32(l2) {
		d = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aG == 0 {
		at = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aH == 0 {
		at = w
		goto m
	}
	d = j
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto k
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
w:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = b + 68
	R = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78])))
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	if z != aQ {
		goto F
	}
	S = 24
G:
	T = *(*int32)(unsafe.Add(a, uint32(l+S)))
	if T == 0 {
		goto o
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, Q, -2147483646, 0)
	a = m.M
	c = aT
H:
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
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto I
	}
	W = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	B = W
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aV = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	if f == 0 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
K:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	n = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483646), f)
	a = m.M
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
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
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
	if n == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto n
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto n
o:
	aU = m.Env.PyObject_VectorcallDict(m, l, Q, int32(-2147483646), int32(0))
	a = m.M
	c = aU
	goto H
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+85)))
	if aR&8 == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+28))
	S = aS
	goto G
J:
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		ak = C
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj
L:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, p, K, y, L, z, N, aE, aF, A, O, B, P int32
	var q, aG, aH, aI, aJ, aK, Q, C, D, R, aL, S, T, E, g, h int32
	var aM, aN, aO, aP, U, V, i, aQ, F, aR, k, W, X, aS, aT, aU int32
	var Y, c, aV, Z, aW, aa, aX, aY, d, r, ab, aZ, a0, G, H, ac int32
	var ad, ae, af, l, ag, j, ah, a1, a2, ai, s, aj, ak, al, am, an int32
	var ao, a3, a4, ap, aq, I, ar, e, as, f, t, at, au, u, av, aw int32
	var n, v, a5, a6, a7, w, ax, ay, x, az, aA, aB, o int32
	var a8 int64
	_, _ = aI, a7
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	a8 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+106450, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aB = m.G1
	Fn5594(m, aB+63551, 26, aB+1976)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 63622
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+106450, b+32)
	a = m.M
	goto c
w:
	n = g + 2
	goto b
x:
	n = g + 3
	goto b
f:
	V = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[84])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[85])))
	aR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, F, aR)
	a = m.M
	if k == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		c = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	c = k
m:
	aV = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[86])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if aa == 0 {
		goto z
	}
	aX = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = aX
A:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto B
	}
	if 1073741823 < r {
		goto n
	}
	ab = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G32
	if aZ == a0 {
		goto C
	}
	l = d
	ag = b + 60
	j = 0
	ah = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ai = 0
	s = Fn5607(m, l, ag, ah, ai)
	a = m.M
	if j == ai {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if s != 0 {
		goto E
	}
	e = 28
a:
	as = m.G1
	Fn5594(m, as+63551, e, as+1976)
	a = m.M
	f = 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = f
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		o = f
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = f
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
G:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aL == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto G
	}
	E = S
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
H:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM == 0 {
		n = g
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aN != 0 {
		goto I
	}
	n = g + 1
	goto b
t:
	aJ = m.G1
	aK = Fn5685(m, l3, K, b+56, b+72, l2, p, aJ+63622)
	a = m.M
	if aK < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aE = m.G1
	aF = Fn5685(m, l3, K, b+56, b+72, l2, p, aE+63622)
	a = m.M
	if aF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
I:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aO == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aP == 0 {
		goto x
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto H
	}
	goto f
y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	aS = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, X, aT)
	a = m.M
	if aU != 0 {
		goto N
	}
	e = 28
	goto a
q:
	Y = Fn5615(m, F)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	e = 28
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
z:
	aY = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = aY
	goto A
B:
	I = 28
	if 1073741823 < r {
		e = I
		goto a
	}
	ar = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		e = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = I
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = G
	ag = b + 56
	j = H
	ah = 2
	goto D
E:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = m.G33
	if a3 != a4 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		f = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
	f = i
	goto i
Q:
	aq = m.Env.PyObject_Str(m, i)
	a = m.M
	if aq != 0 {
		f = aq
		goto i
	}
	e = 32
	goto a
}
func Fn6617(m *base.Module, l0 int32) {
	a := m.M
	var aJ, aK, aL, aM, aN, aO, aP, b, E, F, c, G, H, d, I, J int32
	var e, K, L, f, N, O, g, P, Q, h, R, S, i, T, U, j int32
	var V, W, k, X, Y, l, Z, aa, n, ab, ac, o, ad, ae, p, af int32
	var ag, q, ah, ai, r, aj, ak, s, al, am, t, an, ao, u, ap, aq int32
	var v, ar, as, w, at, au, x, av, aw, y, ax, ay, z, az, aA, A int32
	var aB, aC, B, aD, aE, C, aF, aG, aQ, aH, D, aR, aI, aS int32
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+196))
	if aK == 0 {
		goto a
	}
	aL = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aL != 0 {
		goto a
	}
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	if aO != aM+3494 {
		goto a
	}
	aP = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aP != 0 {
		goto C
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	aQ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[88])))
	if 7 < D {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if aR != 116 {
		goto D
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[88]))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(aI+958836+D<<2)+uint32(_consts[89]))) = l0
	return
C:
	return
D:
	aS = *(*int32)(unsafe.Add(a, uint32(aH)+160))
	m.T0[aS].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto C
}
func Fn6686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, p, I, x, J, y, K, z, aC, aD, A, L, B int32
	var N, q, aE, aF, aG, C, aH, aI, O, D, E, P, aJ, Q, R, F int32
	var i, j, aK, aL, aM, aN, S, aO, T, d, c, aP, U, aQ, aR, aS int32
	var aT, V, G, aU, aV, aW, aX, W, aY, X, aZ, a0, e, a1, Y, a2 int32
	var Z, a3, a4, aa, ab, ac, a5, a6, a7, a8, ad, a9, ae, ba, bb, f int32
	var bc, af, bd, ag, be, bf, ah, ai, aj, ak, al, am, r, s, an, ao int32
	var g, ap, aq, k, l, ar, as, h, t, at, au, n, u, bg, bh, bi int32
	var v, av, aw, w, ax, ay, az, o int32
	var bj int64
	_, _ = aG, bi
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	bj = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106450, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	az = m.G1
	Fn6255(m, az+85387, 143, az+2714)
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
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+106450, b+32)
	a = m.M
	goto c
s:
	n = i + 2
	goto b
t:
	n = i + 3
	goto b
f:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[92])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if U == 0 {
		goto u
	}
	aQ = m.G14
	aR = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, aQ)
	a = m.M
	V = aR
v:
	G = 0
	if G <= V {
		goto w
	}
	g = 144
a:
	ap = m.G1
	Fn6255(m, ap+85387, g, ap+2714)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		h = G
		goto j
	}
	k = G
	l = aq
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		h = k
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		h = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = k
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = h
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto e
n:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto x
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aJ == 0 {
		n = D
		goto b
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto y
	}
	F = Q
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
z:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK == 0 {
		n = i
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aL != 0 {
		goto A
	}
	n = i + 1
	goto b
p:
	C = 0
	aH = m.G1
	aI = Fn6687(m, l3, I, b+56, C, b+72, l2, p, aH+86927, C)
	a = m.M
	if aI < C {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aC = m.G1
	aD = Fn6687(m, l3, I, b+56, z, b+72, l2, p, aC+86927, z)
	a = m.M
	if aD < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
A:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aM == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aN == 0 {
		goto t
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto z
	}
	goto f
u:
	aS = m.G14
	aT = m.Env.PyObject_SetAttr(m, c, T, aS)
	a = m.M
	V = aT
	goto v
w:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[93])))
	aW = m.Env.PyObject_HasAttrWithError(m, d, aV)
	a = m.M
	switch aW + 1 {
	case 0:
		g = 146
		goto a
	case 1:
		goto g
	default:
	}
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[93])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if X == 0 {
		goto F
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	e = aZ
G:
	if e != 0 {
		goto H
	}
	g = 147
	goto a
o:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		g = r
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = r
	goto a
g:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[94])))
	a7 = m.Env.PyObject_HasAttrWithError(m, d, a6)
	a = m.M
	switch a7 + 1 {
	case 0:
		g = 148
		goto a
	case 1:
		goto h
	default:
	}
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[94])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto I
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	f = ba
J:
	if f != 0 {
		goto K
	}
	g = 149
	goto a
F:
	a0 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	e = a0
	goto G
H:
	a1 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[93])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if Z == 0 {
		goto L
	}
	a3 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, e)
	a = m.M
	aa = a3
M:
	if 0 <= aa {
		goto N
	}
	r = 147
	s = e
	goto o
L:
	a4 = m.Env.PyObject_SetAttr(m, c, Y, e)
	a = m.M
	aa = a4
	goto M
N:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
h:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		k = ak
		l = c
		goto m
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	k = am
	l = c
	goto m
I:
	bb = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	f = bb
	goto J
K:
	bc = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[94])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if ag == 0 {
		goto O
	}
	be = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, f)
	a = m.M
	ah = be
P:
	if 0 <= ah {
		goto Q
	}
	r = 149
	s = f
	goto o
O:
	bf = m.Env.PyObject_SetAttr(m, c, af, f)
	a = m.M
	ah = bf
	goto P
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
}
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, y, S, z, T, A, U, B, aJ, aK, C int32
	var V, D, W, E, X, n, aL, aM, aN, F, aO, aP, Y, Z, G, H int32
	var aQ, I, J, f, g, aR, aS, aT, aU, aa, ab, o, K, L, N, ac int32
	var aV, ad, ae, e, aW, aX, af, ag, ah, ai, c, O, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, x int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+106450, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aH = m.G1
	Fn6255(m, aH+45831, 174, aH+2714)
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
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+106450, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[97])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[98])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[98]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+958836+ae<<2)+uint32(_consts[99])))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aW = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	p = Fn6695(m, aZ, aY+3508, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto C
	}
	G = b + 80 + l2<<2
	H = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ == 0 {
		goto w
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto D
	}
	J = l2 + I
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		j = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aS != 0 {
		goto F
	}
	j = g + 1
	goto a
r:
	F = 0
	aO = m.G1
	aP = Fn6687(m, l3, R, b+64, F, b+80, l2, l, aO+45864, F)
	a = m.M
	if aP < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aJ = m.G1
	aK = Fn6687(m, l3, R, b+64, B, b+80, l2, l, aJ+45864, B)
	a = m.M
	if aK < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto v
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn6255(m, ap+45831, 174, ap+2714)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aH, b, P, k, Q, x, R, y, S, z, T, A, aI, aJ, B int32
	var U, C, V, D, W, l, aK, aL, aM, E, aN, aO, X, Y, F, G int32
	var aP, H, I, e, f, aQ, aR, aS, aT, Z, aa, n, J, K, L, ab int32
	var aU, ac, ad, o, aV, aW, ae, af, ag, ah, c, N, ai, aj, ak, al int32
	var aX, g, aY, aZ, a0, a1, a2, p, am, an, h, ao, ap, aq, ar, as int32
	var at, d, q, au, av, r, aw, ax, s, ay, az, i, t, a3, a4, a5 int32
	var u, aA, aB, v, aC, aD, w, aE, aF, aG, j int32
	var a6, a7 int64
	_, _, _ = aM, aV, a5
	O = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == O {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, l+106450, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aG = m.G1
	Fn6255(m, aG+45752, 177, aG+2714)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+106450, b+32)
	a = m.M
	goto b
u:
	i = f + 2
	goto a
v:
	i = f + 3
	goto a
w:
	i = l2 + G
	goto a
e:
	aa = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[106])))
	if ab < 1 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aU != 88 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[106]))) = ad
	o = *(*int32)(unsafe.Add(a, uint32(ac+958836+ad<<2)+uint32(_consts[107])))
	base.MemoryFill(m, o, int32(0), int32(88))
	aV = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
B:
	aX = m.G2
	g = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	p = Fn6695(m, aY, aX+3509, aZ, c, a0, a1, a2)
	a = m.M
	if p == 0 {
		h = c
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		d = p
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an == 0 {
		as = c
		at = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		j = d
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		j = d
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		I = l2
		goto C
	}
	F = b + 80 + l2<<2
	G = 0
D:
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if aP == 0 {
		goto w
	}
	H = G + 1
	if Y^H != 3 {
		F = F + 4
		G = H
		goto D
	}
	I = l2 + H
C:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + I<<2
	f = I
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ == 0 {
		i = f
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aR != 0 {
		goto F
	}
	i = f + 1
	goto a
r:
	E = 0
	aN = m.G1
	aO = Fn6687(m, l3, Q, b+64, E, b+80, l2, k, aN+45864, E)
	a = m.M
	if aO < E {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = 0
	aI = m.G1
	aJ = Fn6687(m, l3, Q, b+64, A, b+80, l2, k, aI+45864, A)
	a = m.M
	if aJ < A {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
F:
	aS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aS == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aT == 0 {
		goto v
	}
	Z = f + 4
	if Z != 3 {
		e = e + 16
		f = Z
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	d = at
	goto f
i:
	ao = m.G1
	Fn6255(m, ao+45752, 177, ao+2714)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		d = 0
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	ar = 0
	if aq != 0 {
		d = ar
		goto f
	}
	as = h
	at = ar
	goto p
o:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ae = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ae != 0 {
		c = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto i
}
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, y, S, z, T, A, U, B, aJ, aK, C int32
	var V, D, W, E, X, n, aL, aM, aN, F, aO, aP, Y, Z, G, H int32
	var aQ, I, J, f, g, aR, aS, aT, aU, aa, ab, o, K, L, N, ac int32
	var aV, ad, ae, e, aW, aX, af, ag, ah, ai, c, O, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, x int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+106450, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aH = m.G1
	Fn6255(m, aH+45793, 216, aH+2714)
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
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+106450, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[110])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[111])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[111]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+958836+ae<<2)+uint32(_consts[112])))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aW = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	p = Fn6695(m, aZ, aY+3510, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto C
	}
	G = b + 80 + l2<<2
	H = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ == 0 {
		goto w
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto D
	}
	J = l2 + I
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		j = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aS != 0 {
		goto F
	}
	j = g + 1
	goto a
r:
	F = 0
	aO = m.G1
	aP = Fn6687(m, l3, R, b+64, F, b+80, l2, l, aO+45864, F)
	a = m.M
	if aP < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aJ = m.G1
	aK = Fn6687(m, l3, R, b+64, B, b+80, l2, l, aJ+45864, B)
	a = m.M
	if aK < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto v
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn6255(m, ap+45793, 216, ap+2714)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn6711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aH, b, P, k, Q, x, R, y, S, z, T, A, aI, aJ, B int32
	var U, C, V, D, W, l, aK, aL, aM, E, aN, aO, X, Y, F, G int32
	var aP, H, I, e, f, aQ, aR, aS, aT, Z, aa, n, J, K, L, ab int32
	var aU, ac, ad, o, aV, aW, ae, af, ag, ah, c, N, ai, aj, ak, al int32
	var aX, g, aY, aZ, a0, a1, a2, p, am, an, h, ao, ap, aq, ar, as int32
	var at, d, q, au, av, r, aw, ax, s, ay, az, i, t, a3, a4, a5 int32
	var u, aA, aB, v, aC, aD, w, aE, aF, aG, j int32
	var a6, a7 int64
	_, _, _ = aM, aV, a5
	O = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == O {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, l+106450, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aG = m.G1
	Fn6255(m, aG+45710, 219, aG+2714)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+106450, b+32)
	a = m.M
	goto b
u:
	i = f + 2
	goto a
v:
	i = f + 3
	goto a
w:
	i = l2 + G
	goto a
e:
	aa = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[115])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	if ab < 1 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aU != 80 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116]))) = ad
	o = *(*int32)(unsafe.Add(a, uint32(ac+958836+ad<<2)+uint32(_consts[117])))
	base.MemoryFill(m, o, int32(0), int32(80))
	aV = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
B:
	aX = m.G2
	g = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	p = Fn6695(m, aY, aX+3511, aZ, c, a0, a1, a2)
	a = m.M
	if p == 0 {
		h = c
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		d = p
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an == 0 {
		as = c
		at = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		j = d
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		j = d
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		I = l2
		goto C
	}
	F = b + 80 + l2<<2
	G = 0
D:
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if aP == 0 {
		goto w
	}
	H = G + 1
	if Y^H != 3 {
		F = F + 4
		G = H
		goto D
	}
	I = l2 + H
C:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + I<<2
	f = I
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ == 0 {
		i = f
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aR != 0 {
		goto F
	}
	i = f + 1
	goto a
r:
	E = 0
	aN = m.G1
	aO = Fn6687(m, l3, Q, b+64, E, b+80, l2, k, aN+45864, E)
	a = m.M
	if aO < E {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = 0
	aI = m.G1
	aJ = Fn6687(m, l3, Q, b+64, A, b+80, l2, k, aI+45864, A)
	a = m.M
	if aJ < A {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
F:
	aS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aS == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aT == 0 {
		goto v
	}
	Z = f + 4
	if Z != 3 {
		e = e + 16
		f = Z
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	d = at
	goto f
i:
	ao = m.G1
	Fn6255(m, ao+45710, 219, ao+2714)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		d = 0
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	ar = 0
	if aq != 0 {
		d = ar
		goto f
	}
	as = h
	at = ar
	goto p
o:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ae = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ae != 0 {
		c = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto i
}
func Fn6886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, v, w, F, x, aG, aH, g, q, aI, aJ, aK, r int32
	var G, y, H, aL, z, aM, i, I, s, aN, aO, aP, J, K, L, aQ int32
	var aR, aS, N, d, aT, O, aU, P, aV, aW, c, t, Q, R, S, aX int32
	var A, aY, j, T, U, aZ, a0, a1, V, e, a2, W, a3, X, a4, a5 int32
	var f, Y, Z, a6, a7, B, C, aa, ab, ac, ad, k, h, ae, af, ag int32
	var l, ah, ai, aj, ak, a8, a9, al, am, an, ao, ap, aq, ar, as, n int32
	var at, D, au, av, aw, ax, ay, az, aA, o, u, aB, aC, aD, p int32
	var ba int64
	_, _ = aK, aP
	E = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aF = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 56606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+106450, b)
	a = m.M
b:
	aD = m.G1
	Fn6255(m, aD+56590, 2250, aD+2714)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = o
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		p = o
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto c
a:
	aA = m.G1
	Fn6255(m, aA+56590, 2251, aA+2714)
	a = m.M
	o = 0
	goto k
d:
	aT = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[123])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if P == 0 {
		goto x
	}
	aV = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = aV
y:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto z
	}
	if 1073741823 < t {
		goto l
	}
	Q = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
A:
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121])))
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[122])))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aX, A, aY)
	a = m.M
	if j == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
m:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[124])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto C
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, e, W)
	a = m.M
	f = a4
D:
	if f == 0 {
		n = e
		goto n
	}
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
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G32
	if a6 == a7 {
		goto E
	}
	k = f
	h = 0
	ae = b + 60
	af = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ag = 0
	l = Fn6235(m, k, ae, af, ag)
	a = m.M
	if h == ag {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if al == 0 {
		goto a
	}
	o = al
	goto k
G:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto H
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, L, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	N = Fn6258(m, z)
	a = m.M
	if N == 0 {
		goto a
	}
	d = N
	goto d
I:
	if g == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if i == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	d = i
	goto d
i:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	y = r
	goto g
j:
	x = 0
	aG = m.G1
	aH = Fn6687(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aG+56606, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < x {
		goto I
	}
	if l2 != 0 {
		y = g
		goto g
	}
	if g != 0 {
		y = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 56606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+106450, b+32)
	a = m.M
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
x:
	aW = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = aW
	goto y
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
n:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto h
	}
	D = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		av = D
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto h
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if n == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto a
	}
	az = n
	goto t
f:
	n = 0
	goto n
z:
	if 1073741823 < t {
		goto a
	}
	as = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto a
	}
	az = d
	goto t
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto M
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	V = Fn6258(m, A)
	a = m.M
	if V == 0 {
		goto f
	}
	e = V
	goto m
C:
	a5 = m.Env.PyObject_GetAttr(m, e, W)
	a = m.M
	f = a5
	goto D
E:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	k = B
	h = C
	ae = b + 56
	af = 2
	goto F
}
func Fn6894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, f, g, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, h int32
	var aX, aY, aZ, a0, a1, q, al, am, i, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, j, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, k int32
	var a5, a6, l int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+106450, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn6255(m, aF+65234, 2319, aF+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 65271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+106450, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[128])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[129])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 44 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[129]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+958836+ad<<2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	q = Fn6695(m, aX, aW+3536, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		k = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aQ != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn6687(m, l3, Q, b+64, F, b+80, l2, n, aM+65271, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn6687(m, l3, Q, b+64, B, b+80, l2, n, aH+65271, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aS == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn6255(m, an+65234, 2319, an+2714)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = i
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn7552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bb, j, bc, p, bd, V, be, bf, bg, bh, W, C, bi, X, bj, bk int32
	var h, Y, Z, aa, bl, bm, o, ab, D, ac, ad, ae, bn, bo, bp, bq int32
	var af, ag, br, ah, E, bs, ai, bt, bu, b, y, bv, bw, bx, by, aj int32
	var ak, al, am, z, an, F, bz, bA, s, A, ao, ap, aq, ar, as, at int32
	var G, au, bB, av, aw, c, bC, t, H, bD, d, bE, e, bF, bG, bH int32
	var bI, ax, bJ, ay, I, az, J, K, aA, aB, L, aC, bK, u, aD, N int32
	var O, aE, bL, aF, P, q, bM, bN, bO, B, Q, aG, R, aH, bP, aI int32
	var S, aJ, bQ, aK, v, T, bR, U, bS, f, aL, aM, bT, aN, g, aO int32
	var i, aP, aQ, aR, aS, w, aT, aU, aV, aW, k, l, n, aX, aY, aZ int32
	var a0, a1, a2, a3, bU, bV, r, a4, a5, bW, bX, a6, a7, a8, a9, x int32
	var ba int32
	bb = m.G0
	j = bb - 16
	m.G0 = j
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bc != 0 {
		ba = 0
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = m.G5
	if l2 == bd {
		goto w
	}
	V = 87
	if l2 == 0 {
		c = V
		goto a
	}
	be = m.G1
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+68036)
	a = m.M
	c = V
a:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bC == 0 {
		goto x
	}
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if H != 0 {
		goto y
	}
	d = 0
z:
	bE = m.G15
	e = *(*int32)(unsafe.Add(a, uint32(bE)))
	if d == e {
		f = H
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if -1 < bG {
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bH&64 == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+84))
	if -1 < ax {
		goto m
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bJ&64 == 0 {
		goto m
	}
	ay = 1
	if d == e {
		u = ay
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if I == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= az {
		goto C
	}
	aD = 0
D:
	U = aD
n:
	if U == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)+88))
	f = bS
A:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = aL
	if f != 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	k = bT
	l = aL
	n = aN
d:
	if k == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 49126
	bU = m.G6
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	r = m.Env.PyObject_CallFunction(m, bV, a3+29262, j)
	a = m.M
	if r != 0 {
		goto F
	}
	if f == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 == 0 {
		a8 = f
		goto o
	}
b:
	a9 = m.G1
	Fn7457(m, a9+94558, c, a9+2538)
	a = m.M
x:
	x = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7468(m, l0)
	a = m.M
	ba = x
v:
	m.G0 = j + 16
	return ba
w:
	bh = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[134])))
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if X == 0 {
		goto G
	}
	bj = m.T0[X].(func(*base.Module, int32, int32) int32)(m, C, W)
	a = m.M
	h = bj
H:
	Y = 88
	if h == 0 {
		c = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
I:
	aa = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	o = m.Env.PyObject_VectorcallMethod(m, bm, j+8, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	D = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		ad = D
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac
J:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if o == 0 {
		c = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	bn = m.G26
	if o == bn {
		goto p
	}
	bo = m.G14
	if o == bo {
		goto p
	}
	bp = m.G5
	if o != bp {
		goto K
	}
p:
	bq = m.G26
	ag = base.B2i32(o == bq)
L:
	if ag != 0 {
		goto M
	}
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[137])))
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto N
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, E, ah)
	a = m.M
	b = bt
O:
	y = 90
	if b == 0 {
		c = y
		goto a
	}
	bv = m.G26
	if b == bv {
		goto q
	}
	bw = m.G14
	if b == bw {
		goto q
	}
	bx = m.G5
	if b != bx {
		goto P
	}
q:
	by = m.G26
	ak = base.B2i32(b == by)
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if ak == 0 {
		goto R
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
S:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[138])))
	s = m.Env.PyObject_VectorcallMethod(m, bA, j+8, int32(-2147483647), F)
	a = m.M
	Fn7442(m, z)
	a = m.M
	A = 91
	if s == F {
		c = A
		goto a
	}
	ao = 0
	Fn7488(m, s, ao, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		c = A
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = A
	goto a
G:
	bk = m.Env.PyObject_GetAttr(m, C, W)
	a = m.M
	h = bk
	goto H
K:
	af = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= af {
		ag = af
		goto L
	}
	c = 89
	goto a
T:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		c = y
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = y
	goto a
M:
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		x = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	x = bB
	goto g
N:
	bu = m.Env.PyObject_GetAttr(m, E, ah)
	a = m.M
	b = bu
	goto O
P:
	aj = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aj < 0 {
		goto T
	}
	ak = aj
	goto Q
R:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		x = ar
		goto g
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	x = at
	goto g
y:
	bD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d = bD
	goto z
h:
	bR = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	U = bR
	goto n
m:
	if ax&67108864 == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= N {
		goto U
	}
	T = 0
s:
	U = T
	goto n
c:
	aD = u
	goto D
B:
	L = d
V:
	if L == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aC != e {
		L = aC
		goto V
	}
	u = ay
	goto c
C:
	J = I + 16
	K = az + -1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = base.B2i32(aA == e)
	if aA == e {
		u = aB
		goto c
	}
	if K != 0 {
		J = J + 4
		K = K + -1
		goto X
	}
	u = aB
	goto c
W:
	bK = m.G23
	u = base.B2i32(e == bK)
	goto c
U:
	O = e + 16
	aE = N
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == bL {
		goto Z
	}
	aF = aE + -1
	if aF != 0 {
		O = O + 4
		aE = aF
		goto Y
	}
	P = 0
aa:
	q = *(*int32)(unsafe.Add(a, uint32(e+16+P<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	if -1 < bN {
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if bO&64 == 0 {
		goto e
	}
	B = 1
	if d == q {
		v = B
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if Q == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aG < 1 {
		goto e
	}
	R = Q + 16
	aH = aG
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if bP == q {
		v = B
		goto f
	}
	aI = aH + -1
	if aI == 0 {
		goto e
	}
	R = R + 4
	aH = aI
	goto ac
Z:
	T = 1
	goto s
f:
	T = v
	goto s
ad:
	v = 0
	goto f
e:
	aK = P + 1
	if aK != N {
		P = aK
		goto aa
	}
	goto ad
ab:
	S = d
ae:
	if S == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aJ != q {
		S = aJ
		goto ae
	}
	v = B
	goto f
af:
	bQ = m.G23
	if q == bQ {
		v = B
		goto f
	}
	goto e
E:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
ag:
	i = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if i == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = f
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		k = w
		l = g
		n = 0
		goto d
	}
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		k = w
		l = g
		n = i
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		k = w
		l = g
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = w
	l = g
	n = i
	goto d
u:
	if i != 0 {
		goto aj
	}
	k = w
	l = g
	n = 0
	goto d
o:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto b
F:
	m.Env.PyException_SetCause(m, r, f)
	a = m.M
	bW = m.G6
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetObject(m, bX, r)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto b
	}
	a8 = r
	goto o
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, C, aA, q, D, v, E, w, F, aB, aC, x, G, y, H int32
	var r, aD, aE, aF, aG, aH, I, z, A, J, aI, K, L, B, h, i int32
	var aJ, aK, aL, aM, N, aN, O, j, c, aO, P, aP, aQ, Q, R, e int32
	var aR, S, aS, T, aT, aU, U, V, W, f, aV, X, aW, Y, aX, aY int32
	var Z, aa, ab, g, aZ, ac, a0, ad, a1, a2, ae, af, ag, a3, ah, a4 int32
	var ai, a5, a6, a7, a8, aj, ak, al, am, l, n, an, ao, d, ap, k int32
	var aq, ar, as, at, o, s, a9, ba, bb, t, au, av, u, aw, ax, ay int32
	var p int32
	var bc int64
	_, _ = aF, bb
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bc = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto h
	}
	D = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29262
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+106450, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ay = m.G1
	Fn8160(m, ay+84038, 107, ay+1010)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+106450, b+32)
	a = m.M
	goto c
t:
	o = h + 2
	goto b
u:
	o = h + 3
	goto b
f:
	aN = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[141])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if P == 0 {
		goto v
	}
	aP = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, j)
	a = m.M
	Q = aP
w:
	R = 0
	if R <= Q {
		goto x
	}
	d = 108
a:
	ap = m.G1
	Fn8160(m, ap+84038, d, ap+1010)
	a = m.M
	k = R
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		p = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		p = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = k
	goto e
l:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto y
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
z:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		o = z
		goto b
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto z
	}
	B = K
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 72 + B<<2
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		o = h
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aK != 0 {
		goto B
	}
	o = h + 1
	goto b
q:
	aG = m.G1
	aH = Fn8329(m, l3, D, b+56, b+72, l2, q, aG+86927)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto l
h:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aB = m.G1
	aC = Fn8329(m, l3, D, b+56, b+72, l2, q, aB+86927)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
B:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aM == 0 {
		goto u
	}
	N = h + 4
	if N != 2 {
		h = N
		i = i + 16
		goto A
	}
	goto f
v:
	aQ = m.Env.PyObject_SetAttr(m, c, O, j)
	a = m.M
	Q = aQ
	goto w
x:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		d = 109
		goto a
	}
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[142])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if T == 0 {
		goto G
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, e)
	a = m.M
	U = aT
H:
	if 0 <= U {
		goto I
	}
	l = e
	n = 109
m:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		d = n
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = n
	goto a
G:
	aU = m.Env.PyObject_SetAttr(m, c, S, e)
	a = m.M
	U = aU
	goto H
I:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	f = m.Env.PySet_New(m, int32(0))
	a = m.M
	if f == 0 {
		d = 110
		goto a
	}
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[143])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if Y == 0 {
		goto J
	}
	aX = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, f)
	a = m.M
	Z = aX
K:
	if 0 <= Z {
		goto L
	}
	l = f
	n = 110
	goto m
J:
	aY = m.Env.PyObject_SetAttr(m, c, X, f)
	a = m.M
	Z = aY
	goto K
L:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		d = 111
		goto a
	}
	aZ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[144])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ad == 0 {
		goto M
	}
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, g)
	a = m.M
	ae = a1
N:
	if 0 <= ae {
		goto O
	}
	l = g
	n = 111
	goto m
M:
	a2 = m.Env.PyObject_SetAttr(m, c, ac, g)
	a = m.M
	ae = a2
	goto N
O:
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
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[145])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if ai == 0 {
		goto P
	}
	a5 = m.G5
	a6 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, a5)
	a = m.M
	aj = a6
Q:
	if 0 <= aj {
		goto R
	}
	d = 112
	goto a
P:
	a7 = m.G5
	a8 = m.Env.PyObject_SetAttr(m, c, ah, a7)
	a = m.M
	aj = a8
	goto Q
R:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		k = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	k = am
	goto j
}
func Fn8764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, N, aJ, v, O, D, P, E, Q, aK, aL, F, R, G, S int32
	var w, aM, aN, aO, aP, aQ, T, H, I, U, aR, V, W, J, k, l int32
	var aS, aT, aU, aV, X, aW, Y, n, e, aX, Z, aY, aZ, c, f, a0 int32
	var aa, a1, ab, a2, a3, g, K, ac, h, ad, ae, af, ag, a4, ah, a5 int32
	var ai, a6, a7, d, L, a8, aj, a9, ak, ba, bb, i, o, al, am, an int32
	var ao, ap, aq, ar, as, p, q, r, s, at, au, av, aw, ax, ay, x int32
	var y, az, aA, j, z, aB, aC, t, A, bc, bd, be, B, aD, aE, C int32
	var aF, aG, aH, u int32
	var bf int64
	_, _ = aO, be
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bf = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto j
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 5714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29262
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, w+106450, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aH = m.G1
	Fn8579(m, aH+5695, 864, aH+1614)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 5714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29262
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, A+106450, b+32)
	a = m.M
	goto b
x:
	t = k + 2
	goto a
y:
	t = k + 3
	goto a
e:
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[148])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto z
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	c = aY
A:
	f = 0
	if c == f {
		p = f
		q = f
		r = f
		s = f
		goto f
	}
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[149])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto B
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	g = a2
C:
	if g != 0 {
		goto D
	}
	K = 0
	p = K
	q = c
	r = K
	s = K
f:
	Fn8550(m, q)
	a = m.M
	Fn8550(m, r)
	a = m.M
	Fn8550(m, s)
	a = m.M
	Fn8550(m, p)
	a = m.M
	at = m.G1
	Fn8579(m, at+5695, 866, at+1614)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		x = au
		y = f
		goto k
	}
	j = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = j
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		u = j
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = j
	goto d
l:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto E
	}
	H = l2
	I = b + 72 + l2<<2
	U = T
F:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR == 0 {
		t = H
		goto a
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto F
	}
	J = V
E:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = J
	l = b + 72 + J<<2
G:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS == 0 {
		t = k
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aT != 0 {
		goto H
	}
	t = k + 1
	goto a
u:
	aP = m.G1
	aQ = Fn8680(m, l3, O, b+56, b+72, l2, v, aP+5714)
	a = m.M
	if aQ < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto e
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aK = m.G1
	aL = Fn8680(m, l3, O, b+56, b+72, l2, v, aK+5714)
	a = m.M
	if aL < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto j
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aU == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aV == 0 {
		goto y
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto G
	}
	goto e
z:
	aZ = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	c = aZ
	goto A
k:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		j = y
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		j = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
	goto h
M:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	x = e
	y = ap
	goto k
B:
	a3 = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	g = a3
	goto C
D:
	ac = 0
	h = Fn8696(m, c, g, ac)
	a = m.M
	if h == 0 {
		p = ac
		q = c
		r = g
		s = 0
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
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
	a4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[149])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ai == 0 {
		goto N
	}
	a6 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	d = a6
O:
	L = 0
	if d == L {
		aq = L
		goto q
	}
	a8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[148])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ak == 0 {
		goto P
	}
	ba = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, n, aj)
	a = m.M
	i = ba
Q:
	if i == 0 {
		ar = L
		as = d
		goto r
	}
	o = Fn8696(m, d, i, 0)
	a = m.M
	if o != 0 {
		goto R
	}
	p = 0
	q = i
	r = d
	s = h
	goto f
N:
	a7 = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	d = a7
	goto O
r:
	p = ar
	q = 0
	r = as
	s = h
	goto f
q:
	ar = aq
	as = 0
	goto r
P:
	bb = m.Env.PyObject_GetAttr(m, n, aj)
	a = m.M
	i = bb
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	ap = m.Env.PyNumber_FloorDivide(m, h, o)
	a = m.M
	if ap != 0 {
		goto M
	}
	aq = o
	goto q
}
func Fn9094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, aJ, G, H, Q, I, aK, aL, h, y, aM, aN, aO, z int32
	var R, c, aP, S, aQ, T, aR, A, aS, aT, aU, U, V, aV, B, J int32
	var W, f, aW, X, aX, Y, aY, aZ, i, Z, C, a0, aa, a1, ab, a2 int32
	var a3, o, ac, ad, D, a4, ae, a5, af, a6, a7, d, ag, a8, a9, ba int32
	var bb, ah, ai, aj, j, ak, al, am, an, g, bc, ao, bd, ap, be, bf int32
	var e, bg, bh, bi, bj, aq, ar, k, as, at, au, av, l, n, p, K int32
	var L, aw, bk, ax, N, O, ay, az, aA, aB, aC, q, r, s, t, u int32
	var v, w, aD, aE, E, F, aF, aG, aH, x int32
	var bl int64
	_, _ = aO, aU
	P = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aJ = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == P {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 95815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107070
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, A+106450, b)
	a = m.M
a:
	aH = m.G1
	Fn8855(m, aH+95723, 400, aH+1770)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
i:
	J = 401
	W = 0
	if B != 0 {
		goto r
	}
	Z = 0
s:
	C = 0
	ay = C
	az = C
	aA = Z
	aB = C
	aC = C
t:
	q = ay
	r = az
	s = 0
	t = J
	u = aA
	v = aB
	w = aC
e:
	Fn8814(m, s)
	a = m.M
	Fn8814(m, u)
	a = m.M
	Fn8814(m, v)
	a = m.M
	Fn8814(m, w)
	a = m.M
	Fn8814(m, r)
	a = m.M
	Fn8814(m, q)
	a = m.M
	aD = m.G1
	Fn8855(m, aD+95723, t, aD+1770)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		x = W
		goto d
	}
	E = aE
	F = W
u:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		x = F
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	if aG != 0 {
		x = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = F
	goto d
v:
	aV = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	B = aV
	goto i
w:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aP = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[151])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if T == 0 {
		goto v
	}
	aR = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	B = aR
	goto i
g:
	if l2 != 1 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	c = z
	goto f
h:
	I = 0
	aK = m.G1
	aL = Fn9016(m, l3, l1+l2<<2, b+64, I, b+76, l2, G, aK+95815, I)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < I {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 95815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107070
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, y+106450, b+32)
	a = m.M
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto h
z:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[153])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto A
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a6
B:
	if d != 0 {
		goto C
	}
	ag = 0
	N = ag
	O = ag
j:
	q = 0
	r = N
	s = i
	t = 402
	u = f
	v = o
	w = O
	goto e
k:
	D = 0
	q = D
	r = D
	s = ac
	t = J
	u = ad
	v = D
	w = D
	goto e
D:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[152])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto E
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	o = a2
F:
	if o != 0 {
		goto z
	}
	ac = i
	ad = f
	goto k
r:
	f = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if f == 0 {
		ac = B
		ad = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[151])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Y == 0 {
		goto G
	}
	aY = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	i = aY
H:
	if i != 0 {
		goto D
	}
	Z = f
	goto s
G:
	aZ = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	i = aZ
	goto H
E:
	a3 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	o = a3
	goto F
A:
	a7 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a7
	goto B
C:
	a8 = m.G26
	if d == a8 {
		goto l
	}
	a9 = m.G14
	if d == a9 {
		goto l
	}
	ba = m.G5
	if d != ba {
		goto I
	}
l:
	bb = m.G26
	aj = base.B2i32(d == bb)
J:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj != 0 {
		goto K
	}
	if 1073741823 < j {
		goto m
	}
	ak = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		g = al
		goto b
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	g = an
b:
	bc = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[154])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ap == 0 {
		goto L
	}
	be = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = be
M:
	if e != 0 {
		goto N
	}
	N = 0
	O = g
	goto j
I:
	ah = 0
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < ah {
		N = d
		O = ah
		goto j
	}
	aj = ai
	goto J
K:
	if 1073741823 < j {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = d
	goto b
L:
	bf = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bf
	goto M
N:
	bg = m.G26
	if e == bg {
		goto n
	}
	bh = m.G14
	if e == bh {
		goto n
	}
	bi = m.G5
	if e != bi {
		goto O
	}
n:
	bj = m.G26
	ar = base.B2i32(e == bj)
P:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar != 0 {
		goto Q
	}
	if 1073741823 < k {
		goto o
	}
	as = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		l = at
		goto c
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
c:
	n = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if n != 0 {
		goto R
	}
	q = 0
	r = l
	s = i
	t = J
	u = f
	v = o
	w = g
	goto e
O:
	aq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto P
	}
	q = e
	r = 0
	s = i
	t = 402
	u = f
	v = o
	w = g
	goto e
Q:
	if 1073741823 < k {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = e
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = i
	p = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if p == 0 {
		K = 0
		ay = n
		az = K
		aA = f
		aB = K
		aC = K
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		ax = L
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = bk
S:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ax
	E = c
	F = p
	goto u
}
func Fn9160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, H, aE, p, I, x, J, y, K, z, aF, aG, A, L, B int32
	var N, q, aH, aI, aJ, C, aK, aL, O, D, E, P, aM, Q, R, F int32
	var i, j, aN, aO, aP, aQ, S, aR, T, d, c, aS, U, aT, aU, V int32
	var G, aV, W, aW, X, aX, aY, aZ, a0, Y, a1, Z, a2, aa, a3, a4 int32
	var e, a5, ab, a6, ac, a7, a8, ad, ae, af, a9, ag, ba, ah, bb, bc int32
	var f, bd, ai, be, aj, bf, bg, ak, al, am, an, ao, ap, r, s, aq int32
	var ar, g, as, at, k, l, au, av, h, t, aw, ax, n, u, bh, bi int32
	var bj, v, ay, az, w, aA, aB, aC, o int32
	var bk int64
	_, _ = aJ, bj
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	bk = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto i
	}
	I = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+106450, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aC = m.G1
	Fn8855(m, aC+82499, 1138, aC+1770)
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
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29262
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106450, b+32)
	a = m.M
	goto c
r:
	n = i + 2
	goto b
s:
	n = i + 3
	goto b
f:
	aR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[151])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if U == 0 {
		goto t
	}
	aT = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, d)
	a = m.M
	V = aT
u:
	G = 0
	if G <= V {
		goto v
	}
	g = 1139
a:
	as = m.G1
	Fn8855(m, as+82499, g, as+1770)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		h = G
		goto h
	}
	k = G
	l = at
k:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		h = k
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		h = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = k
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		o = h
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto e
l:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto w
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
x:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		n = D
		goto b
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto x
	}
	F = Q
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
y:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN == 0 {
		n = i
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aO != 0 {
		goto z
	}
	n = i + 1
	goto b
o:
	C = 0
	aK = m.G1
	aL = Fn9016(m, l3, I, b+56, C, b+72, l2, p, aK+86927, C)
	a = m.M
	if aL < C {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aF = m.G1
	aG = Fn9016(m, l3, I, b+56, z, b+72, l2, p, aF+86927, z)
	a = m.M
	if aG < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
z:
	aP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aP == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aQ == 0 {
		goto s
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto y
	}
	goto f
t:
	aU = m.Env.PyObject_SetAttr(m, c, T, d)
	a = m.M
	V = aU
	goto u
v:
	aV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[157])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if X == 0 {
		goto E
	}
	aX = m.G5
	aY = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, aX)
	a = m.M
	Y = aY
F:
	if 0 <= Y {
		goto G
	}
	g = 1140
	goto a
E:
	aZ = m.G5
	a0 = m.Env.PyObject_SetAttr(m, c, W, aZ)
	a = m.M
	Y = a0
	goto F
G:
	a1 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[158])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aa == 0 {
		goto H
	}
	a3 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a3
I:
	if e != 0 {
		goto J
	}
	g = 1141
	goto a
H:
	a4 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a4
	goto I
J:
	a5 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[158])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ac == 0 {
		goto K
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, e)
	a = m.M
	ad = a7
L:
	if 0 <= ad {
		goto M
	}
	r = 1141
	s = e
N:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		g = r
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = r
	goto a
K:
	a8 = m.Env.PyObject_SetAttr(m, c, ab, e)
	a = m.M
	ad = a8
	goto L
M:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a9 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[159])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ah == 0 {
		goto O
	}
	bb = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, ag)
	a = m.M
	f = bb
P:
	if f != 0 {
		goto Q
	}
	g = 1142
	goto a
O:
	bc = m.Env.PyObject_GetAttr(m, d, ag)
	a = m.M
	f = bc
	goto P
Q:
	bd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[159])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if aj == 0 {
		goto R
	}
	bf = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, f)
	a = m.M
	ak = bf
S:
	if 0 <= ak {
		goto T
	}
	r = 1142
	s = f
	goto N
R:
	bg = m.Env.PyObject_SetAttr(m, c, ai, f)
	a = m.M
	ak = bg
	goto S
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		k = an
		l = c
		goto k
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	k = ap
	l = c
	goto k
}
func Fn9986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aI, b, aJ, C, D, I, aK, aL, i, v, aM, aN, aO, w, J int32
	var d, aP, K, aQ, L, aR, x, aS, aT, aU, N, O, aV, e, p, aW int32
	var P, aX, Q, aY, aZ, j, R, S, T, a0, y, a1, a2, a3, U, c int32
	var V, W, a4, X, a5, Y, a6, a7, g, Z, a8, z, a9, ba, bb, aa int32
	var h, ab, ac, A, bc, bd, be, ad, bf, bg, ae, af, ag, ah, ai, aj int32
	var ak, al, E, bh, f, B, am, an, bi, ao, ap, aq, o, F, q, r int32
	var G, ar, bj, as, at, au, bk, av, aw, ax, ay, az, aA, bl, bm, bn int32
	var aB, aC, aD, k, l, n, aE, bo, s, t, aF, aG, aH, u int32
	var bp int64
	_, _ = aO, aU
	H = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aJ = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == H {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107070
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+106450, b)
	a = m.M
a:
	aH = m.G1
	Fn9932(m, aH+90353, 202, aH+3230)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
i:
	p = 0
	if e == p {
		k = p
		l = p
		n = p
		goto b
	}
	aW = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[161])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Q == 0 {
		goto u
	}
	aY = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	j = aY
v:
	if j != 0 {
		goto w
	}
	R = 0
	k = R
	l = R
	n = e
b:
	Fn9917(m, n)
	a = m.M
	Fn9917(m, k)
	a = m.M
	Fn9917(m, l)
	a = m.M
	aE = m.G1
	Fn9932(m, aE+90353, 203, aE+3230)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = bo
	t = p
x:
	if s == 0 {
		u = t
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		u = t
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = t
	goto c
y:
	aV = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	e = aV
	goto i
z:
	if i == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	aP = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[162])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if L == 0 {
		goto y
	}
	aR = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	e = aR
	goto i
g:
	if l2 != 1 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	d = w
	goto e
h:
	aK = m.G1
	aL = Fn9972(m, l3, l1+l2<<2, b+64, b+60, l2, C, aK+90405)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aL < 0 {
		goto z
	}
	if l2 != 0 {
		d = i
		goto e
	}
	if i != 0 {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107070
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+106450, b+32)
	a = m.M
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto h
u:
	aZ = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	j = aZ
	goto v
w:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a0 = m.G1
	y = m.Env.PyObject_Str(m, j)
	a = m.M
	if y == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a3 = m.G33
	if a2 == a3 {
		c = y
		goto C
	}
	U = Fn9987(m, y, a1)
	a = m.M
	if U == 0 {
		goto k
	}
	c = U
C:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a4 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[164])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Y == 0 {
		goto D
	}
	a6 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	g = a6
E:
	if g != 0 {
		goto F
	}
	Z = 0
	k = Z
	l = Z
	n = c
	goto b
k:
	aD = 0
	k = j
	l = aD
	n = aD
	goto b
D:
	a7 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	g = a7
	goto E
F:
	a8 = m.G1
	z = m.Env.PyObject_Str(m, g)
	a = m.M
	if z == 0 {
		k = g
		l = 0
		n = c
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[163])))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bb = m.G33
	if ba == bb {
		h = z
		goto m
	}
	aa = Fn9987(m, z, a9)
	a = m.M
	if aa != 0 {
		h = aa
		goto m
	}
	k = g
	l = 0
	n = c
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	A = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = bf + bg + 3
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = 25
	ah = 31
	ai = 2
	aj = 7
	ak = af<<(uint(ag)%32)>>(uint(ah)%32) + int32(uint32(af)>>(uint(ai)%32))&aj | (ad<<(uint(ag)%32)>>(uint(ah)%32) + int32(uint32(ad)>>(uint(ai)%32))&aj)
	al = 4
	if ak < al {
		goto G
	}
	E = al
H:
	bh = *(*int32)(unsafe.Add(a, uint32(A+561040+E<<2)))
	f = m.Env.PyUnicode_New(m, ae, bh)
	a = m.M
	if f == 0 {
		goto d
	}
	B = E >> 1
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am&32 == 0 {
		goto I
	}
	if am&64 != 0 {
		goto J
	}
	an = 28
K:
	ao = f + an
L:
	ap = int32(base.Ui32(int32(2147483647)) >> (uint(B) % 32))
	if ap < ae {
		goto o
	}
	aq = 0
	o = aq
	F = aq
M:
	q = *(*int32)(unsafe.Add(a, uint32(b+64+F)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		av = o
		goto N
	}
	if ap-r < o {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if G&32 == 0 {
		goto O
	}
	if G&64 != 0 {
		goto P
	}
	ar = 28
Q:
	as = q + ar
R:
	if int32(uint32(G)>>2)&7 != int32(1)<<(uint(B)%32) {
		goto S
	}
	at = r << (uint(B) % 32)
	if at == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(int64(ao)+int64(o<<(uint(B)%32))), as, at)
f:
	av = r + o
N:
	aw = F + 4
	if aw != 20 {
		o = av
		F = aw
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	s = d
	t = f
	goto x
d:
	k = 0
	l = h
	n = c
	goto b
G:
	E = ak
	goto H
I:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ao = bi
	goto L
J:
	an = 20
	goto K
r:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
o:
	bl = m.G1
	bm = m.G40
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+58665)
	a = m.M
	goto r
O:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	as = bj
	goto R
P:
	ar = 20
	goto Q
S:
	au = 0
	bk = m.Env.PyUnicode_CopyCharacters(m, f, o, q, au, r)
	a = m.M
	if bk < au {
		goto r
	}
	goto f
	goto f
}
func Fn10966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[168])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+106450, b)
	a = m.M
a:
	aA = m.G1
	Fn10735(m, aA+89699, 307, aA+3421)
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
	Fn10692(m, A)
	a = m.M
	Fn10692(m, z)
	a = m.M
	Fn10692(m, B)
	a = m.M
	Fn10692(m, C)
	a = m.M
	aw = m.G1
	Fn10735(m, aw+89699, D, aw+3421)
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
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[169])))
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
	aE = Fn10924(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, aD+90405, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+106450, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[170])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = m.G33
	if aR == aS {
		d = q
		goto A
	}
	X = Fn10967(m, q, aQ)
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
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[171])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[170])))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = m.G33
	if aZ == a0 {
		e = r
		goto E
	}
	ad = Fn10967(m, r, aY)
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
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[172])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[170])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = m.G33
	if a7 == a8 {
		f = s
		goto I
	}
	ai = Fn10967(m, s, a6)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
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
	ao = Fn10968(m, b+64, u, bd+be+bf+33, am<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(am)>>(uint(N)%32))&u|(al<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(al)>>(uint(N)%32))&u)|(an<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(an)>>(uint(N)%32))&u))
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
func Fn11158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, p, I, y, J, z, K, aC, L, aD, A, N, B int32
	var O, q, aE, aF, aG, aH, P, aI, Q, C, D, R, aJ, S, T, E int32
	var g, h, aK, aL, aM, aN, U, d, aO, aP, aQ, aR, V, W, X, Y int32
	var r, F, aS, aT, aU, Z, aa, aV, aW, c, ab, ac, ad, ae, aX, aY int32
	var af, i, ag, G, ah, ai, aj, aZ, ak, a0, a1, j, a2, s, al, a3 int32
	var am, a4, a5, e, f, an, ao, k, l, ap, aq, t, ar, as, u, at int32
	var au, n, v, a6, a7, a8, w, av, aw, x, ax, ay, az, o int32
	var a9 int64
	_, _ = aG, a8
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106450, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	az = m.G1
	Fn11103(m, az+92209, 90, az+1381)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29262
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+106450, b+32)
	a = m.M
	goto c
s:
	n = g + 2
	goto b
t:
	n = g + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto u
	}
	aO = m.G1
	aP = m.G6
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+52889)
	a = m.M
	e = 0
	f = 100
a:
	an = m.G1
	Fn11103(m, an+92209, f, an+1381)
	a = m.M
	k = e
	l = 0
v:
	if k == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = l
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		o = l
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = l
	goto e
m:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 56 + l2<<2
	R = Q
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto x
	}
	E = S
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 56 + E<<2
y:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK == 0 {
		n = g
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL != 0 {
		goto z
	}
	n = g + 1
	goto b
p:
	aH = m.G1
	P = 0
	aI = Fn11149(m, l3, I, b+64, b+56, l2, p, aH+92333, P)
	a = m.M
	if aI < P {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aC = m.G1
	L = 0
	aD = Fn11149(m, l3, I, b+64, b+56, l2, p, aC+92333, L)
	a = m.M
	if aD < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto l
z:
	aM = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aM == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aN == 0 {
		goto t
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto y
	}
	goto f
E:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
F:
	k = i
	l = i
	goto v
u:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[179])))
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[180])))
	if F != aS {
		goto H
	}
	Z = 24
I:
	aa = *(*int32)(unsafe.Add(a, uint32(r+Z)))
	if aa == 0 {
		goto n
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, X, -2147483646, 0)
	a = m.M
	c = aV
J:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ad = 100
	if c != 0 {
		goto K
	}
	e = 0
	f = ad
	goto a
n:
	aW = m.Env.PyObject_VectorcallDict(m, r, X, int32(-2147483646), int32(0))
	a = m.M
	c = aW
	goto J
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if aT&8 == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+28))
	Z = aU
	goto I
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = 0
	i = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto j
	}
	G = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ai = G
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
M:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		e = af
		f = ad
		goto a
	}
	aZ = m.G5
	if i != aZ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	a0 = m.G21
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	j = Fn11100(m, a1, b+68, -2147483647)
	a = m.M
	a2 = m.G5
	s = 102
	if j == ak {
		e = a2
		f = s
		goto a
	}
	Fn11159(m, j)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = m.G5
	if 1073741823 < al {
		e = a3
		f = s
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	a4 = m.G5
	if am != 0 {
		e = a4
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a5 = m.G5
	e = a5
	f = s
	goto a
}
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, u, v, D, aC, E, aD, e, p, aE, aF, aG, q int32
	var F, w, f, aH, aI, aJ, r, aK, aL, aM, G, H, I, J, K, s int32
	var x, aN, aO, aP, L, N, aQ, aR, c, O, P, Q, R, aS, y, aT int32
	var j, S, T, aU, aV, aW, U, d, aX, aY, z, A, V, W, X, Y int32
	var h, Z, k, aa, ab, i, ac, ad, ae, af, aZ, g, ag, a0, a1, ah int32
	var ai, aj, ak, al, am, an, ao, ap, l, aq, B, ar, as, at, au, av int32
	var aw, n, t, ax, ay, az, o int32
	var a2 int64
	_, _ = aG, aM
	C = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aB = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == C {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 58186
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+106450, b)
	a = m.M
b:
	az = m.G1
	Fn11103(m, az+58117, 119, az+1381)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = n
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = n
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
a:
	aw = m.G1
	Fn11103(m, aw+58117, 120, aw+1381)
	a = m.M
	n = 0
	goto j
w:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	J = b + 68
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[179])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[180])))
	if x != aN {
		goto y
	}
	L = 24
z:
	N = *(*int32)(unsafe.Add(a, uint32(s+L)))
	if N == 0 {
		goto k
	}
	aQ = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, J, -2147483646, 0)
	a = m.M
	c = aQ
A:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
B:
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[183])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184])))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aS, y, aT)
	a = m.M
	if j == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	d = j
m:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G32
	if aX == aY {
		goto D
	}
	h = 0
	Z = b + 68
	k = d
	aa = -2147483648
E:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = Fn11100(m, k, Z, aa)
	a = m.M
	if h == ab {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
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
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[185])))
	if g == 0 {
		l = i
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
F:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[186])))
	ah = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483647), g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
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
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if ah != 0 {
		n = ah
		goto j
	}
	goto a
G:
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto w
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+52889)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	w = q
	goto f
i:
	aC = m.G1
	E = 0
	aD = Fn11149(m, l3, l1+l2<<2, b+64, b+60, l2, u, aC+58186, E)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD < E {
		goto G
	}
	if l2 != 0 {
		w = e
		goto f
	}
	if e != 0 {
		w = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 58186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+106450, b+32)
	a = m.M
	goto b
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
k:
	aR = m.Env.PyObject_VectorcallDict(m, s, J, int32(-2147483646), int32(0))
	a = m.M
	c = aR
	goto A
y:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aO&8 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+28))
	L = aP
	goto z
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto g
	}
	B = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		as = B
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto g
	}
	as = ar
J:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if l == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
e:
	l = 0
	goto o
C:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aU = m.G20
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, T, aV)
	a = m.M
	if aW == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn11105(m, y)
	a = m.M
	if U == 0 {
		goto e
	}
	d = U
	goto m
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
L:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
M:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto t
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = A
	Z = b + 64
	k = z
	aa = 1
	goto E
}
func Fn12093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, E, aw, n, F, v, G, w, H, ax, ay, x, I, y, J int32
	var o, az, aA, aB, aC, aD, K, z, A, L, aE, N, O, B, h, i int32
	var aF, aG, aH, aI, P, f, aJ, aK, aL, p, Q, d, C, R, D, aM int32
	var aN, S, c, aO, aP, aQ, T, U, aR, V, W, aS, aT, aU, X, aV int32
	var Y, Z, aW, aX, aY, aZ, e, aa, ab, a0, a1, ac, ad, ae, af, ag int32
	var j, ah, ai, aj, ak, al, g, q, am, an, r, ao, ap, k, s, a2 int32
	var a3, a4, t, aq, ar, u, as, at, au, l int32
	var a5 int64
	_, _ = aB, a4
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	a5 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 96279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+106450, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	au = m.G1
	Fn11792(m, au+96256, 593, au+1278)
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
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 96279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+106450, b+32)
	a = m.M
	goto c
y:
	k = h + 2
	goto b
z:
	k = h + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if aK&1 != 0 {
		goto A
	}
	aL = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[189])))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		g = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	g = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		l = g
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		l = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = g
	goto e
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto B
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
C:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if aE == 0 {
		k = z
		goto b
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto C
	}
	B = N
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 72 + B<<2
D:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		k = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto E
	}
	k = h + 1
	goto b
v:
	aC = m.G1
	aD = Fn11978(m, l3, F, b+56, b+72, l2, n, aC+96279)
	a = m.M
	if aD < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	ax = m.G1
	ay = Fn11978(m, l3, F, b+56, b+72, l2, n, ax+96279)
	a = m.M
	if ay < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto m
E:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto z
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto D
	}
	goto f
A:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		D = C
		goto J
	}
	R = C + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	D = R
J:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G27
	if aM != aN {
		goto K
	}
	if 1073741823 < D {
		c = d
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	c = d
o:
	aO = m.G5
	if c == aO {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = m.G27
	if aP != aQ {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(T) {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(U) {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = aR * (1 - U&3)
	if V != 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
	e = c
a:
	if e == 0 {
		j = c
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if ac != 0 {
		g = ac
		goto i
	}
g:
	al = m.G1
	Fn11792(m, al+96256, 596, al+1278)
	a = m.M
	g = 0
	goto i
q:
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
	if j == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
K:
	S = m.Env.PyNumber_Long(m, d)
	a = m.M
	if S != 0 {
		c = S
		goto o
	}
	j = 0
	goto q
L:
	aY = m.G5
	aZ = m.Env.PyNumber_Subtract(m, aY, f)
	a = m.M
	e = aZ
	goto a
k:
	aX = Fn12037(m, c, f)
	a = m.M
	e = aX
	goto a
p:
	aV = m.G27
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if Y == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z == 0 {
		goto k
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	e = aW
	goto a
M:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aU&1 == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	e = c
	goto a
N:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = m.Env.PyLong_FromSsize_t(m, aS*(1-T&3)-V)
	a = m.M
	e = aT
	goto a
}
func Fn12118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, au, b, av, t, u, x, aw, ax, j, o, ay, az, aA, p, y int32
	var e, z, aB, A, aC, B, aD, q, aE, aF, aG, C, D, aH, f, E int32
	var aI, aJ, F, G, H, aK, r, v, I, c, aL, J, aM, K, aN, aO int32
	var d, aP, L, aQ, N, aR, O, P, Q, aS, R, S, aT, aU, T, aV int32
	var U, V, aW, W, X, aX, Y, aY, Z, aZ, aa, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, g, k, ab, ac, ad, ae, bb, bc, af, ag int32
	var ah, ai, aj, h, i, ak, al, am, an, ao, ap, aq, l, s, ar, as int32
	var at, n int32
	var bd int64
	_, _, _ = aA, aG, a8
	w = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	av = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	if l3 == w {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 54668
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106450, b+16)
	a = m.M
b:
	at = m.G1
	Fn11792(m, at+54579, 755, at+1278)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
m:
	if f != 0 {
		goto x
	}
	E = 0
	h = E
	i = E
d:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if h == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	aq = m.G1
	Fn11792(m, aq+54579, 757, aq+1278)
	a = m.M
	l = 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		n = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		n = l
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
z:
	aH = m.Env.PyObject_GetAttr(m, e, A)
	a = m.M
	f = aH
	goto m
A:
	if j == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
B:
	aB = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[192])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if B == 0 {
		goto z
	}
	aD = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, A)
	a = m.M
	f = aD
	goto m
k:
	if l2 != 1 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	e = p
	goto h
l:
	aw = m.G1
	ax = Fn11978(m, l3, l1+l2<<2, b+72, b+68, l2, t, aw+54668)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto h
	}
	if j != 0 {
		e = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 54668
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 107070
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106450, b+48)
	a = m.M
	goto b
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto l
x:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G27
	if aI != aJ {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto F
	}
	c = f
i:
	aL = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[193])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if K == 0 {
		goto G
	}
	aN = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	d = aN
H:
	if d != 0 {
		goto I
	}
	h = c
	i = 0
	goto d
o:
	if 1073741823 < v {
		c = r
		goto i
	}
	I = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		c = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = r
	goto i
E:
	H = m.Env.PyNumber_Long(m, f)
	a = m.M
	if H != 0 {
		goto J
	}
	h = 0
	i = f
	goto d
F:
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	r = f
	v = G
	goto o
J:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H
	v = aK
	goto o
G:
	aO = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	d = aO
	goto H
I:
	aP = m.G5
	if c == aP {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = m.G27
	if L != aQ {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aR * (1 - N&3)
	if O != 0 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		k = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	k = d
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	af = m.Env.PyObject_VectorcallMethod(m, bc, b+72, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if af != 0 {
		l = af
		goto y
	}
	goto e
a:
	if g == 0 {
		h = c
		i = d
		goto d
	}
	k = g
	goto p
K:
	a9 = m.G5
	ba = m.Env.PyNumber_Xor(m, a9, d)
	a = m.M
	g = ba
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if W == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+56))
	if X == 0 {
		goto f
	}
	aX = m.G39
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if aX != Y {
		g = Y
		goto a
	}
	aY = m.G39
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Z {
		goto f
	}
	aZ = m.G39
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa
	if aa != 0 {
		goto f
	}
	a0 = m.G39
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 94
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+106850, b)
	a = m.M
	h = c
	i = d
	goto d
u:
	aV = m.G27
	U = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if U == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if V == 0 {
		goto j
	}
	aW = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = aW
	goto a
L:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aU&1 == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	g = c
	goto a
M:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = aS * (1 - Q&3)
	if R != 0 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
	g = c
	goto a
N:
	aT = m.Env.PyLong_FromSsize_t(m, R^O)
	a = m.M
	g = aT
	goto a
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aM, b, N, B, C, O, D, P, E, Q, aN, aO, R, aP, o int32
	var S, F, T, aQ, U, aR, V, G, aS, p, aT, aU, aV, q, W, X int32
	var r, Y, Z, s, aa, H, I, J, ab, aW, t, ac, K, aX, ad, aY int32
	var ae, f, g, af, u, L, ag, aZ, ah, ai, c, a0, h, a1, aj, ak int32
	var al, a2, a3, a4, v, am, an, w, ao, ap, aq, a5, ar, as, at, au int32
	var d, av, aw, ax, a6, j, a7, a8, a9, ba, bb, x, ay, az, k, aA int32
	var aB, aC, aD, aE, aF, e, y, aG, aH, z, aI, aJ, A, aK, aL, l int32
	var bc, bd, i int64
	_, _, _, _ = aV, a0, a1, a4
	n = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == n {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 18118
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	aj = h + 7868
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto x
	}
	ak = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto z
	}
	al = h + 29262
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+106450, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aq = m.G1
	Fn11792(m, aq+18095, 921, aq+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		l = e
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		l = e
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aF
	goto a
j:
	aA = m.G1
	Fn11792(m, aA+18095, 921, aA+1278)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		e = 0
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	aD = 0
	if aC != 0 {
		e = aD
		goto a
	}
	aE = k
	aF = aD
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
D:
	a6 = m.G2
	j = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	x = Fn11997(m, a7, a6+6748, a8, d, a9, ba, bb)
	a = m.M
	if x == 0 {
		k = d
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = x
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az == 0 {
		aE = d
		aF = x
		goto o
	}
	e = x
	goto a
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ar = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ar != 0 {
		d = ar
		goto p
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		k = as
		goto j
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	k = au
	goto j
d:
	af = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[198])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[199])))
	if ag < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aZ != 52 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[199]))) = ai
	c = *(*int32)(unsafe.Add(a, uint32(ah+1024580+ai<<2)+4036))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	a0 = m.Env.PyObject_Init(m, c, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		I = n
		goto r
	case 1:
		Z = n
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn11978(m, l3, l1+l2<<2, b+64, b+80, l2, B, aN+18118)
	a = m.M
	if aO < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R != 0 {
		F = R
		goto F
	}
	aP = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[197])))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	F = o
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		G = T
		goto H
	}
	aQ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < U {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = U + 1
I:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	G = V
H:
	if l2 != 0 {
		f = F
		g = G
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS != 0 {
		f = F
		g = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 18118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+106450, b+32)
	a = m.M
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto m
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto n
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if H != 0 {
		K = H
		goto N
	}
	aW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[197])))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	K = t
N:
	if I != 0 {
		f = K
		g = I
		goto d
	}
	aX = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ad {
		goto P
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ad + 1
P:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = K
	g = ae
	goto d
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	H = s
	I = Z
	goto r
E:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	Z = r
	goto s
v:
	aj = h + 8549
	goto w
x:
	ak = 1
	goto y
z:
	al = h + 107070
	goto A
}
