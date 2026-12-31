//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p120"
	"unsafe"
)

func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aS, b, aT, F, G, S, H, aU, aV, l, B, aW, aX, aY, C int32
	var T, h, U, aZ, I, a0, v, V, D, a1, a2, a3, W, X, Y, a4 int32
	var a5, a6, Z, e, aa, ab, ac, ad, a7, a8, a9, ba, c, ae, af, ag int32
	var bb, J, bc, w, ah, ai, bd, be, bf, aj, n, x, o, ak, al, am int32
	var an, bg, K, bh, y, ao, ap, bi, bj, bk, aq, d, ar, bl, L, bm int32
	var z, as, at, bn, bo, bp, au, av, f, aw, ax, ay, az, bq, br, bs int32
	var bt, g, aA, aB, aC, aD, aE, aF, bu, bv, bw, bx, u, aG, aH, aI int32
	var aJ, N, O, aK, aL, P, p, i, q, r, s, aM, Q, j, k, aN int32
	var aO, t, E, aP, aQ, aR, A int32
	var by int64
	_, _ = aY, a3
	R = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aT = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == R {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 46177
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107423
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, D+106803, b)
	a = m.M
b:
	aR = m.G1
	Fn277(m, aR+46173, 215, aR+2009)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		A = t
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		A = t
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		A = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	A = t
	goto d
c:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		t = j
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		t = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = j
	goto e
a:
	Fn236(m, q)
	a = m.M
	Fn236(m, p)
	a = m.M
	Fn236(m, r)
	a = m.M
	aM = m.G1
	Fn277(m, aM+46173, s, aM+2009)
	a = m.M
	Q = 0
	if i == Q {
		t = Q
		goto e
	}
	j = Q
	k = i
	goto c
k:
	P = 0
	p = P
	i = P
	q = aK
	r = P
	s = aL
	goto a
l:
	aK = 0
	aL = 216
	goto k
f:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if ac == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto m
	}
	a7 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	c = a7
n:
	if c != 0 {
		goto D
	}
	aK = e
	aL = 216
	goto k
E:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto F
	}
	a4 = m.G20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, Y, a5)
	a = m.M
	if a6 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	Z = Fn278(m, I)
	a = m.M
	if Z == 0 {
		goto l
	}
	e = Z
	goto f
G:
	if l == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	I = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, I, a0)
	a = m.M
	if v == 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		e = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = V + 1
	e = v
	goto f
i:
	if l2 != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	h = C
	goto g
j:
	H = 0
	aU = m.G1
	aV = Fn411(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aU+46177, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV < H {
		goto G
	}
	if l2 != 0 {
		h = l
		goto g
	}
	if l != 0 {
		h = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 46177
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107423
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, B+106803, b+32)
	a = m.M
	goto b
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
m:
	if ab == 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if a8 != 0 {
		a9 = Fn430(m, e, h)
		a = m.M
		c = a9
		goto n
	}
J:
	ba = Fn431(m, e, h)
	a = m.M
	c = ba
	goto n
D:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ag = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bb, J, bc)
	a = m.M
	if w == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		n = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
	n = w
p:
	x = 0
	o = 217
	ak = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if x <= ak {
		goto L
	}
	p = 0
	i = c
	q = n
	r = x
	s = o
	goto a
h:
	O = 0
	p = O
	i = c
	q = O
	r = O
	s = N
	goto a
q:
	N = 217
	goto h
K:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto M
	}
	bd = m.G20
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ai, be)
	a = m.M
	if bf == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aj = Fn278(m, J)
	a = m.M
	if aj == 0 {
		goto q
	}
	n = aj
	goto p
L:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if ak != 1 {
		goto N
	}
	an = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if y == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		d = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
	d = y
s:
	ar = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bl, L, bm)
	a = m.M
	if z == 0 {
		goto P
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		f = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
	f = z
t:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if ay == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto u
	}
	bq = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	g = bq
v:
	if g == 0 {
		p = f
		i = c
		q = d
		r = x
		s = o
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	if aE == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF == 0 {
		goto x
	}
	bu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	u = bu
y:
	if u != 0 {
		goto Q
	}
	p = 0
	i = c
	q = d
	r = g
	s = o
	goto a
N:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		j = h
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
	j = h
	k = c
	goto c
O:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto R
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ap, bj)
	a = m.M
	if bk == 0 {
		N = o
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aq = Fn278(m, K)
	a = m.M
	if aq == 0 {
		N = o
		goto h
	}
	d = aq
	goto s
P:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto z
	}
	bn = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, at, bo)
	a = m.M
	if bp != 0 {
		goto S
	}
	p = 0
	i = c
	q = d
	r = x
	s = o
	goto a
z:
	au = Fn278(m, L)
	a = m.M
	if au != 0 {
		f = au
		goto t
	}
	p = 0
	i = c
	q = d
	r = x
	s = o
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
u:
	if ax == 0 {
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if br != 0 {
		bs = Fn430(m, f, c)
		a = m.M
		g = bs
		goto v
	}
T:
	bt = Fn431(m, f, c)
	a = m.M
	g = bt
	goto v
x:
	if aD == 0 {
		goto U
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bv != 0 {
		bw = Fn430(m, d, g)
		a = m.M
		u = bw
		goto y
	}
U:
	bx = Fn431(m, d, g)
	a = m.M
	u = bx
	goto y
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		j = u
		k = c
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		j = u
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = u
	k = c
	goto c
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, r, K, B, L, C, N, aE, aF, D, O, E, P int32
	var s, aG, aH, aI, aJ, aK, Q, F, G, R, aL, S, T, H, i, j int32
	var aM, aN, aO, aP, U, aQ, V, c, d, aR, W, aS, aT, g, X, Y int32
	var Z, aU, aV, aa, aW, aX, aY, t, aZ, k, a0, ab, ac, a1, l, ad int32
	var a2, a3, e, ae, af, ag, a4, a5, ah, a6, a7, a8, a9, ba, ai, aj int32
	var ak, al, am, an, ao, bb, bc, bd, be, u, n, o, ap, aq, f, ar int32
	var I, as, v, w, at, au, h, x, av, aw, p, y, bf, bg, bh, z int32
	var ax, ay, A, az, aA, aB, q int32
	var bi int64
	_, _, _ = aI, a9, bh
	aC = m.G0
	b = aC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 95478
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 29060
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+106803, b+16)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aB = m.G1
	Fn619(m, aB+95447, 77, aB+2155)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 95478
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 29060
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, y+106803, b+48)
	a = m.M
	goto d
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
g:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto A
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	g = aS
B:
	if g != 0 {
		goto C
	}
	f = 78
a:
	ar = m.G1
	Fn619(m, ar+95447, f, ar+2155)
	a = m.M
	I = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as == I {
		h = I
		goto i
	}
	v = as
	w = I
D:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		h = w
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		h = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		q = h
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		q = h
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		q = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto f
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 88 + l2<<2
	R = Q
F:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == 0 {
		p = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto F
	}
	H = S
E:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = H
	j = b + 88 + H<<2
G:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if aM == 0 {
		p = i
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aN != 0 {
		goto H
	}
	p = i + 1
	goto b
v:
	aJ = m.G1
	aK = Fn705(m, l3, K, b+72, b+88, l2, r, aJ+95478)
	a = m.M
	if aK < 0 {
		goto d
	}
	goto l
j:
	if l2 != 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	goto g
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	aE = m.G1
	aF = Fn705(m, l3, K, b+72, b+88, l2, r, aE+95478)
	a = m.M
	if aF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	goto k
H:
	aO = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aP == 0 {
		goto z
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto G
	}
	goto g
A:
	aT = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	g = aT
	goto B
C:
	X = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if 0 <= X {
		goto M
	}
	n = 78
	o = g
m:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		f = n
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
	goto a
M:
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
	if X != 1 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if aV&1 == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aW * (1 - aa&3)
o:
	if t != -1 {
		goto p
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto p
	}
	f = 79
	goto a
q:
	n = 81
	o = e
	goto m
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+52))
	an = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if an == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto r
	}
	bb = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	u = bb
s:
	if u != 0 {
		v = d
		w = u
		goto D
	}
	f = 82
	goto a
t:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto c
N:
	a1 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	e = m.Env.PyObject_VectorcallMethod(m, a3, b+72, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if e != 0 {
		goto R
	}
	f = 81
	goto a
O:
	aY = Fn712(m, c)
	a = m.M
	t = aY
	goto o
P:
	aX = m.Env.PyLong_AsLong(m, c)
	a = m.M
	t = aX
	goto o
p:
	k = m.Env.PyUnicode_FromOrdinal(m, t)
	a = m.M
	if k == 0 {
		f = 79
		goto a
	}
	a0 = m.Env.PyObject_SetItem(m, d, c, k)
	a = m.M
	if !(0 <= a0) {
		n = 79
		o = k
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac == 0 {
		ak = k
		goto t
	}
	goto c
R:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G33
	if ag == a4 {
		goto S
	}
	a5 = m.G5
	if e != a5 {
		ah = m.G1
		a6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ah + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
		a7 = m.G16
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		a9 = m.Env.PyErr_Format(m, a8, ah+28825, b)
		a = m.M
		goto q
	}
S:
	ba = m.Env.PyObject_SetItem(m, d, c, e)
	a = m.M
	if ba < 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto c
	}
	ak = e
	goto t
r:
	if am == 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bc != 0 {
		bd = Fn713(m, d, c)
		a = m.M
		u = bd
		goto s
	}
T:
	be = Fn714(m, d, c)
	a = m.M
	u = be
	goto s
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aT, b, d, F, G, g, H, I, aU, B, C, J, K, L, aV int32
	var aW, h, N, O, P, Q, R, S, T, U, V, W, u, X, v, aX int32
	var aY, aZ, i, n, a0, a1, a2, Y, Z, aa, w, D, a3, a4, a5, ab int32
	var ac, a6, a7, j, ad, ae, r, a8, af, a9, ag, ba, bb, c, ah, ai int32
	var e, bc, aj, bd, be, ak, bf, bg, bh, bi, al, x, am, an, ao, ap int32
	var aq, ar, y, as, k, bj, at, bk, au, bl, bm, av, z, aw, ax, ay int32
	var az, aA, o, aB, aC, aD, aE, f, aF, E, aG, s, t, aH, aI, q int32
	var aJ, aK, aL, aM, aN, A, bn, bo, bp, aO, aP, aQ, aR, aS, p int32
	var bq int64
	_, _ = aZ, bp
	l = 0
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == l {
		p = l
		goto c
	}
	F = 1
	if F < l2 {
		goto w
	}
	G = F
x:
	g = m.Env.PyTuple_FromArray(m, l1+4, G+-1)
	a = m.M
	if g != 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		p = l
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		aN = l
		goto g
	}
	p = l
c:
	m.G0 = b + 80
	return p
b:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aS = m.G1
	Fn780(m, aS+83330, 138, aS+2244)
	a = m.M
	p = l
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107423
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+106803, b+32)
	a = m.M
	goto b
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = aN
	goto c
y:
	aU = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto k
	}
	if l2 == 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
z:
	K = 1
	if l2 < K {
		goto B
	}
	L = K
C:
	aV = m.G1
	aW = Fn927(m, l3, l1+l2<<2, b+64, d, b+60, L, B, aV+87280, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < 0 {
		goto D
	}
	if 0 < l2 {
		i = h
		goto e
	}
	N = (1 - l2) & 7
	if N == 0 {
		S = l2
		goto E
	}
	O = l2
	P = N
F:
	if h == 0 {
		goto j
	}
	Q = O + 1
	R = P + -1
	if R != 0 {
		O = Q
		P = R
		goto F
	}
	S = Q
E:
	if uint32(l2+6) < 7 {
		i = h
		goto e
	}
	T = S + -1
G:
	if h == 0 {
		goto j
	}
	U = T + 8
	if U != 0 {
		T = U
		goto G
	}
	i = h
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto H
	}
	a0 = m.G1
	a1 = m.G6
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.Env.PyErr_SetString(m, a2, a0+53166)
	a = m.M
	f = 139
a:
	aF = m.G1
	Fn780(m, aF+83330, f, aF+2244)
	a = m.M
	E = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == E {
		q = E
		goto f
	}
	s = aG
	t = E
l:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		q = t
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		q = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	q = t
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		p = q
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		p = q
		goto c
	}
	aN = q
	goto g
w:
	G = l2
	goto x
k:
	if l2 < 1 {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	i = u
	goto e
B:
	L = l2
	goto C
D:
	if h == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107423
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+106803, b)
	a = m.M
	goto b
H:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11])))
	D = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	if D != a3 {
		goto L
	}
	ab = 24
M:
	ac = *(*int32)(unsafe.Add(a, uint32(w+ab)))
	if ac == 0 {
		goto n
	}
	a6 = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, Z, -2147483646, 0)
	a = m.M
	j = a6
N:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	r = 139
	if j == 0 {
		f = r
		goto a
	}
	a8 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[13])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ag == 0 {
		goto O
	}
	ba = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, j, af)
	a = m.M
	c = ba
P:
	if c == 0 {
		o = j
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	if aj == 0 {
		goto R
	}
	bd = m.G1
	be = m.Env.Py_EnterRecursiveCall(m, bd+14034)
	a = m.M
	if be != 0 {
		o = e
		goto d
	}
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, g, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ak != 0 {
		x = ak
		goto q
	}
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf != 0 {
		o = e
		goto d
	}
	bg = m.G1
	bh = m.G24
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+53319)
	a = m.M
	o = e
d:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if c == 0 {
		f = r
		goto a
	}
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		f = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = r
	goto a
n:
	a7 = m.Env.PyObject_VectorcallDict(m, w, Z, int32(-2147483646), int32(0))
	a = m.M
	j = a7
	goto N
L:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if a4&8 == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ab = a5
	goto M
O:
	bb = m.Env.PyObject_GetAttr(m, j, af)
	a = m.M
	c = bb
	goto P
q:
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
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	y = 140
	as = 0
	k = m.Env.PyList_New(m, as)
	a = m.M
	if k == as {
		f = y
		goto a
	}
	bj = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[14])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if au == 0 {
		goto S
	}
	bl = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, i, at, k)
	a = m.M
	av = bl
T:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if av < 0 {
		goto U
	}
	if 1073741823 < z {
		goto v
	}
	aw = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		s = i
		t = ax
		goto l
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	s = i
	t = az
	goto l
R:
	al = m.Env.PyObject_Call(m, c, g, e)
	a = m.M
	if al == 0 {
		o = e
		goto d
	}
	x = al
	goto q
S:
	bm = m.Env.PyObject_SetAttr(m, i, at, k)
	a = m.M
	av = bm
	goto T
U:
	if 1073741823 < z {
		f = y
		goto a
	}
	aA = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = y
	goto a
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aI, b, aJ, C, D, R, E, aK, aL, r, v, aM, aN, aO, w int32
	var S, l, F, e, T, aP, aQ, U, x, aR, aS, aT, V, W, X, Y int32
	var y, aU, Z, G, d, z, h, f, aV, aW, aa, aX, H, ab, I, ac int32
	var J, ad, K, ae, af, aY, aZ, a0, ag, ah, ai, aj, L, A, c, ak int32
	var al, a1, am, a2, an, a3, a4, g, a5, s, a6, a7, N, a8, a9, ba int32
	var i, bb, bc, bd, be, bf, O, ao, ap, bg, t, aq, ar, bh, as, bi int32
	var at, bj, bk, n, bl, P, bm, bn, au, av, o, p, aw, ax, j, k int32
	var ay, az, aA, aB, aC, aD, aE, q, B, aF, aG, aH, u int32
	var bo int64
	_, _ = aO, aT
	Q = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	aJ = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == Q {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 16720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107423
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+106803, b)
	a = m.M
a:
	aH = m.G1
	Fn780(m, aH+16538, 210, aH+2244)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = q
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		u = q
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = q
	goto f
d:
	aE = m.G1
	Fn780(m, aE+16538, 212, aE+2244)
	a = m.M
	q = F
	goto c
b:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if k == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
k:
	h = G
	f = 0
l:
	if z != 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aV != aW {
		goto C
	}
	if aa <= h {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aX+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab < 1073741824 {
		J = H
		ad = ab
		goto r
	}
	K = H
s:
	A = h + 1
	c = K
D:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a1 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if an == 0 {
		goto E
	}
	a3 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a3
F:
	if g != 0 {
		goto G
	}
	o = c
	p = 0
e:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		j = p
		k = d
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		j = p
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	k = d
	goto b
H:
	Y = 0
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto I
	}
	j = Y
	k = 0
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	X = 0
	G = X
	d = l
	z = X
	goto k
K:
	if r == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	F = 0
	e = m.Env.PyList_New(m, F)
	a = m.M
	if e == F {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = m.G11
	if T == aP {
		goto L
	}
	aQ = m.G13
	if T != aQ {
		goto H
	}
L:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U <= 1073741823 {
		goto J
	}
	G = 0
	d = l
	z = 0
	goto k
o:
	if l2 != 1 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	l = w
	goto n
p:
	E = 0
	aK = m.G1
	aL = Fn927(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aK+16720, E)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < E {
		goto K
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 16720
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107423
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+106803, b+32)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto p
I:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if Z == 0 {
		j = Y
		k = y
		goto b
	}
	G = -1
	d = y
	z = Z
	goto k
t:
	o = c
	p = n
	goto e
O:
	L = 0
	if f == L {
		j = L
		k = d
		goto b
	}
	o = f
	p = L
	goto e
g:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f != 0 {
		goto P
	}
	q = e
	goto c
B:
	ae = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ae != 0 {
		A = h
		c = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto g
	}
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn804(m, af, aZ)
	a = m.M
	if a0 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
	K = J
	goto s
C:
	if aa <= h {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		K = I
		goto s
	}
	J = I
	ad = ac
	goto r
P:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ai <= 1073741823) {
		q = e
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
	goto c
E:
	a4 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a4
	goto F
G:
	a5 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	a6 = m.G5
	if s != a6 {
		goto Q
	}
	a7 = m.G5
	if g != a7 {
		goto h
	}
	t = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if t == 0 {
		h = A
		f = c
		goto l
	}
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[17])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if at == 0 {
		goto R
	}
	bj = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	n = bj
S:
	if n != 0 {
		goto T
	}
	o = c
	p = 0
	goto e
U:
	bg = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	t = base.B2i32(bg != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, s, int32(2))
	a = m.M
	if i == 0 {
		o = c
		p = g
		goto e
	}
	bb = m.G26
	if i == bb {
		goto w
	}
	bc = m.G14
	if i == bc {
		goto w
	}
	bd = m.G5
	if i != bd {
		goto V
	}
w:
	be = m.G26
	O = base.B2i32(i == be)
W:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= O {
		t = O
		goto i
	}
	o = c
	p = g
	goto e
Q:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G25
	if N == a8 {
		goto h
	}
	a9 = m.G27
	if N != a9 {
		goto X
	}
	if g != s {
		goto h
	}
	t = 1
	goto i
X:
	ba = m.G33
	if N != ba {
		goto h
	}
	if g != s {
		goto U
	}
	t = 1
	goto i
V:
	bf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	O = bf
	goto W
R:
	bk = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	n = bk
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(bl <= P) {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
		bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(bm+P<<2))) = n
		h = A
		f = c
		goto l
	}
	bn = m.Env.PyList_Append(m, e, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if bn == 0 {
		h = A
		f = c
		goto l
	}
	goto t
	goto t
}
func Fn972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, Q, aI, t, R, B, S, C, T, D, aJ, aK, E, U, F int32
	var V, u, aL, aM, aN, G, aO, aP, W, H, I, X, aQ, Y, Z, J int32
	var h, i, aR, aS, aT, aU, aa, aV, ab, c, aW, ac, aX, aY, d, K int32
	var L, aZ, p, a0, a1, N, a2, a3, a4, f, a5, a6, a7, a8, a9, O int32
	var ad, ae, af, ba, q, ag, ah, ai, bb, aj, ak, bc, al, am, P, g int32
	var an, ao, bd, be, j, ap, aq, ar, bf, bg, k, as, at, au, bh, bi int32
	var v, av, aw, l, n, o, ax, e, w, ay, az, x, aA, aB, r, y int32
	var bj, bk, bl, z, aC, aD, A, aE, aF, aG, s int32
	var bm int64
	_, _ = aN, bl
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	bm = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 63134
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+106803, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aG = m.G1
	Fn780(m, aG+63076, 296, aG+2244)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 63134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+106803, b+32)
	a = m.M
	goto d
y:
	r = h + 2
	goto c
z:
	r = h + 3
	goto c
g:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ac == 0 {
		goto A
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	d = aX
B:
	K = 0
	L = 297
	if d == K {
		P = L
		goto k
	}
	aZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[16])))
	a0 = m.G5
	if p != a0 {
		goto C
	}
	a1 = m.G5
	if d != a1 {
		goto h
	}
	q = 1
i:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		goto D
	}
	bb = m.G33
	if ai != bb {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	e = c
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		s = e
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		s = e
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		s = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = e
	goto f
q:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto F
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aQ == 0 {
		r = H
		goto c
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto G
	}
	J = Y
F:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = J
	i = b + 72 + J<<2
H:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		r = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto I
	}
	r = h + 1
	goto c
v:
	G = 0
	aO = m.G1
	aP = Fn927(m, l3, R, b+56, G, b+72, l2, t, aO+63134, G)
	a = m.M
	if aP < G {
		goto d
	}
	goto q
n:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aJ = m.G1
	aK = Fn927(m, l3, R, b+56, D, b+72, l2, t, aJ+63134, D)
	a = m.M
	if aK < D {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto o
I:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto z
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto H
	}
	goto g
A:
	aY = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	d = aY
	goto B
b:
	Fn746(m, o)
	a = m.M
	Fn746(m, l)
	a = m.M
	ax = m.G1
	Fn780(m, ax+63076, n, ax+2244)
	a = m.M
	e = 0
	goto a
m:
	an = 299
	ao = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20])))
	be = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[21])))
	j = m.Env.PyUnicode_Replace(m, g, bd, be, int32(-1))
	a = m.M
	if j != 0 {
		goto N
	}
	l = 0
	n = an
	o = g
	goto b
k:
	l = 0
	n = P
	o = K
	goto b
O:
	ba = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(ba != 0)
	goto i
h:
	f = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if f != 0 {
		goto P
	}
	l = 0
	n = L
	o = d
	goto b
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G25
	if N == a2 {
		goto h
	}
	a3 = m.G27
	if N != a3 {
		goto Q
	}
	if d != p {
		goto h
	}
	q = 1
	goto i
Q:
	a4 = m.G33
	if N != a4 {
		goto h
	}
	if d != p {
		goto O
	}
	q = 1
	goto i
P:
	a5 = m.G26
	if f == a5 {
		goto r
	}
	a6 = m.G14
	if f == a6 {
		goto r
	}
	a7 = m.G5
	if f != a7 {
		goto R
	}
r:
	a8 = m.G26
	O = base.B2i32(f == a8)
S:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	af = 0
	if af <= O {
		q = O
		goto i
	}
	l = af
	n = L
	o = d
	goto b
R:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	O = a9
	goto S
D:
	bc = m.G33
	if ai != bc {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	g = c
	goto m
E:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		e = ak
		goto a
	}
	P = 298
	goto k
T:
	am = m.Env.PyObject_Str(m, c)
	a = m.M
	if am != 0 {
		g = am
		goto m
	}
	P = 299
	goto k
N:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ar = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[22])))
	bg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
	k = m.Env.PyUnicode_Replace(m, j, bf, bg, int32(-1))
	a = m.M
	if k == 0 {
		l = j
		n = an
		o = K
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	au = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[24])))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	v = m.Env.PyUnicode_Replace(m, k, bh, bi, int32(-1))
	a = m.M
	if v == 0 {
		l = 0
		n = 300
		o = k
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		e = v
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = v
	goto a
}
func Fn983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, ay, b, az, C, D, Q, E, aA, aB, o, y, aC, aD, aE, z int32
	var R, l, F, G, n, A, aF, aG, aH, S, T, aI, U, aJ, V, aK int32
	var aL, c, W, X, aM, t, aN, aO, H, aP, aQ, aR, j, aS, aT, aU int32
	var aV, aW, I, Y, Z, aa, aX, u, ab, ac, p, h, ad, J, aY, B int32
	var aZ, ae, a0, af, a1, a2, d, ag, ah, a3, v, a4, a5, K, a6, a7 int32
	var a8, k, a9, ba, bb, bc, bd, L, ai, aj, ak, be, w, al, am, s int32
	var i, an, N, bf, ao, bg, ap, bh, aq, bi, bj, O, ar, as, at, au int32
	var e, f, g, av, bk, q, r, aw, ax, x int32
	var bl int64
	_, _ = aE, aH
	P = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	az = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == P {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 23617
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107423
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, A+106803, b)
	a = m.M
b:
	at = m.G1
	Fn780(m, at+23535, 347, at+2244)
	a = m.M
	x = 0
c:
	m.G0 = b + 80
	return x
d:
	if q == 0 {
		x = r
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		x = r
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		x = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	x = r
	goto c
a:
	Fn746(m, e)
	a = m.M
	Fn746(m, f)
	a = m.M
	av = m.G1
	Fn780(m, av+23535, g, av+2244)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = bk
	r = F
	goto d
l:
	e = 0
	f = au
	g = G
	goto a
x:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[15])))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto y
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, n, U)
	a = m.M
	c = aK
z:
	if c != 0 {
		goto A
	}
	e = n
	f = 0
	g = G
	goto a
B:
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
i:
	F = 0
	G = 349
	n = Fn948(m, l, F, F)
	a = m.M
	if n != 0 {
		goto x
	}
	au = 0
	goto l
j:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	l = z
	goto i
k:
	E = 0
	aA = m.G1
	aB = Fn927(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aA+23617, E)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < E {
		goto B
	}
	if l2 != 0 {
		l = o
		goto i
	}
	if o != 0 {
		l = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 23617
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107423
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, y+106803, b+32)
	a = m.M
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto k
y:
	aL = m.Env.PyObject_GetAttr(m, n, U)
	a = m.M
	c = aL
	goto z
A:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	aM = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[26])))
	aN = m.G5
	if t != aN {
		goto E
	}
	aO = m.G5
	if c != aO {
		goto e
	}
	u = 1
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	p = 0
	h = Fn948(m, l, p, p)
	a = m.M
	if u == p {
		goto F
	}
	ad = 350
	if h != 0 {
		goto G
	}
	e = p
	f = 0
	g = ad
	goto a
H:
	aX = m.Env.PyUnicode_Equal(m, c, t)
	a = m.M
	u = base.B2i32(aX != 0)
	goto f
e:
	j = m.Env.PyObject_RichCompare(m, c, t, int32(2))
	a = m.M
	if j == 0 {
		au = c
		goto l
	}
	aS = m.G26
	if j == aS {
		goto o
	}
	aT = m.G14
	if j == aT {
		goto o
	}
	aU = m.G5
	if j != aU {
		goto I
	}
o:
	aV = m.G26
	I = base.B2i32(j == aV)
J:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aa = 0
	if I < aa {
		e = aa
		f = c
		g = G
		goto a
	}
	u = I
	goto f
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G25
	if H == aP {
		goto e
	}
	aQ = m.G27
	if H != aQ {
		goto K
	}
	if c != t {
		goto e
	}
	u = 1
	goto f
K:
	aR = m.G33
	if H != aR {
		goto e
	}
	if c != t {
		goto H
	}
	u = 1
	goto f
I:
	aW = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	I = aW
	goto J
F:
	B = 351
	if h != 0 {
		goto L
	}
	e = p
	f = 0
	g = B
	goto a
G:
	J = m.Env.PyList_New(m, int32(1))
	a = m.M
	if J == 0 {
		e = p
		f = h
		g = ad
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(aY))) = h
	q = l
	r = J
	goto d
L:
	aZ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[15])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if af == 0 {
		goto M
	}
	a1 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	d = a1
N:
	if d != 0 {
		goto O
	}
	e = h
	f = 0
	g = B
	goto a
M:
	a2 = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	d = a2
	goto N
O:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	a3 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[27])))
	a4 = m.G5
	if v != a4 {
		goto P
	}
	a5 = m.G5
	if d != a5 {
		goto g
	}
	w = 1
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	s = 0
	i = Fn948(m, l, s, s)
	a = m.M
	if w == s {
		goto Q
	}
	an = 352
	if i != 0 {
		goto R
	}
	e = s
	f = 0
	g = an
	goto a
S:
	be = m.Env.PyUnicode_Equal(m, d, v)
	a = m.M
	w = base.B2i32(be != 0)
	goto h
g:
	k = m.Env.PyObject_RichCompare(m, d, v, int32(2))
	a = m.M
	if k == 0 {
		e = p
		f = d
		g = B
		goto a
	}
	a9 = m.G26
	if k == a9 {
		goto s
	}
	ba = m.G14
	if k == ba {
		goto s
	}
	bb = m.G5
	if k != bb {
		goto T
	}
s:
	bc = m.G26
	L = base.B2i32(k == bc)
U:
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
	ak = 0
	if L < ak {
		e = ak
		f = d
		g = B
		goto a
	}
	w = L
	goto h
P:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G25
	if K == a6 {
		goto g
	}
	a7 = m.G27
	if K != a7 {
		goto V
	}
	if d != v {
		goto g
	}
	w = 1
	goto h
V:
	a8 = m.G33
	if K != a8 {
		goto g
	}
	if d != v {
		goto S
	}
	w = 1
	goto h
T:
	bd = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	L = bd
	goto U
Q:
	ao = 353
	if i != 0 {
		goto W
	}
	e = s
	f = 0
	g = ao
	goto a
R:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	if N == 0 {
		e = s
		f = i
		g = an
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(bf))) = i
	q = l
	r = N
	goto d
W:
	bg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[28])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aq == 0 {
		goto X
	}
	bi = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, i, ap)
	a = m.M
	O = bi
Y:
	if O != 0 {
		goto Z
	}
	e = i
	f = 0
	g = ao
	goto a
X:
	bj = m.Env.PyObject_GetAttr(m, i, ap)
	a = m.M
	O = bj
	goto Y
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	q = l
	r = O
	goto d
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aI, b, aJ, C, D, R, E, aK, aL, r, v, aM, aN, aO, w int32
	var S, l, F, e, T, aP, aQ, U, x, aR, aS, aT, V, W, X, Y int32
	var y, aU, Z, G, d, z, h, f, aV, aW, aa, aX, H, ab, I, ac int32
	var J, ad, K, ae, af, aY, aZ, a0, ag, ah, ai, aj, L, A, c, ak int32
	var al, a1, am, a2, an, a3, a4, g, a5, s, a6, a7, N, a8, a9, ba int32
	var i, bb, bc, bd, be, bf, O, ao, ap, bg, t, aq, ar, bh, as, bi int32
	var at, bj, bk, n, bl, P, bm, bn, au, av, o, p, aw, ax, j, k int32
	var ay, az, aA, aB, aC, aD, aE, q, B, aF, aG, aH, u int32
	var bo int64
	_, _ = aO, aT
	Q = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	aJ = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == Q {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107423
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+106803, b)
	a = m.M
a:
	aH = m.G1
	Fn780(m, aH+20954, 473, aH+2244)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = q
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		u = q
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = q
	goto f
d:
	aE = m.G1
	Fn780(m, aE+20954, 475, aE+2244)
	a = m.M
	q = F
	goto c
b:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if k == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
k:
	h = G
	f = 0
l:
	if z != 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aV != aW {
		goto C
	}
	if aa <= h {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aX+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab < 1073741824 {
		J = H
		ad = ab
		goto r
	}
	K = H
s:
	A = h + 1
	c = K
D:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a1 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if an == 0 {
		goto E
	}
	a3 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a3
F:
	if g != 0 {
		goto G
	}
	o = c
	p = 0
e:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		j = p
		k = d
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		j = p
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	k = d
	goto b
H:
	Y = 0
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto I
	}
	j = Y
	k = 0
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	X = 0
	G = X
	d = l
	z = X
	goto k
K:
	if r == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	F = 0
	e = m.Env.PyList_New(m, F)
	a = m.M
	if e == F {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = m.G11
	if T == aP {
		goto L
	}
	aQ = m.G13
	if T != aQ {
		goto H
	}
L:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U <= 1073741823 {
		goto J
	}
	G = 0
	d = l
	z = 0
	goto k
o:
	if l2 != 1 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	l = w
	goto n
p:
	E = 0
	aK = m.G1
	aL = Fn927(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aK+20990, E)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < E {
		goto K
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 20990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107423
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+106803, b+32)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto p
I:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if Z == 0 {
		j = Y
		k = y
		goto b
	}
	G = -1
	d = y
	z = Z
	goto k
t:
	o = c
	p = n
	goto e
O:
	L = 0
	if f == L {
		j = L
		k = d
		goto b
	}
	o = f
	p = L
	goto e
g:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f != 0 {
		goto P
	}
	q = e
	goto c
B:
	ae = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ae != 0 {
		A = h
		c = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto g
	}
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn804(m, af, aZ)
	a = m.M
	if a0 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
	K = J
	goto s
C:
	if aa <= h {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		K = I
		goto s
	}
	J = I
	ad = ac
	goto r
P:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ai <= 1073741823) {
		q = e
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
	goto c
E:
	a4 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a4
	goto F
G:
	a5 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[29])))
	a6 = m.G5
	if s != a6 {
		goto Q
	}
	a7 = m.G5
	if g != a7 {
		goto h
	}
	t = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if t == 0 {
		h = A
		f = c
		goto l
	}
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[29])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if at == 0 {
		goto R
	}
	bj = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	n = bj
S:
	if n != 0 {
		goto T
	}
	o = c
	p = 0
	goto e
U:
	bg = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	t = base.B2i32(bg != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, s, int32(2))
	a = m.M
	if i == 0 {
		o = c
		p = g
		goto e
	}
	bb = m.G26
	if i == bb {
		goto w
	}
	bc = m.G14
	if i == bc {
		goto w
	}
	bd = m.G5
	if i != bd {
		goto V
	}
w:
	be = m.G26
	O = base.B2i32(i == be)
W:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= O {
		t = O
		goto i
	}
	o = c
	p = g
	goto e
Q:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G25
	if N == a8 {
		goto h
	}
	a9 = m.G27
	if N != a9 {
		goto X
	}
	if g != s {
		goto h
	}
	t = 1
	goto i
X:
	ba = m.G33
	if N != ba {
		goto h
	}
	if g != s {
		goto U
	}
	t = 1
	goto i
V:
	bf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	O = bf
	goto W
R:
	bk = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	n = bk
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(bl <= P) {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
		bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(bm+P<<2))) = n
		h = A
		f = c
		goto l
	}
	bn = m.Env.PyList_Append(m, e, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if bn == 0 {
		h = A
		f = c
		goto l
	}
	goto t
	goto t
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, aU, b, aV, K, L, aa, N, aW, aX, i, z, aY, aZ, a0, A int32
	var ab, O, ac, a1, a2, f, B, a3, a4, a5, ad, ae, af, a6, a7, ag int32
	var ah, ai, aj, ak, C, a8, al, a9, D, P, E, F, am, G, c, s int32
	var j, h, ba, bb, an, bc, Q, ao, R, ap, S, aq, T, ar, as, bd int32
	var be, bf, at, au, av, aw, d, ax, ay, bg, az, bh, aA, bi, bj, e int32
	var bk, t, bl, bm, U, bn, bo, bp, aB, g, bq, br, bs, bt, bu, V int32
	var aC, aD, bv, u, aE, aF, bw, aG, bx, aH, by, bz, W, aI, aJ, l int32
	var v, w, x, aK, aL, n, o, p, aM, aN, q, r, aO, X, Y, H int32
	var I, aP, aQ, k, J, aR, aS, aT, y int32
	var bA int64
	_, _ = a0, a5
	Z = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aV = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == Z {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 21625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 107423
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+106803, b)
	a = m.M
a:
	aT = m.G1
	Fn780(m, aT+21573, 846, aT+2244)
	a = m.M
	y = 0
c:
	m.G0 = b + 64
	return y
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		y = k
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		y = k
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	if aS != 0 {
		y = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = k
	goto c
o:
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		k = I
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	if aQ != 0 {
		k = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	k = I
	goto d
p:
	if X == 0 {
		k = Y
		goto d
	}
	H = X
	I = Y
	goto o
b:
	aO = m.G1
	Fn780(m, aO+21573, r, aO+2244)
	a = m.M
	X = q
	Y = ac
	goto p
B:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = m.G11
	if af == a6 {
		goto C
	}
	a7 = m.G13
	if af != a7 {
		goto D
	}
C:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag <= 1073741823 {
		goto E
	}
	G = 0
	c = f
	s = 0
i:
	j = G
	h = 0
F:
	if s != 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != bb {
		goto H
	}
	if an <= j {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bc+j<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ao < 1073741824 {
		S = Q
		aq = ao
		goto q
	}
	T = Q
r:
	aw = j + 1
	d = T
I:
	if h == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bg = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aA == 0 {
		goto J
	}
	bi = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	e = bi
K:
	if e != 0 {
		goto L
	}
	n = d
	o = c
	p = 849
k:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		q = n
		r = p
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		q = n
		r = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = n
	r = p
	goto b
M:
	if i == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
	f = Fn772(m, a2, b+60, -2147483647)
	a = m.M
	if f != 0 {
		goto B
	}
	q = 0
	r = 848
	goto b
m:
	if l2 != 1 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	O = A
	goto l
n:
	N = 0
	aW = m.G1
	aX = Fn927(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, aW+21625, N)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < N {
		goto M
	}
	if l2 != 0 {
		O = i
		goto l
	}
	if i != 0 {
		O = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 21625
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107423
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, z+106803, b+32)
	a = m.M
	goto a
z:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto n
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if w == 0 {
		q = v
		r = x
		goto b
	}
	n = v
	o = w
	p = x
	goto k
t:
	if 1073741823 < P {
		G = D
		c = E
		s = F
		goto i
	}
	am = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		G = D
		c = E
		s = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	G = D
	c = E
	s = F
	goto i
D:
	aj = 0
	ak = 848
	C = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if C != 0 {
		goto P
	}
	l = f
	v = aj
	w = 0
	x = ak
	goto f
E:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	ai = 0
	D = ai
	P = ah
	E = f
	F = ai
	goto t
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	if al == 0 {
		l = f
		v = aj
		w = C
		x = ak
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	D = -1
	P = a9
	E = C
	F = al
	goto t
Q:
	bw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[31])))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aH == 0 {
		goto R
	}
	by = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	W = by
S:
	if W != 0 {
		goto T
	}
	n = d
	o = c
	p = 850
	goto k
e:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		goto U
	}
	X = h
	Y = av
	goto p
G:
	ar = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ar != 0 {
		aw = j
		d = ar
		goto I
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto e
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn804(m, as, be)
	a = m.M
	if bf != 0 {
		goto V
	}
	n = h
	o = c
	p = 848
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
	T = S
	goto r
H:
	if an <= j {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		T = R
		goto r
	}
	S = R
	aq = ap
	goto q
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
U:
	q = h
	r = 851
	goto b
J:
	bj = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	e = bj
	goto K
L:
	bk = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[32])))
	bl = m.G5
	if t != bl {
		goto W
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	u = 1
h:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if u == 0 {
		j = aw
		h = d
		goto F
	}
	goto Q
X:
	bv = m.Env.PyUnicode_Equal(m, e, t)
	a = m.M
	u = base.B2i32(bv != 0)
	goto h
g:
	aB = 849
	g = m.Env.PyObject_RichCompare(m, e, t, int32(2))
	a = m.M
	if g != 0 {
		goto Y
	}
	l = e
	v = d
	w = c
	x = aB
	goto f
W:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G25
	if U == bn {
		goto g
	}
	bo = m.G27
	if U != bo {
		goto Z
	}
	if e != t {
		goto g
	}
	u = 1
	goto h
Z:
	bp = m.G33
	if U != bp {
		goto g
	}
	if e != t {
		goto X
	}
	u = 1
	goto h
Y:
	bq = m.G26
	if g == bq {
		goto w
	}
	br = m.G14
	if g == br {
		goto w
	}
	bs = m.G5
	if g != bs {
		goto aa
	}
w:
	bt = m.G26
	V = base.B2i32(g == bt)
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if 0 <= V {
		u = V
		goto h
	}
	l = e
	v = d
	w = c
	x = aB
	goto f
aa:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	V = bu
	goto ab
R:
	bz = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	W = bz
	goto S
T:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	H = d
	I = W
	goto o
}
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, D, E, I, aG, aH, k, u, aI, aJ, aK, v, J int32
	var f, K, L, c, d, aL, N, aM, O, aN, aO, g, r, aP, P, aQ int32
	var Q, aR, aS, l, F, R, S, T, q, U, V, W, X, Y, Z, aa int32
	var aT, aU, e, ab, ac, ad, ae, aV, aW, aX, aY, af, ag, ah, ai, w int32
	var aj, ak, aZ, a0, a1, s, al, x, am, a2, a3, a4, a5, an, y, ao int32
	var ap, aq, n, ar, as, at, au, h, i, av, a6, G, z, A, aw, o int32
	var p, ax, ay, j, B, az, aA, aB, aC, C, a7, a8, a9, aD, t int32
	var ba int64
	_, _ = aK, a9
	H = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aF = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == H {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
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
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 7813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107423
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, C+106803, b)
	a = m.M
c:
	aD = m.G1
	Fn1193(m, aD+7782, 260, aD+2429)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
w:
	if k == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
f:
	K = 0
	L = m.Env.PyList_New(m, K)
	a = m.M
	if L == K {
		goto x
	}
	c = L
	d = 0
b:
	aL = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[34])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if O == 0 {
		goto y
	}
	aN = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	g = aN
z:
	r = 266
	if g == 0 {
		h = d
		i = r
		goto a
	}
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[35])))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Q == 0 {
		goto A
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	l = aR
B:
	F = 0
	if l == F {
		n = F
		goto g
	}
	R = m.Env.PyObject_Size(m, l)
	a = m.M
	if R != -1 {
		goto C
	}
	n = l
g:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if n == 0 {
		h = d
		i = r
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		h = d
		i = r
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		h = d
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = d
	i = r
a:
	av = m.G1
	Fn1193(m, av+7782, i, av+2429)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a6
	z = 0
	A = h
D:
	if 1073741823 < G {
		o = z
		p = A
		goto h
	}
	aw = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		o = z
		p = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = z
	p = A
h:
	if p == 0 {
		j = o
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		j = o
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		j = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = o
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = j
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		t = j
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		t = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = j
	goto d
k:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	f = v
	goto f
l:
	aG = m.G1
	aH = Fn1234(m, l3, l1+l2<<2, b+56, b+52, l2, D, aG+7813)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto w
	}
	if l2 != 0 {
		f = k
		goto f
	}
	if k != 0 {
		f = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 7813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107423
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+106803, b+32)
	a = m.M
	goto c
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto l
x:
	aq = m.G1
	Fn1193(m, aq+7782, 265, aq+2429)
	a = m.M
	j = 0
	goto e
y:
	aO = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	g = aO
	goto z
A:
	aS = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	l = aS
	goto B
C:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	q = m.Env.PyLong_FromSsize_t(m, R)
	a = m.M
	if q == 0 {
		n = F
		goto g
	}
	U = Fn1263(m, g, q)
	a = m.M
	if !(0 <= U) {
		n = q
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if U == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
H:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e != 0 {
		goto I
	}
	h = d
	i = 267
	goto a
r:
	if ai == 0 {
		goto J
	}
	w = Fn1251(m, c, e, 1)
	a = m.M
	if w != 0 {
		goto K
	}
	h = e
	i = 269
	goto a
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto L
	}
	o = c
	p = d
	goto h
I:
	if d == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aV = m.G26
	if e == aV {
		goto s
	}
	aW = m.G14
	if e == aW {
		goto s
	}
	aX = m.G5
	if e != aX {
		goto M
	}
s:
	aY = m.G26
	ai = base.B2i32(e == aY)
	goto r
M:
	af = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= af {
		ai = af
		goto r
	}
	h = e
	i = 268
	goto a
L:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	G = ah
	z = c
	A = d
	goto D
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	a1 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
	if aZ != a0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al <= x {
		goto t
	}
	if x <= al>>1 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a2+x<<2))) = s
P:
	d = e
	goto b
K:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		c = w
		d = e
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		c = w
		d = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = w
	d = e
	goto b
j:
	h = e
	i = 271
	goto a
N:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = 0
	y = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), an)
	a = m.M
	if y == an {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		d = e
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		d = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto P
t:
	a3 = m.Env.PyList_Append(m, c, s)
	a = m.M
	if 0 <= a3 {
		d = e
		goto b
	}
	goto j
	goto j
}
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aG, b, aH, y, z, H, aI, aJ, f, t, aK, aL, aM, u, I int32
	var c, A, J, B, aN, aO, g, K, aP, aQ, l, L, N, O, P, Q int32
	var aR, C, aS, n, R, v, aT, aU, aV, S, T, U, aW, aX, aY, V int32
	var d, aZ, a0, D, E, W, X, Y, Z, o, i, aa, ab, p, ac, ad int32
	var ae, af, ag, ah, a1, ai, a2, a3, F, a4, a5, aj, a6, ak, a7, a8 int32
	var a9, ba, h, al, am, an, bb, bc, w, ao, ap, aq, ar, as, bd, be int32
	var bf, at, au, av, aw, ax, q, r, ay, j, k, az, aA, aB, aC, e int32
	var x, aD, aE, aF, s int32
	var bg int64
	_, _ = aM, aV
	G = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aH = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == G {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 97614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107423
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+106803, b)
	a = m.M
a:
	aF = m.G1
	Fn1773(m, aF+97599, 25, aF+1457)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = e
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		s = e
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		s = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = e
	goto d
f:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if j == 0 {
		e = k
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		e = k
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto b
c:
	ay = m.G1
	Fn1773(m, ay+97599, r, ay+1457)
	a = m.M
	j = q
	k = 0
	goto f
m:
	q = 0
	r = 31
	goto c
e:
	ax = m.G1
	Fn1773(m, ax+97599, 30, ax+1457)
	a = m.M
	e = 0
	goto b
x:
	if 1073741823 < B {
		goto e
	}
	aw = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G32
	if aZ == a0 {
		goto y
	}
	o = d
	i = 0
	aa = b + 68
	ab = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	p = Fn1793(m, o, aa, ab)
	a = m.M
	if i == 0 {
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
	ag = 31
	if p != 0 {
		goto A
	}
	q = 0
	r = ag
	goto c
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto C
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	V = Fn1814(m, C)
	a = m.M
	if V == 0 {
		goto m
	}
	d = V
	goto g
D:
	if f == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto E
	}
	J = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	B = J
E:
	aN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	if g == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
F:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[41])))
	l = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483647), g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if l == 0 {
		goto e
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[43])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if n == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		d = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	d = n
	goto g
j:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	c = u
	goto i
k:
	aI = m.G1
	aJ = Fn1813(m, l3, l1+l2<<2, b+64, b+60, l2, y, aI+97614)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < 0 {
		goto D
	}
	if l2 != 0 {
		c = f
		goto i
	}
	if f != 0 {
		c = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 97614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107423
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+106803, b+32)
	a = m.M
	goto a
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
y:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
J:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	o = D
	i = E
	aa = b + 64
	ab = 2
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	ai = b + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[45])))
	a3 = m.G33
	F = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a2 != F {
		goto K
	}
	aj = 24
L:
	a6 = m.G33
	ak = *(*int32)(unsafe.Add(a, uint32(a6+aj)))
	if ak == 0 {
		goto r
	}
	a7 = m.G33
	a8 = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, a7, ai, -2147483646, 0)
	a = m.M
	h = a8
M:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if h != 0 {
		goto N
	}
	q = 0
	r = ag
	goto c
r:
	a9 = m.G33
	ba = m.Env.PyObject_VectorcallDict(m, a9, ai, int32(-2147483646), int32(0))
	a = m.M
	h = ba
	goto M
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a4&8 == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aj = a5
	goto L
N:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if w == 0 {
		q = h
		r = 32
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	as = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[47])))
	be = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[48])))
	bf = m.Env.PyObject_SetItem(m, c, bd, be)
	a = m.M
	if !(0 <= bf) {
		q = h
		r = 33
		goto c
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = h
		k = at
		goto f
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = h
	k = av
	goto f
}
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bw, d, c, bx, by, bz, bA, bB, h, ak, bC, bD, bE, z, bF, bG int32
	var al, am, A, bH, an, B, C, V, ao, ap, bI, i, W, f, bJ, aq int32
	var bK, X, ar, Y, as, Z, at, aa, au, p, ab, av, aw, bL, bM, bN int32
	var q, ax, ay, az, aA, aB, aC, b, g, aD, aE, bO, bP, aF, aG, D int32
	var aH, bQ, aI, ac, aJ, aK, r, bR, bS, bT, bU, ad, aL, aM, bV, bW int32
	var bX, E, aN, ae, aO, aP, af, aQ, s, t, aR, aS, e, aT, aU, bY int32
	var ag, j, u, aV, bZ, b0, aW, aX, aY, aZ, a0, v, w, F, a1, a2 int32
	var G, a3, a4, ah, b1, a5, b2, a6, a7, H, a8, a9, x, y, ba, bb int32
	var bc, bd, b3, be, bf, b4, b5, b6, bg, bh, bi, bj, I, bk, J, K int32
	var L, N, O, P, Q, R, S, T, bl, bm, k, l, n, o, bn, bo int32
	var bp, bq, br, bs, bt, bu, ai, b7, bv, U, aj int32
	_, _, _, _ = bE, bU, bX, b6
	bw = m.G0
	d = bw - 64
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto E
	case 1:
		goto F
	default:
		aj = 0
	}
p:
	m.G0 = d + 64
	return aj
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2082(m, l0)
	a = m.M
	aj = U
	goto p
a:
	ai = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b7 == ai {
		U = ai
		goto c
	}
	bv = m.G1
	Fn2226(m)
	a = m.M
	Fn2071(m, bv+37159, 565, bv+2406)
	a = m.M
	U = ai
	goto c
d:
	if k == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
q:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		k = P
		l = R
		n = S
		o = T
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		k = P
		l = R
		n = S
		o = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	k = P
	l = R
	n = S
	o = T
	goto d
k:
	if K == 0 {
		k = J
		l = L
		n = N
		o = O
		goto d
	}
	P = J
	Q = K
	R = L
	S = N
	T = O
	goto q
e:
	bk = 0
	J = b
	K = g
	L = bk
	N = bk
	O = I
	goto k
r:
	J = 0
	K = bg
	L = bh
	N = bi
	O = bj
	goto k
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	b3 = Fn2165(m)
	a = m.M
	if b3 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	be = m.G1
	if j != 0 {
		goto H
	}
	bf = 29060
I:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = be + bf
	b4 = m.G34
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, be+55889, d+48)
	a = m.M
G:
	bg = g
	bh = j
	bi = 0
	bj = 0
	goto r
b:
	ba = 0
	bg = x
	bh = ba
	bi = ba
	bj = y
	goto r
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = m.G13
	if aE == bO {
		goto J
	}
	bP = m.G11
	if aE != bP {
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF != 2 {
		r = aF
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		aI = aG
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aH + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = bQ
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aJ <= 1073741823 {
		aP = D
		af = ac
		aQ = aJ
		goto w
	}
	s = D
	t = ac
x:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		v = s
		w = t
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS == 0 {
		aY = b
		aZ = s
		a0 = t
		goto y
	}
	v = s
	w = t
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if F == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if G == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	ah = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = m.Env.PyObject_Size(m, b1)
	a = m.M
	if a5 == -1 {
		x = g
		y = ah
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = m.Env.PyObject_Size(m, b2)
	a = m.M
	if a6 == -1 {
		x = g
		y = ah
		goto b
	}
	a7 = m.Env.PyLong_FromSsize_t(m, a6+a5)
	a = m.M
	if a7 == 0 {
		x = g
		y = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aj = a7
	goto p
g:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		U = az
		goto c
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	U = aB
	goto c
A:
	av = m.T0[ab].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if av != 0 {
		aC = au
		b = av
		g = p
		aD = ab
		goto u
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		q = p
		goto g
	}
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = Fn2093(m, aw, bM)
	a = m.M
	if bN != 0 {
		goto M
	}
	x = p
	y = 0
	goto b
o:
	bJ = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W != bJ {
		goto N
	}
	if aq <= i {
		q = f
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bK+i<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if ar < 1073741824 {
		Z = X
		at = ar
		goto B
	}
	aa = X
C:
	aC = i + 1
	b = aa
	g = f
	aD = 0
	goto u
F:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	if l2 == V {
		x = C
		y = V
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ap != 0 {
		au = ao
		p = C
		ab = ap
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = ao
	W = bI
	f = C
	goto o
E:
	by = m.G5
	if l2 == by {
		goto O
	}
	if l2 == 0 {
		goto a
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+38801)
	a = m.M
	goto a
O:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		ak = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = ak + 98613
		bC = m.G43
		bD = *(*int32)(unsafe.Add(a, uint32(bC)))
		bE = m.Env.PyErr_Format(m, bD, ak+10539, d)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = m.G11
	if z == bF {
		goto P
	}
	bG = m.G13
	if z != bG {
		goto Q
	}
P:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		i = al
		W = z
		f = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
	i = al
	W = z
	f = h
	goto o
Q:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	if an != 0 {
		au = -1
		p = A
		ab = an
		goto A
	}
	B = 0
	P = B
	Q = A
	R = B
	S = B
	T = B
	goto q
B:
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
	aa = Z
	goto C
N:
	if aq <= i {
		q = f
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+i<<2+16)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		aa = Y
		goto C
	}
	Z = Y
	at = as
	goto B
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	q = p
	goto g
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	v = aZ
	w = a0
	goto f
K:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e != 0 {
		goto R
	}
	I = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(af))) = aQ + 1
	s = aP
	t = af
	goto x
S:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aO {
		s = E
		t = ae
		goto x
	}
	aP = E
	af = ae
	aQ = aO
	goto w
v:
	if r < 3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	bR = m.G1
	bS = m.G34
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, bR+106887, d+16)
	a = m.M
	I = 0
	goto e
J:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK == 2 {
		goto S
	}
	r = aK
	goto v
U:
	ad = 0
	if r < ad {
		I = ad
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	aL = m.G1
	if r == 1 {
		goto V
	}
	aM = 29060
W:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aL + aM
	bV = m.G34
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, aL+55889, d+32)
	a = m.M
	I = ad
	goto e
V:
	aM = 107423
	goto W
R:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	j = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j == 0 {
		bb = 0
		goto s
	}
	u = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		bb = 1
		goto s
	}
	aV = 0
	bZ = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b0 = Fn2166(m, bZ, 2)
	a = m.M
	if b0 < aV {
		J = aV
		K = g
		L = j
		N = u
		O = e
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		v = j
		w = u
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		v = j
		w = u
		goto f
	}
	aY = e
	aZ = j
	a0 = u
	goto y
H:
	bf = 107423
	goto I
}
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aL, b, P, o, Q, A, R, B, S, C, T, D, aM, aN, E int32
	var U, F, V, G, W, p, aO, aP, aQ, H, aR, aS, X, Y, I, J int32
	var aT, K, L, f, g, aU, aV, aW, aX, Z, aY, h, aa, k, aZ, a0 int32
	var i, ab, ac, a1, a2, a3, ad, ae, af, a4, a5, ag, a6, a7, a8, c int32
	var ah, a9, ba, ai, aj, ak, bb, N, al, am, d, bc, bd, be, q, an int32
	var ao, ap, aq, ar, as, r, s, at, au, av, aw, e, ax, j, t, ay int32
	var az, u, aA, aB, v, aC, aD, l, w, bf, bg, bh, x, aE, aF, y int32
	var aG, aH, z, aI, aJ, aK, n int32
	var bi, bj int64
	_, _ = aQ, bh
	O = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == O {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+106803, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aK = m.G1
	Fn2266(m, aK+64990, 263, aK+777)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29060
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+106803, b+32)
	a = m.M
	goto c
w:
	l = g + 2
	goto b
x:
	l = g + 3
	goto b
y:
	l = l2 + J
	goto b
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
z:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if i != 0 {
		goto A
	}
	e = 265
a:
	ax = m.G1
	Fn2266(m, ax+64990, e, ax+777)
	a = m.M
	j = 0
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		n = j
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		n = j
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		n = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = j
	goto e
p:
	X = 3
	Y = l2 & X
	if Y == X {
		L = l2
		goto B
	}
	I = b + 80 + l2<<2
	J = 0
C:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if aT == 0 {
		goto y
	}
	K = J + 1
	if Y^K != 3 {
		I = I + 4
		J = K
		goto C
	}
	L = l2 + K
B:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + L<<2
	g = L
D:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto E
	}
	l = g + 1
	goto b
t:
	H = 0
	aR = m.G1
	aS = Fn2356(m, l3, Q, b+64, H, b+80, l2, o, aR+65124, H)
	a = m.M
	if aS < H {
		goto c
	}
	goto p
k:
	if l2 != 3 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aM = m.G1
	aN = Fn2356(m, l3, Q, b+64, D, b+80, l2, o, aM+65124, D)
	a = m.M
	if aN < D {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto p
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto l
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto m
E:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto x
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto f
A:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[52])))
	a3 = m.Env.PyObject_SetItem(m, k, a2, i)
	a = m.M
	if 0 <= a3 {
		goto L
	}
	r = i
	s = 265
M:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		e = s
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		e = s
		goto a
	}
	av = r
	aw = s
N:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = aw
	goto a
L:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = m.G9
	a5 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[52])))
	if af == a4 {
		goto O
	}
	a6 = m.G10
	if af != a6 {
		goto P
	}
O:
	a7 = Fn2392(m, k, ag)
	a = m.M
	c = a7
Q:
	ah = 266
	if c == 0 {
		e = ah
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G33
	if a9 != ba {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = c
		goto S
	}
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	N = aj
	al = c
T:
	if 1073741823 < N {
		goto r
	}
	am = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	d = al
S:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[53])))
	be = m.Env.PyObject_SetItem(m, k, bd, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if be < 0 {
		goto U
	}
	if 1073741823 < q {
		goto s
	}
	an = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto o
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto o
P:
	a8 = m.Env.PyObject_GetItem(m, k, ag)
	a = m.M
	c = a8
	goto Q
R:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		r = c
		s = 266
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bb
	al = ak
	goto T
U:
	if 1073741823 < q {
		e = ah
		goto a
	}
	ar = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 266
	if ar != 0 {
		e = as
		goto a
	}
	av = d
	aw = as
	goto N
}
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aM, b, P, z, A, Q, B, R, C, S, D, aN, aO, T, aP int32
	var U, aQ, V, l, aR, E, aS, n, W, F, G, X, H, Y, aT, Z int32
	var aU, aa, f, aV, ab, ac, aW, aX, aY, g, c, h, ad, o, I, J int32
	var aZ, a0, e, ae, a1, a2, i, af, ag, ah, ai, aj, ak, a3, al, a4 int32
	var am, a5, a6, d, an, ao, a7, a8, ap, aq, K, ar, as, at, L, au int32
	var p, N, O, av, j, q, aw, ax, r, ay, az, s, aA, aB, t, aC int32
	var aD, aE, u, a9, ba, bb, v, aF, aG, w, aH, aI, x, aJ, aK, aL int32
	var k int32
	var bc, bd int64
	_, _, _ = aV, aY, bb
	y = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 24072
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29060
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ab = f + 7696
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto A
	}
	ac = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, f+106803, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aL = m.G1
	Fn2841(m, aL+24005, 110, aL+2281)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 24072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+106803, b+32)
	a = m.M
	goto d
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h <= 1073741823 {
		goto C
	}
	o = h
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	e = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	if e == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
E:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[59])))
	i = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), e)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if i != 0 {
		goto F
	}
	p = 118
g:
	N = c
	O = p
s:
	av = m.G1
	Fn2841(m, av+24005, O, av+2281)
	a = m.M
	j = 0
	q = N
G:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = j
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		k = j
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
	goto c
k:
	switch l2 + -2 {
	case 0:
		F = y
		goto u
	case 1:
		goto H
	default:
		goto x
	}
l:
	D = 0
	aN = m.G1
	aO = Fn2888(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aN+24072, D)
	a = m.M
	if aO < D {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		l = T
		goto I
	}
	aP = m.G14
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < U {
		goto J
	}
	aQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U + 1
J:
	V = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	l = V
I:
	if 1 < uint32(l2) {
		g = l
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aR == 0 {
		aE = l2
		goto o
	}
	E = l2 + 1
	if E == 2 {
		g = l
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if aS == 0 {
		aE = E
		goto o
	}
	g = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		g = F
		goto a
	}
	aT = m.G14
	Z = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Z {
		goto P
	}
	aU = m.G14
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z + 1
P:
	aa = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	g = aa
	goto a
H:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	F = n
	goto u
y:
	ab = f + 8377
	goto z
A:
	ac = 2
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		o = 1073741824
		goto p
	}
	ad = h + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	o = ad
	goto p
D:
	L = 118
	if 1073741823 < o {
		p = L
		goto g
	}
	au = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		p = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = L
	goto g
F:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	a3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[60])))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if am == 0 {
		goto R
	}
	a5 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, I, al)
	a = m.M
	d = a5
S:
	an = 119
	if d == 0 {
		N = i
		O = an
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ap = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto j
	}
	K = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		as = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto j
	}
	as = ar
U:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if ap == 0 {
		N = i
		O = an
		goto s
	}
	j = ap
	q = i
	goto G
R:
	a6 = m.Env.PyObject_GetAttr(m, I, al)
	a = m.M
	d = a6
	goto S
}
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aI, b, N, n, O, x, P, y, Q, z, R, aJ, aK, A, S int32
	var B, T, C, U, o, aL, aM, aN, aO, aP, V, W, D, E, aQ, F int32
	var G, e, f, aR, aS, aT, aU, X, Y, aV, aW, H, aX, I, aY, i int32
	var Z, aa, aZ, a0, a1, ab, c, a2, a3, J, K, ac, ad, ae, af, j int32
	var g, ag, ah, d, ai, aj, ak, al, a4, am, a5, an, a6, a7, ao, p int32
	var ap, aq, ar, as, at, au, h, q, av, aw, r, ax, ay, s, az, aA int32
	var k, t, a8, a9, ba, u, aB, aC, v, aD, aE, w, aF, aG, aH, l int32
	var bb, bc int64
	_, _ = aN, ba
	L = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == L {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29060
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, o+106803, b)
	a = m.M
d:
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
	Fn3230(m, aH+86405, 75, aH+1058)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29060
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+106803, b+32)
	a = m.M
	goto c
x:
	k = f + 2
	goto b
y:
	k = f + 3
	goto b
z:
	k = l2 + E
	goto b
f:
	Y = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[64])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[65])))
	aY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aX, I, aY)
	a = m.M
	if i == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	c = i
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto B
	}
	j = c
	g = 0
	ag = b + 68
	ah = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = Fn3260(m, j, ag, ah)
	a = m.M
	if g == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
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
	if d == 0 {
		goto a
	}
	a4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[66])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if an == 0 {
		goto D
	}
	a6 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, H, am, d)
	a = m.M
	ao = a6
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao < 0 {
		goto F
	}
	if 1073741823 < p {
		goto q
	}
	ap = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		h = aq
		goto r
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	h = as
r:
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
		l = h
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		l = h
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
s:
	V = 3
	W = l2 & V
	if W == V {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 0 {
		goto z
	}
	F = E + 1
	if W^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + G<<2
	f = G
I:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		k = f
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aS != 0 {
		goto J
	}
	k = f + 1
	goto b
u:
	aO = m.G1
	aP = Fn3343(m, l3, O, b+64, b+80, l2, n, aO+87280)
	a = m.M
	if aP < 0 {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aJ = m.G1
	aK = Fn3343(m, l3, O, b+64, b+80, l2, n, aJ+87280)
	a = m.M
	if aK < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
J:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aT == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aU == 0 {
		goto y
	}
	X = f + 4
	if X != 3 {
		e = e + 16
		f = X
		goto I
	}
	goto f
a:
	au = m.G1
	Fn3230(m, au+86405, 76, au+1058)
	a = m.M
	h = 0
	goto r
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto Q
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, aa, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ab = Fn3233(m, I)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto o
B:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = J
	g = K
	ag = b + 64
	ah = 3
	goto C
D:
	a7 = m.Env.PyObject_SetAttr(m, H, am, d)
	a = m.M
	ao = a7
	goto E
F:
	if 1073741823 < p {
		goto a
	}
	at = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn3364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+106803, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn3230(m, aQ+94575, 78, aQ+1058)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+106803, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[70])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[71])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[71]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+935204+aj<<2)+672))
	base.MemoryFill(m, o, int32(0), int32(68))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	p = Fn3235(m, ba, a9+1660, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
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
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn3343(m, l3, Q, b+64, b+96, l2, k, aZ+94911)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn3343(m, l3, Q, b+64, b+96, l2, k, aU+94911)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn3230(m, au+94575, 78, au+1058)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aM, b, P, D, E, Q, F, R, G, S, H, aN, aO, T, aP int32
	var U, aQ, V, r, aR, I, aS, s, W, J, K, X, L, Y, aT, Z int32
	var aU, aa, l, aV, ab, ac, aW, aX, aY, g, ad, t, N, O, ae, aZ int32
	var af, ag, i, a0, a1, ah, ai, aj, ak, al, c, am, an, ao, u, d int32
	var ap, a2, a3, a4, aq, a5, a6, a7, n, ar, a8, a9, ba, bb, e, o int32
	var p, as, at, j, k, au, f, h, av, aw, v, ax, ay, w, az, aA int32
	var x, aB, aC, aD, y, bc, bd, be, z, aE, aF, A, aG, aH, B, aI int32
	var aJ, aK, q int32
	var bf, bg, aL int64
	_, _, _, _ = aV, aY, a0, be
	C = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62068
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ab = l + 7696
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto y
	}
	ac = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+106803, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aK = m.G1
	Fn3811(m, aK+62039, 5031, aK+1634)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, y+106803, b+32)
	a = m.M
	goto f
b:
	ad = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[79])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[80])))
	if ae < 1 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto r
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[80]))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(af+939556+ag<<2)+2600))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(i))) = aL
	a0 = m.Env.PyObject_Init(m, i, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
D:
	u = 5034
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = c
		k = u
		goto a
	}
	ap = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[81])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[82])))
	a4 = m.Env.PyDict_SetItem(m, d, a2, a3)
	a = m.M
	if a4 < 0 {
		goto i
	}
	aq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[83])))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[82])))
	a7 = m.Env.PyDict_SetItem(m, d, a5, a6)
	a = m.M
	if a7 < 0 {
		goto i
	}
	n = m.G1
	ar = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	e = Fn3795(m, n+764768, ar, a8, c, a9, ba, bb)
	a = m.M
	if e == ar {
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
		f = e
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = c
e:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto k
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		q = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = f
	goto d
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto t
	case 1:
		goto E
	default:
		goto v
	}
n:
	H = 0
	aN = m.G1
	aO = Fn3972(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aN+62068, H)
	a = m.M
	if aO < H {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		r = T
		goto F
	}
	aP = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < U {
		goto G
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U + 1
G:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	r = V
F:
	if 1 < uint32(l2) {
		g = r
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aR == 0 {
		aD = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		g = r
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if aS == 0 {
		aD = I
		goto q
	}
	g = r
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		g = J
		goto b
	}
	aT = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Z {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z + 1
M:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	g = aa
	goto b
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	J = s
	goto t
w:
	ab = l + 8377
	goto x
y:
	ac = 2
	goto z
a:
	au = m.G1
	Fn3811(m, au+62039, k, au+1634)
	a = m.M
	f = 0
	h = j
	goto e
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	ah = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if ah != 0 {
		c = ah
		goto A
	}
	ai = 5031
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		j = aj
		k = ai
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	j = al
	k = ai
	goto a
i:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		j = c
		k = u
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		j = c
		k = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = c
	k = u
	goto a
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aJ, b, I, x, y, J, z, K, A, L, aK, aL, N, aM, O int32
	var aN, P, k, aO, B, aP, l, Q, C, D, R, n, S, aQ, T, aR int32
	var U, g, aS, V, W, aT, aU, aV, o, aW, f, h, i, d, aX, aY int32
	var aZ, X, Y, Z, p, E, a0, a1, a2, aa, ab, a3, a4, c, ac, ad int32
	var F, ae, G, a5, e, af, a6, a7, q, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, H, ar, as, at, au, j, av, aw, ax, ay, az, aA int32
	var aB, r, a8, a9, ba, s, aC, aD, t, aE, aF, u, aG, aH, aI, v int32
	var bb, bc int64
	_, _, _ = aS, aV, ba
	w = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == w {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29060
	aS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	V = g + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto B
	}
	W = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, g+106803, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	aI = m.G1
	Fn5307(m, aI+85370, 128, aI+1509)
	a = m.M
	v = 0
g:
	m.G0 = b + 96
	return v
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29060
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+106803, b+32)
	a = m.M
	goto d
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto D
	}
	aX = m.G1
	aY = m.G6
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+53166)
	a = m.M
a:
	au = m.G1
	Fn5307(m, au+85370, 154, au+1509)
	a = m.M
	j = 0
p:
	if f == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		v = j
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		v = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = j
	goto g
c:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = aW
	h = o
	goto o
j:
	switch l2 + -2 {
	case 0:
		C = w
		goto q
	case 1:
		goto E
	default:
		goto y
	}
k:
	aK = m.G1
	aL = Fn5347(m, l3, l1+l2<<2, b+64, b+80, l2, x, aK+87280)
	a = m.M
	if aL < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		k = N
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	k = P
F:
	if 1 < uint32(l2) {
		o = k
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aO == 0 {
		aB = l2
		goto n
	}
	B = l2 + 1
	if B == 2 {
		o = k
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aP == 0 {
		aB = B
		goto n
	}
	o = k
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto l
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto m
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	if C != 0 {
		f = n
		h = C
		goto o
	}
	aQ = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < T {
		goto M
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = T + 1
M:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	o = U
	goto c
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto q
z:
	V = g + 8377
	goto A
B:
	W = 2
	goto C
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[90])))
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	if E != a0 {
		goto P
	}
	aa = 24
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(p+aa)))
	if ab == 0 {
		goto r
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, Y, -2147483646, 0)
	a = m.M
	c = a3
R:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto S
	}
	ae = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	G = ae
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[92])))
	if e == 0 {
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
U:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[93])))
	q = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), e)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto p
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto p
r:
	a4 = m.Env.PyObject_VectorcallDict(m, p, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a4
	goto R
P:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a1&8 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = a2
	goto Q
T:
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		as = H
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar
V:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aT, b, N, y, z, O, aU, aV, h, aW, P, aX, Q, A, R int32
	var aY, S, aZ, T, B, U, a0, V, a1, W, C, X, a2, a3, a4, Y int32
	var Z, aa, ab, D, p, a5, E, a6, a7, ac, a8, ad, a9, i, ba, ae int32
	var af, bb, bc, bd, ag, ah, q, ai, aj, r, ak, al, am, F, G, H int32
	var an, be, I, bf, j, ao, ap, bg, bh, bi, aq, d, bj, ar, bk, as int32
	var bl, bm, f, s, at, bn, bo, k, l, au, av, J, K, aw, ax, c int32
	var e, t, u, bp, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, n, v, aN, aO, w, aP, aQ, x, aR, aS, o int32
	var bq, br int64
	_ = bd
	L = 0
	aT = m.G0
	b = aT - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	N = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	if l3 == L {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 134
	ba = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	if -1 < l2 {
		goto w
	}
	ae = i + 8377
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if -1 < l2 {
		goto y
	}
	af = i + 29060
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, i+106803, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	am = m.G1
	Fn5882(m, am+110, 2522, am+1538)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
f:
	an = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[96])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	bf = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, be, I, bf)
	a = m.M
	if j == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
	d = j
o:
	bj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[98])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if as == 0 {
		goto B
	}
	bl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	f = bl
C:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto D
	}
	if 1073741823 < s {
		goto p
	}
	at = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G32
	if bn == bo {
		goto E
	}
	c = 0
	e = f
	t = b + 48 | 4
	u = -2147483648
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	bp = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[99])))
	if g == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
G:
	az = m.Env.PyObject_Vectorcall(m, e, t, u, g)
	a = m.M
	if c == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if az == 0 {
		goto a
	}
	n = az
H:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 0 {
		o = n
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		o = n
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = n
	goto c
I:
	if h == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
m:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto v
	}
n:
	aU = m.G1
	aV = Fn5937(m, l3, l1+l2<<2, b+48, b+32, l2, y, aU+134)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aV < 0 {
		goto I
	}
	if h != 0 {
		A = h
		goto L
	}
	aW = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < P {
		goto M
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = P + 1
M:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	A = Q
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if R != 0 {
		B = R
		goto N
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto O
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
O:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	B = T
N:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U != 0 {
		F = A
		G = B
		H = U
		goto f
	}
	a0 = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto P
	}
	a1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
P:
	W = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	F = A
	G = B
	H = W
	goto f
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	goto n
k:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	a7 = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ac {
		goto R
	}
	a8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a8))) = ac + 1
R:
	ad = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	a9 = m.G5
	F = E
	G = a9
	H = ad
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if 1073741823 < D {
		E = p
		goto k
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = D + 1
	E = p
	goto k
J:
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if Y < 1073741824 {
		goto S
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	E = Z
	goto k
K:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
T:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	p = C
	goto s
S:
	aa = m.G5
	ab = Y + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	D = ab
	p = aa
	goto s
w:
	ae = i + 7696
	goto x
y:
	af = i + 107423
	goto z
a:
	aM = m.G1
	Fn5882(m, aM+110, 2610, aM+1538)
	a = m.M
	n = 0
	goto H
A:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto U
	}
	bg = m.G20
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ap, bh)
	a = m.M
	if bi == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aq = Fn5889(m, I)
	a = m.M
	if aq == 0 {
		goto a
	}
	d = aq
	goto o
B:
	bm = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	f = bm
	goto C
t:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto a
D:
	if 1073741823 < s {
		goto a
	}
	aK = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto a
	}
	aL = d
	goto t
E:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
W:
	J = 1
	K = b + 48
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		c = l
		e = k
		t = K
		u = J
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		c = l
		e = k
		t = K
		u = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = l
	e = k
	t = K
	u = J
	goto g
F:
	if c == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ == 0 {
		aL = e
		goto t
	}
	goto a
	goto a
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aL, b, e, aM, aN, H, aO, aP, aQ, I, aR, u, aS, k, J int32
	var K, aT, aU, aV, L, f, aW, aX, v, w, N, O, P, Q, i, l int32
	var R, S, aY, aZ, a0, T, U, V, W, X, Y, t, d, Z, a1, a2 int32
	var a3, aa, a4, a5, a6, ab, a7, a8, a9, ac, ba, bb, bc, n, bd, be int32
	var bf, bg, x, o, ad, bh, y, bi, p, ae, af, bj, bk, bl, ag, ah int32
	var ai, g, bm, bn, z, A, aj, ak, al, am, an, q, j, ao, bo, bp int32
	var ap, h, aq, ar, as, at, B, bq, br, C, D, au, av, aw, ax, r int32
	var ay, E, az, bs, bt, bu, s, aA, aB, aC, aD, aE, F, aF, aG, aH int32
	var aI, bv, c, bw, aJ, bx, aK int32
	G = 0
	aL = m.G0
	b = aL - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aK = G
	}
v:
	m.G0 = b + 32
	return aK
i:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = bx
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	aJ = m.G1
	Fn6255(m, aJ+46036, c, aJ+2714)
	a = m.M
	goto c
w:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aI + 1
	goto c
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G32
	if aW == aX {
		goto x
	}
	i = 0
	l = f
	R = b | 4
	S = -2147483645
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	T = 0
	U = Fn6235(m, l, R, S, T)
	a = m.M
	if i == T {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if U != 0 {
		goto z
	}
	c = 175
	goto a
u:
	if l2 != 0 {
		goto d
	}
	c = 201
	goto a
t:
	aN = m.G5
	if l2 == aN {
		goto A
	}
	H = 174
	if l2 == 0 {
		c = H
		goto a
	}
	aO = m.G1
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+68460)
	a = m.M
	c = H
	goto a
A:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[100])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, u, aS)
	a = m.M
	if k == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		f = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	f = k
	goto e
B:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto k
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto C
	}
	c = 175
	goto a
k:
	L = Fn6258(m, u)
	a = m.M
	if L != 0 {
		f = L
		goto e
	}
	c = 175
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
x:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
E:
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
	i = w
	l = v
	R = b
	S = 4
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	t = 177
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = t
		goto a
	}
	Z = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[102])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[103])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ab = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[108])))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[109])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	x = Fn6233(m, n+817928, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[100])))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[113])))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bh, y, bi)
	a = m.M
	if p == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		g = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	g = p
m:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = m.G32
	if bm == bn {
		goto G
	}
	an = b + 4
	q = g
	j = 0
	ao = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	ap = 0
	h = Fn6235(m, q, an, ao, ap)
	a = m.M
	if j == ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	B = 201
	if h == 0 {
		c = B
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G32
	if bq == br {
		goto I
	}
	r = h
	ay = b | 4
	E = 0
	az = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	s = Fn6235(m, r, ay, az, 0)
	a = m.M
	Fn6160(m, E)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		c = B
		goto a
	}
	aC = Fn6701(m, l0, s, b+28)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aC == 1 {
		goto w
	}
	if aC != 0 {
		c = B
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		c = t
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = t
	goto a
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, af, bk)
	a = m.M
	if bl != 0 {
		goto K
	}
	c = 201
	goto a
q:
	ag = Fn6258(m, y)
	a = m.M
	if ag != 0 {
		g = ag
		goto m
	}
	c = 201
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
L:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	an = b
	q = z
	j = A
	ao = 3
	goto H
I:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
N:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
O:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	r = C
	ay = b
	E = D
	az = 4
	goto J
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aK, b, e, aL, aM, H, aN, aO, aP, I, aQ, u, aR, l, J int32
	var K, aS, aT, aU, L, g, aV, aW, v, w, N, O, P, Q, h, f int32
	var R, S, aX, aY, aZ, a0, k, T, U, V, W, X, Y, Z, aa, s int32
	var d, ab, a1, a2, a3, ac, a4, a5, a6, ad, a7, a8, a9, ae, ba, bb int32
	var bc, n, bd, be, bf, bg, x, o, t, bh, bi, i, bj, bk, y, z int32
	var af, ag, ah, ai, aj, p, A, ak, bl, bm, j, al, am, bn, bo, B int32
	var C, an, ao, ap, aq, q, D, ar, as, bp, bq, br, r, at, au, av int32
	var aw, ax, E, ay, az, aA, aB, bs, aC, aD, aE, aF, F, aG, aH, c int32
	var bt, aI, bu, aJ int32
	G = 0
	aK = m.G0
	b = aK - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto s
	case 1:
		goto t
	default:
		aJ = G
	}
u:
	m.G0 = b + 32
	return aJ
i:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = bu
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto i
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	aI = m.G1
	Fn6255(m, aI+46036, c, aI+2714)
	a = m.M
	goto c
v:
	if f == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	F = 217
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = F
	goto a
b:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		c = s
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = s
	goto a
w:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		goto c
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aB + 1
	goto c
f:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G32
	if aV == aW {
		goto x
	}
	h = g
	f = 0
	R = b | 4
	S = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[115])))
	if k == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
z:
	U = m.Env.PyObject_Vectorcall(m, h, R, S, k)
	a = m.M
	if f == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if U != 0 {
		goto A
	}
	c = 217
	goto a
t:
	if l2 != 0 {
		goto d
	}
	c = 227
	goto a
s:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 216
	if l2 == 0 {
		c = H
		goto a
	}
	aN = m.G1
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+68460)
	a = m.M
	c = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[100])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, u, aR)
	a = m.M
	if l == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	g = l
	goto f
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto l
	}
	aS = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	c = 217
	goto a
l:
	L = Fn6258(m, u)
	a = m.M
	if L != 0 {
		g = L
		goto f
	}
	c = 217
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
x:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = v
	f = w
	R = b
	S = 2
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	s = 219
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = s
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[104])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ad = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[106])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[107])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ae = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[108])))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[109])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	x = Fn6233(m, n+817960, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	t = 227
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[113])))
	i = Fn6228(m, bi)
	a = m.M
	if i == 0 {
		c = t
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G32
	if bj == bk {
		goto G
	}
	aj = b + 4
	p = i
	A = 0
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	j = Fn6235(m, p, aj, ak, 0)
	a = m.M
	Fn6160(m, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if j == 0 {
		c = t
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G32
	if bn == bo {
		goto I
	}
	q = j
	D = 0
	ar = b | 4
	as = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	r = Fn6235(m, q, ar, as, 0)
	a = m.M
	Fn6160(m, D)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		c = t
		goto a
	}
	av = Fn6701(m, l0, r, b+28)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if av == 1 {
		goto w
	}
	if av != 0 {
		c = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
G:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aj = b
	p = y
	A = z
	ak = 3
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
N:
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
	q = B
	D = C
	ar = b
	as = 4
	goto J
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, c, aF, w, x, H, y, aG, aH, h, p, aI, aJ, aK, q int32
	var I, b, J, aL, aM, aN, aO, r, aP, aQ, aR, K, L, N, O, P int32
	var z, aS, aT, s, aU, aV, j, A, Q, R, S, T, aW, aX, d, U int32
	var V, W, aY, aZ, a0, a1, X, Y, Z, aa, B, a2, a3, ab, a4, a5 int32
	var k, C, ac, ad, ae, a6, af, a7, a8, a9, ba, l, D, ag, ah, bb int32
	var ai, bc, bd, be, bf, bg, aj, bh, ak, bi, n, bj, al, am, an, bk int32
	var bl, t, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, f, az int32
	var i, aA, bm, E, u, F, aB, g, v, aC, aD, o int32
	var bn int64
	_, _ = aK, aR
	G = 0
	aE = m.G0
	c = aE - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
	aF = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bn
	if l3 == G {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 57279
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 107423
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+106803, c)
	a = m.M
b:
	O = m.G1
	Fn6255(m, O+57263, 2226, O+2714)
	a = m.M
	o = 0
f:
	m.G0 = c + 64
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if v == 0 {
		o = g
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		o = g
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = g
	goto f
l:
	if 1073741823 < E {
		g = u
		goto d
	}
	aB = E + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aB
	if aB != 0 {
		g = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	g = u
	goto d
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	E = bm
	u = 0
	F = b
	goto l
c:
	aA = m.G1
	Fn6255(m, aA+57263, i, aA+2714)
	a = m.M
	if b != 0 {
		goto m
	}
	g = 0
	goto d
n:
	if P != 0 {
		goto w
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aT
	s = 2228
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	j = Fn6235(m, aV, c+60, -2147483647, z)
	a = m.M
	if j == z {
		i = s
		goto c
	}
	A = 0
	Fn6291(m, j, A, A, A)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		i = s
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = s
	goto c
x:
	N = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= N {
		P = N
		goto n
	}
	i = 2227
	goto c
y:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
z:
	aL = m.G26
	if b == aL {
		goto o
	}
	aM = m.G14
	if b == aM {
		goto o
	}
	aN = m.G5
	if b != aN {
		goto x
	}
o:
	aO = m.G26
	P = base.B2i32(b == aO)
	goto n
j:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	b = q
	goto h
k:
	y = 0
	aG = m.G1
	aH = Fn6687(m, l3, l1+l2<<2, c+56, y, c+52, l2, w, aG+57279, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aH < y {
		goto y
	}
	if l2 != 0 {
		b = h
		goto h
	}
	if h != 0 {
		b = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 57279
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 107423
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+106803, c+32)
	a = m.M
	goto b
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	goto k
w:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
C:
	T = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	d = m.Env.PyObject_VectorcallMethod(m, aX, c+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	W = 2229
	if d == 0 {
		f = W
		goto a
	}
	aY = m.G26
	if d == aY {
		goto q
	}
	aZ = m.G14
	if d == aZ {
		goto q
	}
	a0 = m.G5
	if d != a0 {
		goto D
	}
q:
	a1 = m.G26
	Y = base.B2i32(d == a1)
E:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if Y != 0 {
		goto F
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a3
	ab = 2230
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = Fn6235(m, a5, c+60, -2147483647, B)
	a = m.M
	if k == B {
		f = ab
		goto a
	}
	C = 0
	Fn6291(m, k, C, C, C)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		f = ab
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	ae = 2230
	if ad == 0 {
		ax = ae
		ay = k
		goto s
	}
	f = ae
a:
	az = m.G1
	Fn6255(m, az+57263, f, az+2714)
	a = m.M
	goto m
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = ax
	goto a
G:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		f = W
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 2229
	if av != 0 {
		f = aw
		goto a
	}
	ax = aw
	ay = d
	goto s
D:
	X = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if X < 0 {
		goto G
	}
	Y = X
	goto E
F:
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[119])))
	if b != af {
		goto H
	}
	e = b
e:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		g = e
		goto d
	}
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	E = at
	u = e
	F = e
	goto l
H:
	a7 = m.G5
	if b == a7 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = m.G33
	if a8 != a9 {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ba != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = l & 32
	ag = int32(uint32(l)>>2) & 7
	if ag == 1 {
		goto J
	}
	if ag != 2 {
		goto K
	}
	if D == 0 {
		goto L
	}
	if l&64 != 0 {
		goto M
	}
	ah = 28
N:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+ah))))
	n = bb
g:
	if n == 47 {
		e = b
		goto e
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 1
O:
	an = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, bl, c+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	if t != 0 {
		goto P
	}
	f = 2232
	goto a
I:
	bj = m.Env.PyObject_RichCompare(m, b, af, int32(3))
	a = m.M
	al = Fn6765(m, bj)
	a = m.M
	if 0 <= al {
		goto Q
	}
	i = 2231
	goto c
K:
	if D == 0 {
		goto R
	}
	if l&64 != 0 {
		goto S
	}
	aj = 28
T:
	ak = b + aj
U:
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = bi
	goto g
L:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	n = bg
	goto g
J:
	if D == 0 {
		goto V
	}
	if l&64 != 0 {
		goto W
	}
	ai = 28
X:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+ai))))
	n = bc
	goto g
M:
	ah = 20
	goto N
V:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	n = be
	goto g
W:
	ai = 20
	goto X
R:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ak = bh
	goto U
S:
	aj = 20
	goto T
Q:
	if al != 0 {
		goto i
	}
	e = b
	goto e
P:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		e = t
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		e = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = t
	goto e
}
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, B, aL, l, Q, C, R, D, S, E, T, F, aM, aN, G int32
	var aO, aP, aQ, aR, n, aS, aT, aU, H, aV, aW, U, V, I, J, aX int32
	var K, L, f, g, aY, aZ, a0, a1, W, o, X, a2, a3, a4, a5, a6 int32
	var Y, p, N, O, P, Z, a7, aa, ab, e, a8, a9, ac, ad, ae, af int32
	var c, ag, ah, ai, aj, ba, h, bb, bc, bd, be, bf, q, ak, al, i int32
	var am, an, ao, ap, aq, ar, d, r, as, at, s, au, av, t, aw, ax int32
	var u, ay, az, j, v, bg, bh, bi, w, aA, aB, x, aC, aD, y, aE int32
	var aF, z, aG, aH, aI, k int32
	var aJ, bj, bk, A int64
	_, _, _, _, _ = aR, aU, a6, a8, bi
	aK = m.G0
	b = aK - 144
	m.G0 = b
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	B = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	bj = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 65759
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 29060
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, n+106803, b+16)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn6255(m, aI+65722, 2381, aI+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 65759
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 29060
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+106803, b+64)
	a = m.M
	goto a
w:
	j = g + 2
	goto b
x:
	j = g + 3
	goto b
y:
	j = l2 + J
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o != 0 {
		goto z
	}
	X = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 65759
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, X+96915, b+48)
	a = m.M
	goto a
q:
	U = 3
	V = l2 & U
	if V == U {
		L = l2
		goto A
	}
	I = b + 128 + l2<<2
	J = 0
B:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if aX == 0 {
		goto y
	}
	K = J + 1
	if V^K != 3 {
		I = I + 4
		J = K
		goto B
	}
	L = l2 + K
A:
	if uint32(l2) < 3 {
		goto i
	}
	f = b + 128 + L<<2
	g = L
C:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY == 0 {
		j = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aZ != 0 {
		goto D
	}
	j = g + 1
	goto b
t:
	H = 0
	aV = m.G1
	aW = Fn6687(m, l3, Q, b+96, H, b+128, l2, l, aV+65759, H)
	a = m.M
	if aW < H {
		goto a
	}
	goto q
n:
	if l2 != 3 {
		goto v
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 65759
	aO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, G+96915, b)
	a = m.M
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	F = 0
	aM = m.G1
	aN = Fn6687(m, l3, Q, b+96, F, b+128, l2, l, aM+65759, F)
	a = m.M
	if aN < F {
		goto a
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto q
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	goto o
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	goto p
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a0 == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a1 == 0 {
		goto x
	}
	W = g + 4
	if W != 3 {
		f = f + 16
		g = W
		goto C
	}
	goto i
z:
	Y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[128])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129])))
	if Z < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 32 {
		goto r
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[129]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+961620+ab<<2)+uint32(_consts[130])))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	a8 = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
L:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	q = Fn6695(m, bb, ba+3540, bc, c, bd, be, bf)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		d = q
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al == 0 {
		aq = c
		ar = q
		goto s
	}
	d = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		k = d
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		k = d
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
s:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	d = ar
	goto e
j:
	am = m.G1
	Fn6255(m, am+65722, 2381, am+2714)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		d = 0
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	ap = 0
	if ao != 0 {
		d = ap
		goto e
	}
	aq = i
	ar = ap
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ac = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto H
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto j
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto j
}
func Fn8118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, a6, b, U, V, h, a7, F, G, W, X, Y, a8, a9, e, Z int32
	var aa, ab, ac, ad, ae, af, ag, v, ah, f, i, ai, w, ba, bb, bc int32
	var aj, ak, al, d, am, an, ao, ap, bd, be, aq, ar, as, x, bf, at int32
	var H, c, y, j, k, bg, bh, au, bi, I, av, J, aw, ax, K, L int32
	var ay, az, bj, bk, bl, aA, aB, aC, aD, g, aE, aF, aG, bm, N, bn int32
	var s, aH, aI, bo, bp, bq, aJ, l, aK, aL, aM, aN, aO, aP, O, z int32
	var P, Q, aQ, aR, n, o, p, aS, aT, A, B, R, S, T, aU, q int32
	var t, r, aV, aW, aX, aY, C, aZ, a0, a1, a2, D, br, bs, bt, a3 int32
	var a4, a5, u int32
	var bu int64
	_, _ = bc, bt
	E = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	U = 1
	if U < l2 {
		goto A
	}
	V = U
B:
	h = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if h == 0 {
		u = E
		goto b
	}
	a7 = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	if l2 == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
C:
	X = 1
	if l2 < X {
		goto E
	}
	Y = X
F:
	a8 = m.G1
	a9 = Fn8089(m, l3, l1+l2<<2, b+64, b+76, Y, F, a8+11087)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a9 < 0 {
		goto G
	}
	if 0 < l2 {
		f = e
		goto d
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto H
	}
	aa = l2
	ab = Z
I:
	if e == 0 {
		goto l
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto I
	}
	ae = ac
H:
	if uint32(l2+6) < 7 {
		f = e
		goto d
	}
	af = ae + -1
J:
	if e == 0 {
		goto l
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto J
	}
	f = e
d:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto K
	}
	ai = 0
	R = 132
	S = ai
	T = ai
m:
	aU = m.G1
	Fn8042(m, aU+11073, R, aU+1882)
	a = m.M
	q = S
	t = 0
	r = T
n:
	if r == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if q == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		u = t
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		u = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = t
b:
	m.G0 = b + 80
	return u
A:
	V = l2
	goto B
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	a5 = m.G1
	Fn8042(m, a5+11073, 121, a5+1882)
	a = m.M
	u = E
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 11087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 107423
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+106803, b+32)
	a = m.M
	goto a
K:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	d = m.Env.PyNumber_Add(m, i, h)
	a = m.M
	if d != 0 {
		goto M
	}
	am = 0
	O = 132
	z = i
	P = am
	Q = am
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if P == 0 {
		A = O
		B = Q
		goto h
	}
	n = O
	o = P
	p = Q
i:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		A = n
		B = p
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		A = n
		B = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = n
	B = p
h:
	R = A
	S = B
	T = d
	goto m
G:
	if e == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 11087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107423
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, w+106803, b)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	f = v
	goto d
E:
	Y = l2
	goto F
M:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G11
	if ap == bd {
		goto Q
	}
	be = m.G13
	if ap != be {
		goto R
	}
Q:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		H = aq
		c = d
		y = aq
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
	as = 0
	H = as
	c = d
	y = as
r:
	j = H
	k = 0
S:
	if y != 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg != bh {
		goto U
	}
	if au <= j {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(bi+j<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av < 1073741824 {
		ax = av
		K = I
		goto s
	}
	L = I
t:
	aD = j + 1
	g = L
V:
	if k == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aG = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[136])))
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[137])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bm, N, bn)
	a = m.M
	if s == 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		l = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
	l = s
u:
	aK = m.Env.PyObject_IsInstance(m, g, l)
	a = m.M
	if aK != -1 {
		goto X
	}
	O = 134
	z = l
	P = c
	Q = g
	goto N
R:
	x = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if x == 0 {
		R = 133
		S = 0
		T = d
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	if at != 0 {
		H = -1
		c = x
		y = at
		goto r
	}
	n = 133
	o = x
	p = 0
	goto i
v:
	n = 134
	o = c
	p = g
	goto i
w:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	q = g
	t = g
	r = d
	goto n
c:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
Z:
	q = k
	t = f
	r = d
	goto n
T:
	ay = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ay != 0 {
		aD = j
		g = ay
		goto V
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto c
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn8105(m, az, bk)
	a = m.M
	if bl != 0 {
		goto aa
	}
	n = 133
	o = c
	p = k
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
	L = K
	goto t
U:
	if au <= j {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		L = J
		goto t
	}
	ax = aw
	K = J
	goto s
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
W:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aI, bp)
	a = m.M
	if bq == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn8044(m, N)
	a = m.M
	if aJ == 0 {
		goto v
	}
	l = aJ
	goto u
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aK != 0 {
		j = aD
		k = g
		goto S
	}
	goto w
	goto w
}
func Fn8388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 71397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+106803, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn8163(m, aQ+71189, 143, aQ+1010)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 71397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+106803, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[141])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[142])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 72 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[142]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+979972+aj<<2)+2372))
	base.MemoryFill(m, o, int32(0), int32(72))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	p = Fn8375(m, ba, a9+4674, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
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
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn8352(m, l3, Q, b+64, b+96, l2, k, aZ+71397)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn8352(m, l3, Q, b+64, b+96, l2, k, aU+71397)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn8163(m, au+71189, 143, au+1010)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, b, c, bf, bg, bh, bi, bj, i, W, bk, bl, bm, y, bn, bo int32
	var X, Y, z, bp, Z, J, A, aa, ab, ac, ad, bq, j, K, f, br int32
	var ae, bs, L, af, N, ag, ah, O, P, ai, o, Q, aj, ak, bt, bu int32
	var bv, p, al, am, an, ao, ap, aq, g, ar, as, B, at, au, av, bw int32
	var R, bx, r, aw, ax, by, bz, bA, ay, e, bB, az, bC, aA, bD, bE int32
	var d, aB, aC, bF, aD, h, aE, bG, aF, bH, aG, bI, bJ, bK, aH, s int32
	var aI, aJ, bL, bM, S, T, aK, aL, aM, aN, aO, q, t, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, C, aY, aZ, a0, a1, bN, bO, bP, bQ, D int32
	var a2, a3, a4, u, v, w, x, E, F, G, H, a5, a6, k, l, n int32
	var a7, a8, a9, ba, bb, bc, U, bR, bd, I, V int32
	_, _ = bm, bQ
	be = m.G0
	b = be - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bf {
	case 0:
		goto A
	case 1:
		goto B
	default:
		V = 0
	}
m:
	m.G0 = b + 32
	return V
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8174(m, l0)
	a = m.M
	V = I
	goto m
a:
	U = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bR == U {
		I = U
		goto b
	}
	bd = m.G1
	Fn8377(m)
	a = m.M
	Fn8163(m, bd+37159, 381, bd+1010)
	a = m.M
	I = U
	goto b
c:
	if k == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		k = E
		l = G
		n = H
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		k = E
		l = G
		n = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = E
	l = G
	n = H
	goto c
d:
	if v == 0 {
		k = u
		l = w
		n = x
		goto c
	}
	E = u
	F = v
	G = w
	H = x
	goto n
o:
	a4 = 0
	u = a2
	v = a3
	w = a4
	x = a4
	goto d
e:
	a2 = 0
	a3 = D
	goto o
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	if B == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	av = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[148])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[149])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if r == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		e = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	e = r
q:
	bB = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[150])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aA == 0 {
		goto D
	}
	bD = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	d = bD
E:
	if d == 0 {
		a2 = e
		a3 = g
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bF = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if h != 0 {
		goto F
	}
	a0 = bF + 59568
	a1 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	bN = m.G1
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+67870, b+16)
	a = m.M
	u = 0
	v = g
	w = a1
	x = d
	goto d
f:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		I = an
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	I = ap
	goto b
t:
	aj = m.T0[Q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aj != 0 {
		aq = ai
		g = o
		ar = aj
		as = Q
		goto p
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		p = o
		goto f
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn8197(m, ak, bu)
	a = m.M
	if bv == 0 {
		D = o
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	p = o
	goto f
j:
	br = m.G11
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K != br {
		goto H
	}
	if ae <= j {
		p = f
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bs+j<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if af < 1073741824 {
		ah = af
		O = L
		goto u
	}
	P = L
v:
	aq = j + 1
	g = f
	ar = P
	as = 0
	goto p
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	if l2 != 0 {
		goto I
	}
	ab = 0
	u = ab
	v = A
	w = ab
	x = aa
	goto d
A:
	bg = m.G5
	if l2 == bg {
		goto J
	}
	if l2 == 0 {
		goto a
	}
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+38801)
	a = m.M
	goto a
J:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		W = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = W + 98613
		bk = m.G43
		bl = *(*int32)(unsafe.Add(a, uint32(bk)))
		bm = m.Env.PyErr_Format(m, bl, W+10539, b)
		a = m.M
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bn = m.G11
	if y == bn {
		goto K
	}
	bo = m.G13
	if y != bo {
		goto L
	}
K:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		j = X
		K = y
		f = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	j = X
	K = y
	f = i
	goto j
L:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	if Z != 0 {
		ai = -1
		o = z
		Q = Z
		goto t
	}
	J = 0
	E = J
	F = z
	G = J
	H = J
	goto n
I:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad != 0 {
		ai = ac
		o = A
		Q = ad
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = ac
	K = bq
	f = A
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
	P = O
	goto v
H:
	if ae <= j {
		p = f
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+j<<2+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		P = N
		goto v
	}
	ah = ag
	O = N
	goto u
C:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto M
	}
	by = m.G20
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ax, bz)
	a = m.M
	if bA == 0 {
		D = g
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ay = Fn8166(m, R)
	a = m.M
	if ay == 0 {
		D = g
		goto e
	}
	e = ay
	goto q
D:
	bE = m.Env.PyObject_GetAttr(m, e, az)
	a = m.M
	d = bE
	goto E
F:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		aF = aD
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = bG
N:
	bH = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if aG == 0 {
		a0 = bH + 14636
		a1 = h
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	aH = 0
	s = m.Env.PyObject_VectorcallMethod(m, bK, b+20, int32(-2147483645), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if s == 0 {
		u = aH
		v = g
		w = 0
		x = d
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G32
	if bL == bM {
		goto O
	}
	aO = b + 24
	q = 0
	t = d
	aP = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	aQ = 0
	aR = Fn8156(m, t, aO, aP, aQ)
	a = m.M
	if q == aQ {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if aR == 0 {
		D = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	V = aR
	goto m
O:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
R:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aO = b + 20
	q = T
	t = S
	aP = 2
	goto P
}
func Fn8560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, n, C, h, o, D, p, b, E, F, G, H, I, f, q int32
	var r, J, g, i, s, t, u, v, w, d, x, j, k, l, K, L int32
	var y, z, N, O, c, P, Q int32
	var e float64
	A = m.G5
	if l1 != A {
		goto e
	}
	B = m.G5
	if l0 != B {
		goto c
	}
	return 1
b:
	return 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(P-Q == 0)
a:
	return c
c:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	O = Fn8561(m, N)
	a = m.M
	c = O
	goto a
e:
	if l0 == l1 {
		c = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G25
	if n != C {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto h
	}
	o = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(e, base.F64_convert_i32_s(D*(o-h&3))) != 0 {
		c = o
		goto a
	}
	goto b
g:
	J = m.G27
	if n != J {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != i {
		goto i
	}
	d = int32(uint32(g) >> 3)
j:
	if d == 0 {
		c = 1
		goto a
	}
	if d == 1 {
		goto f
	}
	x = d<<2 + 8
	j = l0 + x
	k = l1 + x
	l = d
k:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	y = K - L
	if uint32(l) < 2 {
		goto l
	}
	z = -4
	if y == 0 {
		j = j + z
		k = k + z
		l = l + -1
		goto k
	}
l:
	return base.B2i32(y == 0)
h:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		goto b
	}
	p = h & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto m
	}
	if 1 < uint32(p) {
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
n:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto o
	}
	return -1
m:
	if p == 0 {
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto n
o:
	E = m.G26
	if b == E {
		goto d
	}
	F = m.G14
	if b == F {
		goto d
	}
	G = m.G5
	if b != G {
		goto p
	}
d:
	H = m.G26
	f = base.B2i32(b == H)
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = f
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return f
p:
	I = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	f = I
	goto q
i:
	s = 3
	t = g & s
	if t != i&s {
		return 0
	}
	u = 0
	v = 3
	w = int32(uint32(g) >> (uint(v) % 32))
	if base.B2i32(w-int32(uint32(i)>>(uint(v)%32)) != u)&base.B2i32(t != 1) != 0 {
		c = u
		goto a
	}
	d = w
	goto j
}
func Fn8838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, N, aL, o, O, z, P, A, Q, aM, aN, B, R, C, S int32
	var p, aO, aP, aQ, aR, aS, T, D, E, U, aT, V, W, F, g, h int32
	var aU, aV, aW, aX, X, Y, c, aY, G, aZ, k, Z, aa, a0, a1, a2 int32
	var ab, e, a3, ac, q, ad, r, ae, a4, af, a5, ag, a6, a7, d, a8 int32
	var ah, a9, ai, ba, bb, i, bc, bd, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, j, ay, az, aA, be, s, H, aB, I int32
	var t, J, bf, K, L, u, aC, f, v, aD, aE, l, w, bg, bh, bi int32
	var x, aF, aG, y, aH, aI, aJ, n int32
	var bj int64
	_, _ = aQ, bi
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bj = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+106803, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aJ = m.G1
	Fn8606(m, aJ+81588, 1075, aJ+1614)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 81607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29060
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+106803, b+32)
	a = m.M
	goto c
A:
	l = g + 2
	goto b
B:
	l = g + 3
	goto b
f:
	Y = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[154])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[155])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aY, G, aZ)
	a = m.M
	if k == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	e = k
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = Fn8833(m, a3, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac < 0 {
		goto D
	}
	if 1073741823 < q {
		goto n
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac == 0 {
		goto E
	}
	if r <= 1073741823 {
		goto F
	}
	f = c
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = f
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		n = f
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = f
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto G
	}
	D = l2
	E = b + 56 + l2<<2
	U = T
H:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT == 0 {
		l = D
		goto b
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto H
	}
	F = V
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 56 + F<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU == 0 {
		l = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aV != 0 {
		goto J
	}
	l = g + 1
	goto b
x:
	aR = m.G1
	aS = Fn8707(m, l3, O, b+64, b+56, l2, o, aR+81607)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aM = m.G1
	aN = Fn8707(m, l3, O, b+64, b+56, l2, o, aM+81607)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
J:
	aW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aW == 0 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aX == 0 {
		goto B
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto I
	}
	goto f
p:
	if 1073741823 < K {
		f = u
		goto g
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aC
	if aC != 0 {
		f = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = u
	goto g
i:
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	K = bf
	L = t
	u = J
	goto p
j:
	aB = m.G1
	Fn8606(m, aB+81588, H, aB+1614)
	a = m.M
	I = 0
	if s == I {
		f = I
		goto g
	}
	t = s
	J = I
	goto i
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto q
	}
	a0 = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, aa, a1)
	a = m.M
	if a2 != 0 {
		goto O
	}
	s = c
	H = 1076
	goto j
q:
	ab = Fn8602(m, G)
	a = m.M
	if ab != 0 {
		e = ab
		goto m
	}
	s = c
	H = 1076
	goto j
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
r:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = be
	H = aA
	goto j
a:
	ay = m.G1
	Fn8606(m, ay+81588, j, ay+1614)
	a = m.M
	t = c
	J = 0
	goto i
P:
	aw = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	ax = 1076
	if aw == 0 {
		az = e
		aA = ax
		goto r
	}
	j = ax
	goto a
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	as = 1078
	if d == 0 {
		j = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		j = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 1078
	if au != 0 {
		j = av
		goto a
	}
	az = d
	aA = av
	goto r
D:
	if q <= 1073741823 {
		goto P
	}
	j = 1076
	goto a
E:
	if 1073741823 < r {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
Q:
	a4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[156])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ag == 0 {
		goto R
	}
	a6 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = a6
S:
	if d == 0 {
		goto s
	}
	a8 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[157])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ai == 0 {
		goto T
	}
	ba = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	i = ba
U:
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if aj != 0 {
		t = c
		J = aj
		goto i
	}
	j = 1078
	goto a
F:
	ae = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	K = ae
	L = c
	u = c
	goto p
R:
	a7 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = a7
	goto S
T:
	bb = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	i = bb
	goto U
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, e, C, O, a2, a3, a4, P, Q, q, R, a5, S, T, U, a6 int32
	var V, W, G, a7, a8, X, Y, H, a9, ba, d, I, bb, bc, b, Z int32
	var bd, aa, be, ab, bf, bg, c, J, v, ac, ad, ae, bh, K, bi, w int32
	var af, ag, bj, bk, bl, ah, u, bm, bn, L, ai, aj, ak, al, am, an int32
	var ao, r, ap, bo, bp, bq, s, aq, br, bs, D, ar, as, at, au, av int32
	var aw, ax, ay, i, j, bt, az, bu, bv, bw, E, k, N, bx, aA, by int32
	var bz, aB, bA, bB, bC, bD, aC, aD, aE, aF, aG, aH, l, n, o, p int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, f, g, h, x, y, z int32
	var aS, A, F, B, aT, aU, aV, aW, aX, aY, aZ, a0, t int32
	_ = bw
	a1 = m.G0
	e = a1 - 32
	m.G0 = e
	if l2 == 0 {
		goto l
	}
	C = 0
	O = m.Env.PyDict_Size(m, l2)
	a = m.M
	if O < C {
		t = C
		goto b
	}
	if O == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+87)))
	if a3&4 != 0 {
		goto y
	}
	a4 = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if a4 == 0 {
		t = C
		goto b
	}
y:
	P = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if P == 0 {
		t = C
		goto b
	}
	q = P
z:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
A:
	a5 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = 0
	U = 1185
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[159])))
	V = m.Env.PyDict_Contains(m, q, a6)
	a = m.M
	if T <= V {
		goto B
	}
	W = 0
	x = W
	y = U
	z = W
d:
	aS = m.G1
	Fn8882(m, aS+41586, y, aS+1770)
	a = m.M
	A = x
	F = T
	B = z
C:
	if A == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	if B == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		t = F
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		t = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = F
b:
	m.G0 = e + 32
	return t
l:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		q = Q
		goto z
	}
	t = 0
	goto b
B:
	if V == 1 {
		goto D
	}
	G = 0
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[169])))
	X = m.Env.PyDict_Contains(m, q, a8)
	a = m.M
	if X < G {
		x = G
		y = U
		z = G
		goto d
	}
	Y = 0
	if X != 1 {
		i = Y
		j = Y
		goto e
	}
D:
	H = 0
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[160])))
	d = Fn8864(m, ba, H, H)
	a = m.M
	if d != 0 {
		goto E
	}
	x = H
	y = 1186
	z = 0
	goto d
a:
	x = h
	y = g
	z = f
	goto d
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		f = i
		g = E
		h = j
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		f = i
		g = E
		h = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = i
	g = E
	h = j
	goto a
i:
	A = j
	F = aD
	B = i
	goto C
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	if o == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if l == 0 {
		f = b
		g = n
		h = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		f = b
		g = n
		h = d
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		f = b
		g = n
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = b
	g = n
	h = d
	goto a
o:
	l = aG
	n = aH
	o = 0
	p = ao
	goto c
F:
	aG = r
	aH = 1188
	goto o
e:
	bt = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bt != 0 {
		goto G
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 73896
	bu = m.G17
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, az+67870, e)
	a = m.M
	f = i
	g = 1195
	h = j
	goto a
E:
	I = 0
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[161])))
	b = Fn8864(m, bc, I, I)
	a = m.M
	if b == 0 {
		x = d
		y = 1187
		z = I
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
H:
	bd = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[162])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ab == 0 {
		goto I
	}
	bf = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = bf
J:
	J = 0
	v = 1194
	if c != 0 {
		goto K
	}
	ac = 0
	l = ac
	n = v
	o = J
	p = ac
	goto c
I:
	bg = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bg
	goto J
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
L:
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	K = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[164])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bh, K, bi)
	a = m.M
	if w == 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		u = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	u = w
p:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	L = m.Env.PyObject_VectorcallMethod(m, bn, e+16, int32(-2147483646), int32(0))
	a = m.M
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
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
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
	ao = 0
	if L != 0 {
		goto N
	}
	aG = 0
	aH = v
	goto o
M:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto t
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ag, bk)
	a = m.M
	if bl != 0 {
		goto O
	}
	l = c
	n = v
	o = J
	p = c
	goto c
t:
	ah = Fn8880(m, K)
	a = m.M
	if ah != 0 {
		u = ah
		goto p
	}
	l = c
	n = v
	o = J
	p = c
	goto c
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
N:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		l = 0
		n = v
		o = L
		p = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	ap = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	bp = m.G49
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bq
	s = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[167])))
	if s == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
P:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[168])))
	D = m.Env.PyObject_VectorcallMethod(m, bs, e+16, int32(-2147483645), s)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if D == 0 {
		f = b
		g = 1188
		h = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		i = b
		j = d
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay
	if ay != 0 {
		i = b
		j = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = b
	j = d
	goto e
G:
	E = 1195
	k = m.Env.PyDict_Copy(m, q)
	a = m.M
	if k == 0 {
		f = i
		g = E
		h = j
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+64))
	if aA == 0 {
		goto Q
	}
	by = m.G1
	bz = m.Env.Py_EnterRecursiveCall(m, by+14034)
	a = m.M
	if bz != 0 {
		goto f
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, N, l1, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		aD = aB
		goto x
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA != 0 {
		goto f
	}
	bB = m.G1
	bC = m.G24
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+53319)
	a = m.M
	goto f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto i
Q:
	aC = m.Env.PyObject_Call(m, N, l1, k)
	a = m.M
	if aC == 0 {
		goto f
	}
	aD = aC
	goto x
}
func Fn10468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aT, b, R, E, F, S, G, T, H, U, aU, aV, V, aW, W int32
	var aX, X, I, Y, aY, p, Z, J, aZ, q, a0, a1, a2, r, aa, ab int32
	var s, ac, ad, t, ae, K, L, N, af, a3, ag, a4, ah, O, a5, u int32
	var ai, v, w, a6, P, k, x, a7, a8, a9, Q, aj, f, ba, ak, al int32
	var am, bb, bc, bd, y, an, ao, z, ap, aq, ar, c, be, as, bf, at int32
	var bg, bh, e, au, av, g, aw, ax, bi, A, bj, bk, bl, ay, d, az int32
	var aA, bm, bn, aB, bo, bp, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var h, i, j, aM, l, B, aN, aO, C, aP, aQ, D, aR, aS, n int32
	var bq, br int64
	_, _, _ = a2, ba, bd
	o = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == o {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7485
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ak = f + 7696
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 1 {
		goto A
	}
	al = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	if l2 < 1 {
		goto C
	}
	am = f + 29060
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, f+106803, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ar = m.G1
	Fn10331(m, ar+7434, 386, ar+2132)
	a = m.M
	n = 0
c:
	m.G0 = b + 96
	return n
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		n = l
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		n = l
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
a:
	Fn10305(m, j)
	a = m.M
	Fn10305(m, h)
	a = m.M
	Fn10305(m, i)
	a = m.M
	aM = m.G1
	Fn10331(m, aM+7434, 387, aM+2132)
	a = m.M
	l = k
	goto n
o:
	be = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[174])))
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if at == 0 {
		goto E
	}
	bg = m.T0[at].(func(*base.Module, int32, int32) int32)(m, P, as)
	a = m.M
	e = bg
F:
	if e != 0 {
		goto G
	}
	au = 0
	h = au
	i = au
	j = c
	goto a
d:
	a6 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = 0
	x = m.Env.PyObject_Str(m, w)
	a = m.M
	if x == k {
		h = k
		i = k
		j = k
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[173])))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = m.G33
	if a8 == a9 {
		c = x
		goto o
	}
	Q = 0
	aj = Fn10441(m, x, a7)
	a = m.M
	if aj != 0 {
		c = aj
		goto o
	}
	h = Q
	i = Q
	j = Q
	goto a
j:
	switch l2 + -1 {
	case 0:
		K = 0
		L = o
		goto p
	case 1:
		ad = o
		goto q
	case 2:
		goto H
	default:
		goto x
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto b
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
k:
	aU = m.G1
	aV = Fn10423(m, l3, l1+l2<<2, b+64, b+80, l2, E, aU+7485)
	a = m.M
	if aV < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V != 0 {
		I = V
		goto I
	}
	aW = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < W {
		goto J
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = W + 1
J:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	I = X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		J = Y
		goto K
	}
	aY = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[172])))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	J = p
K:
	if l2 != 0 {
		v = I
		w = J
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ != 0 {
		v = I
		w = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107423
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+106803, b+32)
	a = m.M
	goto e
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto l
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto m
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if K != 0 {
		O = K
		goto Q
	}
	a3 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ag {
		goto R
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
R:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	O = ah
Q:
	if L != 0 {
		v = O
		w = L
		goto d
	}
	a5 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[172])))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = O
	w = u
	goto d
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	K = t
	L = ad
	goto p
H:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ad = s
	goto q
y:
	ak = f + 8377
	goto z
A:
	al = 1
	goto B
C:
	am = f + 107423
	goto D
E:
	bh = m.Env.PyObject_GetAttr(m, P, as)
	a = m.M
	e = bh
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	g = Fn10323(m, e, b+68, -2147483647)
	a = m.M
	if g == 0 {
		h = e
		i = av
		j = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bi = m.G1
	A = m.Env.PyObject_Str(m, g)
	a = m.M
	if A == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[173])))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bl = m.G33
	if bk == bl {
		d = A
		goto V
	}
	ay = Fn10441(m, A, bj)
	a = m.M
	if ay == 0 {
		goto s
	}
	d = ay
V:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = 25
	aE = 31
	aF = 2
	aG = 7
	aH = Fn10442(m, b+64, 3, bo+bp+1, aC<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aC)>>(uint(aF)%32))&aG|(aB<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aB)>>(uint(aF)%32))&aG))
	a = m.M
	if aH != 0 {
		goto W
	}
	h = d
	i = 0
	j = c
	goto a
s:
	h = 0
	i = g
	j = c
	goto a
W:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	l = aH
	goto n
}
func Fn11085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, I, x, y, J, z, K, A, aJ, aK, L, n, N int32
	var B, aL, o, aM, aN, aO, p, O, P, q, Q, C, D, R, r, S int32
	var d, e, T, aP, U, aQ, V, aR, g, aS, W, X, Y, aT, aU, aV int32
	var s, Z, aa, ab, aW, c, aX, ac, aY, ad, aZ, a0, h, a1, a2, j int32
	var ae, af, ag, ah, ai, aj, ak, a3, E, a4, k, al, am, a5, a6, a7 int32
	var an, i, ao, ap, t, F, a8, a9, ba, aq, ar, bb, bc, G, as, at int32
	var au, u, av, aw, ax, ay, az, aA, aB, aC, f, v, aD, aE, w, aF int32
	var aG, l int32
	var bd int64
	_, _, _ = aO, aS, aV
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bd = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 20529
	aS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	W = g + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto B
	}
	X = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto D
	}
	Y = g + 29060
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, g+106803, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ab = m.G1
	Fn10762(m, ab+20491, 984, ab+3421)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
l:
	if c == 0 {
		goto m
	}
	aX = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[179])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ad == 0 {
		goto F
	}
	aZ = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	h = aZ
G:
	if h == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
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
	if j == 0 {
		goto H
	}
	ak = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[181])))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[182])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if k == 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		i = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	i = k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = b + 68
	ap = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[183])))
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[184])))
	if F != a8 {
		goto J
	}
	aq = 24
K:
	ar = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	if ar == 0 {
		goto r
	}
	bb = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ao, -2147483646, 0)
	a = m.M
	G = bb
L:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if G != 0 {
		u = G
		goto M
	}
t:
	au = m.G1
	Fn10762(m, au+20491, 997, au+3421)
	a = m.M
	u = 0
M:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		f = u
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		f = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = u
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		l = f
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		l = f
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = f
	goto b
N:
	aW = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	c = aW
	goto l
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
O:
	aP = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[178])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if V == 0 {
		goto N
	}
	aR = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	c = aR
	goto l
i:
	switch l2 + -1 {
	case 0:
		C = 0
		goto u
	case 1:
		goto P
	default:
		goto y
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
j:
	A = 0
	aJ = m.G1
	aK = Fn10951(m, l3, l1+l2<<2, b+64, A, b+56, l2, x, aJ+20529, A)
	a = m.M
	if aK < A {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L != 0 {
		B = L
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(I)+8))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	B = n
Q:
	if l2 != 0 {
		d = B
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL != 0 {
		d = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 20529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107423
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, o+106803, b+32)
	a = m.M
	goto d
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	goto j
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	if C != 0 {
		d = C
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(I)+8))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	d = r
	goto c
P:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	C = q
	goto u
z:
	W = g + 8377
	goto A
B:
	X = 1
	goto C
D:
	Y = g + 107423
	goto E
v:
	f = 0
	goto f
H:
	aC = m.G1
	Fn10762(m, aC+20491, 996, aC+3421)
	a = m.M
	goto v
m:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aB = m.G1
	Fn10762(m, aB+20491, 996, aB+3421)
	a = m.M
	goto v
F:
	a0 = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	h = a0
	goto G
I:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto X
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, am, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	an = Fn10769(m, E)
	a = m.M
	if an == 0 {
		goto t
	}
	i = an
	goto q
r:
	bc = m.Env.PyObject_VectorcallDict(m, t, ao, int32(-2147483646), int32(0))
	a = m.M
	G = bc
	goto L
J:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a9&8 == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aq = ba
	goto K
}
func Fn11762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, E, aE, o, F, u, G, v, H, aF, aG, w, I, x, J int32
	var p, aH, aI, aJ, aK, aL, K, y, z, L, aM, N, O, A, g, h int32
	var aN, aO, aP, aQ, P, e, i, f, aR, aS, aT, Q, R, S, q, B int32
	var aU, aV, aW, T, U, aX, aY, d, V, W, X, Y, aZ, a0, c, Z int32
	var C, aa, ab, ac, ad, ae, af, a1, a2, j, ag, ah, a3, a4, ai, aj int32
	var ak, al, am, an, ao, ap, D, aq, ar, as, at, k, au, av, aw, ax int32
	var l, r, a5, a6, a7, s, ay, az, t, aA, aB, aC, n int32
	var a8 int64
	_, _ = aJ, a7
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 88795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+106803, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aC = m.G1
	Fn11697(m, aC+88670, 82, aC+934)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 88795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29060
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, r+106803, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aR = m.G1
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+53166)
	a = m.M
a:
	at = m.G1
	Fn11697(m, at+88670, 83, at+934)
	a = m.M
	k = 0
y:
	if i == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if e == 0 {
		n = k
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		n = k
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
	goto e
l:
	K = (2 - l2) & 3
	if K == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 56 + l2<<2
	L = K
A:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if aM == 0 {
		l = y
		goto b
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		y = N
		z = z + 4
		L = O
		goto A
	}
	A = N
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = A
	h = b + 56 + A<<2
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		l = g
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aO != 0 {
		goto C
	}
	l = g + 1
	goto b
s:
	aK = m.G1
	aL = Fn11737(m, l3, F, b+64, b+56, l2, o, aK+88795)
	a = m.M
	if aL < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aF = m.G1
	aG = Fn11737(m, l3, F, b+64, b+56, l2, o, aF+88795)
	a = m.M
	if aG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
C:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aQ == 0 {
		goto w
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto B
	}
	goto f
x:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[187])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[188])))
	if B != aU {
		goto I
	}
	T = 24
J:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto m
	}
	aX = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	d = aX
K:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
L:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto i
	}
	C = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		ab = C
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
M:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
O:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483647), af)
	a = m.M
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
	if j == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ai == 0 {
		goto a
	}
	k = ai
	goto y
m:
	aY = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	d = aY
	goto K
I:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aV&8 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+28))
	T = aW
	goto J
P:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto a
	}
	D = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ar = D
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq
Q:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn12020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, i, q, aN, aO, aP, r, R int32
	var c, S, o, aQ, E, j, aR, T, F, s, aS, aT, aU, U, V, W int32
	var G, X, aV, H, d, e, Y, Z, aW, aX, k, aa, ab, aY, ac, t int32
	var ad, ae, af, ag, ah, ai, aj, ak, aZ, al, a0, u, v, l, f, a1 int32
	var am, a2, a3, a4, a5, a6, I, a7, an, J, ao, a8, ap, K, aq, a9 int32
	var ba, L, N, bb, w, bc, bd, p, O, be, ar, as, bf, bg, g, h int32
	var at, x, au, av, aw, ax, ay, az, y, aA, aB, z, aC, aD, A, aE int32
	var aF, bh, n, aG, aH, aI, B int32
	var bi int64
	_, _ = aP, aU
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == P {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107423
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106803, b)
	a = m.M
b:
	aI = m.G1
	Fn11819(m, aI+78341, 137, aI+1278)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aY = m.G1
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	if t == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		n = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		n = k
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		B = n
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		B = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = n
	goto g
y:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
A:
	aV = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	H = j
	d = G
	e = aV
	goto r
B:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
d:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = aQ
C:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto D
	}
	aR = m.G5
	if j != aR {
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if T != 0 {
		E = T
		goto C
	}
	F = 0
	H = F
	d = F
	e = F
	goto r
p:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	c = r
	goto d
q:
	aL = m.G1
	aM = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+78351)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto B
	}
	if l2 != 0 {
		c = i
		goto d
	}
	if i != 0 {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107423
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+106803, b+32)
	a = m.M
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto q
x:
	aj = 148
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a0 = m.G40
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1278
a:
	at = *(*int32)(unsafe.Add(a, uint32(o)+92))
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	if x == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bh = m.G1
	Fn11819(m, bh+78341, g, h)
	a = m.M
	n = 0
	goto c
F:
	if k != 0 {
		goto G
	}
	u = 148
H:
	if k != 0 {
		goto I
	}
	v = aY + 1278
J:
	l = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l == f {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if am&67108864 == 0 {
		goto K
	}
	a2 = Fn12017(m, l, f)
	a = m.M
	L = a2
t:
	if L != 0 {
		goto e
	}
	g = u
	h = v
	goto a
G:
	u = 0
	goto H
I:
	v = 0
	goto J
e:
	N = m.G1
	Fn11819(m, N+78341, u, v)
	a = m.M
	Fn12018(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 150
	bc = m.G34
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn11812(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1278
	goto a
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < a4 {
		goto f
	}
	if -1 < am {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if a5&1073741824 == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a6&64 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if I == 0 {
		goto M
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= an {
		goto N
	}
	g = aj
	h = a7 + 1278
	goto a
f:
	ba = m.Env.PyErr_GivenExceptionMatches(m, l, f)
	a = m.M
	L = ba
	goto t
M:
	K = l
O:
	if K == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aq == f {
		goto e
	}
	K = aq
	goto O
N:
	J = I + 16
	ao = an
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == f {
		goto e
	}
	ap = ao + -1
	if ap != 0 {
		J = J + 4
		ao = ap
		goto Q
	}
	g = u
	h = v
	goto a
P:
	a9 = m.G23
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn11853(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1278
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1278
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1278
	goto a
}
func Fn12134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aR, b, c, aS, aT, S, B, aU, aV, aW, aX, T, C, aY, U int32
	var aZ, a0, g, a1, a2, V, W, X, a3, t, D, Y, u, Z, a4, aa int32
	var E, a5, ab, a6, a7, f, a8, a9, F, ac, ad, G, H, v, ae, i int32
	var af, ba, bb, l, I, ag, ah, ai, bc, bd, be, bf, bg, bh, bi, bj int32
	var aj, ak, bk, J, al, am, an, bl, n, o, bm, ao, bn, bo, bp, K int32
	var bq, br, ap, bs, aq, bt, bu, bv, bw, k, ar, as, L, p, bx, w int32
	var at, au, h, r, s, av, by, bz, bA, aw, bB, bC, bD, bE, N, x int32
	var ax, ay, q, az, bF, bG, bH, O, aA, aB, y, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, d, e, z, aK, aL, aM, aN, j, P, bI, aO, A, Q int32
	var bJ, bK, aP, aQ int64
	var bL float64
	R = 0
	aR = m.G0
	b = aR - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto v
	case 1:
		goto w
	default:
		Q = R
	}
l:
	m.G0 = b + 16
	return Q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11830(m, l0)
	a = m.M
	Q = A
	goto l
b:
	P = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == P {
		A = P
		goto d
	}
	aO = m.G1
	Fn12027(m)
	a = m.M
	Fn11819(m, aO+15415, j, aO+1278)
	a = m.M
	A = P
	goto d
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if e == 0 {
		j = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		j = d
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	goto b
m:
	d = 687
	e = aJ
	goto a
e:
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		goto x
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto n
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn11842(m, av, bz)
	a = m.M
	if bA != 0 {
		goto y
	}
	d = 686
	e = h
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	ao = b + 4
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[198])))
	bp = m.G41
	K = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bo != K {
		goto z
	}
	ap = 24
A:
	bs = m.G41
	aq = *(*int32)(unsafe.Add(a, uint32(bs+ap)))
	if aq == 0 {
		goto o
	}
	bt = m.G41
	bu = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bt, ao, -2147483646, 0)
	a = m.M
	k = bu
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	L = 686
	if k != 0 {
		goto C
	}
	d = L
	e = 0
	goto a
c:
	if n != 0 {
		o = n
		goto g
	}
	d = 686
	e = 0
	goto a
D:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ah != 0 {
		goto E
	}
	an = am
F:
	bl = m.Env.PyLong_FromLong(m, an+1)
	a = m.M
	n = bl
	goto c
G:
	J = 685
	if 1073741823 < G {
		j = J
		goto b
	}
	al = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		j = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = J
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	if l2 == ak {
		aJ = aj
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = aj
	r = bk
	goto e
v:
	aT = m.G5
	if l2 == aT {
		goto H
	}
	S = 677
	B = 0
	if l2 == B {
		d = S
		e = B
		goto a
	}
	aU = m.G1
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+38801)
	a = m.M
	d = S
	e = B
	goto a
H:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[195])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto I
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, C, T)
	a = m.M
	g = aZ
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto K
	}
	j = 684
	goto b
I:
	a0 = m.Env.PyObject_GetAttr(m, C, T)
	a = m.M
	g = a0
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = m.G27
	if a1 != a2 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V <= 1073741823 {
		goto M
	}
	u = g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	a4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[196])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ab == Z {
		goto N
	}
	a6 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, E, aa)
	a = m.M
	f = a6
O:
	if f != 0 {
		goto P
	}
	d = 685
	e = 0
	goto a
q:
	if 1073741823 < D {
		u = t
		goto h
	}
	Y = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		u = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = t
	goto h
L:
	X = m.Env.PyNumber_Long(m, g)
	a = m.M
	if X != 0 {
		goto Q
	}
	d = 684
	e = 0
	goto a
M:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	t = g
	D = W
	goto q
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	t = X
	D = a3
	goto q
N:
	a7 = m.Env.PyObject_GetAttr(m, E, aa)
	a = m.M
	f = a7
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G27
	if a8 != a9 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto S
	}
	H = f
	v = F
r:
	if 1073741823 < v {
		goto s
	}
	ae = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = m.G27
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[197])))
	if af != ba {
		goto T
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if I&1 == 0 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		o = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	o = l
	goto g
R:
	ad = m.Env.PyNumber_Long(m, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if ad == 0 {
		goto G
	}
	H = ad
	v = G
	goto r
S:
	ac = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	H = f
	v = ac
	goto r
T:
	bh = m.G25
	if af != bh {
		goto V
	}
	bL = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bL, float64(1)))
	a = m.M
	n = bi
	goto c
U:
	ah = I & 2
	ai = int32(uint32(I) >> 3)
	if ai == 1 {
		goto D
	}
	if ai != 2 {
		goto W
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	aP = bJ<<30 | bK
	if ah != 0 {
		goto X
	}
	aQ = aP
Y:
	bc = m.Env.PyLong_FromLongLong(m, aQ+1)
	a = m.M
	n = bc
	goto c
W:
	bd = m.G27
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, i, l)
	a = m.M
	n = bg
	goto c
X:
	aQ = 0 - aP
	goto Y
V:
	bj = m.Env.PyNumber_Add(m, i, l)
	a = m.M
	n = bj
	goto c
E:
	an = 0 - am
	goto F
o:
	bv = m.G41
	bw = m.Env.PyObject_VectorcallDict(m, bv, ao, int32(-2147483646), int32(0))
	a = m.M
	k = bw
	goto B
z:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bq&8 == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ap = br
	goto A
C:
	p = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if p == 0 {
		d = L
		e = 0
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	if w == 0 {
		d = L
		e = p
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		h = p
		r = w
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		h = p
		r = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = p
	r = w
	goto e
n:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		goto d
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	goto d
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
x:
	aw = m.G5
	if s == aw {
		N = aw
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bC = m.G27
	if bB == bC {
		N = s
		goto i
	}
	bD = Fn12135(m, b+12)
	a = m.M
	if 0 <= bD {
		goto Z
	}
	d = 686
	e = h
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	if x == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	O = m.Env.PyObject_VectorcallMethod(m, bH, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if O == 0 {
		aJ = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = O
	goto l
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = bE
	goto i
}
func Fn12137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, aQ, b, c, aR, aS, R, B, aT, aU, aV, aW, S, C, aX, T int32
	var aY, aZ, g, a0, a1, U, V, W, a2, t, D, X, u, Y, a3, Z int32
	var E, a4, aa, a5, a6, f, a7, a8, F, ab, ac, G, v, h, ad, ae int32
	var a9, ba, l, H, af, ag, ah, bb, bc, bd, be, bf, bg, bh, bi, ai int32
	var aj, bj, I, ak, al, am, bk, n, o, bl, an, bm, bn, bo, J, bp int32
	var bq, ao, br, ap, bs, bt, bu, bv, k, aq, ar, K, p, bw, w, as int32
	var at, i, r, s, au, bx, by, bz, av, bA, bB, bC, bD, L, x, aw int32
	var ax, q, ay, bE, bF, bG, N, az, aA, y, aB, aC, aD, aE, aF, aG int32
	var aH, aI, d, e, z, aJ, aK, aL, aM, j, O, bH, aN, A, P int32
	var bI, bJ, aO, aP int64
	var bK float64
	Q = 0
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aR {
	case 0:
		goto v
	case 1:
		goto w
	default:
		P = Q
	}
l:
	m.G0 = b + 16
	return P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11830(m, l0)
	a = m.M
	P = A
	goto l
b:
	O = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bH == O {
		A = O
		goto d
	}
	aN = m.G1
	Fn12027(m)
	a = m.M
	Fn11819(m, aN+91516, j, aN+1278)
	a = m.M
	A = O
	goto d
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if e == 0 {
		j = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		j = d
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	goto b
m:
	d = 693
	e = aI
	goto a
e:
	s = m.T0[r].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		goto x
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto n
	}
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn11842(m, au, by)
	a = m.M
	if bz != 0 {
		goto y
	}
	d = 692
	e = i
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	an = b + 4
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[198])))
	bo = m.G41
	J = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bn != J {
		goto z
	}
	ao = 24
A:
	br = m.G41
	ap = *(*int32)(unsafe.Add(a, uint32(br+ao)))
	if ap == 0 {
		goto o
	}
	bs = m.G41
	bt = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, bs, an, -2147483646, 0)
	a = m.M
	k = bt
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	K = 692
	if k != 0 {
		goto C
	}
	d = K
	e = 0
	goto a
c:
	if n != 0 {
		o = n
		goto g
	}
	d = 692
	e = 0
	goto a
D:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ag != 0 {
		goto E
	}
	am = al
F:
	bk = m.Env.PyLong_FromLong(m, am+1)
	a = m.M
	n = bk
	goto c
G:
	I = 691
	if 1073741823 < G {
		j = I
		goto b
	}
	ak = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		j = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = I
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	if l2 == aj {
		aI = ai
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = ai
	r = bj
	goto e
v:
	aS = m.G5
	if l2 == aS {
		goto H
	}
	R = 689
	B = 0
	if l2 == B {
		d = R
		e = B
		goto a
	}
	aT = m.G1
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+38801)
	a = m.M
	d = R
	e = B
	goto a
H:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[195])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto I
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, C, S)
	a = m.M
	g = aY
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto K
	}
	j = 690
	goto b
I:
	aZ = m.Env.PyObject_GetAttr(m, C, S)
	a = m.M
	g = aZ
	goto J
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = m.G27
	if a0 != a1 {
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U <= 1073741823 {
		goto M
	}
	u = g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	a3 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[196])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if aa == Y {
		goto N
	}
	a5 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, E, Z)
	a = m.M
	f = a5
O:
	if f != 0 {
		goto P
	}
	d = 691
	e = 0
	goto a
q:
	if 1073741823 < D {
		u = t
		goto h
	}
	X = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		u = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = t
	goto h
L:
	W = m.Env.PyNumber_Long(m, g)
	a = m.M
	if W != 0 {
		goto Q
	}
	d = 690
	e = 0
	goto a
M:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	t = g
	D = V
	goto q
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	t = W
	D = a2
	goto q
N:
	a6 = m.Env.PyObject_GetAttr(m, E, Z)
	a = m.M
	f = a6
	goto O
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = m.G27
	if a7 != a8 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto S
	}
	v = F
	h = f
r:
	if 1073741823 < v {
		goto s
	}
	ad = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = m.G27
	ba = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[197])))
	if ae != a9 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if H&1 == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		o = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	o = l
	goto g
R:
	ac = m.Env.PyNumber_Long(m, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		goto G
	}
	v = G
	h = ac
	goto r
S:
	ab = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	v = ab
	h = f
	goto r
T:
	bg = m.G25
	if ae != bg {
		goto V
	}
	bK = *(*float64)(unsafe.Add(a, uint32(h)+8))
	bh = m.Env.PyFloat_FromDouble(m, base.F64_add(bK, float64(1)))
	a = m.M
	n = bh
	goto c
U:
	ag = H & 2
	ah = int32(uint32(H) >> 3)
	if ah == 1 {
		goto D
	}
	if ah != 2 {
		goto W
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	aO = bI<<30 | bJ
	if ag != 0 {
		goto X
	}
	aP = aO
Y:
	bb = m.Env.PyLong_FromLongLong(m, aP+1)
	a = m.M
	n = bb
	goto c
W:
	bc = m.G27
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+48))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	n = bf
	goto c
X:
	aP = 0 - aO
	goto Y
V:
	bi = m.Env.PyNumber_Add(m, h, l)
	a = m.M
	n = bi
	goto c
E:
	am = 0 - al
	goto F
o:
	bu = m.G41
	bv = m.Env.PyObject_VectorcallDict(m, bu, an, int32(-2147483646), int32(0))
	a = m.M
	k = bv
	goto B
z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bp&8 == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ao = bq
	goto A
C:
	p = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if p == 0 {
		d = K
		e = 0
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if w == 0 {
		d = K
		e = p
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		i = p
		r = w
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		i = p
		r = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = p
	r = w
	goto e
n:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		A = aF
		goto d
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	A = aH
	goto d
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
x:
	av = m.G5
	if s == av {
		L = av
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = m.G27
	if bA == bB {
		L = s
		goto i
	}
	bC = Fn12135(m, b+12)
	a = m.M
	if 0 <= bC {
		goto Z
	}
	d = 692
	e = i
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	if x == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ay + 1
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	N = m.Env.PyObject_VectorcallMethod(m, bG, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if N == 0 {
		aI = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = N
	goto l
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = bD
	goto i
}
