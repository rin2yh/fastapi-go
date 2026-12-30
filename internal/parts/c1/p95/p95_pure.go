//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p94"
	"unsafe"
)

func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 43007
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 95378
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, y+94797, b)
	a = m.M
a:
	aJ = m.G1
	Fn481(m, aJ+42995, 218, aJ+2093)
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
	aU = m.G30
	if Y == aU {
		goto x
	}
	aV = m.G31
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
	aY = m.G30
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
	s = Fn601(m, h, 1, O)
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
	Fn481(m, aD+42995, u, aD+2093)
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
	Fn481(m, V+42995, 219, V+2093)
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
	aN = Fn569(m, l3, l1+l2<<2, b+64, b+76, l2, F, aM+43007)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 43007
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+94797, b+32)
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
	a0 = m.G25
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn503(m, aj, a1)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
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
	P = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[2])))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		A = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2])))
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
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G24
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 49784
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
	aZ = m.G26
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
	bd = Fn1232(m, c)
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
	aQ = Fn1221(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 49812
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
	bs = m.G27
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+56043)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[3])))
	if al != bf {
		goto I
	}
	am = Fn1226(m, c, l1, l2, l3)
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
	a5 = m.G18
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
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn1222(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn1226(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[5])))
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
	t = Fn1196(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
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
	bp = Fn1233(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn1221(m, l0, l, b+60, ay)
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
	Fn1224(m, az, aD, 0)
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
	m.Env.PyErr_SetString(m, bz, bx+52588)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+41824)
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
	bK = m.Env.PyErr_Format(m, bJ, bH+84572, b)
	a = m.M
	y = n
	goto af
H:
	Fn1224(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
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
	aF = Fn2072(m, l3, l1+l2<<2, b+64, b+112, 0, x, aE+9675)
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
	Fn1806(m, aB+9648, 389, aB+2056)
	a = m.M
	v = 0
i:
	m.G0 = b + 144
	return v
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 9675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 24961
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, n+94797, b+16)
	a = m.M
	goto a
u:
	z = Fn2124(m, c, k, e, f, g, h, i, j)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 9675
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+84514, b)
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
	aN = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < K {
		goto C
	}
	aO = m.G12
	*(*int32)(unsafe.Add(a, uint32(aO))) = K + 1
C:
	L = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 9675
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, U+84514, b+48)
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
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G24
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 49784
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
	aZ = m.G26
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
	bd = Fn2348(m, c)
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
	aQ = Fn2336(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 49812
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
	bs = m.G27
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+56043)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[12])))
	if al != bf {
		goto I
	}
	am = Fn2341(m, c, l1, l2, l3)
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
	a5 = m.G18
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
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn2337(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn2341(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[14])))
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
	t = Fn2344(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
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
	bp = Fn2349(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn2336(m, l0, l, b+60, ay)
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
	Fn2339(m, az, aD, 0)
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
	m.Env.PyErr_SetString(m, bz, bx+52588)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+41824)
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
	bK = m.Env.PyErr_Format(m, bJ, bH+84572, b)
	a = m.M
	y = n
	goto af
H:
	Fn2339(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+56311)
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
	Fn2425(m)
	a = m.M
	Fn2318(m, aO+37101, h, aO+1651)
	a = m.M
	K = J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2328(m, l0)
	a = m.M
	aP = K
v:
	m.G0 = c + 16
	return aP
w:
	N = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[18])))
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
	ba = m.G21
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
	q = Fn2344(m, x, ac, ad)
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
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, P, a0)
	a = m.M
	if a1 != 0 {
		goto D
	}
	h = 23
	goto a
o:
	Q = Fn2359(m, C)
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
	a4 = m.G15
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
	U = Fn2359(m, D)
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[19])))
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
	bf = m.G21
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
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	l = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21])))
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
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G24
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 49784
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
	aZ = m.G26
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
	bd = Fn2565(m, c)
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
	aQ = Fn2553(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 49812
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
	bs = m.G27
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+56043)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[22])))
	if al != bf {
		goto I
	}
	am = Fn2558(m, c, l1, l2, l3)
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
	a5 = m.G18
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
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn2554(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[23])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn2558(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[24])))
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
	t = Fn2561(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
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
	bp = Fn2566(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn2553(m, l0, l, b+60, ay)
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
	Fn2556(m, az, aD, 0)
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
	m.Env.PyErr_SetString(m, bz, bx+52588)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+41824)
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
	bK = m.Env.PyErr_Format(m, bJ, bH+84572, b)
	a = m.M
	y = n
	goto af
H:
	Fn2556(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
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
	aC = Fn2959(m, l3, l1+l2<<2, b+56, b+72, A, t, aB+723)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 723
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, C+84514, b+48)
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
	Fn2863(m, ay+701, 273, ay+2139)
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
	Fn2863(m, ar+701, h, ar+2139)
	a = m.M
	j = c
	k = 0
	goto e
h:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2863(m, ao+701, y, ao+2139)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 723
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 24961
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, q+94797, b+16)
	a = m.M
	goto b
t:
	aN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[28])))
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
	aR = m.G12
	if d == aR {
		goto l
	}
	aS = m.G11
	if d == aS {
		goto l
	}
	aT = m.G5
	if d != aT {
		goto w
	}
l:
	aU = m.G12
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
	N = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 723
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+84514, b)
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
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[29])))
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
	P = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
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
	S = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if T == 0 {
		goto H
	}
	a8 = m.G1
	a9 = m.Env.Py_EnterRecursiveCall(m, a8+12646)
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
	bc = m.G14
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+45831)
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[32])))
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
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 33679
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+94797, b)
	a = m.M
b:
	aB = m.G1
	Fn3327(m, aB+33523, 31, aB+838)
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
	Fn3327(m, aw+33523, n, aw+838)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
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
	aR = m.G15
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
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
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
	aH = Fn3427(m, l3, F, b+64, b+60, l2, s, aG+33679)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+94797, b+32)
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
	aF = Fn3427(m, l3, F, b+64, b+60, l2, s, aE+33679)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn3330(m, A)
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
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn3330(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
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
	a3 = m.G21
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
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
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
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 33679
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+94797, b)
	a = m.M
b:
	aB = m.G1
	Fn3629(m, aB+33648, 401, aB+4345)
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
	Fn3629(m, aw+33648, n, aw+4345)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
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
	aR = m.G15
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
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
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
	aH = Fn3734(m, l3, F, b+64, b+60, l2, s, aG+33679)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+94797, b+32)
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
	aF = Fn3734(m, l3, F, b+64, b+60, l2, s, aE+33679)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn3636(m, A)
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
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn3636(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[45])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[46])))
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
	a3 = m.G21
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
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[48])))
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
func Fn3865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 33679
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+94797, b)
	a = m.M
b:
	aB = m.G1
	Fn3773(m, aB+33443, 80, aB+2865)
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
	Fn3773(m, aw+33443, n, aw+2865)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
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
	aR = m.G15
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
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[51])))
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
	aH = Fn3860(m, l3, F, b+64, b+60, l2, s, aG+33679)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+94797, b+32)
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
	aF = Fn3860(m, l3, F, b+64, b+60, l2, s, aE+33679)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn3775(m, A)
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
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn3775(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[54])))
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
	a3 = m.G21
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
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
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
func Fn5059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 76596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+94797, b)
	a = m.M
b:
	aw = m.G1
	Fn4859(m, aw+76577, 943, aw+1878)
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
	Fn4859(m, at+76577, 945, at+1878)
	a = m.M
	o = 0
	goto j
d:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[60])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[61])))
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
	aV = m.G34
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
	W = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[62])))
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
	a5 = m.G21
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
	ae = Fn4845(m, l, ac, ad)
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
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, K, aK)
	a = m.M
	if aL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	L = Fn4855(m, y)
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
	aE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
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
	aA = Fn4959(m, l3, l1+l2<<2, b+64, b+60, l2, w, az+76596)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 76596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+94797, b+32)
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
	aX = Fn4961(m, c)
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
func Fn5371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 74926
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24961
	aK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	Q = f + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 2 {
		goto y
	}
	R = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, f+94797, b)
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
	Fn5134(m, ax+74801, 395, ax+2003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 74926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, o+94797, b+32)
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
	aA = Fn5294(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, az+74926, w)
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
	Q = f + 7675
	goto x
y:
	R = 2
	goto z
A:
	U = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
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
	aV = m.G21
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
	ae = Fn5122(m, i, ac, ad)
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
	Fn5134(m, aj+74801, 398, aj+2003)
	a = m.M
	d = 0
	goto g
L:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto O
	}
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, W, aS)
	a = m.M
	if aT == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	X = Fn5132(m, B)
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
func Fn5429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 74926
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24961
	aJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	U = e + 7248
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto x
	}
	V = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+94797, b)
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
	Fn5134(m, az+74859, 1037, az+2003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 74926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+94797, b+32)
	a = m.M
	goto d
a:
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[65])))
	E = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[69])))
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
	aV = m.G21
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
	ag = Fn5122(m, h, ae, af)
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
	Fn5134(m, al+74859, 1038, al+2003)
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
	aC = Fn5294(m, l3, l1+l2<<2, b+80, z, b+64, l2, v, aB+74926, z)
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
	U = e + 7675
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
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Y, aS)
	a = m.M
	if aT == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn5132(m, E)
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
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 33974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+94797, b)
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
	Fn5477(m, aD+33969, 164, aD+3391)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+94797, b+32)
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
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[72])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aR != 92 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[73]))) = aa
	n = *(*int32)(unsafe.Add(a, uint32(Z+858884+aa<<2)+1628))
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
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	p = Fn5639(m, aV, aU+2981, aW, c, ai, ai, aX)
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
	aL = Fn5627(m, l3, N, b+64, b+80, l2, j, aK+33974)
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
	aG = Fn5627(m, l3, N, b+64, b+80, l2, j, aF+33974)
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
	Fn5477(m, al+33969, 164, al+3391)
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
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 14070
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	U = g + 7248
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto w
	}
	V = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+94797, b)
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
	Fn5477(m, aC+14052, 526, aC+3391)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 14070
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+94797, b+32)
	a = m.M
	goto e
a:
	W = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[80])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[81])))
	if X < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 20 {
		goto p
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[81]))) = Z
	f = *(*int32)(unsafe.Add(a, uint32(Y+858884+Z<<2)+1952))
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
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	o = Fn5639(m, aV, aU+2986, aW, c, aX, aY, aZ)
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
	aG = Fn5627(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+14070)
	a = m.M
	if aG < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto D
	}
	aH = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto E
	}
	aI = m.G11
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
E:
	O = m.G11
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
	aL = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < S {
		goto K
	}
	aM = m.G11
	*(*int32)(unsafe.Add(a, uint32(aM))) = S + 1
K:
	T = m.G11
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
	U = g + 7675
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
	Fn5477(m, aj+14052, 526, aj+3391)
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
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5726(m, aE+5804, 162, aE+3406)
	a = m.M
	j = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+94797, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = az
	goto b
w:
	aG = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[85])))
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
	aI = Fn5778(m, l3, l1+l2<<2, b+56, c, b+52, G, v, aH+5812, 1)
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
	aM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	x = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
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
	aS = m.G21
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
	d = Fn5724(m, o, ac, ab)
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
	aV = m.Env.Py_EnterRecursiveCall(m, aU+12646)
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
	aY = m.G14
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+45831)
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
	Fn5726(m, as+5804, 167, as+3406)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+94797, b)
	a = m.M
	goto a
F:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto L
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, V, aP)
	a = m.M
	if aQ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	W = Fn5735(m, x)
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
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	T = h + 7248
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 2 {
		goto v
	}
	U = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, h+94797, b)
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
	Fn6298(m, ay+74336, 1571, ay+1266)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+94797, b+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[90])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[91])))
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
	Fn6298(m, ak+74336, f, ak+1266)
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
	aB = Fn6398(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aA+74495, B)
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
	T = h + 7675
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
	ad = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[92])))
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
func Fn6546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bl = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+94797, b)
	a = m.M
a:
	aE = m.G1
	Fn6298(m, aE+77932, 1575, aE+1266)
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
	Fn6265(m, u)
	a = m.M
	Fn6265(m, v)
	a = m.M
	Fn6265(m, t)
	a = m.M
	az = m.G1
	Fn6298(m, az+77932, w, az+1266)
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
	J = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[92])))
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
	aI = Fn6398(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aH+77959, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+94797, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[95])))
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
	E = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[94])))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[94])))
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
	D = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[97])))
	aZ = m.G5
	if D == aZ {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	a1 = m.G20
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
	R = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[92])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[91])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[98])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[96])))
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
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+94797, b)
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
	Fn6298(m, ax+73711, 1597, ax+1266)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+94797, b+32)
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
	aM = m.G12
	if c == aM {
		goto l
	}
	aN = m.G11
	if c == aN {
		goto l
	}
	aO = m.G5
	if c != aO {
		goto x
	}
l:
	aP = m.G12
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
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[90])))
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
	af = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[101])))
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
	Fn6298(m, am+73711, I, am+1266)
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
	aG = Fn6398(m, l3, K, b+56, D, b+72, l2, o, aF+74495, D)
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
	aB = Fn6398(m, l3, K, b+56, A, b+72, l2, o, aA+74495, A)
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
func Fn6880(m *base.Module) int32 {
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
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	x = Fn6900(m, b+60, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))) = x
	if x == 0 {
		goto a
	}
	r = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	y = Fn6900(m, b+56, b+64, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	z = Fn6900(m, b+52, b+64, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))) = z
	if z == 0 {
		goto a
	}
	s = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	A = Fn6900(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122]))) = A
	if A == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	B = Fn6900(m, b+44, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	C = Fn6900(m, b+40, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	D = Fn6900(m, b+36, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	E = Fn6900(m, b+32, b+64, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	F = Fn6900(m, b+28, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	G = Fn6900(m, b+24, b+64, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))) = G
	if G == 0 {
		goto a
	}
	p = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	H = Fn6900(m, b+20, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	I = Fn6900(m, b+16, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	J = Fn6900(m, b+12, b+64, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	K = Fn6900(m, b+8, b+64, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	L = Fn6900(m, b+4, b+64, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166]))) = L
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
func Fn7248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7019(m, l0)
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
	Fn7208(m)
	a = m.M
	Fn7008(m, aP+31976, 345, aP+4278)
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
	a5 = m.G30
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
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am + 18600
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, am+55760, q+16)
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
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+32934)
	a = m.M
	goto b
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(q))) = Q + 85806
		aW = m.G37
		aX = *(*int32)(unsafe.Add(a, uint32(aW)))
		aY = m.Env.PyErr_Format(m, aX, Q+9457, q)
		a = m.M
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = m.G30
	if R == aZ {
		goto F
	}
	a0 = m.G31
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
	a7 = m.G25
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn7031(m, ab, a8)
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
		bk = m.G10
		bl = *(*int32)(unsafe.Add(a, uint32(bk)))
		m.Env.PyErr_SetString(m, bl, bj+55662)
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
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[168])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if ao == 0 {
		goto L
	}
	bo = m.G1
	bp = m.Env.Py_EnterRecursiveCall(m, bo+12646)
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
	bs = m.G14
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+45831)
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
	bu = m.G12
	if j == bu {
		goto t
	}
	bv = m.G11
	if j == bv {
		goto t
	}
	bw = m.G5
	if j != bw {
		goto M
	}
t:
	bx = m.G12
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
func Fn7270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[169])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 13488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 95378
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+94797, b)
	a = m.M
b:
	aD = m.G1
	Fn7008(m, aD+13456, 504, aD+4278)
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
	Fn7008(m, aA+13456, 511, aA+4278)
	a = m.M
	p = 0
	goto k
d:
	P = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[173])))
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
	a3 = m.G21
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
	l = Fn7000(m, k, ab, ac, ad)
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
	a5 = m.G21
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
	ap = Fn7000(m, n, am, an, ao)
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
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, N, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	O = Fn7015(m, z)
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
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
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
	aH = Fn7196(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aG+13488, x)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 13488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 95378
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+94797, b+32)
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
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, R, aW)
	a = m.M
	if aX == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn7015(m, A)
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
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a0 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[174])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 17320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+94797, b)
	a = m.M
b:
	aA = m.G1
	Fn7008(m, aA+17288, 685, aA+4278)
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
	Fn7008(m, ax+17288, 686, ax+4278)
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
	Fn7008(m, au+17288, 687, au+4278)
	a = m.M
	t = 0
	goto k
e:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[178])))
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
	aX = m.G21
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
	e = Fn7000(m, n, X, Y, Z)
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
	aZ = m.G21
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
	an = Fn7000(m, o, ak, al, am)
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
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, P, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	Q = Fn7015(m, y)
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
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[176])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[170])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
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
	aE = Fn7196(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aD+17320, x)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 17320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+94797, b+32)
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
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[179])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 41407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 95378
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+94797, b)
	a = m.M
a:
	V = m.G1
	Fn7375(m, V+41314, 122, V+1612)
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
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[184])))
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[186])))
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
	u = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[187])))
	D = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[188])))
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
	v = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[187])))
	E = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[188])))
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
	a5 = m.G9
	ao = Fn7372(m, a5, b+68, -2147483647)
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
	Fn7375(m, ar+41314, 136, ar+1612)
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
	Fn7375(m, X+41314, A, X+1612)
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
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	n = Fn7369(m, l+747456, 0, aL, c, aM, aN, aO)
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
	s = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
	if K < 1 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aF != 12 {
		goto q
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[181]))) = N
	k = *(*int32)(unsafe.Add(a, uint32(L+893380+N<<2)+680))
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
	aB = Fn7421(m, l3, l1+l2<<2, b+64, b+60, l2, y, aA+41407, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 41407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+94797, b+32)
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
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, aa, aS)
	a = m.M
	if aT == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	ab = Fn7377(m, C)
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
func Fn8339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+94797, b)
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
	Fn8063(m, av+47617, 461, av+1558)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47642
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+94797, b+32)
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
	A = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[191])))
	aL = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == aL {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(R)+84))
	aN = m.G20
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
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[193])))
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
	aW = m.G21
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
	j = Fn8056(m, i, aa, ab)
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
	Fn8097(m, j, ag, ag, aX)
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
	Fn8063(m, aj+47617, 464, aj+1558)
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
	aE = Fn8248(m, l3, G, b+56, b+72, l2, l, aD+47642)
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
	az = Fn8248(m, l3, G, b+56, b+72, l2, l, ay+47642)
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
	Fn8063(m, am+47617, 463, am+1558)
	a = m.M
	goto i
z:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn8070(m, C)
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
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, v, w, y, ah, ai, g, o, aj, ak, al, p, z int32
	var d, am, A, an, B, ao, q, ap, aq, ar, C, D, as, h, i, at int32
	var r, au, av, aw, E, c, F, G, ax, H, ay, I, az, aA, e, aB int32
	var s, aC, aD, aE, J, f, K, L, aF, aG, N, aH, aI, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, j, k, l, aa, ab, t, u int32
	var ac, ad, ae, n int32
	var aJ int64
	_, _ = al, ar
	x = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == x {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 47540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+94797, b)
	a = m.M
a:
	ae = m.G1
	Fn8063(m, ae+47443, 763, ae+1558)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
g:
	i = 0
	if h == i {
		j = i
		k = i
		l = i
		goto c
	}
	at = m.G1
	r = m.Env.PyObject_Str(m, h)
	a = m.M
	if r == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[196])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = m.G20
	if av == aw {
		c = r
		goto p
	}
	E = Fn8249(m, r, au)
	a = m.M
	if E == 0 {
		goto h
	}
	c = E
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ax = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[197])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if I == 0 {
		goto q
	}
	az = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	e = az
r:
	if e != 0 {
		goto s
	}
	U = 0
t:
	j = U
	k = c
	l = 0
c:
	Fn8022(m, l)
	a = m.M
	Fn8022(m, k)
	a = m.M
	Fn8022(m, j)
	a = m.M
	aa = m.G1
	Fn8063(m, aa+47443, 765, aa+1558)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		n = i
		goto b
	}
	t = ab
	u = i
u:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		n = u
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		n = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
	goto b
v:
	as = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	h = as
	goto g
w:
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[195])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto v
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	h = ao
	goto g
e:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = p
	goto d
f:
	ah = m.G1
	ai = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, v, ah+47540)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 47540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+94797, b+32)
	a = m.M
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto f
h:
	Z = 0
	j = Z
	k = Z
	l = h
	goto c
q:
	aA = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	e = aA
	goto r
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	t = d
	u = T
	goto u
s:
	aB = m.G1
	s = m.Env.PyObject_Str(m, e)
	a = m.M
	if s == 0 {
		j = 0
		k = c
		l = e
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[196])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = m.G20
	if aD == aE {
		f = s
		goto l
	}
	J = Fn8249(m, s, aC)
	a = m.M
	if J != 0 {
		f = J
		goto l
	}
	j = 0
	k = c
	l = e
	goto c
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = 25
	Q = 31
	R = 2
	S = 7
	T = Fn8292(m, b+64, 3, aH+aI+1, O<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(O)>>(uint(R)%32))&S|(N<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(N)>>(uint(R)%32))&S))
	a = m.M
	if T != 0 {
		goto z
	}
	U = f
	goto t
}
func Fn8430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	a4 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 8068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+94797, b)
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
	Fn8063(m, as+8050, 1241, as+1558)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 8068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+94797, b+32)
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
	P = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[201])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[202])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	if S == 0 {
		goto y
	}
	aN = m.G1
	aO = m.Env.Py_EnterRecursiveCall(m, aN+12646)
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
	aR = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+45831)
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
	Fn8063(m, aj+8050, 1252, aj+1558)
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
	aB = Fn8248(m, l3, E, b+64, b+56, l2, k, aA+8068)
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
	aw = Fn8248(m, l3, E, b+64, b+56, l2, k, av+8068)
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
	aT = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[203])))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[204])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[205])))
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
func Fn8446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ax, b, ay, A, B, E, az, aA, l, u, aB, aC, aD, v, F int32
	var e, aE, G, aF, H, aG, w, aH, aI, aJ, I, J, aK, j, K, C int32
	var aL, L, aM, N, aN, aO, n, O, p, P, Q, R, S, aP, T, x int32
	var aQ, aR, aS, U, d, V, W, aT, X, aU, Y, aV, aW, c, q, r int32
	var Z, aX, aa, ab, ac, y, aY, aZ, ad, a0, a1, a2, a3, o, a4, a5 int32
	var k, ae, af, ag, ah, a6, a7, ai, a8, a9, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, f, g, h, i, at, s, z, au, av, aw, t int32
	var ba int64
	_, _ = aD, aJ
	D = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	ay = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == D {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 95378
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, w+94797, b)
	a = m.M
b:
	aw = m.G1
	Fn8063(m, aw+77077, 1427, aw+1558)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
i:
	K = 1428
	if j != 0 {
		goto t
	}
	C = 0
	f = C
	g = C
	h = C
	i = K
a:
	Fn8022(m, h)
	a = m.M
	Fn8022(m, g)
	a = m.M
	Fn8022(m, f)
	a = m.M
	at = m.G1
	Fn8063(m, at+77077, i, at+1558)
	a = m.M
	s = 0
u:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		t = s
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		t = s
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = s
	goto c
v:
	aK = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	j = aK
	goto i
w:
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
d:
	aE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[206])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if H == 0 {
		goto v
	}
	aG = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	j = aG
	goto i
g:
	if l2 != 1 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = v
	goto d
h:
	az = m.G1
	aA = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, A, az+77101)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA < 0 {
		goto w
	}
	if l2 != 0 {
		e = l
		goto d
	}
	if l != 0 {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, u+94797, b+32)
	a = m.M
	goto b
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto h
t:
	aL = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[207])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if N == 0 {
		goto z
	}
	aN = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	n = aN
A:
	if n != 0 {
		goto B
	}
	O = 0
	f = O
	g = O
	h = j
	i = K
	goto a
z:
	aO = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	n = aO
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	p = Fn8056(m, j, b+68, -2147483647)
	a = m.M
	if p == 0 {
		f = 0
		g = n
		h = j
		i = 1428
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aP = m.G1
	T = 0
	x = m.Env.PyObject_Str(m, p)
	a = m.M
	if x == T {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[196])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS = m.G20
	if aR == aS {
		d = x
		goto C
	}
	U = Fn8249(m, x, aQ)
	a = m.M
	if U == 0 {
		goto l
	}
	d = U
C:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[208])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Y == 0 {
		goto D
	}
	aV = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	c = aV
E:
	q = 1429
	r = 0
	if c != 0 {
		goto F
	}
	f = 0
	g = d
	h = r
	i = q
	goto a
l:
	f = p
	g = 0
	h = T
	i = 1428
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	c = aW
	goto E
F:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aX&1 == 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		o = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
	o = c
e:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[209])))
	k = m.Env.PyObject_Format(m, o, a5)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if k == 0 {
		f = c
		g = d
		h = r
		i = q
		goto a
	}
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
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ak = 25
	al = 31
	am = 2
	an = 7
	ao = Fn8292(m, b+64, 3, a8+a9+1, aj<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(aj)>>(uint(am)%32))&an|(ai<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(ai)>>(uint(am)%32))&an))
	a = m.M
	if ao != 0 {
		goto H
	}
	f = 0
	g = d
	h = k
	i = 1428
	goto a
G:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if ab == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	if ac == 0 {
		goto f
	}
	y = m.T0[ac].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if y == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = m.G34
	if aY == aZ {
		o = y
		goto e
	}
	ad = Fn8374(m, y)
	a = m.M
	if ad != 0 {
		o = ad
		goto e
	}
	f = c
	g = d
	h = r
	i = q
	goto a
f:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 != 0 {
		f = c
		g = d
		h = r
		i = q
		goto a
	}
	a1 = m.G1
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+64035)
	a = m.M
	f = c
	g = d
	h = r
	i = q
	goto a
H:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	s = ao
	goto u
}
func Fn8602(m *base.Module) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	r = Fn8628(m, b+44, b+48, O, P, Q, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221]))) = r
	if r == 0 {
		goto a
	}
	l = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[223])))
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[224])))
	s = Fn8628(m, b+40, b+48, U, V, W, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	t = Fn8628(m, b+36, b+48, ad, ae, af, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	bv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	u = Fn8628(m, b+32, b+48, av, aw, ax, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247]))) = u
	if u == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bw
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	v = Fn8628(m, b+28, b+48, aN, aO, aP, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	bz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bz
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	w = Fn8628(m, b+24, b+48, a1, a2, a3, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	bA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	x = Fn8628(m, b+20, b+48, ba, bb, bc, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	y = Fn8628(m, b+16, b+48, bk, bl, bm, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bB = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	z = Fn8628(m, b+12, b+48, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287]))) = z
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
func Fn8716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[290])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5329
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	aP = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	al = g + 7248
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 3 {
		goto z
	}
	am = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, g+94797, b)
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
	Fn8610(m, aH+5316, 221, aH+2627)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5329
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+94797, b+32)
	a = m.M
	goto d
a:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = Fn8717(m, aT, aU, aV, d, c)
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
	aL = Fn8688(m, l3, l1+l2<<2, b+64, b+96, l2, E, aK+5329)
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
	al = g + 7675
	goto y
z:
	am = 3
	goto A
}
func Fn9535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a9 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[291])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 45823
	aQ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	if -1 < l2 {
		goto y
	}
	N = h + 7675
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if -1 < l2 {
		goto A
	}
	O = h + 24961
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, h+94797, b)
	a = m.M
b:
	aL = m.G1
	Fn9497(m, aL+45752, 21, aL+4169)
	a = m.M
	t = 0
c:
	m.G0 = b + 32
	return t
l:
	T = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[292])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[293])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[292])))
	D = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[294])))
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
	a5 = m.G21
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
	f = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[295])))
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
	a8 = m.G21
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
	au = Fn9492(m, p, as, at)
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
	Fn9497(m, aI+45752, 32, aI+4169)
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
	aP = Fn9536(m, l3, l1+l2<<2, b+24, b+20, l2, w, aO+45823)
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
	N = h + 7248
	goto z
A:
	O = h + 95378
	goto B
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto O
	}
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, V, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	W = Fn9494(m, C)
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
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, Z, a2)
	a = m.M
	if a3 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn9494(m, D)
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
func Fn9545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[291])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52240
	aM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if -1 < l2 {
		goto y
	}
	N = k + 7675
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if -1 < l2 {
		goto A
	}
	O = k + 24961
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, k+94797, b)
	a = m.M
b:
	aH = m.G1
	Fn9497(m, aH+52218, 94, aH+4169)
	a = m.M
	s = 0
c:
	m.G0 = b + 48
	return s
k:
	S = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[292])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[296])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[292])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[297])))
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
	a1 = m.G21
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
	af = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[295])))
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
	Fn9497(m, as+52218, 95, as+4169)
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
	aL = Fn9536(m, l3, l1+l2<<2, b+32, b+28, l2, x, aK+52240)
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
	N = k + 7248
	goto z
A:
	O = k + 95378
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
	Fn9497(m, aD+52218, 98, aD+4169)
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
	Fn9497(m, aB+52218, 95, aB+4169)
	a = m.M
	d = 0
	goto a
t:
	aa = m.G1
	Fn9497(m, aa+52218, 95, aa+4169)
	a = m.M
	d = 0
	goto a
C:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto R
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	V = Fn9494(m, E)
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
	aX = m.G15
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
	Z = Fn9494(m, F)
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
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[295])))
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
func Fn9679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[299])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49760
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ag = h + 7248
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
	ai = h + 24961
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, h+94797, b)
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
	Fn9582(m, al+49726, 22, al+3834)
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
	Fn9582(m, aG+49726, f, aG+3834)
	a = m.M
	e = 0
	goto b
o:
	bb = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = m.G1
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, bc+58379, b+32)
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
	a4 = Fn9682(m, a3)
	a = m.M
	P = a4
	goto r
I:
	a1 = m.G33
	if af != a1 {
		goto s
	}
	a2 = Fn9681(m, c, d)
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
	aU = m.G34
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
	aO = Fn9680(m, l3, l1+l2<<2, b+72, b+88, l2, C, aN+49760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 49760
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 95378
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+94797, b+48)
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
	ag = h + 7675
	goto z
A:
	ah = 1
	goto B
C:
	ai = h + 95378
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[300])))
	x = m.Env.PyNumber_Add(m, i, ba)
	a = m.M
	if x != 0 {
		goto E
	}
	y = 26
	z = i
	goto p
}
func Fn9689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aF, b, I, y, z, J, A, K, B, L, aG, aH, N, aI, O int32
	var aJ, P, j, aK, C, aL, k, Q, D, E, R, F, S, aM, T, aN int32
	var U, g, aO, V, W, aP, aQ, aR, f, X, l, G, H, Y, aS, Z int32
	var aa, d, aT, aU, ab, ac, ad, ae, c, af, ag, ah, aV, n, aW, aX int32
	var ai, aY, o, aj, ak, h, al, am, an, ao, ap, aq, e, p, ar, as int32
	var q, at, au, r, av, aw, ax, s, aZ, a0, a1, t, ay, az, u, aA int32
	var aB, v, aC, aD, aE, i int32
	var a2, a3, w int64
	_, _, _, _ = aO, aR, aT, a1
	x = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 22839
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 7248
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+94797, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aE = m.G1
	Fn9582(m, aE+22805, 51, aE+3834)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 22839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+94797, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[303])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[304])))
	if Y < 1 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aS != 36 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[304]))) = aa
	d = *(*int32)(unsafe.Add(a, uint32(Z+919188+aa<<2)+872))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	aT = m.Env.PyObject_Init(m, d, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
B:
	aV = m.G2
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308])))
	o = Fn9691(m, aW, aV+5264, aX, c, ai, ai, aY)
	a = m.M
	if o == 0 {
		h = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = o
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = o
		goto q
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		i = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		i = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = e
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
	aG = m.G1
	aH = Fn9680(m, l3, l1+l2<<2, b+64, b+80, l2, y, aG+22839)
	a = m.M
	if aH < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		j = N
		goto D
	}
	aI = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto E
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	j = P
D:
	if 1 < uint32(l2) {
		f = j
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		f = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aL == 0 {
		ax = C
		goto o
	}
	f = j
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
		f = D
		goto a
	}
	aM = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto K
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	f = U
	goto a
C:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	D = k
	goto r
u:
	V = g + 7675
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto d
h:
	al = m.G1
	Fn9582(m, al+22805, 51, al+3834)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		e = 0
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto d
	}
	ap = h
	aq = ao
	goto q
p:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		h = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	h = ae
	goto h
}
func Fn11162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, B, C, F, av, aw, f, q, ax, ay, az, r, G int32
	var g, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, d, j, L int32
	var t, N, aH, O, P, h, aI, aJ, Q, R, S, T, e, U, k, u int32
	var v, w, x, aK, c, aL, V, y, W, X, Y, Z, aa, ab, ac, ad int32
	var aM, aN, D, aO, aP, aQ, l, ae, af, ag, aR, aS, aT, i, ah, ai int32
	var aU, aV, aj, ak, al, n, o, am, an, z, A, ao, ap, aq, p int32
	var aW, ar, as int64
	_, _, _, _ = az, aF, aI, aS
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	au = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == E {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 38949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+94797, b)
	a = m.M
a:
	aq = m.G1
	Fn11033(m, aq+38913, 372, aq+2830)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if d == j {
		n = j
		o = j
		goto c
	}
	L = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[311])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[312])))
	if N < 1 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aH != 20 {
		goto j
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[312]))) = P
	h = *(*int32)(unsafe.Add(a, uint32(O+930676+P<<2)+1668))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(h))) = ar
	aI = m.Env.PyObject_Init(m, h, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
v:
	k = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	v = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	w = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[315])))
	x = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[317])))
	c = m.Env.X_PyObject_GC_New(m, aK)
	a = m.M
	if c == 0 {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aL = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL + 6080
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
w:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(y)
	as = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	if v == y {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	if w == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	if u == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	if x == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aN)
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	if aM == D {
		goto x
	}
	aO = m.G1
	aP = m.G24
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+49784)
	a = m.M
	n = D
	o = c
c:
	Fn11010(m, n)
	a = m.M
	Fn11010(m, o)
	a = m.M
	am = m.G1
	Fn11033(m, am+38913, 379, am+2830)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		p = j
		goto b
	}
	z = an
	A = j
y:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		p = A
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		p = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = A
	goto b
z:
	aG = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	d = aG
	goto i
A:
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[310])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto z
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	d = aC
	goto i
g:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	g = r
	goto e
h:
	av = m.G1
	aw = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, B, av+38949)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw < 0 {
		goto A
	}
	if l2 != 0 {
		g = f
		goto e
	}
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 38949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+94797, b+32)
	a = m.M
	goto a
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto h
f:
	n = d
	o = 0
	goto c
x:
	aR = m.G5
	aS = Fn11051(m, c, aR, b+64)
	a = m.M
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aT)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i != 0 {
		goto D
	}
	n = 0
	o = c
	goto c
d:
	ae = m.G1
	Fn11033(m, ae+30357, 379, ae+2830)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+152))
	Q = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if Q != 0 {
		e = Q
		goto u
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		l = R
		goto d
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	l = T
	goto d
D:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[318])))
	aj = m.Env.PyUnicode_Join(m, aV, i)
	a = m.M
	if aj == 0 {
		n = i
		o = 0
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	z = g
	A = aj
	goto y
}
func Fn11190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, D, E, g, aI, x, y, F, G, H, aJ, aK, I, J int32
	var K, L, N, O, P, Q, R, o, S, T, z, U, p, aL, aM, aN int32
	var V, aO, A, aP, i, W, X, aQ, aR, aS, Y, d, aT, Z, aU, aa int32
	var aV, aW, f, q, ab, aX, aY, j, k, ac, ad, B, C, ae, af, e int32
	var c, r, s, aZ, ag, a0, h, ah, t, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, l, u, aA, aB, aC int32
	var aD, v, a1, a2, a3, aE, aF, aG, n int32
	var a4 int64
	_, _ = aN, a3
	w = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	D = 1
	if D < l2 {
		goto s
	}
	E = D
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	if g == 0 {
		n = w
		goto c
	}
	aI = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	if l2 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
u:
	G = 1
	if l2 < G {
		goto w
	}
	H = G
x:
	aJ = m.G1
	aK = Fn11118(m, l3, l1+l2<<2, b+64, b+60, H, x, aJ+76683)
	a = m.M
	if aK < 0 {
		goto y
	}
	if 0 < l2 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = (1 - l2) & 7
	if J == 0 {
		P = l2
		goto z
	}
	K = l2
	L = J
A:
	if I == 0 {
		goto j
	}
	N = K + 1
	O = L + -1
	if O != 0 {
		K = N
		L = O
		goto A
	}
	P = N
z:
	if uint32(l2+6) < 7 {
		goto d
	}
	Q = P + -1
B:
	if I == 0 {
		goto j
	}
	R = Q + 8
	if R != 0 {
		Q = R
		goto B
	}
d:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[319])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[320])))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aO, A, aP)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
k:
	aT = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[321])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if aa == 0 {
		goto D
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = aV
E:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < q {
		goto l
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G21
	if aX == aY {
		goto G
	}
	e = f
	c = 0
	r = -2147483647
	s = b + 68
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	ag = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[323])))
	if h == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
I:
	t = m.Env.PyObject_Vectorcall(m, e, s, r, h)
	a = m.M
	if c == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if t == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto p
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		n = l
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = l
c:
	m.G0 = b + 80
	return n
s:
	E = l2
	goto t
b:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aG = m.G1
	Fn11033(m, aG+76604, 510, aG+2830)
	a = m.M
	n = w
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 76683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 95378
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+94797, b+32)
	a = m.M
	goto b
i:
	if l2 < 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto d
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
w:
	H = l2
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+94797, b)
	a = m.M
	goto b
a:
	az = m.G1
	Fn11033(m, az+76604, 511, az+2830)
	a = m.M
	l = 0
	goto p
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto L
	}
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, X, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Y = Fn11036(m, A)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto k
D:
	aW = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = aW
	goto E
r:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
F:
	if 1073741823 < q {
		goto a
	}
	ax = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	ay = d
	goto r
G:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
N:
	B = 2
	C = b + 64
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	r = B
	s = C
	goto e
H:
	if c == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw == 0 {
		ay = e
		goto r
	}
	goto a
	goto a
}
func Fn11191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, D, E, g, aI, x, y, F, G, H, aJ, aK, I, J int32
	var K, L, N, O, P, Q, R, o, S, T, z, U, p, aL, aM, aN int32
	var V, aO, A, aP, i, W, X, aQ, aR, aS, Y, d, aT, Z, aU, aa int32
	var aV, aW, f, q, ab, aX, aY, j, k, ac, ad, B, C, ae, af, e int32
	var c, r, s, aZ, ag, a0, h, ah, t, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, l, u, aA, aB, aC int32
	var aD, v, a1, a2, a3, aE, aF, aG, n int32
	var a4 int64
	_, _ = aN, a3
	w = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	D = 1
	if D < l2 {
		goto s
	}
	E = D
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	if g == 0 {
		n = w
		goto c
	}
	aI = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	if l2 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
u:
	G = 1
	if l2 < G {
		goto w
	}
	H = G
x:
	aJ = m.G1
	aK = Fn11118(m, l3, l1+l2<<2, b+64, b+60, H, x, aJ+76819)
	a = m.M
	if aK < 0 {
		goto y
	}
	if 0 < l2 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = (1 - l2) & 7
	if J == 0 {
		P = l2
		goto z
	}
	K = l2
	L = J
A:
	if I == 0 {
		goto j
	}
	N = K + 1
	O = L + -1
	if O != 0 {
		K = N
		L = O
		goto A
	}
	P = N
z:
	if uint32(l2+6) < 7 {
		goto d
	}
	Q = P + -1
B:
	if I == 0 {
		goto j
	}
	R = Q + 8
	if R != 0 {
		Q = R
		goto B
	}
d:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[319])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[320])))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aO, A, aP)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
k:
	aT = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[321])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if aa == 0 {
		goto D
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = aV
E:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < q {
		goto l
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G21
	if aX == aY {
		goto G
	}
	e = f
	c = 0
	r = -2147483647
	s = b + 68
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	ag = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[323])))
	if h == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
I:
	t = m.Env.PyObject_Vectorcall(m, e, s, r, h)
	a = m.M
	if c == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if t == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto p
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		n = l
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = l
c:
	m.G0 = b + 80
	return n
s:
	E = l2
	goto t
b:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aG = m.G1
	Fn11033(m, aG+76782, 513, aG+2830)
	a = m.M
	n = w
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 76819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 95378
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+94797, b+32)
	a = m.M
	goto b
i:
	if l2 < 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto d
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
w:
	H = l2
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+94797, b)
	a = m.M
	goto b
a:
	az = m.G1
	Fn11033(m, az+76782, 514, az+2830)
	a = m.M
	l = 0
	goto p
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto L
	}
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, X, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Y = Fn11036(m, A)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto k
D:
	aW = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = aW
	goto E
r:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
F:
	if 1073741823 < q {
		goto a
	}
	ax = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	ay = d
	goto r
G:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
N:
	B = 2
	C = b + 64
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	r = B
	s = C
	goto e
H:
	if c == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw == 0 {
		ay = e
		goto r
	}
	goto a
	goto a
}
func Fn12002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	ba = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[326])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+94797, b)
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
	Fn11778(m, aB+13391, 357, aB+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 13400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24961
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+94797, b+32)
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[327])))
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
	i = Fn11929(m, c, aQ, 1)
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
	Fn11753(m, u)
	a = m.M
	al = m.G1
	Fn11778(m, al+13391, v, al+2537)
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
	aK = Fn11892(m, l3, R, b+56, H, b+72, l2, o, aJ+13400, H)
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
	aF = Fn11892(m, l3, R, b+56, E, b+72, l2, o, aE+13400, E)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[328])))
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
	N = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[329])))
	aZ = m.G5
	if N == aZ {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+84))
	a1 = m.G20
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
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	j = Fn11805(m, a5, b+60, -2147483647, s)
	a = m.M
	if j == s {
		t = s
		goto k
	}
	k = 0
	Fn11813(m, j, k, k)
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
