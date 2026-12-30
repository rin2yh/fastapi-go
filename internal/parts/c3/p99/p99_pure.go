//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p98"
	"unsafe"
)

func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, K, aT, s, L, A, N, B, O, aU, aV, C, P, D, Q int32
	var t, aW, aX, aY, aZ, a0, R, E, F, S, a1, T, U, G, k, l int32
	var a2, a3, a4, a5, V, W, a6, n, a7, H, a8, p, X, Y, a9, ba int32
	var bb, Z, c, bc, aa, bd, ab, be, bf, d, bg, ac, bh, ad, bi, bj int32
	var e, bk, bl, I, J, ae, af, ag, ah, g, f, ai, aj, bm, j, ak int32
	var u, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, h, i, aC, aD, aE, aF, aG, aH, aI, o, v, aJ, aK, w int32
	var aL, aM, q, x, bn, bo, bp, y, aN, aO, z, aP, aQ, aR, r int32
	var bq int64
	_, _ = aY, bp
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+88888, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aR = m.G1
	Fn363(m, aR+81083, 360, aR+1587)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+88888, b+32)
	a = m.M
	goto d
A:
	q = k + 2
	goto b
B:
	q = k + 3
	goto b
g:
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if p == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	c = p
n:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto D
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	d = be
E:
	if d != 0 {
		goto F
	}
	h = 0
	i = c
c:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aI = m.G1
	Fn363(m, aI+81083, 362, aI+1587)
	a = m.M
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = o
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = o
	goto f
q:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto G
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 == 0 {
		q = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto H
	}
	G = T
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = G
	l = b + 56 + G<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == 0 {
		q = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a3 != 0 {
		goto J
	}
	q = k + 1
	goto b
x:
	aZ = m.G1
	a0 = Fn574(m, l3, L, b+64, b+56, l2, s, aZ+81547)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aU = m.G1
	aV = Fn574(m, l3, L, b+64, b+56, l2, s, aU+81547)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a5 == 0 {
		goto B
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto g
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto O
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn366(m, H)
	a = m.M
	if Z == 0 {
		goto a
	}
	c = Z
	goto n
D:
	bf = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	d = bf
	goto E
F:
	bg = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ad == 0 {
		goto P
	}
	bi = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, n, ac)
	a = m.M
	e = bi
Q:
	if e != 0 {
		goto R
	}
	h = 0
	i = c
	goto c
P:
	bj = m.Env.PyObject_GetAttr(m, n, ac)
	a = m.M
	e = bj
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G28
	if bk == bl {
		goto S
	}
	g = c
	f = 0
	ai = b + 64 | 4
	aj = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[6])))
	if j == 0 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
V:
	u = m.Env.PyObject_Vectorcall(m, g, ai, aj, j)
	a = m.M
	if f == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		o = ax
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	o = az
	goto p
S:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	g = I
	f = J
	ai = b + 64
	aj = 2
	goto T
U:
	if f == 0 {
		h = e
		i = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		h = e
		i = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	i = g
	goto c
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, K, aT, s, L, A, N, B, O, aU, aV, C, P, D, Q int32
	var t, aW, aX, aY, aZ, a0, R, E, F, S, a1, T, U, G, k, l int32
	var a2, a3, a4, a5, V, W, a6, n, a7, H, a8, p, X, Y, a9, ba int32
	var bb, Z, c, bc, aa, bd, ab, be, bf, d, bg, ac, bh, ad, bi, bj int32
	var e, bk, bl, I, J, ae, af, ag, ah, g, f, ai, aj, bm, j, ak int32
	var u, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, h, i, aC, aD, aE, aF, aG, aH, aI, o, v, aJ, aK, w int32
	var aL, aM, q, x, bn, bo, bp, y, aN, aO, z, aP, aQ, aR, r int32
	var bq int64
	_, _ = aY, bp
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+88888, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aR = m.G1
	Fn363(m, aR+80931, 499, aR+1587)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+88888, b+32)
	a = m.M
	goto d
A:
	q = k + 2
	goto b
B:
	q = k + 3
	goto b
g:
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if p == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	c = p
n:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto D
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	d = be
E:
	if d != 0 {
		goto F
	}
	h = 0
	i = c
c:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aI = m.G1
	Fn363(m, aI+80931, 501, aI+1587)
	a = m.M
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = o
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = o
	goto f
q:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto G
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 == 0 {
		q = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto H
	}
	G = T
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = G
	l = b + 56 + G<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == 0 {
		q = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a3 != 0 {
		goto J
	}
	q = k + 1
	goto b
x:
	aZ = m.G1
	a0 = Fn574(m, l3, L, b+64, b+56, l2, s, aZ+81547)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aU = m.G1
	aV = Fn574(m, l3, L, b+64, b+56, l2, s, aU+81547)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a5 == 0 {
		goto B
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto g
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto O
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn366(m, H)
	a = m.M
	if Z == 0 {
		goto a
	}
	c = Z
	goto n
D:
	bf = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	d = bf
	goto E
F:
	bg = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ad == 0 {
		goto P
	}
	bi = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, n, ac)
	a = m.M
	e = bi
Q:
	if e != 0 {
		goto R
	}
	h = 0
	i = c
	goto c
P:
	bj = m.Env.PyObject_GetAttr(m, n, ac)
	a = m.M
	e = bj
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G28
	if bk == bl {
		goto S
	}
	g = c
	f = 0
	ai = b + 64 | 4
	aj = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[9])))
	if j == 0 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
V:
	u = m.Env.PyObject_Vectorcall(m, g, ai, aj, j)
	a = m.M
	if f == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		o = ax
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	o = az
	goto p
S:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	g = I
	f = J
	ai = b + 64
	aj = 2
	goto T
U:
	if f == 0 {
		h = e
		i = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		h = e
		i = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	i = g
	goto c
}
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, K, aT, s, L, A, N, B, O, aU, aV, C, P, D, Q int32
	var t, aW, aX, aY, aZ, a0, R, E, F, S, a1, T, U, G, k, l int32
	var a2, a3, a4, a5, V, W, a6, n, a7, H, a8, p, X, Y, a9, ba int32
	var bb, Z, c, bc, aa, bd, ab, be, bf, d, bg, ac, bh, ad, bi, bj int32
	var e, bk, bl, I, J, ae, af, ag, ah, g, f, ai, aj, bm, j, ak int32
	var u, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, h, i, aC, aD, aE, aF, aG, aH, aI, o, v, aJ, aK, w int32
	var aL, aM, q, x, bn, bo, bp, y, aN, aO, z, aP, aQ, aR, r int32
	var bq int64
	_, _ = aY, bp
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+88888, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aR = m.G1
	Fn363(m, aR+80874, 541, aR+1587)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+88888, b+32)
	a = m.M
	goto d
A:
	q = k + 2
	goto b
B:
	q = k + 3
	goto b
g:
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if p == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	c = p
n:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto D
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, n, aa)
	a = m.M
	d = be
E:
	if d != 0 {
		goto F
	}
	h = 0
	i = c
c:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aI = m.G1
	Fn363(m, aI+80874, 543, aI+1587)
	a = m.M
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = o
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = o
	goto f
q:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto G
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 == 0 {
		q = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto H
	}
	G = T
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = G
	l = b + 56 + G<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a2 == 0 {
		q = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a3 != 0 {
		goto J
	}
	q = k + 1
	goto b
x:
	aZ = m.G1
	a0 = Fn574(m, l3, L, b+64, b+56, l2, s, aZ+81547)
	a = m.M
	if a0 < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aU = m.G1
	aV = Fn574(m, l3, L, b+64, b+56, l2, s, aU+81547)
	a = m.M
	if aV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a5 == 0 {
		goto B
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto I
	}
	goto g
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto O
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn366(m, H)
	a = m.M
	if Z == 0 {
		goto a
	}
	c = Z
	goto n
D:
	bf = m.Env.PyObject_GetAttr(m, n, aa)
	a = m.M
	d = bf
	goto E
F:
	bg = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ad == 0 {
		goto P
	}
	bi = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, n, ac)
	a = m.M
	e = bi
Q:
	if e != 0 {
		goto R
	}
	h = 0
	i = c
	goto c
P:
	bj = m.Env.PyObject_GetAttr(m, n, ac)
	a = m.M
	e = bj
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G28
	if bk == bl {
		goto S
	}
	g = c
	f = 0
	ai = b + 64 | 4
	aj = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[9])))
	if j == 0 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
V:
	u = m.Env.PyObject_Vectorcall(m, g, ai, aj, j)
	a = m.M
	if f == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		o = ax
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	o = az
	goto p
S:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	g = I
	f = J
	ai = b + 64
	aj = 2
	goto T
U:
	if f == 0 {
		h = e
		i = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		h = e
		i = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	i = g
	goto c
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, N, aY, u, O, E, P, F, Q, aZ, a0, G, R, H, S int32
	var v, a1, a2, a3, a4, a5, T, I, J, U, a6, V, W, K, j, k int32
	var a7, a8, a9, ba, X, c, Y, Z, bb, bc, d, aa, ab, ac, bd, be int32
	var bf, bg, ad, ae, af, ag, p, bh, bi, g, bj, ah, bk, ai, bl, bm int32
	var f, w, aj, bn, bo, l, h, ak, al, am, an, bp, ao, L, bq, ap int32
	var aq, i, q, ar, as, at, r, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, aM, x, y, e, aN, o int32
	var z, aO, aP, A, aQ, aR, s, B, br, bs, bt, C, aS, aT, D, aU int32
	var aV, aW, t int32
	var bu int64
	_, _ = a3, bt
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bu = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+88888, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aW = m.G1
	Fn363(m, aW+44463, 804, aW+1587)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 18628
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+88888, b+32)
	a = m.M
	goto c
y:
	s = j + 2
	goto b
z:
	s = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
A:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ac = 806
	if d == 0 {
		e = ac
		goto a
	}
	bd = m.G11
	if d == bd {
		goto n
	}
	be = m.G12
	if d == be {
		goto n
	}
	bf = m.G5
	if d != bf {
		goto B
	}
n:
	bg = m.G11
	ae = base.B2i32(d == bg)
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ae != 0 {
		goto D
	}
	p = 807
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[13])))
	g = Fn350(m, bi)
	a = m.M
	if g == 0 {
		e = p
		goto a
	}
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[14])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto E
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, g, ah)
	a = m.M
	f = bl
F:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto G
	}
	if 1073741823 < w {
		goto p
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G28
	if bn != bo {
		goto H
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
I:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
J:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[15])))
	if ao == 0 {
		goto K
	}
	aq = b + 56
	i = ao
	q = l
	ar = h
	as = 1
L:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
M:
	r = m.Env.PyObject_Vectorcall(m, q, aq, as, i)
	a = m.M
	Fn315(m, ar)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r == 0 {
		e = p
		goto a
	}
	ay = 0
	Fn404(m, r, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		e = p
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	aB = 807
	if aA == 0 {
		x = r
		y = aB
		goto g
	}
	e = aB
a:
	aN = m.G1
	Fn363(m, aN+44463, e, aN+1587)
	a = m.M
	o = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = o
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = o
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = o
	goto e
u:
	T = (2 - l2) & 3
	if T == 0 {
		K = l2
		goto N
	}
	I = l2
	J = b + 72 + l2<<2
	U = T
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == 0 {
		s = I
		goto b
	}
	V = I + 1
	W = U + -1
	if W != 0 {
		I = V
		J = J + 4
		U = W
		goto O
	}
	K = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 72 + K<<2
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		s = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto Q
	}
	s = j + 1
	goto b
v:
	a4 = m.G1
	a5 = Fn574(m, l3, O, b+56, b+72, l2, u, a4+44600)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto u
k:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aZ = m.G1
	a0 = Fn574(m, l3, O, b+56, b+72, l2, u, aZ+44600)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto z
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto P
	}
	goto f
g:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto a
h:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		e = p
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	aM = 807
	if aL != 0 {
		e = aM
		goto a
	}
	x = n
	y = aM
	goto g
V:
	n = f
	goto h
G:
	if 1073741823 < w {
		e = p
		goto a
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 807
	if aI == 0 {
		x = g
		y = aJ
		goto g
	}
	e = aJ
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG <= 1073741823 {
		goto W
	}
	n = l
	goto h
X:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = ac
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = 806
	if aE == 0 {
		x = d
		y = aF
		goto g
	}
	e = aF
	goto a
B:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ad < 0 {
		goto X
	}
	ae = ad
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		o = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	o = c
	goto t
E:
	bm = m.Env.PyObject_GetAttr(m, g, ah)
	a = m.M
	f = bm
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	if ap == L {
		goto V
	}
	aq = b + 60
	i = ap
	q = f
	ar = L
	as = -2147483648
	goto L
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		n = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = l
	goto h
}
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, N, aY, u, O, E, P, F, Q, aZ, a0, G, R, H, S int32
	var v, a1, a2, a3, a4, a5, T, I, J, U, a6, V, W, K, j, k int32
	var a7, a8, a9, ba, X, c, Y, Z, bb, bc, d, aa, ab, ac, bd, be int32
	var bf, bg, ad, ae, af, ag, p, bh, bi, g, bj, ah, bk, ai, bl, bm int32
	var f, w, aj, bn, bo, l, h, ak, al, am, an, bp, ao, L, bq, ap int32
	var aq, i, q, ar, as, at, r, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, aM, x, y, e, aN, o int32
	var z, aO, aP, A, aQ, aR, s, B, br, bs, bt, C, aS, aT, D, aU int32
	var aV, aW, t int32
	var bu int64
	_, _ = a3, bt
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bu = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+88888, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aW = m.G1
	Fn363(m, aW+44422, 822, aW+1587)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 18628
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+88888, b+32)
	a = m.M
	goto c
y:
	s = j + 2
	goto b
z:
	s = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
A:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ac = 824
	if d == 0 {
		e = ac
		goto a
	}
	bd = m.G11
	if d == bd {
		goto n
	}
	be = m.G12
	if d == be {
		goto n
	}
	bf = m.G5
	if d != bf {
		goto B
	}
n:
	bg = m.G11
	ae = base.B2i32(d == bg)
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ae != 0 {
		goto D
	}
	p = 825
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[13])))
	g = Fn350(m, bi)
	a = m.M
	if g == 0 {
		e = p
		goto a
	}
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto E
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, g, ah)
	a = m.M
	f = bl
F:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto G
	}
	if 1073741823 < w {
		goto p
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G28
	if bn != bo {
		goto H
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
I:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
J:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[15])))
	if ao == 0 {
		goto K
	}
	aq = b + 56
	i = ao
	q = l
	ar = h
	as = 1
L:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
M:
	r = m.Env.PyObject_Vectorcall(m, q, aq, as, i)
	a = m.M
	Fn315(m, ar)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r == 0 {
		e = p
		goto a
	}
	ay = 0
	Fn404(m, r, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		e = p
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	aB = 825
	if aA == 0 {
		x = r
		y = aB
		goto g
	}
	e = aB
a:
	aN = m.G1
	Fn363(m, aN+44422, e, aN+1587)
	a = m.M
	o = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = o
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = o
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = o
	goto e
u:
	T = (2 - l2) & 3
	if T == 0 {
		K = l2
		goto N
	}
	I = l2
	J = b + 72 + l2<<2
	U = T
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == 0 {
		s = I
		goto b
	}
	V = I + 1
	W = U + -1
	if W != 0 {
		I = V
		J = J + 4
		U = W
		goto O
	}
	K = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 72 + K<<2
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		s = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto Q
	}
	s = j + 1
	goto b
v:
	a4 = m.G1
	a5 = Fn574(m, l3, O, b+56, b+72, l2, u, a4+44600)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto u
k:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	aZ = m.G1
	a0 = Fn574(m, l3, O, b+56, b+72, l2, u, aZ+44600)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto z
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto P
	}
	goto f
g:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto a
h:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		e = p
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	aM = 825
	if aL != 0 {
		e = aM
		goto a
	}
	x = n
	y = aM
	goto g
V:
	n = f
	goto h
G:
	if 1073741823 < w {
		e = p
		goto a
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 825
	if aI == 0 {
		x = g
		y = aJ
		goto g
	}
	e = aJ
	goto a
K:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG <= 1073741823 {
		goto W
	}
	n = l
	goto h
X:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = ac
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = 824
	if aE == 0 {
		x = d
		y = aF
		goto g
	}
	e = aF
	goto a
B:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ad < 0 {
		goto X
	}
	ae = ad
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		o = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	o = c
	goto t
E:
	bm = m.Env.PyObject_GetAttr(m, g, ah)
	a = m.M
	f = bm
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	if ap == L {
		goto V
	}
	aq = b + 60
	i = ap
	q = f
	ar = L
	as = -2147483648
	goto L
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		n = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = l
	goto h
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, by, g, b, bz, bA, bB, bC, bD, q, ai, bE, bF, bG, aj, bH int32
	var bI, ak, al, z, bJ, am, an, ao, A, ap, bK, bL, bM, bN, aq, ar int32
	var as, at, c, B, au, av, aw, ax, R, d, r, h, C, bO, bP, ay int32
	var bQ, S, az, T, aA, aB, U, V, aC, W, aD, D, aE, aF, aG, bR int32
	var X, bS, v, aH, aI, bT, bU, bV, aJ, bW, bX, bY, aK, f, bZ, b0 int32
	var w, x, aL, aM, Y, Z, aN, aO, E, l, i, F, b1, e, aP, aQ int32
	var aR, aS, aT, b2, b3, aU, aV, aW, G, b4, aX, b5, aa, aY, aZ, a0 int32
	var a1, j, H, k, b6, b7, a2, b8, ab, a3, ac, a4, ad, a5, ae, a6 int32
	var a7, b9, ca, cb, I, J, n, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, K, bk, bl, af, bm, cc, bn, L, bo, bp, bq, s, t int32
	var u, N, O, P, br, bs, o, p, bt, bu, bv, bw, ag, cd, bx, Q int32
	var ah int32
	_ = bG
	y = 0
	by = m.G0
	g = by - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bz {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ah = y
	}
o:
	m.G0 = g + 16
	return ah
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn784(m, l0)
	a = m.M
	ah = Q
	goto o
a:
	ag = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cd == ag {
		Q = ag
		goto c
	}
	bx = m.G1
	Fn889(m)
	a = m.M
	Fn762(m, bx+22065, 454, bx+2085)
	a = m.M
	Q = ag
	goto c
d:
	if o == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if p == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
p:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		o = O
		p = P
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		o = O
		p = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	o = O
	p = P
	goto d
b:
	if s == 0 {
		o = t
		p = u
		goto d
	}
	N = s
	O = t
	P = u
	goto p
q:
	R = at
	d = au
	r = av
	h = aw
	C = ax
r:
	switch R {
	case 0:
		goto F
	default:
	}
	if C != 0 {
		goto G
	}
	j = h
	H = d
	k = r
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b6 != b7 {
		goto I
	}
	if k < a2 {
		goto J
	}
	I = H
	J = k
	n = j
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	R = 0
	d = I
	r = J
	h = n
	goto r
t:
	at = 0
	c = aq
	B = ar
	au = as
	av = y
	aw = y
	ax = y
	goto q
E:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	if l2 == A {
		s = ao
		t = A
		u = ap
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = 1
	c = ao
	B = bM
	au = bN
	av = bL
	aw = ap
	ax = bK
	goto q
D:
	bA = m.G5
	if l2 == bA {
		goto K
	}
	if l2 == 0 {
		goto a
	}
	bB = m.G1
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+22475)
	a = m.M
	goto a
K:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = ai + 82728
		bE = m.G42
		bF = *(*int32)(unsafe.Add(a, uint32(bE)))
		bG = m.Env.PyErr_Format(m, bF, ai+6390, g)
		a = m.M
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = m.G20
	if aj == bH {
		goto L
	}
	bI = m.G21
	if aj != bI {
		goto M
	}
L:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		al = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	al = 0
N:
	aq = q
	ar = al
	as = 0
	goto t
M:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bJ)+112))
	if am != 0 {
		aq = z
		ar = am
		as = -1
		goto t
	}
	an = 0
	N = z
	O = an
	P = an
	goto p
u:
	s = c
	t = 0
	u = bq
	goto b
h:
	bq = 0
	goto u
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	if K == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bm {
		bn = af
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = cc
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = bn
	goto o
e:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		Q = bc
		goto c
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	Q = be
	goto c
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
G:
	a6 = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if a6 == 0 {
		goto Q
	}
	bf = h
	bg = a6
	bh = d
	bi = r
	bj = C
	goto v
F:
	if B != 0 {
		goto R
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bO != bP {
		goto S
	}
	if ay <= d {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bQ+d<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if az < 1073741824 {
		aB = az
		U = S
		goto x
	}
	V = S
y:
	W = d + 1
	aD = V
T:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	if D == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aG = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[19])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if v == 0 {
		goto U
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		f = v
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	f = v
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G28
	if bZ == b0 {
		goto V
	}
	E = -2147483647
	l = f
	i = 0
	F = g + 12
l:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b1
	e = Fn768(m, l, F, E)
	a = m.M
	if i == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if e != 0 {
		goto W
	}
	s = c
	t = 0
	u = 0
	goto b
U:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto X
	}
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aJ, bX)
	a = m.M
	if bY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aK = Fn774(m, X)
	a = m.M
	if aK == 0 {
		goto h
	}
	f = aK
	goto z
Y:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto e
	}
	bT = m.G37
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = Fn795(m, aI, bU)
	a = m.M
	if bV != 0 {
		goto P
	}
	goto h
R:
	aC = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aC == 0 {
		goto Y
	}
	W = d
	aD = aC
	goto T
x:
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	V = U
	goto y
S:
	if ay <= d {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		V = T
		goto y
	}
	aB = aA
	U = T
	goto x
V:
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
aa:
	Y = 2
	Z = g + 8
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		E = Y
		l = w
		i = x
		F = Z
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		E = Y
		l = w
		i = x
		F = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = Y
	l = w
	i = x
	F = Z
	goto l
W:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G20
	if aT == b2 {
		goto ab
	}
	b3 = m.G21
	if aT != b3 {
		goto ac
	}
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		j = e
		H = W
		k = 0
		goto H
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	aW = 0
	aa = aV
	aY = aW
	aZ = e
	a0 = aW
ad:
	if 1073741823 < aa {
		goto B
	}
	a1 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	R = 1
	d = W
	r = aY
	h = aZ
	C = a0
	goto r
ac:
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G == 0 {
		s = c
		t = e
		u = 0
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	if aX == 0 {
		s = c
		t = e
		u = G
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = b5
	aY = -1
	aZ = G
	a0 = aX
	goto ad
n:
	bf = j
	bg = ae
	bh = H
	bi = k + 1
	bj = 0
	goto v
C:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
	ae = ad
	goto n
I:
	if k < a2 {
		goto ae
	}
	I = H
	J = k
	n = j
	goto g
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b8+k<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a3 < 1073741824 {
		ad = ab
		a5 = a3
		goto C
	}
	ae = ab
	goto n
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(j+k<<2+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a4 {
		ae = ac
		goto n
	}
	ad = ac
	a5 = a4
	goto C
Q:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		I = d
		J = r
		n = h
		goto g
	}
	b9 = m.G37
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn795(m, a7, ca)
	a = m.M
	if cb == 0 {
		bq = h
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	I = d
	J = r
	n = h
	goto g
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, c, aF, y, z, N, A, aG, aH, i, s, aI, aJ, aK, t int32
	var O, b, P, Q, aL, aM, f, R, S, u, aN, aO, aP, T, U, aQ int32
	var aR, aS, aT, V, W, X, Y, Z, aa, ab, ac, aU, B, aV, l, ad int32
	var ae, aW, aX, aY, af, d, n, aZ, ag, a0, a1, a2, C, a3, a4, ah int32
	var a5, a6, ai, a7, v, D, aj, ak, al, am, o, a8, an, E, F, G int32
	var a9, ba, H, ao, bb, I, bc, bd, ap, be, bf, bg, bh, bi, bj, bk int32
	var bl, aq, bm, bn, ar, bo, bp, bq, br, bs, bt, as, bu, bv, bw, bx int32
	var by, bz, at, J, bA, bB, j, au, e, av, aw, w, x, ax, ay, k int32
	var az, K, aA, g, h, aB, aC, aD, p int32
	var bC int64
	var bD, bE, q, r float64
	_, _ = aK, aP
	L = 0
	aE = m.G0
	c = aE - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = L
	aF = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bC
	if l3 == L {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 56489
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 89434
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+88888, c)
	a = m.M
d:
	aD = m.G1
	Fn956(m, aD+56471, 697, aD+1451)
	a = m.M
	p = 0
g:
	m.G0 = c + 64
	return p
e:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		p = g
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		p = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = g
	goto g
f:
	az = m.G1
	Fn956(m, az+56471, k, az+1451)
	a = m.M
	K = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aA == K {
		p = K
		goto g
	}
	g = K
	h = aA
	goto e
v:
	aQ = m.G11
	if f == aQ {
		goto n
	}
	aR = m.G12
	if f == aR {
		goto n
	}
	aS = m.G5
	if f != aS {
		goto w
	}
n:
	aT = m.G11
	W = base.B2i32(f == aT)
x:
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
	if W != 0 {
		goto y
	}
	Z = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		h = b
		goto e
	}
	ab = m.G11
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	g = ab
	h = b
	goto e
z:
	if i == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
A:
	Q = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	f = m.Env.PyObject_VectorcallMethod(m, aM, c+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	if f != 0 {
		goto v
	}
	k = 698
	goto f
l:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	b = t
	goto h
m:
	A = 0
	aG = m.G1
	aH = Fn1094(m, l3, l1+l2<<2, c+56, A, c+52, l2, y, aG+56489, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aH < A {
		goto z
	}
	if l2 != 0 {
		b = i
		goto h
	}
	if i != 0 {
		b = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s + 56489
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s + 89434
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+88888, c+32)
	a = m.M
	goto d
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	goto m
q:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		k = x
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		k = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = x
	goto f
w:
	V = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= V {
		W = V
		goto x
	}
	w = f
	x = 698
	goto q
y:
	ac = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23])))
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if l == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	d = l
r:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G27
	if n != aZ {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G27
	if ag != a0 {
		goto F
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a1 = m.G11
	if base.F64_ne(bE, bD) != 0 {
		goto b
	}
	e = a1
a:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		g = e
		h = b
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		g = e
		h = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = e
	h = b
	goto e
D:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto s
	}
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, ae, aX)
	a = m.M
	if aY != 0 {
		goto G
	}
	k = 700
	goto f
s:
	af = Fn959(m, B)
	a = m.M
	if af != 0 {
		d = af
		goto r
	}
	k = 700
	goto f
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
i:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	e = j
	goto a
j:
	bB = m.G12
	j = bB
	goto i
k:
	bA = m.G11
	if J == 0 {
		j = bA
		goto i
	}
	goto j
c:
	at = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if at != 0 {
		e = at
		goto a
	}
	w = d
	x = 700
	goto q
H:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = by - bz
	goto k
I:
	bf = m.G10
	if n != bf {
		goto J
	}
	bg = m.G11
	if d == b {
		e = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = m.G10
	if bh != bi {
		goto c
	}
	bj = m.G12
	bk = m.G11
	bl = m.Env.PyUnicode_Equal(m, d, b)
	a = m.M
	if bl != 0 {
		goto K
	}
	aq = bj
L:
	e = aq
	goto a
b:
	be = m.G12
	e = be
	goto a
E:
	a5 = m.G26
	if n != a5 {
		goto I
	}
	a6 = m.G11
	if d == b {
		e = a6
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = m.G26
	if ai != a7 {
		goto M
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != D {
		goto N
	}
	o = int32(uint32(v) >> 3)
O:
	a8 = m.G11
	if o == 0 {
		j = a8
		goto i
	}
	if o == 1 {
		goto H
	}
	an = o<<2 + 8
	E = d + an
	F = o
	G = b + an
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	H = a9 - ba
	if uint32(F) < 2 {
		J = H
		goto k
	}
	ao = -4
	if H == 0 {
		E = E + ao
		F = F + -1
		G = G + ao
		goto P
	}
	J = H
	goto k
F:
	a2 = m.G26
	if ag != a2 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(C) {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = m.G11
	if base.F64_ne(q, base.F64_convert_i32_s(a3*(1-C&3))) != 0 {
		goto b
	}
	e = a4
	goto a
Q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		goto b
	}
	ah = C & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto R
	}
	if 1 < uint32(ah) {
		goto b
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
R:
	if ah == 0 {
		goto b
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
M:
	bb = m.G27
	if ai != bb {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(I) {
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G11
	if base.F64_ne(r, base.F64_convert_i32_s(bc*(1-I&3))) != 0 {
		goto b
	}
	e = bd
	goto a
N:
	aj = 3
	ak = v & aj
	if ak != D&aj {
		goto j
	}
	al = 3
	am = int32(uint32(v) >> (uint(al) % 32))
	if base.B2i32(am-int32(uint32(D)>>(uint(al)%32)) != 0)&base.B2i32(ak != 1) != 0 {
		goto j
	}
	o = am
	goto O
S:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	ap = I & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto T
	}
	if 1 < uint32(ap) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
T:
	if ap == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
J:
	bm = m.G32
	if n != bm {
		goto U
	}
	bn = m.G11
	if d == b {
		e = bn
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = m.G32
	if ar != bo {
		goto V
	}
	bp = Fn1189(m, d, b)
	a = m.M
	e = bp
	goto a
K:
	aq = bk
	goto L
U:
	bs = m.G41
	if n != bs {
		goto c
	}
	bt = m.G11
	if d == b {
		e = bt
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = m.G41
	if as != bu {
		goto W
	}
	bv = Fn1191(m, d, b)
	a = m.M
	e = bv
	goto a
V:
	bq = m.G41
	if ar != bq {
		goto c
	}
	br = Fn1190(m, d, b)
	a = m.M
	e = br
	goto a
W:
	bw = m.G32
	if as != bw {
		goto c
	}
	bx = Fn1192(m, d, b)
	a = m.M
	e = bx
	goto a
}
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, ac, a5, r, ad, A, ae, B, af, C, a6, a7, D, ag, E int32
	var ah, s, a8, a9, ba, F, bb, bc, ai, G, H, aj, bd, ak, al, I int32
	var h, i, be, bf, bg, bh, am, bi, an, j, ao, ap, bj, bk, c, bl int32
	var k, t, bm, bn, bo, aq, d, f, bp, bq, br, e, ar, as, J, bs int32
	var bt, bu, at, bv, bw, au, av, aw, ax, ay, l, az, aA, aB, aC, bx int32
	var by, K, L, aD, aE, aF, aG, aH, N, aI, n, o, aJ, aK, aL, aM int32
	var aN, O, aO, aP, aQ, P, Q, R, aR, S, T, U, V, W, X, Y int32
	var Z, aa, ab, aS, u, aT, aU, g, v, aV, aW, w, aX, aY, p, x int32
	var bz, bA, bB, y, aZ, a0, z, a1, a2, a3, q int32
	var bC int64
	_, _ = ba, bB
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	bC = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto j
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto k
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 18114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+88888, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	a3 = m.G1
	Fn956(m, a3+18096, 750, a3+1451)
	a = m.M
	q = 0
d:
	m.G0 = b + 112
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 18114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, x+88888, b+32)
	a = m.M
	goto b
A:
	p = h + 2
	goto a
B:
	p = h + 3
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	an = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = m.Env.PySet_New(m, an)
	a = m.M
	if j == 0 {
		goto C
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ap != -1 {
		goto D
	}
	P = 753
l:
	Q = 0
	R = P
m:
	T = 0
	U = ao
	V = Q
	W = R
n:
	X = T
	Y = 0
	Z = U
	aa = V
	ab = W
o:
	Fn926(m, aa)
	a = m.M
	Fn926(m, X)
	a = m.M
	Fn926(m, Z)
	a = m.M
	Fn926(m, Y)
	a = m.M
	aS = m.G1
	Fn956(m, aS+18096, ab, aS+1451)
	a = m.M
	u = 0
E:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		g = u
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		g = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = u
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		q = g
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		q = g
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = g
	goto d
p:
	ai = (2 - l2) & 3
	if ai == 0 {
		I = l2
		goto F
	}
	G = l2
	H = b + 64 + l2<<2
	aj = ai
G:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == 0 {
		p = G
		goto a
	}
	ak = G + 1
	al = aj + -1
	if al != 0 {
		G = ak
		H = H + 4
		aj = al
		goto G
	}
	I = ak
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = I
	i = b + 64 + I<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if be == 0 {
		p = h
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bf != 0 {
		goto I
	}
	p = h + 1
	goto a
x:
	F = 0
	bb = m.G1
	bc = Fn1094(m, l3, ad, b+80, F, b+64, l2, r, bb+18114, F)
	a = m.M
	if bc < F {
		goto b
	}
	goto p
j:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = 0
	a6 = m.G1
	a7 = Fn1094(m, l3, ad, b+80, C, b+64, l2, r, a6+18114, C)
	a = m.M
	if a7 < C {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto k
I:
	bg = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bh == 0 {
		goto B
	}
	am = h + 4
	if am != 2 {
		h = am
		i = i + 16
		goto H
	}
	goto e
q:
	T = d
	U = f
	V = c
	W = k
	goto n
f:
	S = 0
	X = S
	Y = S
	Z = S
	aa = aN
	ab = 754
	goto o
C:
	aR = m.G1
	Fn956(m, aR+18096, 752, aR+1451)
	a = m.M
	g = 0
	goto h
D:
	if ap < 2 {
		goto N
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	c = Fn946(m, bk)
	a = m.M
	if c == 0 {
		P = 754
		goto l
	}
	bl = m.G1
	k = 755
	t = m.Env.PyObject_Repr(m, bi)
	a = m.M
	if t == 0 {
		Q = c
		R = k
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[28])))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = m.G10
	if bn == bo {
		d = t
		goto O
	}
	aq = Fn1151(m, t, bm)
	a = m.M
	if aq == 0 {
		Q = c
		R = k
		goto m
	}
	d = aq
O:
	f = m.Env.PySequence_List(m, an)
	a = m.M
	if f == 0 {
		T = d
		U = ao
		V = c
		W = k
		goto n
	}
	bp = m.Env.PyList_Sort(m, f)
	a = m.M
	if bp < 0 {
		goto q
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
	e = m.Env.PyUnicode_Join(m, br, f)
	a = m.M
	if e == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	J = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = 25
	aw = 31
	ax = 2
	ay = 7
	l = Fn1098(m, b+80, 5, bv+bw+50, au<<(uint(av)%32)>>(uint(aw)%32)+int32(uint32(au)>>(uint(ax)%32))&ay|(at<<(uint(av)%32)>>(uint(aw)%32)+int32(uint32(at)>>(uint(ax)%32))&ay))
	a = m.M
	if l != 0 {
		goto P
	}
	X = d
	Y = e
	Z = 0
	aa = c
	ab = k
	goto o
N:
	aQ = m.Env.PySet_Pop(m, j)
	a = m.M
	if aQ != 0 {
		u = aQ
		goto E
	}
	P = 757
	goto l
P:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G28
	if bx == by {
		goto Q
	}
	aH = b + 76
	N = 0
	aI = -2147483647
	n = c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	o = Fn949(m, n, aH, aI, 0)
	a = m.M
	Fn926(m, N)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	aN = 0
	if o == aN {
		goto f
	}
	O = 0
	Fn992(m, o, O, O, O)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
Q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aD + 1
S:
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aE + 1
T:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aH = b + 72
	N = L
	aI = 2
	n = K
	goto R
}
func Fn1353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aM, b, aN, B, C, R, aO, aP, i, t, aQ, aR, aS, u, S int32
	var c, aT, aU, aV, T, aW, D, aX, n, U, v, aY, aZ, a0, V, W int32
	var X, a1, a2, a3, Y, j, Z, aa, ab, a4, ac, a5, ad, a6, a7, E int32
	var ae, a8, F, a9, o, af, ag, ba, bb, bc, ah, d, ai, bd, be, bf int32
	var bg, bh, bi, aj, ak, G, bj, bk, bl, bm, al, H, bn, bo, am, an int32
	var ao, ap, aq, bp, bq, ar, as, l, at, br, bs, h, bt, au, bu, av int32
	var bv, bw, e, aw, ax, bx, by, I, J, ay, az, aA, aB, p, aC, K int32
	var aD, q, aE, aF, r, aG, aH, L, f, g, w, x, y, aI, N, aJ int32
	var z, s, bz, O, A, P, aK, aL, k int32
	var bA int64
	_, _ = aS, a0
	Q = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aN = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == Q {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 23845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+88888, b)
	a = m.M
b:
	aL = m.G1
	Fn1227(m, aL+23822, 60, aL+1069)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
l:
	if 1073741823 < O {
		k = A
		goto c
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aK
	if aK != 0 {
		k = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	k = A
	goto c
d:
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	O = bz
	A = z
	P = s
	goto l
e:
	Fn1203(m, w)
	a = m.M
	Fn1203(m, y)
	a = m.M
	aI = m.G1
	Fn1227(m, aI+23822, x, aI+1069)
	a = m.M
	N = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ == N {
		k = N
		goto c
	}
	z = N
	s = aJ
	goto d
a:
	w = 0
	x = f
	y = g
	goto e
m:
	f = 62
	g = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	O = L
	A = c
	P = c
	goto l
z:
	a8 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[35])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, T, F, a9)
	a = m.M
	if o == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
	d = o
o:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G27
	if ai == bd {
		goto g
	}
	be = m.G27
	bf = m.Env.PyType_IsSubtype(m, ai, be)
	a = m.M
	if bf != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if bh&1 != 0 {
		goto g
	}
	bi = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if bi != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+84))
	bk = m.G41
	if G == bk {
		goto q
	}
	if bj&134217728 != 0 {
		goto q
	}
	bl = m.G41
	bm = m.Env.PyType_IsSubtype(m, G, bl)
	a = m.M
	if bm == 0 {
		goto B
	}
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
C:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	am = m.Env.PyObject_VectorcallMethod(m, bo, b+56, int32(-2147483647), H)
	a = m.M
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
	if am != 0 {
		z = am
		s = c
		goto d
	}
	f = 70
	g = H
	goto a
h:
	Z = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	if Z != -1 {
		goto D
	}
	w = j
	x = 62
	y = 0
	goto e
E:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto F
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, X, a2)
	a = m.M
	if a3 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	Y = Fn1230(m, D)
	a = m.M
	if Y == 0 {
		goto m
	}
	j = Y
	goto h
G:
	if i == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
i:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[34])))
	if aU&16 == 0 {
		goto z
	}
	aW = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, T, D, aX)
	a = m.M
	if n == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		j = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	j = n
	goto h
j:
	if l2 != 1 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto i
k:
	aO = m.G1
	aP = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, B, aO+23845)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < 0 {
		goto G
	}
	if l2 != 0 {
		c = i
		goto i
	}
	if i != 0 {
		c = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 23845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+88888, b+32)
	a = m.M
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
D:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if Z == 0 {
		goto J
	}
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[38])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto K
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	E = a6
L:
	if E != 0 {
		z = E
		s = c
		goto d
	}
	f = 63
	g = 0
	goto a
J:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto M
	}
	k = c
	goto c
K:
	a7 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	E = a7
	goto L
M:
	L = ae + 1
	goto n
t:
	f = 66
	g = 0
	goto a
A:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto N
	}
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ag, bb)
	a = m.M
	if bc == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ah = Fn1230(m, F)
	a = m.M
	if ah == 0 {
		goto t
	}
	d = ah
	goto o
B:
	l = 72
	at = 0
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[39])))
	h = Fn1220(m, bs)
	a = m.M
	if h != 0 {
		goto O
	}
	w = at
	x = l
	y = 0
	goto e
f:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G10
	if bp != bq {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar <= 1073741823 {
		goto Q
	}
	k = c
	goto c
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
P:
	as = m.Env.PyObject_Str(m, c)
	a = m.M
	if as != 0 {
		z = as
		s = c
		goto d
	}
	f = 68
	g = 0
	goto a
Q:
	L = ar + 1
	goto n
O:
	bt = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[40])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if av == 0 {
		goto R
	}
	bv = m.T0[av].(func(*base.Module, int32, int32) int32)(m, h, au)
	a = m.M
	e = bv
S:
	if e == 0 {
		w = at
		x = l
		y = h
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G28
	if bx == by {
		goto T
	}
	p = e
	aC = b + 60
	K = 0
	aD = -2147483648
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	q = Fn1223(m, p, aC, aD)
	a = m.M
	Fn1203(m, K)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q != 0 {
		goto V
	}
	f = l
	g = 0
	goto a
R:
	bw = m.Env.PyObject_GetAttr(m, h, au)
	a = m.M
	e = bw
	goto S
T:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
W:
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	p = I
	aC = b + 56
	K = J
	aD = 1
	goto U
V:
	r = 0
	Fn1264(m, q, r, r)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		f = l
		g = r
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		f = l
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = l
	g = r
	goto a
}
func Fn1401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, ac, bc, y, ad, L, ae, N, af, bd, be, O, ag, P, ah int32
	var z, bf, bg, bh, bi, bj, ai, Q, R, aj, bk, ak, al, S, j, k int32
	var bl, bm, bn, bo, am, bp, an, f, l, bq, ao, br, bs, g, ap, aq int32
	var ar, T, as, at, d, A, bt, bu, e, U, bv, au, bw, av, bx, by int32
	var c, aw, ax, ay, bz, az, bA, aA, bB, bC, B, aB, h, bD, bE, bF int32
	var V, W, aC, aD, aE, aF, aG, aH, n, C, bG, i, aI, t, aJ, aK int32
	var aL, aM, aN, aO, X, aP, aQ, aR, u, aS, aT, aU, aV, D, E, Y int32
	var o, p, q, r, s, aW, aX, aY, aZ, a0, a1, a2, Z, bH, aa, ab int32
	var F, a3, G, v, H, a4, a5, w, I, bI, bJ, bK, J, a6, a7, K int32
	var a8, a9, ba, x int32
	var bL int64
	_, _ = bh, bK
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ac = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto j
	}
	ad = l1 + l2<<2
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 22769
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 18628
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+88888, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ba = m.G1
	Fn1227(m, ba+22746, 203, ba+1069)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 22769
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, I+88888, b+32)
	a = m.M
	goto c
v:
	w = j + 2
	goto a
w:
	w = j + 3
	goto a
f:
	bp = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[43])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ao == 0 {
		goto x
	}
	br = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l, an)
	a = m.M
	g = br
y:
	ap = 210
	if g != 0 {
		goto z
	}
	D = 0
	E = ap
h:
	Y = 0
	o = Y
	p = D
	q = Y
	r = E
	s = Y
b:
	aW = 0
	aX = o
	aY = p
	aZ = q
	a0 = r
	a1 = s
A:
	Fn1203(m, aW)
	a = m.M
	Fn1203(m, a1)
	a = m.M
	Fn1203(m, aY)
	a = m.M
	Fn1203(m, aZ)
	a = m.M
	Fn1203(m, aX)
	a = m.M
	a2 = m.G1
	Fn1227(m, a2+22746, a0, a2+1069)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		v = 0
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bH
	ab = Z
	F = 0
C:
	if 1073741823 < aa {
		G = F
		goto i
	}
	a3 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3
	if a3 != 0 {
		G = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	G = F
i:
	v = G
B:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		x = v
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		x = v
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		x = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = v
	goto e
l:
	ai = (2 - l2) & 3
	if ai == 0 {
		S = l2
		goto D
	}
	Q = l2
	R = b + 56 + l2<<2
	aj = ai
E:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if bk == 0 {
		w = Q
		goto a
	}
	ak = Q + 1
	al = aj + -1
	if al != 0 {
		Q = ak
		R = R + 4
		aj = al
		goto E
	}
	S = ak
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = S
	k = b + 56 + S<<2
F:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if bl == 0 {
		w = j
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bm != 0 {
		goto G
	}
	w = j + 1
	goto a
s:
	bi = m.G1
	bj = Fn1354(m, l3, ad, b+64, b+56, l2, y, bi+22769)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	bd = m.G1
	be = Fn1354(m, l3, ad, b+64, b+56, l2, y, bd+22769)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto k
G:
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bn == 0 {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bo == 0 {
		goto w
	}
	am = j + 4
	if am != 2 {
		j = am
		k = k + 16
		goto F
	}
	goto f
x:
	bs = m.Env.PyObject_GetAttr(m, l, an)
	a = m.M
	g = bs
	goto y
z:
	aq = 0
	ar = Fn1402(m, f, g)
	a = m.M
	if !(aq <= ar) {
		T = 0
		aW = g
		aX = T
		aY = T
		aZ = aq
		a0 = ap
		a1 = T
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if ar == 0 {
		goto L
	}
	d = 211
	A = 0
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[39])))
	e = Fn1220(m, bu)
	a = m.M
	if e != 0 {
		goto M
	}
	U = 0
	o = U
	p = U
	q = U
	r = d
	s = A
	goto b
L:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		G = f
		goto i
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	aa = aV
	ab = f
	F = f
	goto C
M:
	bv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[44])))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if av == 0 {
		goto N
	}
	bx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	c = bx
O:
	if c != 0 {
		goto P
	}
	aw = 0
	o = aw
	p = e
	q = aw
	r = d
	s = A
	goto b
N:
	by = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	c = by
	goto O
P:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bz = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[43])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aA == 0 {
		goto Q
	}
	bB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l, az)
	a = m.M
	B = bB
R:
	if B != 0 {
		goto S
	}
	aB = 0
	o = aB
	p = aB
	q = c
	r = d
	s = A
	goto b
Q:
	bC = m.Env.PyObject_GetAttr(m, l, az)
	a = m.M
	B = bC
	goto R
S:
	h = m.Env.PyList_New(m, int32(1))
	a = m.M
	if h == 0 {
		o = 0
		p = B
		q = c
		r = d
		s = A
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(bD))) = B
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G28
	if bE == bF {
		goto T
	}
	aG = b + 68
	aH = -2147483648
	n = c
	C = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	bG = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[45])))
	if i == 0 {
		aP = h
		aQ = n
		aR = C
		goto V
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
W:
	t = m.Env.PyObject_Vectorcall(m, n, aG, aH, i)
	a = m.M
	Fn1203(m, C)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if t != 0 {
		goto X
	}
	X = 0
	aP = X
	aQ = X
	aR = X
V:
	o = aP
	p = 0
	q = aQ
	r = d
	s = aR
	goto b
T:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aG = b + 64
	aH = 1
	n = V
	C = W
	goto U
X:
	u = 0
	Fn1264(m, t, u, u)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		D = u
		E = d
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		D = u
		E = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	D = u
	E = d
	goto h
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, U, a3, v, V, H, W, I, X, a4, a5, J, Y, K, Z int32
	var w, a6, a7, a8, a9, ba, aa, L, N, ab, bb, ac, ad, O, h, i int32
	var bc, bd, be, bf, ae, af, x, P, Q, ag, bg, ah, ai, q, bh, aj int32
	var bi, ak, al, am, an, ao, c, ap, aq, bj, ar, R, bk, as, bl, bm int32
	var d, at, y, au, z, av, bn, aw, ax, j, bo, bp, ay, az, aA, aB int32
	var f, aC, aD, bq, r, br, bs, bt, bu, bv, e, aE, aF, aG, aH, bw int32
	var bx, S, by, bz, bA, s, A, aI, aJ, aK, bB, bC, T, B, aL, aM int32
	var aN, k, l, n, o, aO, g, p, aP, aQ, C, aR, aS, D, aT, aU int32
	var t, E, bD, bE, bF, F, aV, aW, G, aX, aY, aZ, u int32
	var bG, a0, a1 int64
	_, _, _, _, _ = a8, bh, bo, bC, bF
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto k
	}
	V = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 37930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 18628
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+88888, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	aZ = m.G1
	Fn1227(m, aZ+37898, 644, aZ+1069)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 37930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 18628
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, E+88888, b+32)
	a = m.M
	goto c
v:
	t = h + 2
	goto a
w:
	t = h + 3
	goto a
f:
	af = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[48])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[49])))
	if ag < 1 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bg != 16 {
		goto m
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49]))) = ai
	q = *(*int32)(unsafe.Add(a, uint32(ah+762676+ai<<2)+2380))
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(q))) = a0
	bh = m.Env.PyObject_Init(m, q, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
z:
	bj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[50])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if as == 0 {
		goto A
	}
	bl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, R, ar)
	a = m.M
	d = bl
B:
	at = 645
	y = 0
	if d != 0 {
		goto C
	}
	k = c
	l = 0
	n = at
	o = y
b:
	Fn1203(m, l)
	a = m.M
	Fn1203(m, o)
	a = m.M
	aO = m.G1
	Fn1227(m, aO+37898, n, aO+1069)
	a = m.M
	g = 0
	p = k
h:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		u = g
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		u = g
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		u = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = g
	goto e
o:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto D
	}
	L = l2
	N = b + 72 + l2<<2
	ab = aa
E:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if bb == 0 {
		t = L
		goto a
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto E
	}
	O = ac
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = O
	i = b + 72 + O<<2
F:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if bc == 0 {
		t = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bd != 0 {
		goto G
	}
	t = h + 1
	goto a
s:
	a9 = m.G1
	ba = Fn1354(m, l3, V, b+56, b+72, l2, v, a9+37930)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	a4 = m.G1
	a5 = Fn1354(m, l3, V, b+56, b+72, l2, v, a4+37930)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto l
G:
	be = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if be == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bf == 0 {
		goto w
	}
	ae = h + 4
	if ae != 2 {
		h = ae
		i = i + 16
		goto F
	}
	goto f
m:
	aj = 0
	bi = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ak = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, x, aj)
	a = m.M
	if ak != 0 {
		c = ak
		goto x
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		ao = al
		goto L
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	ao = an
L:
	k = ao
	l = aj
	n = 644
	o = 0
	goto b
A:
	bm = m.Env.PyObject_GetAttr(m, R, ar)
	a = m.M
	d = bm
	goto B
C:
	au = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[51])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[52])))
	if av < 1 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bn != 20 {
		goto p
	}
	aw = m.G1
	ax = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52]))) = ax
	j = *(*int32)(unsafe.Add(a, uint32(aw+762676+ax<<2)+2416))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(j))) = a1
	bo = m.Env.PyObject_Init(m, j, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
N:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
O:
	bq = m.G2
	r = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	e = Fn1455(m, br, bq+630, bs, f, bt, bu, bv)
	a = m.M
	if e == 0 {
		s = f
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bx)
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	if bw == S {
		goto P
	}
	by = m.G1
	bz = m.G38
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+39158)
	a = m.M
	aN = S
Q:
	k = c
	l = aN
	n = at
	o = e
	goto b
P:
	bB = m.G5
	bC = Fn1245(m, e, bB, b+56)
	a = m.M
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(T)
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == T {
		aN = T
		goto Q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		g = B
		p = c
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		g = B
		p = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = B
	p = c
	goto h
j:
	A = 645
	aI = m.G1
	Fn1227(m, aI+21304, A, aI+1069)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		k = c
		l = d
		n = A
		o = y
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		k = c
		l = d
		n = A
		o = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = c
	l = d
	n = A
	o = y
	goto b
p:
	bp = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ay = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ay != 0 {
		f = ay
		goto M
	}
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		s = az
		goto j
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	s = aB
	goto j
}
func Fn1947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, y, z, n, a1, a2, h, a3, O, a4, P, A, Q, a5 int32
	var R, a6, S, B, T, a7, U, a8, V, C, W, a9, X, ba, Y, D int32
	var Z, bb, aa, bc, ab, bd, c, be, ac, bf, ad, bg, ae, bh, af, bi int32
	var i, o, bj, bk, bl, ag, ah, p, ai, aj, q, ak, al, r, am, an int32
	var s, ao, ap, aq, E, F, G, H, I, ar, bm, J, bn, j, as, at int32
	var bo, bp, bq, au, e, br, bs, K, L, av, aw, ax, ay, d, f, az int32
	var aA, aB, bt, g, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, k, t, aP, aQ, u, aR, aS, v, aT, aU, w, aV, aW, x, aX int32
	var aY, l int32
	var aZ, bu, bv, bw int64
	_ = bl
	N = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	y = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == N {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z <= -1 {
		goto a
	}
	if z == 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
	n = 0
	a1 = m.G1
	a2 = Fn1888(m, l3, l1+l2<<2, b+64, n, b+32, n, z, a1+62062, n)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a2 < n {
		goto v
	}
	if h != 0 {
		A = h
		goto w
	}
	a3 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < O {
		goto x
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = O + 1
x:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	A = P
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Q != 0 {
		B = Q
		goto y
	}
	a5 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < R {
		goto z
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = R + 1
z:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	B = S
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != 0 {
		C = T
		goto A
	}
	a7 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U {
		goto B
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = U + 1
B:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	C = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 0 {
		D = W
		goto C
	}
	a9 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < X {
		goto D
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
D:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	D = Y
C:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z != 0 {
		E = A
		F = Z
		G = B
		H = C
		I = D
		goto p
	}
	bb = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < aa {
		goto E
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa + 1
E:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	E = A
	F = ab
	G = B
	H = C
	I = D
p:
	ar = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[62])))
	bn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bm, J, bn)
	a = m.M
	if j == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		e = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
	e = j
q:
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = m.G28
	if br == bs {
		goto G
	}
	d = 0
	f = e
	az = b + 64 | 4
	aA = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aB = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	g = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[64])))
	if g == 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aC + 1
J:
	aD = m.Env.PyObject_Vectorcall(m, f, az, aA, g)
	a = m.M
	if d == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if aD == 0 {
		goto b
	}
	k = aD
K:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if t == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if x == 0 {
		l = k
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		l = k
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = k
c:
	m.G0 = b + 96
	return l
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	aq = m.G1
	Fn1783(m, aq+62036, 1680, aq+2303)
	a = m.M
	l = 0
	goto c
v:
	if h == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, o+88888, b)
	a = m.M
	goto a
n:
	if l2 != 0 {
		goto o
	}
	bd = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	if c < 1073741824 {
		goto L
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
M:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
N:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
O:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
t:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	E = i
	F = i
	G = i
	H = i
	I = i
	goto p
P:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	if 1073741819 < c {
		goto t
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = c + 5
	goto t
Q:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	if c != 1073741821 {
		goto P
	}
	goto O
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	if c < 1073741822 {
		goto Q
	}
	goto N
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	if c != 1073741823 {
		goto R
	}
	goto M
b:
	aO = m.G1
	Fn1783(m, aO+62036, 1688, aO+2303)
	a = m.M
	k = 0
	goto K
F:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto S
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, at, bp)
	a = m.M
	if bq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	au = Fn1799(m, J)
	a = m.M
	if au == 0 {
		goto b
	}
	e = au
	goto q
G:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
T:
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
U:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	d = L
	f = K
	az = b + 64
	aA = 1
	goto H
I:
	if d == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, aU, b, U, q, V, B, W, C, X, D, Y, aV, aW, E, Z int32
	var F, aa, G, ab, r, aX, aY, aZ, a0, a1, ac, ad, H, I, a2, J int32
	var K, i, j, a3, a4, a5, a6, ae, a7, af, a8, s, ag, f, a9, t int32
	var ba, bb, c, L, ah, bc, bd, k, be, bf, bg, u, ai, aj, ak, al int32
	var am, an, ao, ap, bh, bi, d, bj, bk, g, bl, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, N, O, P, aC, aD, Q, R, aE, e int32
	var aF, S, aG, l, n, aH, aI, h, v, aJ, aK, w, aL, aM, o, x int32
	var bm, bn, bo, y, aN, aO, z, aP, aQ, A, aR, aS, aT, p int32
	var bp, bq int64
	_, _ = aZ, bo
	T = 0
	aU = m.G0
	b = aU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == T {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 38069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+88888, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aT = m.G1
	Fn2215(m, aT+38031, 707, aT+741)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 38069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+88888, b+32)
	a = m.M
	goto c
C:
	o = j + 2
	goto b
D:
	o = j + 3
	goto b
E:
	o = l2 + I
	goto b
f:
	a7 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a8 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[67])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if af != a7 {
		goto F
	}
	if t == 0 {
		goto G
	}
	ba = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, s)
	a = m.M
	c = ba
H:
	L = 718
	if c == 0 {
		e = L
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
I:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[68])))
	k = m.Env.PyNumber_Add(m, bd, ag)
	a = m.M
	if k == 0 {
		goto J
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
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
	if u == 0 {
		e = L
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap == 0 {
		au = u
		goto r
	}
g:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		l = f
		n = av
		goto s
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	l = f
	n = ax
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		h = n
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		h = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		p = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		p = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto e
t:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		K = l2
		goto K
	}
	H = b + 80 + l2<<2
	I = 0
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a2 == 0 {
		goto E
	}
	J = I + 1
	if ad^J != 3 {
		H = H + 4
		I = J
		goto L
	}
	K = l2 + J
K:
	if uint32(l2) < 3 {
		goto f
	}
	i = b + 80 + K<<2
	j = K
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a3 == 0 {
		o = j
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a4 != 0 {
		goto N
	}
	o = j + 1
	goto b
z:
	a0 = m.G1
	a1 = Fn2322(m, l3, V, b+64, b+80, l2, q, a0+38069)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto t
l:
	if l2 != 3 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aV = m.G1
	aW = Fn2322(m, l3, V, b+64, b+80, l2, q, aV+38069)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto m
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto n
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a5 == 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a6 == 0 {
		goto D
	}
	ae = j + 4
	if ae != 3 {
		i = i + 16
		j = ae
		goto M
	}
	goto f
a:
	aF = m.G1
	Fn2215(m, aF+38031, e, aF+741)
	a = m.M
	S = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aG == S {
		h = S
		goto j
	}
	l = aG
	n = S
	goto s
u:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	if aE != 0 {
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = R
	goto a
v:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		e = P
		goto a
	}
	aD = aC
	Q = O
	R = P
	goto u
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		e = L
		goto a
	}
	N = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N == 0 {
		goto U
	}
	aD = N
	Q = c
	R = 718
	goto u
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aA = 720
	if g != 0 {
		O = g
		P = aA
		goto v
	}
	e = aA
	goto a
r:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto g
F:
	if t == 0 {
		goto V
	}
	bh = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, s)
	a = m.M
	d = bh
W:
	if d != 0 {
		goto X
	}
	e = 720
	goto a
G:
	bb = m.Env.PyObject_GetAttr(m, f, s)
	a = m.M
	c = bb
	goto H
V:
	bi = m.Env.PyObject_GetAttr(m, f, s)
	a = m.M
	d = bi
	goto W
X:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[68])))
	g = m.Env.PyNumber_Add(m, bk, ag)
	a = m.M
	if g == 0 {
		goto w
	}
	bl = m.Env.PyObject_SetItem(m, d, g, af)
	a = m.M
	if bl < 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto g
	}
	au = g
	goto r
U:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = c
	P = 718
	goto v
}
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, D, E, Q, F, R, aT, S, aU, T, aV, s, U int32
	var G, aW, t, aX, aY, aZ, u, V, W, v, X, H, I, Y, a0, w int32
	var Z, x, aa, h, a1, J, a2, o, ab, i, a3, ac, ad, ae, a4, a5 int32
	var a6, y, af, ag, ah, ai, a7, a8, a9, aj, c, ak, K, ba, bb, d int32
	var al, am, an, bc, bd, be, bf, L, bg, bh, bi, bj, j, ao, ap, bk int32
	var bl, N, O, aq, ar, as, at, k, p, au, av, e, aw, ax, ay, az int32
	var aA, aB, l, z, aC, A, n, f, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, g, B, aM, aN, C, aO, aP, q int32
	var bm int64
	var bn, aQ, r float64
	_, _, _ = aZ, a3, a6
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bm = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43790
	a3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	ac = i + 4318
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 1 {
		goto C
	}
	ad = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	if l2 < 1 {
		goto E
	}
	ae = i + 18628
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+88888, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	ah = m.G1
	Fn2755(m, ah+43776, 605, ah+1948)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		q = g
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		q = g
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		q = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = g
	goto c
a:
	aL = m.G1
	Fn2755(m, aL+43776, 623, aL+1948)
	a = m.M
	g = 0
	goto d
j:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
G:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), K)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if d == 0 {
		n = c
		f = K
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G27
	bd = m.G1
	if an != bc {
		goto H
	}
	bn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	r = bn
e:
	bj = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), r))
	a = m.M
	j = bj
I:
	if j != 0 {
		goto J
	}
	n = c
	f = d
k:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		aK = f
		goto r
	}
	goto a
K:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ai, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn2758(m, J)
	a = m.M
	if aj == 0 {
		goto a
	}
	c = aj
	goto j
f:
	aa = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, J, a2)
	a = m.M
	if o == 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	c = o
	goto j
m:
	switch l2 + -1 {
	case 0:
		H = 0
		goto s
	case 1:
		goto M
	default:
		goto z
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
n:
	aT = m.G1
	S = 0
	aU = Fn2840(m, l3, l1+l2<<2, b+56, b+72, l2, D, aT+43790, S)
	a = m.M
	if aU < S {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T != 0 {
		G = T
		goto N
	}
	aV = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[72])))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	G = s
N:
	if l2 != 0 {
		x = G
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aW != 0 {
		x = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 43790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+88888, b+32)
	a = m.M
	goto g
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	goto n
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto o
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	if H != 0 {
		x = H
		goto f
	}
	a0 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[72])))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = w
	goto f
M:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	H = v
	goto s
A:
	ac = i + 5029
	goto B
C:
	ad = 1
	goto D
E:
	ae = i + 89434
	goto F
r:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto a
U:
	if 1073741823 < z {
		goto a
	}
	aJ = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto a
	}
	aK = e
	goto r
V:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		g = A
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		g = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = A
	goto d
H:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[72])))
	bf = m.G26
	if an != bf {
		goto W
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L&1 != 0 {
		r = float64(0)
		goto e
	}
	if 15 < uint32(L) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = base.F64_convert_i32_s(bg * (1 - L&2))
	goto e
W:
	bi = m.Env.PyNumber_Subtract(m, be, d)
	a = m.M
	j = bi
	goto I
X:
	aQ = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(aQ, float64(-1)) != 0 {
		r = aQ
		goto e
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		r = float64(-1)
		goto e
	}
	n = c
	f = d
	goto k
J:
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
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G28
	if bk == bl {
		goto Y
	}
	k = 0
	p = c
	au = b + 60
	av = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = Fn2741(m, p, au, av)
	a = m.M
	if k == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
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
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if e == 0 {
		goto a
	}
	l = m.Env.PyNumber_Negative(m, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto U
	}
	if 1073741823 < z {
		goto w
	}
	aC = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	A = m.Env.PyNumber_TrueDivide(m, l, x)
	a = m.M
	if A != 0 {
		goto V
	}
	n = l
	f = 0
	goto k
Y:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	k = O
	p = N
	au = b + 56
	av = 2
	goto Z
}
func Fn4540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, b, u, ab, v, q, w, ac, x, y, r, z, A, B, g int32
	var C, D, o, ad, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ae, N, O, P, Q, R, S, T, U, c, af, k int32
	var V, W, f, X, Y, l, n int32
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ae, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	c = d
a:
	if e != 0 {
		k = e
		goto p
	}
	af = m.Env.PyImport_ImportModuleLevelObject(m, l0, aa, j, c, int32(0))
	a = m.M
	k = af
p:
	if c == 0 {
		f = k
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = k
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		l = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
q:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto r
	}
	return 0
i:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
t:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ac)
	a = m.M
	if x != 0 {
		goto u
	}
	y = 6
v:
	if x == -1 {
		goto w
	}
	r = y
x:
	if r == 0 {
		goto y
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto q
	}
j:
	v = -1
	goto k
s:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto z
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto A
	}
	E = 0
B:
	p = E
z:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
y:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto t
	}
	n = b
	goto d
u:
	y = 0
	goto v
w:
	r = 5
	goto x
A:
	E = -1
	goto B
r:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aH, b, D, l, E, s, F, t, G, u, H, aI, aJ, v, I int32
	var w, J, x, K, n, aK, aL, aM, aN, aO, L, N, y, z, aP, A int32
	var B, e, f, aQ, aR, aS, aT, O, aU, P, g, h, c, aV, Q, aW int32
	var aX, R, S, aY, T, aZ, U, a0, a1, V, a2, W, a3, X, a4, a5 int32
	var a6, a7, Y, a8, Z, a9, aa, ba, bb, bc, bd, ab, be, ac, bf, ad int32
	var bg, bh, bi, bj, ae, bk, af, bl, ag, bm, bn, bo, bp, ah, ai, aj int32
	var ak, bq, al, br, bs, am, bt, an, bu, ao, bv, bw, bx, by, ap, aq int32
	var ar, as, d, at, i, au, av, aw, ax, ay, az, j, o, bz, bA, bB int32
	var p, aA, aB, q, aC, aD, r, aE, aF, aG, k int32
	var bC, bD int64
	_, _ = aM, bB
	C = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == C {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+88888, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aG = m.G1
	Fn5262(m, aG+65514, 46, aG+778)
	a = m.M
	k = 0
e:
	m.G0 = b + 96
	return k
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, o+88888, b+32)
	a = m.M
	goto c
s:
	j = f + 2
	goto b
t:
	j = f + 3
	goto b
u:
	j = l2 + z
	goto b
f:
	aU = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[79])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if Q == 0 {
		goto v
	}
	aW = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, h)
	a = m.M
	R = aW
w:
	S = 0
	if S <= R {
		goto x
	}
	d = 47
a:
	at = m.G1
	Fn5262(m, at+65514, d, at+778)
	a = m.M
	i = S
m:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if h == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		k = i
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto e
o:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto y
	}
	y = b + 80 + l2<<2
	z = 0
z:
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP == 0 {
		goto u
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto z
	}
	B = l2 + A
y:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + B<<2
	f = B
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ == 0 {
		j = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aR != 0 {
		goto B
	}
	j = f + 1
	goto b
p:
	aN = m.G1
	aO = Fn5368(m, l3, E, b+64, b+80, l2, l, aN+68419)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto f
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	aI = m.G1
	aJ = Fn5368(m, l3, E, b+64, b+80, l2, l, aI+68419)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
B:
	aS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aS == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aT == 0 {
		goto t
	}
	O = f + 4
	if O != 3 {
		e = e + 16
		f = O
		goto A
	}
	goto f
v:
	aX = m.Env.PyObject_SetAttr(m, c, P, h)
	a = m.M
	R = aX
	goto w
x:
	aY = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[80])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if U == 0 {
		goto I
	}
	a0 = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = a0
J:
	if 0 <= V {
		goto K
	}
	d = 48
	goto a
I:
	a1 = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = a1
	goto J
K:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[81])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if X == 0 {
		goto L
	}
	a4 = m.G5
	a5 = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, a4)
	a = m.M
	Y = a5
M:
	if 0 <= Y {
		goto N
	}
	d = 49
	goto a
L:
	a6 = m.G5
	a7 = m.Env.PyObject_SetAttr(m, c, W, a6)
	a = m.M
	Y = a7
	goto M
N:
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[82])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if aa == 0 {
		goto O
	}
	ba = m.G5
	bb = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, ba)
	a = m.M
	ab = bb
P:
	if 0 <= ab {
		goto Q
	}
	d = 50
	goto a
O:
	bc = m.G5
	bd = m.Env.PyObject_SetAttr(m, c, Z, bc)
	a = m.M
	ab = bd
	goto P
Q:
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[83])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ad == 0 {
		goto R
	}
	bg = m.G5
	bh = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, bg)
	a = m.M
	ae = bh
S:
	if 0 <= ae {
		goto T
	}
	d = 51
	goto a
R:
	bi = m.G5
	bj = m.Env.PyObject_SetAttr(m, c, ac, bi)
	a = m.M
	ae = bj
	goto S
T:
	bk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[84])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ag == 0 {
		goto U
	}
	bm = m.G5
	bn = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, bm)
	a = m.M
	ah = bn
V:
	if 0 <= ah {
		goto W
	}
	d = 52
	goto a
U:
	bo = m.G5
	bp = m.Env.PyObject_SetAttr(m, c, af, bo)
	a = m.M
	ah = bp
	goto V
W:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[86])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if al == 0 {
		goto X
	}
	br = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, aj)
	a = m.M
	am = br
Y:
	if 0 <= am {
		goto Z
	}
	d = 53
	goto a
X:
	bs = m.Env.PyObject_SetAttr(m, c, ak, aj)
	a = m.M
	am = bs
	goto Y
Z:
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[87])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if ao == 0 {
		goto aa
	}
	bv = m.G12
	bw = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, bv)
	a = m.M
	ap = bw
ab:
	if 0 <= ap {
		goto ac
	}
	d = 54
	goto a
aa:
	bx = m.G12
	by = m.Env.PyObject_SetAttr(m, c, an, bx)
	a = m.M
	ap = by
	goto ab
ac:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto m
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
	goto m
}
func Fn5401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aY, b, aZ, F, G, Q, a0, a1, g, u, a2, a3, a4, v, R int32
	var w, S, a5, H, a6, q, T, x, a7, a8, a9, U, V, W, ba, bb int32
	var bc, X, d, bd, be, y, h, Y, Z, aa, ab, bf, ac, I, bg, ad int32
	var i, r, s, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, bh int32
	var bi, c, ap, J, aq, ar, as, bj, at, au, av, aw, j, bk, K, k int32
	var bl, ax, L, ay, N, az, bm, z, l, n, bn, bo, aA, aB, bp, bq int32
	var br, A, aC, aD, aE, bs, aF, bt, bu, aG, aH, B, aI, aJ, aK, aL int32
	var aM, o, aN, C, aO, aP, aQ, aR, aS, aT, p, bv, O, D, aU, f int32
	var E, aV, aW, aX, t int32
	var bw int64
	_, _ = a4, a9
	P = 0
	aY = m.G0
	b = aY - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aZ = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == P {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 38384
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 89434
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+88888, b)
	a = m.M
a:
	aX = m.G1
	Fn5262(m, aX+38352, 125, aX+778)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		t = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		t = f
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		t = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = f
	goto d
q:
	if 1073741823 < O {
		f = D
		goto b
	}
	aU = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		f = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = D
	goto b
c:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bv
	D = p
	goto q
f:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z
	if C == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if n == 0 {
		p = o
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		p = o
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto c
y:
	Fn5390(m, j, l, z, n)
	a = m.M
	aM = m.G1
	Fn5262(m, aM+38352, 130, aM+778)
	a = m.M
	p = 0
	goto c
i:
	aL = m.G1
	Fn5262(m, aL+38352, 126, aL+778)
	a = m.M
	f = 0
	goto b
j:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G28
	if bd != be {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
A:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 1
B:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bf = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[89])))
	if ac == 0 {
		goto C
	}
	i = ac
	r = y
	s = h
	ae = b + 56
	af = 1
D:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
E:
	e = m.Env.PyObject_Vectorcall(m, r, ae, af, i)
	a = m.M
	if s == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if e == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
F:
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	J = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		ar = J
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq
G:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if c == 0 {
		goto i
	}
	bj = m.G5
	if c != bj {
		goto H
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		goto b
	}
	av = m.G5
	aw = au + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	O = aw
	D = av
	goto q
I:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto J
	}
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, W, bb)
	a = m.M
	if bc == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	X = Fn5265(m, H)
	a = m.M
	if X == 0 {
		goto i
	}
	d = X
	goto j
K:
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
m:
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[92])))
	H = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93])))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a5, H, a6)
	a = m.M
	if q == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		d = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	d = q
	goto j
o:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	w = v
	goto m
p:
	a0 = m.G1
	a1 = Fn5368(m, l3, l1+l2<<2, b+56, b+52, l2, F, a0+38384)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 < 0 {
		goto K
	}
	if l2 != 0 {
		w = g
		goto m
	}
	if g != 0 {
		w = g
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 38384
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+88888, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto p
e:
	aK = m.G1
	Fn5262(m, aK+38352, 126, aK+778)
	a = m.M
	f = 0
	goto b
u:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
C:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	B = y
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	if ad == I {
		B = d
		goto u
	}
	i = ad
	r = d
	s = I
	ae = b + 60
	af = -2147483648
	goto D
H:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(j)+92))
	K = bk
N:
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	if k == 0 {
		goto O
	}
	bl = m.G5
	if k != bl {
		goto P
	}
O:
	ax = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ax != 0 {
		K = ax
		goto N
	}
	L = 0
	z = L
	l = L
	n = L
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G26
	if bn != bo {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		o = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
	o = c
	goto f
P:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
S:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
T:
	bm = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	z = k
	l = N
	n = bm
	goto Q
R:
	aB = m.Env.PyNumber_Long(m, c)
	a = m.M
	if aB != 0 {
		o = aB
		goto f
	}
	bp = m.G38
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = Fn5402(m, j, bq)
	a = m.M
	if br == 0 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aC
	if A == aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bs = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aF {
		goto U
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aF + 1
U:
	Fn5390(m, j, l, z, n)
	a = m.M
	bu = m.G5
	p = bu
	goto c
}
func Fn5538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, t, Q, B, R, C, S, aT, aU, D, T, E, U int32
	var u, aV, aW, aX, aY, aZ, V, F, G, W, a0, X, Y, H, l, n int32
	var a1, a2, a3, a4, Z, a5, aa, ab, c, a6, ac, a7, a8, d, a9, ba int32
	var bb, bc, ad, ae, af, ag, I, ah, bd, ai, be, aj, bf, bg, o, J int32
	var ak, al, bh, bi, am, bj, an, bk, bl, e, ao, bm, bn, f, ap, K int32
	var aq, ar, as, bo, bp, bq, br, at, au, av, aw, L, ax, bs, ay, bt int32
	var az, bu, bv, h, aA, aB, aC, bw, bx, v, aD, w, N, p, q, aE int32
	var aF, g, aG, O, aH, i, j, aI, aJ, k, x, aK, aL, r, y, by int32
	var bz, bA, z, aM, aN, A, aO, aP, aQ, s int32
	var bB int64
	_, _ = aX, bA
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bB = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 34753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 18628
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+88888, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aQ = m.G1
	Fn5422(m, aQ+34712, 93, aQ+1140)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 34753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, y+88888, b+32)
	a = m.M
	goto c
z:
	r = l + 2
	goto b
A:
	r = l + 3
	goto b
f:
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[96])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ac == 0 {
		goto B
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
C:
	if d != 0 {
		goto D
	}
	g = 94
a:
	aG = m.G1
	Fn5422(m, aG+34712, g, aG+1140)
	a = m.M
	O = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == O {
		k = O
		goto i
	}
	i = aH
	j = O
g:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		k = j
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		k = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		s = k
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		s = k
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = k
	goto e
o:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 72 + l2<<2
	W = V
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		r = F
		goto b
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto F
	}
	H = X
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = H
	n = b + 72 + H<<2
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 == 0 {
		r = l
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a2 != 0 {
		goto H
	}
	r = l + 1
	goto b
w:
	aY = m.G1
	aZ = Fn5522(m, l3, Q, b+56, b+72, l2, t, aY+34753)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aT = m.G1
	aU = Fn5522(m, l3, Q, b+56, b+72, l2, t, aT+34753)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto n
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a4 == 0 {
		goto A
	}
	Z = l + 4
	if Z != 2 {
		l = Z
		n = n + 16
		goto G
	}
	goto f
B:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto C
D:
	a9 = m.G11
	if d == a9 {
		goto p
	}
	ba = m.G12
	if d == ba {
		goto p
	}
	bb = m.G5
	if d != bb {
		goto M
	}
p:
	bc = m.G11
	ae = base.B2i32(d == bc)
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if ae == 0 {
		goto O
	}
	I = m.G11
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if ah < 1073741824 {
		w = I
		N = ah
		goto j
	}
	i = c
	j = I
	goto g
k:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		g = p
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		g = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = p
	goto a
M:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto N
	}
	p = 94
	q = d
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	i = c
	j = w
	goto g
O:
	bd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[97])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if aj == 0 {
		goto P
	}
	bf = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = bf
Q:
	J = 97
	if o == 0 {
		g = J
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bh = m.G5
	if o == bh {
		goto s
	}
	bi = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[97])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if an == 0 {
		goto R
	}
	bk = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	e = bk
S:
	if e == 0 {
		g = J
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	K = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		ar = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq
U:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if f == 0 {
		g = J
		goto a
	}
	bo = m.G11
	if f == bo {
		goto t
	}
	bp = m.G12
	if f == bp {
		goto t
	}
	bq = m.G5
	if f != bq {
		goto V
	}
t:
	br = m.G11
	au = base.B2i32(f == br)
W:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if au == 0 {
		goto s
	}
	L = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if ax < 1073741824 {
		w = L
		N = ax
		goto j
	}
	i = c
	j = L
	goto g
P:
	bg = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = bg
	goto Q
s:
	bs = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[99])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if az == 0 {
		goto X
	}
	bu = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	h = bu
Y:
	if h != 0 {
		goto Z
	}
	g = 100
	goto a
R:
	bl = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	e = bl
	goto S
V:
	at = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= at {
		au = at
		goto W
	}
	p = 97
	q = f
	goto k
X:
	bv = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	h = bv
	goto Y
Z:
	aA = m.Env.PySequence_Contains(m, h, ab)
	a = m.M
	if !(0 <= aA) {
		p = 100
		q = h
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bw = m.G12
	bx = m.G11
	if aA == 1 {
		goto aa
	}
	v = bw
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= aD {
		i = c
		j = v
		goto g
	}
	w = v
	N = aD
	goto j
aa:
	v = bx
	goto ab
}
func Fn6622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, z, V, G, W, H, X, I, a0, a1, J, Y, K int32
	var Z, A, a2, a3, a4, L, a5, a6, aa, N, O, ab, a7, ac, ad, P int32
	var t, u, a8, a9, ba, bb, ae, af, k, d, bc, Q, bd, v, ag, ah int32
	var be, bf, bg, ai, l, aj, ak, al, am, an, ao, R, bh, ap, bi, aq int32
	var bj, bk, g, B, bl, ar, bm, as, bn, bo, n, c, at, au, av, aw int32
	var bp, bq, br, bs, ax, ay, az, o, aA, bt, aB, bu, aC, bv, bw, h int32
	var bx, aD, by, aE, bz, bA, p, aF, i, aG, aH, aI, aJ, w, S, aK int32
	var aL, aM, q, r, s, aN, T, aO, e, f, aP, aQ, j, C, aR, aS int32
	var x, D, bB, bC, bD, E, aT, aU, F, aV, aW, aX, y int32
	var bE int64
	_, _ = a4, bD
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto k
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 18628
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, A+88888, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aX = m.G1
	Fn6328(m, aX+76107, 546, aX+2057)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+88888, b+32)
	a = m.M
	goto d
B:
	x = t + 2
	goto c
C:
	x = t + 3
	goto c
g:
	af = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[102])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[103])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bc, Q, bd)
	a = m.M
	if v == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		l = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	l = v
l:
	aj = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aj == -1 {
		aL = l
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if aj != 0 {
		goto E
	}
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		R = am
		goto F
	}
	ao = m.G12
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	R = ao
F:
	if d != 0 {
		e = R
		f = d
		goto a
	}
	j = R
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = j
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		y = j
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		y = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = j
	goto f
o:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto G
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a7 == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto H
	}
	P = ac
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = P
	u = b + 72 + P<<2
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8 == 0 {
		x = t
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a9 != 0 {
		goto J
	}
	x = t + 1
	goto c
y:
	L = 0
	a5 = m.G1
	a6 = Fn6525(m, l3, V, b+56, L, b+72, l2, z, a5+76573, L)
	a = m.M
	if a6 < L {
		goto d
	}
	goto o
j:
	if l2 != 2 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	a0 = m.G1
	a1 = Fn6525(m, l3, V, b+56, I, b+72, l2, z, a0+76573, I)
	a = m.M
	if a1 < I {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bb == 0 {
		goto C
	}
	ae = t + 4
	if ae != 2 {
		t = ae
		u = u + 16
		goto I
	}
	goto g
a:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		j = e
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		j = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto h
b:
	Fn6289(m, r)
	a = m.M
	Fn6289(m, q)
	a = m.M
	Fn6289(m, s)
	a = m.M
	aN = m.G1
	Fn6328(m, aN+76107, 547, aN+2057)
	a = m.M
	T = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == T {
		j = T
		goto h
	}
	e = T
	f = aO
	goto a
m:
	aM = 0
	q = aM
	r = aL
	s = aM
	goto b
p:
	aL = 0
	goto m
D:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto O
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ai = Fn6335(m, Q)
	a = m.M
	if ai == 0 {
		goto p
	}
	l = ai
	goto l
E:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[104])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto P
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	g = bj
Q:
	B = 0
	if g == B {
		goto q
	}
	bl = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[104])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if as == 0 {
		goto R
	}
	bn = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	n = bn
S:
	if n != 0 {
		goto T
	}
	q = 0
	r = g
	s = B
	goto b
P:
	bk = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	g = bk
	goto Q
q:
	aK = 0
	q = aK
	r = aK
	s = B
	goto b
R:
	bo = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	n = bo
	goto S
T:
	c = Fn6588(m, g, n)
	a = m.M
	if c == 0 {
		q = n
		r = g
		s = B
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bp = m.G11
	if c == bp {
		goto t
	}
	bq = m.G12
	if c == bq {
		goto t
	}
	br = m.G5
	if c != br {
		goto U
	}
t:
	bs = m.G11
	az = base.B2i32(c == bs)
V:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == 0 {
		goto W
	}
	if 1073741823 < o {
		goto u
	}
	aA = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[105])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aC == 0 {
		goto X
	}
	bv = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	h = bv
Y:
	if h == 0 {
		goto q
	}
	bx = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[105])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aE == 0 {
		goto Z
	}
	bz = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	p = bz
aa:
	if p != 0 {
		goto ab
	}
	aF = 0
	q = aF
	r = aF
	s = h
	goto b
U:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ax <= ay {
		az = ay
		goto V
	}
	q = 0
	r = ax
	s = c
	goto b
v:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = S
	f = d
	goto a
Z:
	bA = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	p = bA
	goto aa
W:
	if 1073741823 < o {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		S = c
		goto v
	}
	e = c
	f = d
	goto a
X:
	bw = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	h = bw
	goto Y
ab:
	i = Fn6588(m, h, p)
	a = m.M
	if i == 0 {
		q = p
		r = 0
		s = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		e = i
		f = d
		goto a
	}
	S = i
	goto v
}
func Fn7432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, aN, A, aO, s, L, N, aP, aQ, aR, O, h, aS, P, aT, Q int32
	var aU, aV, e, R, S, aW, t, aX, aY, B, aZ, a0, a1, T, i, a2 int32
	var a3, a4, a5, a6, C, U, V, a7, u, W, X, n, D, Y, a8, a9 int32
	var ba, Z, bb, bc, bd, aa, be, bf, bg, ab, bh, E, bi, v, ac, ad int32
	var bj, bk, bl, ae, j, bm, af, bn, ag, bo, bp, f, ah, ai, bq, w int32
	var br, bs, F, bt, bu, bv, aj, k, bw, bx, by, bz, bA, G, ak, al int32
	var bB, x, am, an, ao, bC, H, bD, y, ap, aq, bE, bF, bG, ar, l int32
	var bH, as, bI, at, bJ, bK, g, au, av, bL, bM, bN, bO, aw, ax, ay int32
	var az, o, I, aA, bP, bQ, bR, aB, bS, bT, bU, aC, bV, bW, bX, p int32
	var J, aD, bY, bZ, b0, aE, b1, b2, b3, aF, b4, b5, b6, b, c, aG int32
	var aH, q, r, aI, aJ, aK, aL, d, aM, z int32
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if s == 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		h = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	h = s
i:
	aS = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[108])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if Q == 0 {
		goto B
	}
	aU = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, h, P)
	a = m.M
	e = aU
C:
	if e != 0 {
		goto D
	}
	q = h
	r = 279
g:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		d = r
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		d = r
		goto a
	}
	aK = q
	aL = r
E:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	d = aL
a:
	aM = m.G1
	Fn7350(m, aM+17083, d, aM+2462)
	a = m.M
	z = 0
h:
	return z
A:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto j
	}
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, N, aQ)
	a = m.M
	if aR != 0 {
		goto F
	}
	d = 279
	goto a
j:
	O = Fn7352(m, A)
	a = m.M
	if O != 0 {
		h = O
		goto i
	}
	d = 279
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
B:
	aV = m.Env.PyObject_GetAttr(m, h, P)
	a = m.M
	e = aV
	goto C
D:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[109])))
	aX = m.G5
	if t != aX {
		goto G
	}
	aY = m.G5
	if e != aY {
		goto c
	}
	u = 1
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if u == 0 {
		goto H
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto I
	}
	d = 281
	goto a
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		d = c
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		d = c
		goto a
	}
	aK = b
	aL = c
	goto E
J:
	a7 = m.Env.PyUnicode_Equal(m, e, t)
	a = m.M
	u = base.B2i32(a7 != 0)
	goto d
c:
	T = 279
	i = m.Env.PyObject_RichCompare(m, e, t, int32(2))
	a = m.M
	if i != 0 {
		goto K
	}
	b = e
	c = T
	goto b
G:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G27
	if B == aZ {
		goto c
	}
	a0 = m.G26
	if B != a0 {
		goto L
	}
	if e != t {
		goto c
	}
	u = 1
	goto d
L:
	a1 = m.G10
	if B != a1 {
		goto c
	}
	if e != t {
		goto J
	}
	u = 1
	goto d
K:
	a2 = m.G11
	if i == a2 {
		goto m
	}
	a3 = m.G12
	if i == a3 {
		goto m
	}
	a4 = m.G5
	if i != a4 {
		goto M
	}
m:
	a5 = m.G11
	C = base.B2i32(i == a5)
N:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if 0 <= C {
		u = C
		goto d
	}
	b = e
	c = T
	goto b
M:
	a6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	C = a6
	goto N
H:
	ab = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[110])))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bh, E, bi)
	a = m.M
	if v == 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		j = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
	j = v
o:
	bm = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[111])))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ag == 0 {
		goto P
	}
	bo = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, j, af)
	a = m.M
	f = bo
Q:
	if f != 0 {
		goto R
	}
	b = j
	c = 285
	goto b
I:
	D = 281
	Y = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[112])))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	ba = m.Env.PyDict_SetItem(m, n, a8, a9)
	a = m.M
	if ba < 0 {
		b = n
		c = D
		goto b
	}
	Z = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[113])))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[114])))
	bd = m.Env.PyDict_SetItem(m, n, bb, bc)
	a = m.M
	if bd < 0 {
		b = n
		c = D
		goto b
	}
	aa = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[115])))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	bg = m.Env.PyDict_SetItem(m, n, be, bf)
	a = m.M
	if bg < 0 {
		b = n
		c = D
		goto b
	}
	z = n
	goto h
O:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto p
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ad, bk)
	a = m.M
	if bl != 0 {
		goto S
	}
	d = 285
	goto a
p:
	ae = Fn7352(m, E)
	a = m.M
	if ae != 0 {
		j = ae
		goto o
	}
	d = 285
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
P:
	bp = m.Env.PyObject_GetAttr(m, j, af)
	a = m.M
	f = bp
	goto Q
R:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bq = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	br = m.G5
	if w != br {
		goto T
	}
	bs = m.G5
	if f != bs {
		goto e
	}
	x = 1
f:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	ao = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[106])))
	H = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[110])))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bC, H, bD)
	a = m.M
	if y == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		l = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	l = y
t:
	bH = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if at == 0 {
		goto V
	}
	bJ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l, as)
	a = m.M
	g = bJ
W:
	if g != 0 {
		goto X
	}
	q = l
	r = 285
	goto g
Y:
	bB = m.Env.PyUnicode_Equal(m, f, w)
	a = m.M
	x = base.B2i32(bB != 0)
	goto f
e:
	aj = 285
	k = m.Env.PyObject_RichCompare(m, f, w, int32(2))
	a = m.M
	if k != 0 {
		goto Z
	}
	q = f
	r = aj
	goto g
T:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = m.G27
	if F == bt {
		goto e
	}
	bu = m.G26
	if F != bu {
		goto aa
	}
	if f != w {
		goto e
	}
	x = 1
	goto f
aa:
	bv = m.G10
	if F != bv {
		goto e
	}
	if f != w {
		goto Y
	}
	x = 1
	goto f
Z:
	bw = m.G11
	if k == bw {
		goto u
	}
	bx = m.G12
	if k == bx {
		goto u
	}
	by = m.G5
	if k != by {
		goto ab
	}
u:
	bz = m.G11
	G = base.B2i32(k == bz)
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if 0 <= G {
		x = G
		goto f
	}
	q = f
	r = aj
	goto g
ab:
	bA = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	G = bA
	goto ac
s:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto ad
	}
	d = 293
	goto a
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto w
	}
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aq, bF)
	a = m.M
	if bG != 0 {
		goto ae
	}
	d = 285
	goto a
w:
	ar = Fn7352(m, H)
	a = m.M
	if ar != 0 {
		l = ar
		goto t
	}
	d = 285
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
V:
	bK = m.Env.PyObject_GetAttr(m, l, as)
	a = m.M
	g = bK
	goto W
X:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bL = m.G11
	if g == bL {
		goto y
	}
	bM = m.G12
	if g == bM {
		goto y
	}
	bN = m.G5
	if g != bN {
		goto af
	}
y:
	bO = m.G11
	ax = base.B2i32(g == bO)
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if ax == 0 {
		goto s
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto ah
	}
	d = 287
	goto a
af:
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto ag
	}
	b = g
	c = 285
	goto b
ah:
	I = 287
	aA = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[119])))
	bR = m.Env.PyDict_SetItem(m, o, bP, bQ)
	a = m.M
	if bR < 0 {
		b = o
		c = I
		goto b
	}
	aB = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[113])))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[114])))
	bU = m.Env.PyDict_SetItem(m, o, bS, bT)
	a = m.M
	if bU < 0 {
		b = o
		c = I
		goto b
	}
	aC = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[115])))
	bW = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[120])))
	bX = m.Env.PyDict_SetItem(m, o, bV, bW)
	a = m.M
	if bX < 0 {
		b = o
		c = I
		goto b
	}
	z = o
	goto h
ad:
	J = 293
	aD = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[112])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[119])))
	b0 = m.Env.PyDict_SetItem(m, p, bY, bZ)
	a = m.M
	if b0 < 0 {
		b = p
		c = J
		goto b
	}
	aE = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[113])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[114])))
	b3 = m.Env.PyDict_SetItem(m, p, b1, b2)
	a = m.M
	if b3 < 0 {
		b = p
		c = J
		goto b
	}
	aF = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[115])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[121])))
	b6 = m.Env.PyDict_SetItem(m, p, b4, b5)
	a = m.M
	if 0 <= b6 {
		z = p
		goto h
	}
	b = p
	c = J
	goto b
}
func Fn7444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, a3, b, a4, a5, j, R, a6, F, a7, r, S, T, a8, a9, ba int32
	var U, l, bb, bc, G, H, V, W, X, Y, o, s, Z, aa, ab, c int32
	var ac, ad, ae, af, t, ag, ah, bd, I, be, u, ai, aj, bf, bg, bh int32
	var ak, k, bi, al, bj, am, bk, bl, i, D, an, ao, ap, bm, bn, E int32
	var d, aq, J, ar, as, at, bo, bp, bq, br, au, K, av, aw, ax, ay int32
	var bs, L, bt, v, az, aA, bu, bv, bw, aB, aC, bx, by, aD, aE, aF int32
	var aG, n, bz, bA, N, O, aH, aI, aJ, aK, w, p, aL, aM, aN, aO int32
	var aP, aQ, aR, q, bB, aS, bC, aT, bD, bE, P, Q, e, f, g, h int32
	var aU, x, y, z, A, aV, aW, aX, aY, aZ, a0, a1, a2, B int32
	C = 0
	a3 = m.G0
	b = a3 - 16
	m.G0 = b
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[122])))
	j = Fn7335(m, a5, C, C)
	a = m.M
	if j == C {
		goto x
	}
	R = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	F = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a6, F, a7)
	a = m.M
	if r == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		l = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	l = r
h:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = m.G28
	if bb == bc {
		goto z
	}
	o = 0
	s = l
	Z = b + 8
	aa = -2147483648
A:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn7342(m, s, Z, aa)
	a = m.M
	if o == ab {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = 0
	if c != 0 {
		goto B
	}
	ag = 0
	e = 359
	f = t
	g = ag
	h = ag
a:
	aU = m.G1
	Fn7350(m, aU+58754, e, aU+2462)
	a = m.M
	x = 0
	y = f
	z = g
	A = h
C:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if z == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	if y == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if A == 0 {
		B = x
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		B = x
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		B = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = x
b:
	m.G0 = b + 16
	return B
k:
	Q = 0
	e = 359
	f = Q
	g = Q
	h = Q
	goto a
l:
	e = 360
	f = t
	g = c
	h = 0
	goto a
m:
	if ax == 0 {
		goto D
	}
	ay = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[106])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[124])))
	bt = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bs, L, bt)
	a = m.M
	if v == 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		n = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
	n = v
n:
	bz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bA = m.G28
	if bz == bA {
		goto F
	}
	w = n
	p = 0
	aL = b + 8
	aM = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	aN = Fn7342(m, w, aL, aM)
	a = m.M
	if p == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if aN != 0 {
		q = aN
		goto p
	}
	e = 361
	f = d
	g = c
	h = 0
	goto a
x:
	aw = m.G1
	Fn7350(m, aw+58754, 357, aw+2462)
	a = m.M
	B = C
	goto b
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto H
	}
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, T, a9)
	a = m.M
	if ba == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	U = Fn7352(m, F)
	a = m.M
	if U == 0 {
		goto k
	}
	l = U
	goto h
z:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	o = H
	s = G
	Z = b + 4
	aa = 1
	goto A
B:
	ah = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[106])))
	I = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[107])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bd, I, be)
	a = m.M
	if u == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		k = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	k = u
r:
	bi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[125])))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if am == 0 {
		goto L
	}
	bk = m.T0[am].(func(*base.Module, int32, int32) int32)(m, k, al)
	a = m.M
	i = bk
M:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto N
	}
	if 1073741823 < D {
		goto s
	}
	an = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
O:
	ap = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	E = 0
	d = m.Env.PyObject_VectorcallMethod(m, bn, b+4, int32(-2147483646), E)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto g
	}
	J = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		as = J
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto g
	}
	as = ar
P:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if d != 0 {
		goto Q
	}
	e = 360
	f = 0
	g = c
	h = E
	goto a
K:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto R
	}
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, aj, bg)
	a = m.M
	if bh == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ak = Fn7352(m, I)
	a = m.M
	if ak == 0 {
		goto l
	}
	k = ak
	goto r
L:
	bl = m.Env.PyObject_GetAttr(m, k, al)
	a = m.M
	i = bl
	goto M
N:
	K = 360
	if D <= 1073741823 {
		goto S
	}
	e = K
	f = t
	g = c
	h = 0
	goto a
Q:
	bo = m.G11
	if d == bo {
		goto t
	}
	bp = m.G12
	if d == bp {
		goto t
	}
	bq = m.G5
	if d != bq {
		goto T
	}
t:
	br = m.G11
	ax = base.B2i32(d == br)
	goto m
T:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		ax = au
		goto m
	}
	e = 361
	f = d
	g = c
	h = 0
	goto a
S:
	av = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		e = K
		f = t
		g = c
		h = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = K
	f = t
	g = c
	h = 0
	goto a
p:
	bB = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[128])))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aT == 0 {
		goto U
	}
	bD = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, q, aS)
	a = m.M
	P = bD
V:
	if P == 0 {
		goto W
	}
	x = P
	y = d
	z = c
	A = q
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	aD = 0
	aE = m.Env.PyObject_VectorcallMethod(m, by, b+4, int32(-2147483646), aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if aE != 0 {
		q = aE
		goto p
	}
	e = 361
	f = d
	g = c
	h = aD
	goto a
E:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto v
	}
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aA, bv)
	a = m.M
	if bw != 0 {
		goto Y
	}
	e = 361
	f = d
	g = c
	h = E
	goto a
v:
	aB = Fn7352(m, L)
	a = m.M
	if aB != 0 {
		n = aB
		goto n
	}
	e = 361
	f = d
	g = c
	h = E
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
F:
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = N
	p = O
	aL = b + 4
	aM = 3
	goto G
U:
	bE = m.Env.PyObject_GetAttr(m, q, aS)
	a = m.M
	P = bE
	goto V
W:
	e = 363
	f = d
	g = c
	h = q
	goto a
}
func Fn7457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, be, b, ab, ac, J, K, ad, L, ae, N, af, bf, bg, h, y int32
	var ag, O, ah, bh, ai, bi, aj, P, ak, bj, al, bk, bl, z, am, an int32
	var A, ao, Q, R, l, ap, B, aq, ar, as, bm, at, bn, au, S, T int32
	var U, bo, av, bp, bq, n, br, aw, ax, bs, bt, bu, ay, az, C, aA int32
	var aB, D, aC, aD, aE, o, p, i, E, aF, V, bv, bw, aG, aH, aI int32
	var q, f, r, s, bx, aJ, by, W, bz, t, aK, aL, bA, bB, bC, aM int32
	var bD, X, bE, u, aN, aO, bF, bG, bH, aP, c, aQ, aR, aS, aT, bI int32
	var bJ, bK, bL, j, F, aU, Y, aV, d, bM, bN, Z, aa, aW, aX, aY int32
	var aZ, k, v, a0, a1, a2, a3, a4, a5, a6, e, a7, g, G, a8, a9 int32
	var H, ba, bb, I, bc, bd, w int32
	var bO, bP int64
	_, _ = br, bu
	x = 0
	be = m.G0
	b = be - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ab = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == x {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J <= -1 {
		goto b
	}
	if J == 0 {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 14571
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	br = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto E
	}
	aw = n + 4318
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 0 {
		goto G
	}
	ax = 3
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, n+88888, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	aE = m.G1
	Fn7350(m, aE+14561, 488, aE+2462)
	a = m.M
	w = 0
e:
	m.G0 = b + 64
	return w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if G == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		w = g
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		w = g
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		w = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = g
	goto e
a:
	a7 = m.G1
	Fn7350(m, a7+14561, e, a7+2462)
	a = m.M
	g = 0
	goto c
d:
	bx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[106])))
	if r == 0 {
		goto I
	}
	by = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[133])))
	bz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, W, bz)
	a = m.M
	if t == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		d = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aK + 1
	d = t
o:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G28
	if bM == bN {
		goto K
	}
	k = 0
	v = d
	a0 = -2147483646
	a1 = s
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	a2 = Fn7342(m, v, a1, a0)
	a = m.M
	if k == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if a2 != 0 {
		g = a2
		goto c
	}
	e = 495
	goto a
q:
	q = aH
	f = aI
	r = 1
	s = b + 36
	goto d
r:
	E = b + 36
	aF = m.G11
	V = base.B2i32(i == aF)
	if i == aF {
		q = o
		f = p
		r = V
		s = E
		goto d
	}
	bv = m.G12
	if i == bv {
		q = o
		f = p
		r = V
		s = E
		goto d
	}
	bw = m.G5
	if i == bw {
		q = o
		f = p
		r = V
		s = E
		goto d
	}
	aG = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aG {
		q = o
		f = p
		r = aG
		s = E
		goto d
	}
	e = 494
	goto a
M:
	if h == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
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
		Q = 0
		R = x
		goto s
	case 2:
		an = x
		goto t
	case 3:
		goto O
	default:
		goto D
	}
l:
	bf = m.G1
	bg = Fn7406(m, l3, l1+l2<<2, b+32, b+48, l2, J, bf+14571)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bg < 0 {
		goto M
	}
	if h != 0 {
		O = h
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	O = y
P:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		P = ah
		goto R
	}
	bh = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ai {
		goto S
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ai + 1
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	P = aj
R:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		o = P
		p = O
		i = ak
		goto r
	}
	bj = m.G11
	al = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < al {
		goto T
	}
	bk = m.G11
	*(*int32)(unsafe.Add(a, uint32(bk))) = al + 1
T:
	bl = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	aH = P
	aI = O
	goto q
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	goto l
n:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto m
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	goto n
u:
	if U != 0 {
		o = S
		p = T
		i = U
		goto r
	}
	bo = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < av {
		goto X
	}
	bp = m.G11
	*(*int32)(unsafe.Add(a, uint32(bp))) = av + 1
X:
	bq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	aH = S
	aI = T
	goto q
v:
	bm = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < at {
		goto Y
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	S = au
	T = ar
	U = as
	goto u
N:
	B = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	ar = B
	as = 0
	goto v
s:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if Q == 0 {
		ar = l
		as = R
		goto v
	}
	S = Q
	T = l
	U = R
	goto u
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	Q = A
	R = an
	goto s
O:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	an = z
	goto t
E:
	aw = n + 5029
	goto F
G:
	ax = 0
	goto H
I:
	bD = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[132])))
	bE = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, X, bE)
	a = m.M
	if u == 0 {
		goto ad
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		c = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
	c = u
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	if aS == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto x
	}
	bI = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	j = bI
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto ae
	}
	if 1073741823 < F {
		g = j
		goto c
	}
	aU = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = j
	goto c
J:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto z
	}
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aL, bB)
	a = m.M
	if bC != 0 {
		goto af
	}
	e = 495
	goto a
z:
	aM = Fn7352(m, W)
	a = m.M
	if aM != 0 {
		d = aM
		goto o
	}
	e = 495
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ad:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto A
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aO, bG)
	a = m.M
	if bH != 0 {
		goto ag
	}
	e = 497
	goto a
A:
	aP = Fn7352(m, X)
	a = m.M
	if aP != 0 {
		c = aP
		goto w
	}
	e = 497
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
x:
	if aR == 0 {
		goto ah
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if bJ != 0 {
		bK = Fn7360(m, c, f)
		a = m.M
		j = bK
		goto y
	}
ah:
	bL = Fn7361(m, c, f)
	a = m.M
	j = bL
	goto y
ae:
	Y = 497
	if 1073741823 < F {
		e = Y
		goto a
	}
	aV = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		e = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = Y
	goto a
K:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + 1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	k = aa
	v = Z
	a0 = 3
	a1 = b + 32
	goto L
}
func Fn7623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a0, b, a1, D, E, W, a2, a3, i, t, a4, a5, a6, u, X int32
	var F, j, a7, G, k, a8, Y, H, v, a9, ba, bb, Z, aa, ab, I int32
	var ac, bc, J, d, e, ad, bd, K, be, p, ae, af, bf, bg, bh, ag int32
	var c, bi, ah, bj, ai, bk, bl, f, w, aj, bm, bn, L, N, ak, al int32
	var am, an, q, n, ao, ap, x, aq, ar, as, at, au, av, O, aw, ax int32
	var r, bo, l, g, bp, ay, bq, br, bs, bt, bu, P, az, aA, Q, bv int32
	var aB, R, aC, bw, bx, S, by, y, aD, z, aE, aF, T, aG, aH, A int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, U, o, aQ, B, aR, aS, aT, aU int32
	var aV, aW, h, C, aX, aY, aZ, s int32
	var bz int64
	_, _ = a6, bb
	V = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	a1 = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	if l3 == V {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 10573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+88888, b)
	a = m.M
a:
	aZ = m.G1
	Fn7499(m, aZ+10564, 78, aZ+2191)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
q:
	ad = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[135])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[136])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if p == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		c = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	c = p
r:
	bi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[137])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ai == 0 {
		goto C
	}
	bk = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bk
D:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto E
	}
	if 1073741823 < w {
		goto s
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = m.G28
	if bm == bn {
		goto F
	}
	q = f
	n = 0
	ao = b + 60
	ap = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	x = Fn7493(m, q, ao, ap)
	a = m.M
	if n == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if x == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	O = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= aw {
		o = O
		goto v
	}
	aP = aw
	U = O
H:
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
	o = U
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	if B == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = o
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		h = o
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		h = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = o
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		s = h
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		s = h
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		s = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto c
I:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
J:
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
K:
	bc = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	J = k
	d = I
	e = bc
	goto q
L:
	if i == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = a7
M:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	if k == 0 {
		goto N
	}
	a8 = m.G5
	if k != a8 {
		goto I
	}
N:
	Y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if Y != 0 {
		G = Y
		goto M
	}
	H = 0
	J = H
	d = H
	e = H
	goto q
o:
	if l2 != 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	F = u
	goto j
p:
	a2 = m.G1
	a3 = Fn7624(m, l3, l1+l2<<2, b+56, b+52, l2, D, a2+10573)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto L
	}
	if l2 != 0 {
		F = i
		goto j
	}
	if i != 0 {
		F = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 10573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+88888, b+32)
	a = m.M
	goto a
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto p
b:
	r = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bo = m.G54
	if r == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bo)))
	if l != g {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	z = r
R:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	T = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if aG < 1073741824 {
		aP = aG
		U = T
		goto H
	}
	o = T
	goto v
B:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto S
	}
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, af, bg)
	a = m.M
	if bh == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ag = Fn7512(m, K)
	a = m.M
	if ag == 0 {
		goto b
	}
	c = ag
	goto r
C:
	bl = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bl
	goto D
E:
	if 1073741823 < w {
		goto b
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
F:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
U:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	q = L
	n = N
	ao = b + 56
	ap = 2
	goto G
e:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	if A == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aO = m.G1
	Fn7499(m, aO+10564, 80, aO+2191)
	a = m.M
	h = 0
	goto d
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	if ay&67108864 == 0 {
		goto V
	}
	bq = Fn7517(m, l, g)
	a = m.M
	S = bq
x:
	if S == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = by
y:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aD
	if y == aD {
		goto k
	}
	z = y
	goto R
V:
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+84))
	if -1 < bs {
		goto f
	}
	if -1 < ay {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bt&1073741824 == 0 {
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bu&64 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if P == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if az < 1 {
		goto e
	}
	aA = az
	Q = P + 16
X:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bv == g {
		y = r
		goto y
	}
	aB = aA + -1
	if aB == 0 {
		goto e
	}
	aA = aB
	Q = Q + 4
	goto X
f:
	bx = m.Env.PyErr_GivenExceptionMatches(m, l, g)
	a = m.M
	S = bx
	goto x
W:
	R = l
Y:
	if R == 0 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if aC != g {
		R = aC
		goto Y
	}
	y = r
	goto y
Z:
	bw = m.G18
	S = base.B2i32(g == bw)
	goto x
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, y, aT, p, O, z, P, A, Q, B, R, C, S, aU, aV int32
	var D, T, E, U, F, V, G, W, q, aW, aX, aY, aZ, a0, X, Y int32
	var H, Z, I, a1, aa, ab, J, h, i, a2, a3, a4, a5, ac, ad, a6 int32
	var ae, j, k, l, e, a7, af, a8, a9, c, ag, ba, bb, f, ah, K int32
	var ai, aj, ak, bc, al, bd, am, be, bf, d, an, ao, bg, bh, r, ap int32
	var L, aq, ar, as, at, au, av, aw, ax, ay, bi, s, N, az, g, aA int32
	var aB, aC, aD, aE, aF, aG, aH, n, t, bj, bk, bl, u, aI, aJ, v int32
	var aK, aL, w, aM, aN, x, aO, aP, aQ, o int32
	var aR, bm, bn int64
	_, _ = aY, bl
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	y = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bm = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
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
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+88888, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aQ = m.G1
	Fn7499(m, aQ+63275, 591, aQ+2191)
	a = m.M
	o = 0
d:
	m.G0 = b + 112
	return o
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, t+88888, b+32)
	a = m.M
	goto b
A:
	n = i + 2
	goto a
B:
	n = i + 3
	goto a
e:
	a6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[141])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if af == 0 {
		goto C
	}
	a8 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = a8
D:
	if c == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483644), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	K = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aj = K
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai
F:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		goto r
	}
	bc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[143])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if am == 0 {
		goto G
	}
	be = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	d = be
H:
	if d == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto k
	}
	L = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		ar = L
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq
J:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if r == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av <= 1073741823 {
		goto K
	}
	g = f
f:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if l == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if j == 0 {
		o = g
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		o = g
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = g
	goto d
v:
	X = 0
	Y = (X - l2) & 3
	if Y == X {
		J = l2
		goto L
	}
	H = b + 96 + l2<<2
	Z = Y
	I = l2
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a1 == 0 {
		n = I
		goto a
	}
	aa = I + 1
	ab = Z + -1
	if ab != 0 {
		H = H + 4
		Z = ab
		I = aa
		goto M
	}
	J = aa
L:
	if uint32(l2+-1) < 3 {
		goto e
	}
	h = b + 96 + J<<2
	i = J
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a2 == 0 {
		n = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a3 != 0 {
		goto O
	}
	n = i + 1
	goto a
x:
	aZ = m.G1
	a0 = Fn7624(m, l3, O, b+64, b+96, l2, p, aZ+63478)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto v
n:
	if l2 != 4 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto e
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aU = m.G1
	aV = Fn7624(m, l3, O, b+64, b+96, l2, p, aU+63478)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto v
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto o
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto p
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto q
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a5 == 0 {
		goto B
	}
	ac = 4
	ad = i + ac
	if ad != ac {
		h = h + 16
		i = ad
		goto N
	}
	goto e
C:
	a9 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = a9
	goto D
w:
	if 1073741823 < N {
		g = s
		goto f
	}
	az = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		g = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = s
	goto f
s:
	ay = m.G1
	Fn7499(m, ay+63275, 593, ay+2191)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	s = 0
	N = bi
	goto w
r:
	ax = m.G1
	Fn7499(m, ax+63275, 592, ax+2191)
	a = m.M
	g = 0
	goto f
G:
	bf = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	d = bf
	goto H
K:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	s = f
	N = aw
	goto w
}
func Fn8132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aU, b, aV, F, G, Q, H, aW, aX, k, y, aY, aZ, a0, z int32
	var R, o, S, A, T, a1, U, V, p, a2, B, a3, a4, a5, W, X int32
	var a6, Y, Z, aa, ab, ac, ad, e, ae, af, a7, a8, h, I, J, ag int32
	var a9, ba, c, q, ah, ai, aj, bb, bc, r, s, ak, al, K, L, am int32
	var an, i, C, l, D, bd, d, ao, ap, aq, ar, t, be, bf, bg, bh int32
	var u, bi, bj, N, O, as, at, au, av, aw, v, n, ax, w, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, aO int32
	var aP, g, j, aQ, aR, E, aS, aT, x int32
	var bk int64
	_, _, _ = a0, a2, a5
	P = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aV = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == P {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 22288
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 89434
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+88888, b)
	a = m.M
a:
	ad = m.G1
	Fn7925(m, ad+22278, 904, ad+2114)
	a = m.M
	x = 0
c:
	m.G0 = b + 64
	return x
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		x = g
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		x = g
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		x = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = g
	goto c
B:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[148])))
	c = Fn7922(m, h, ba)
	a = m.M
	if c == 0 {
		goto C
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
D:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G28
	if bb == bc {
		goto E
	}
	i = 0
	C = b + 60
	l = c
	D = -2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	d = Fn7937(m, l, C, D)
	a = m.M
	if i == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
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
	if d == 0 {
		goto o
	}
	t = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	u = Fn7931(m, t+718436, be, e, bf, bg, bh)
	a = m.M
	if u == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G28
	if bi == bj {
		goto G
	}
	aw = b + 60
	v = d
	n = 0
	ax = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	w = Fn7937(m, v, aw, ax)
	a = m.M
	if n == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		f = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
	f = w
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if f != 0 {
		goto I
	}
	g = 0
	j = e
	goto b
h:
	ag = m.G1
	Fn7925(m, ag+22278, I, ag+2114)
	a = m.M
	g = 0
	j = J
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
J:
	af = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[149])))
	h = Fn7921(m, a8, b+56, 1)
	a = m.M
	if h != 0 {
		goto B
	}
	I = 927
	J = e
	goto h
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+152))
	Y = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if Y != 0 {
		e = Y
		goto t
	}
	Z = 904
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		I = Z
		J = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	I = Z
	J = ac
	goto h
K:
	if k == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	S = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[146])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[147])))
	if T < 1 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if a1 != 12 {
		goto u
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147]))) = V
	p = *(*int32)(unsafe.Add(a, uint32(U+820964+V<<2)+3188))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	a2 = m.Env.PyObject_Init(m, p, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	e = p
	goto t
j:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	o = z
	goto i
k:
	H = 0
	aW = m.G1
	aX = Fn8017(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aW+22288, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < H {
		goto K
	}
	if l2 != 0 {
		o = k
		goto i
	}
	if k != 0 {
		o = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 22288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 89434
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, y+88888, b+32)
	a = m.M
	goto a
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
v:
	f = 0
	goto r
o:
	aL = m.G1
	Fn7925(m, aL+22278, 929, aL+2114)
	a = m.M
	goto v
F:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aK = m.G1
	Fn7925(m, aK+22278, 929, aK+2114)
	a = m.M
	goto v
C:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aH = m.G1
	Fn7925(m, aH+22278, 927, aH+2114)
	a = m.M
	g = 0
	j = e
	goto b
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
N:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
O:
	K = 2
	L = b + 56
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		i = s
		C = L
		l = r
		D = K
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		i = s
		C = L
		l = r
		D = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = s
	C = L
	l = r
	D = K
	goto e
G:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
Q:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aw = b + 56
	v = N
	n = O
	ax = 2
	goto H
I:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		g = f
		j = e
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		g = f
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = f
	j = e
	goto b
}
func Fn8442(m *base.Module) int32 {
	a := m.M
	var aw, b, c, ax, ay, az, aA, aB, aC, J, K, aD, L, N, O, P int32
	var d, aE, aF, Q, e, aG, aH, R, f, aI, aJ, S, g, aK, aL, T int32
	var h, aM, aN, U, i, aO, aP, V, j, aQ, aR, W, k, aS, aT, X int32
	var l, aU, aV, Y, n, aW, aX, Z, o, aY, aZ, aa, p, a0, a1, ab int32
	var q, a2, a3, ac, r, a4, a5, ad, s, a6, a7, ae, t, a8, a9, af int32
	var u, ba, bb, ag, v, bc, bd, ah, w, be, bf, ai, x, bg, bh, aj int32
	var y, bi, bj, ak, z, bk, bl, al, A, bm, bn, am, B, bo, bp, an int32
	var C, bq, br, ao, D, bs, bt, ap, E, bu, bv, aq, F, bw, bx, ar int32
	var G, by, bz, as, H, bA, bB, at, I, bC, bD, au, av int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	aw = m.G0
	b = aw - 144
	m.G0 = b
	c = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	bF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bJ
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	bK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	bR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	J = m.Env.PyTuple_FromArray(m, b, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[175])))
	L = m.G5
	N = m.Env.PySlice_New(m, L, aD, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = S
	if S == 0 {
		goto a
	}
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188]))) = T
	if T == 0 {
		goto a
	}
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191]))) = U
	if U == 0 {
		goto a
	}
	i = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193]))) = V
	if V == 0 {
		goto a
	}
	j = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198]))) = X
	if X == 0 {
		goto a
	}
	l = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200]))) = Y
	if Y == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202]))) = Z
	if Z == 0 {
		goto a
	}
	o = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[211]))) = ad
	if ad == 0 {
		goto a
	}
	s = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213]))) = ae
	if ae == 0 {
		goto a
	}
	t = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215]))) = af
	if af == 0 {
		goto a
	}
	u = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218]))) = ag
	if ag == 0 {
		goto a
	}
	v = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[220]))) = ah
	if ah == 0 {
		goto a
	}
	w = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	ai = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[223]))) = ai
	if ai == 0 {
		goto a
	}
	x = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	aj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226]))) = aj
	if aj == 0 {
		goto a
	}
	y = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	ak = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	al = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231]))) = al
	if al == 0 {
		goto a
	}
	A = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	am = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233]))) = am
	if am == 0 {
		goto a
	}
	B = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	an = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[236]))) = an
	if an == 0 {
		goto a
	}
	C = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[238]))) = ao
	if ao == 0 {
		goto a
	}
	D = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	ap = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[240]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[243]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	ar = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[246]))) = ar
	if ar == 0 {
		goto a
	}
	G = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	as = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[248]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	at = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[251]))) = at
	if at == 0 {
		goto a
	}
	I = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253]))) = au
	if au != 0 {
		av = 0
		goto b
	}
a:
	av = -1
b:
	m.G0 = b + 144
	return av
}
func Fn9049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, aT, B, C, R, aU, aV, i, t, aW, aX, aY, u, S int32
	var c, aZ, T, a0, U, a1, v, a2, a3, a4, V, W, a5, j, X, D int32
	var E, a6, a7, e, Y, Z, a8, a9, ba, bb, aa, ab, ac, ad, ae, af int32
	var bc, F, bd, w, ag, ah, be, bf, bg, ai, bh, aj, bi, ak, bj, bk int32
	var k, G, H, bl, bm, f, al, am, bn, bo, bp, bq, an, ao, ap, aq int32
	var ar, as, br, I, bs, x, at, au, bt, bu, bv, av, bw, aw, bx, ax int32
	var by, bz, l, J, K, bA, bB, g, ay, az, bC, bD, bE, bF, aA, aB int32
	var aC, aD, aE, bG, aF, bH, L, bI, y, aG, aH, bJ, bK, bL, aI, bM int32
	var N, bN, z, aJ, A, q, aK, bO, bP, bQ, aL, O, r, s, n, o int32
	var p, aM, aN, aO, h, d, aP, aQ, aR, P int32
	var bR int64
	_, _ = aY, a4
	Q = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	aT = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	if l3 == Q {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 6776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+88888, b)
	a = m.M
c:
	aR = m.G1
	Fn8860(m, aR+6766, 406, aR+2241)
	a = m.M
	P = 0
j:
	m.G0 = b + 80
	return P
k:
	X = 0
	D = 408
	if j == X {
		O = D
		goto f
	}
	E = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[256])))
	e = Fn8977(m, j, a7, E)
	a = m.M
	if e == E {
		n = j
		o = E
		p = D
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a8 = m.G11
	if e == a8 {
		goto m
	}
	a9 = m.G12
	if e == a9 {
		goto m
	}
	ba = m.G5
	if e != ba {
		goto A
	}
m:
	bb = m.G11
	ac = base.B2i32(e == bb)
B:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if ac != 0 {
		goto C
	}
	af = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[257])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[258])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bc, F, bd)
	a = m.M
	if w == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag < 1073741824 {
		A = ag
		q = w
		goto e
	}
	h = w
	d = c
a:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	P = h
	goto j
E:
	a5 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	j = a5
	goto k
F:
	if i == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
g:
	aZ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[255])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if U == 0 {
		goto E
	}
	a1 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	j = a1
	goto k
h:
	if l2 != 1 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto g
i:
	aU = m.G1
	aV = Fn8960(m, l3, l1+l2<<2, b+64, b+76, l2, B, aU+6776)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV < 0 {
		goto F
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 6776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+88888, b+32)
	a = m.M
	goto c
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
b:
	Fn8835(m, n)
	a = m.M
	Fn8835(m, o)
	a = m.M
	aM = m.G1
	Fn8860(m, aM+6766, p, aM+2241)
	a = m.M
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == aN {
		P = X
		goto j
	}
	h = aN
	d = aO
	goto a
d:
	n = 0
	o = r
	p = s
	goto b
p:
	r = 0
	s = 409
	goto d
f:
	r = 0
	s = O
	goto d
A:
	aa = 0
	ab = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aa <= ab {
		ac = ab
		goto B
	}
	n = aa
	o = e
	p = D
	goto b
q:
	r = 0
	s = 411
	goto d
r:
	r = 0
	s = 413
	goto d
I:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto J
	}
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aK, bP)
	a = m.M
	if bQ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	aL = Fn8866(m, N)
	a = m.M
	if aL != 0 {
		h = aL
		d = c
		goto a
	}
K:
	r = 0
	s = 415
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	h = q
	d = c
	goto a
C:
	bh = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[255])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ak == 0 {
		goto L
	}
	bj = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	k = bj
M:
	G = 410
	if k == 0 {
		O = G
		goto f
	}
	H = 0
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[259])))
	f = Fn8977(m, k, bm, H)
	a = m.M
	if f == H {
		n = H
		o = k
		p = G
		goto b
	}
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
	bn = m.G11
	if f == bn {
		goto t
	}
	bo = m.G12
	if f == bo {
		goto t
	}
	bp = m.G5
	if f != bp {
		goto N
	}
t:
	bq = m.G11
	ap = base.B2i32(f == bq)
O:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if ap != 0 {
		goto P
	}
	as = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[257])))
	I = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[260])))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, br, I, bs)
	a = m.M
	if x == 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if at < 1073741824 {
		A = at
		q = x
		goto e
	}
	h = x
	d = c
	goto a
D:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto R
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn8866(m, F)
	a = m.M
	if ai == 0 {
		goto p
	}
	h = ai
	d = c
	goto a
L:
	bk = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	k = bk
	goto M
N:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if an <= ao {
		ap = ao
		goto O
	}
	n = f
	o = an
	p = G
	goto b
P:
	bw = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[255])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ax == 0 {
		goto S
	}
	by = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = by
T:
	J = 412
	if l == 0 {
		O = J
		goto f
	}
	K = 0
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[261])))
	g = Fn8977(m, l, bB, K)
	a = m.M
	if g == K {
		n = l
		o = K
		p = J
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bC = m.G11
	if g == bC {
		goto w
	}
	bD = m.G12
	if g == bD {
		goto w
	}
	bE = m.G5
	if g != bE {
		goto U
	}
w:
	bF = m.G11
	aC = base.B2i32(g == bF)
V:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bG = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[257])))
	if aC != 0 {
		goto W
	}
	bH = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[262])))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aF, L, bI)
	a = m.M
	if y == 0 {
		goto X
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if aG < 1073741824 {
		A = aG
		q = y
		goto e
	}
	h = y
	d = c
	goto a
Q:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Y
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, au, bu)
	a = m.M
	if bv == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	av = Fn8866(m, I)
	a = m.M
	if av == 0 {
		goto q
	}
	h = av
	d = c
	goto a
S:
	bz = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = bz
	goto T
U:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aA <= aB {
		aC = aB
		goto V
	}
	n = aA
	o = g
	p = J
	goto b
W:
	bM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[263])))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aF, N, bN)
	a = m.M
	if z == 0 {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= aJ {
		h = z
		d = c
		goto a
	}
	A = aJ
	q = z
	goto e
X:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Z
	}
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aH, bK)
	a = m.M
	if bL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aI = Fn8866(m, L)
	a = m.M
	if aI == 0 {
		goto r
	}
	h = aI
	d = c
	goto a
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, L, a0, B, C, N, D, O, E, a1, a2, P, a3, Q, a4 int32
	var R, F, a5, t, a6, a7, a8, u, S, T, v, U, G, H, V, a9 int32
	var W, ba, X, l, c, f, j, bb, Y, Z, aa, bc, bd, be, w, ab int32
	var ac, ad, bf, ae, bg, af, bh, bi, ag, ah, ai, n, aj, bj, bk, bl int32
	var bm, d, bn, bo, ak, al, x, am, bp, I, bq, o, an, ao, br, bs int32
	var bt, ap, e, bu, bv, J, K, aq, ar, as, at, p, k, au, av, aw int32
	var ax, ay, az, aA, aB, bw, bx, by, aC, bz, aD, bA, bB, aE, aF, bC int32
	var aG, bD, bE, y, aH, aI, aJ, aK, aL, aM, aN, aO, aP, q, aQ, aR int32
	var g, h, aS, aT, r, aU, i, z, aV, aW, A, aX, aY, s int32
	var bF int64
	_, _, _ = a8, bb, be
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	bF = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 68419
	bb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	Y = j + 4318
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto z
	}
	Z = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto B
	}
	aa = j + 18628
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, j+88888, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	ad = m.G1
	Fn9206(m, ad+63581, 309, ad+2134)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = i
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		s = i
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = i
	goto c
a:
	aU = m.G1
	Fn9206(m, aU+63581, r, aU+2134)
	a = m.M
	i = 0
	goto d
D:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[266])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	if af == 0 {
		goto E
	}
	bh = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, f)
	a = m.M
	ag = bh
F:
	if 0 <= ag {
		goto G
	}
	g = f
	h = 310
e:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		r = h
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = h
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto D
	}
	r = 310
	goto a
l:
	switch l2 + -1 {
	case 0:
		G = 0
		goto o
	case 1:
		goto H
	default:
		goto w
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
m:
	E = 0
	a1 = m.G1
	a2 = Fn9333(m, l3, l1+l2<<2, b+56, E, b+72, l2, B, a1+68419, E)
	a = m.M
	if a2 < E {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P != 0 {
		F = P
		goto I
	}
	a3 = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Q {
		goto J
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = Q + 1
J:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	F = R
I:
	if l2 != 0 {
		l = F
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 != 0 {
		l = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+88888, b+32)
	a = m.M
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto m
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if G != 0 {
		l = G
		goto f
	}
	a9 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < W {
		goto N
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = W + 1
N:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	l = X
	goto f
H:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	G = v
	goto o
x:
	Y = j + 5029
	goto y
z:
	Z = 1
	goto A
B:
	aa = j + 89434
	goto C
E:
	bi = m.Env.PyObject_SetAttr(m, c, ae, f)
	a = m.M
	ag = bi
	goto F
G:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	n = m.G1
	aj = 0
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	d = Fn9200(m, n+736384, aj, bj, aj, bk, bl, bm)
	a = m.M
	if d == 0 {
		r = 311
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[271])))
	ak = 0
	al = m.Env.PyObject_CallObject(m, bo, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = al
	x = 311
	if al == ak {
		g = d
		h = x
		goto e
	}
	am = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[269])))
	I = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[272])))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bp, I, bq)
	a = m.M
	if o == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		e = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	e = o
q:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G28
	if bu == bv {
		goto Q
	}
	p = e
	k = 0
	au = b + 60
	av = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aw = 0
	ax = Fn9204(m, p, au, av, aw)
	a = m.M
	if k == aw {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if ax == 0 {
		g = d
		h = x
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = ax
	bx = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bx + 5063
	by = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[273])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aD == 0 {
		goto S
	}
	bA = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, d)
	a = m.M
	aE = bA
T:
	aF = 0
	if aF <= aE {
		goto U
	}
	aO = 318
V:
	aP = m.G1
	Fn9206(m, aP+63581, aO, aP+2134)
	a = m.M
	q = aF
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		i = q
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = q
	goto d
P:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto W
	}
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ao, bs)
	a = m.M
	if bt == 0 {
		g = d
		h = x
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ap = Fn9209(m, I)
	a = m.M
	if ap == 0 {
		g = d
		h = x
		goto e
	}
	e = ap
	goto q
Q:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
Y:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	p = J
	k = K
	au = b + 56
	av = 2
	goto R
S:
	bB = m.Env.PyObject_SetAttr(m, c, aC, d)
	a = m.M
	aE = bB
	goto T
U:
	bC = m.G5
	if l == bC {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if y != 0 {
		goto aa
	}
	aO = 320
	goto V
g:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		q = aL
		goto s
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	q = aN
	goto s
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto g
}
func Fn9987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aX, b, R, D, E, S, F, T, G, U, H, aY, aZ, V, a0 int32
	var p, W, q, a1, I, a2, r, X, J, K, Y, L, Z, a3, s, aa int32
	var k, a4, ab, ac, a5, a6, a7, g, ad, a8, h, a9, N, ba, l, ae int32
	var af, bb, bc, bd, ag, c, be, ah, bf, ai, bg, bh, d, t, aj, bi int32
	var bj, O, P, ak, al, am, an, n, ao, i, ap, e, aq, ar, as, at int32
	var Q, bk, au, bl, av, bm, bn, aw, u, ax, bo, ay, bp, az, bq, br int32
	var aA, aB, aC, aD, aE, aF, aG, aH, f, aI, j, v, aJ, aK, w, aL int32
	var aM, x, aN, aO, aP, y, bs, bt, bu, z, aQ, aR, A, aS, aT, B int32
	var aU, aV, aW, o int32
	var bv, bw int64
	_, _, _ = a4, a7, bu
	C = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == C {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ab = k + 4318
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto C
	}
	ac = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, k+88888, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aW = m.G1
	Fn9872(m, aW+66170, 312, aW+2403)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+88888, b+32)
	a = m.M
	goto e
b:
	ad = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[278])))
	N = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[279])))
	ba = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a9, N, ba)
	a = m.M
	if l == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		c = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	c = l
q:
	be = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[280])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ai == 0 {
		goto F
	}
	bg = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bg
G:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto H
	}
	if 1073741823 < t {
		goto r
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G28
	if bi == bj {
		goto I
	}
	n = d
	ao = b + 68
	i = 0
	ap = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	e = Fn9866(m, n, ao, ap)
	a = m.M
	if i == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	Q = 322
	if e == 0 {
		f = Q
		goto a
	}
	bk = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[281])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if av == 0 {
		goto K
	}
	bm = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, h, au, e)
	a = m.M
	aw = bm
L:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw < 0 {
		goto M
	}
	if 1073741823 < u {
		goto t
	}
	ax = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bo = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[282])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if az == 0 {
		goto N
	}
	bq = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, h, ay, g)
	a = m.M
	aA = bq
O:
	if 0 <= aA {
		goto P
	}
	f = 323
a:
	aI = m.G1
	Fn9872(m, aI+66170, f, aI+2403)
	a = m.M
	j = 0
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		o = j
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		o = j
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		o = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = j
	goto d
l:
	switch l2 + -2 {
	case 0:
		J = C
		goto v
	case 1:
		goto Q
	default:
		goto z
	}
m:
	H = 0
	aY = m.G1
	aZ = Fn9955(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aY+68419, H)
	a = m.M
	if aZ < H {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V != 0 {
		q = V
		goto R
	}
	a0 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[277])))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = p
R:
	if 1 < uint32(l2) {
		g = q
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a1 == 0 {
		aP = l2
		goto p
	}
	I = l2 + 1
	if I == 2 {
		g = q
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if a2 == 0 {
		aP = I
		goto p
	}
	g = q
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto m
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto n
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto o
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		g = J
		goto b
	}
	a3 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[277])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	g = s
	goto b
Q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	J = r
	goto v
A:
	ab = k + 5029
	goto B
C:
	ac = 2
	goto D
k:
	f = 322
	goto a
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto aa
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, af, bc)
	a = m.M
	if bd == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ag = Fn9879(m, N)
	a = m.M
	if ag == 0 {
		goto k
	}
	c = ag
	goto q
F:
	bh = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = bh
	goto G
w:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
H:
	aF = 322
	if 1073741823 < t {
		f = aF
		goto a
	}
	aG = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		f = aF
		goto a
	}
	aH = c
	goto w
I:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ab:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ac:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	n = O
	ao = b + 64
	i = P
	ap = 2
	goto J
K:
	bn = m.Env.PyObject_SetAttr(m, h, au, e)
	a = m.M
	aw = bn
	goto L
M:
	if 1073741823 < u {
		f = Q
		goto a
	}
	aE = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE == 0 {
		aH = e
		goto w
	}
	f = Q
	goto a
N:
	br = m.Env.PyObject_SetAttr(m, h, ay, g)
	a = m.M
	aA = br
	goto O
P:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		j = aB
		goto u
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	j = aD
	goto u
}
func Fn10011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aR, b, aS, y, z, H, A, aT, aU, i, q, aV, aW, aX, r int32
	var I, c, J, K, aY, aZ, d, L, N, s, a0, a1, a2, O, P, a3 int32
	var a4, a5, a6, Q, R, S, T, U, a7, a8, t, a9, ba, n, V, W int32
	var X, bb, Y, bc, Z, bd, be, f, aa, bf, ab, bg, ac, bh, bi, e int32
	var ad, ae, bj, bk, o, af, B, ag, ah, ai, aj, ak, u, C, bl, bm int32
	var bn, al, am, bo, bp, k, an, ao, ap, aq, bq, ar, br, as, bs, bt int32
	var l, at, au, v, D, bu, bv, bw, av, aw, bx, by, E, ax, ay, az int32
	var w, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, F, x, aM int32
	var j, aN, g, h, aO, aP, aQ, p int32
	var bz int64
	_, _ = aX, a2
	G = 0
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aS = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == G {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 26067
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 89434
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+88888, b)
	a = m.M
b:
	aQ = m.G1
	Fn9872(m, aQ+26048, 404, aQ+2403)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
c:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		p = g
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		p = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = g
	goto d
a:
	aN = m.G1
	Fn9872(m, aN+26048, j, aN+2403)
	a = m.M
	g = 0
	h = c
	goto c
v:
	a3 = m.G11
	if d == a3 {
		goto j
	}
	a4 = m.G12
	if d == a4 {
		goto j
	}
	a5 = m.G5
	if d != a5 {
		goto w
	}
j:
	a6 = m.G11
	R = base.B2i32(d == a6)
x:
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
	if R != 0 {
		goto y
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	t = 406
	a9 = m.G38
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	n = Fn9866(m, ba, b+68, -2147483647)
	a = m.M
	if n == U {
		j = t
		goto a
	}
	V = 0
	Fn9905(m, n, V, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		j = t
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		j = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = t
	goto a
z:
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
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
A:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aZ, b+64, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d != 0 {
		goto v
	}
	j = 405
	goto a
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto f
i:
	A = 0
	aT = m.G1
	aU = Fn9955(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aT+26067, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU < A {
		goto z
	}
	if l2 != 0 {
		c = i
		goto f
	}
	if i != 0 {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 26067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+88888, b+32)
	a = m.M
	goto b
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto i
e:
	aM = m.G1
	Fn9872(m, aM+26048, x, aM+2403)
	a = m.M
	g = 0
	h = c
	goto c
m:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9872(m, aK+26048, aI, aK+2403)
	a = m.M
	F = 0
	if aL == F {
		p = F
		goto d
	}
	g = F
	h = aL
	goto c
D:
	aG = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 405
	if aG != 0 {
		x = aH
		goto e
	}
	aI = aH
	aJ = d
	goto m
n:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD <= 1073741823 {
		goto E
	}
	x = 407
	goto e
F:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC <= 1073741823 {
		goto D
	}
	x = 405
	goto e
w:
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Q < 0 {
		goto F
	}
	R = Q
	goto x
y:
	bb = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[285])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if Z == 0 {
		goto G
	}
	bd = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = bd
H:
	aa = 407
	if f == 0 {
		j = aa
		goto a
	}
	bf = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[281])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ac == 0 {
		goto I
	}
	bh = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	e = bh
J:
	if e == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
K:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	o = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto g
	}
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		ah = B
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag
L:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = b + 68
	ak = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[288])))
	C = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[289])))
	if C != bl {
		goto M
	}
	al = 24
N:
	am = *(*int32)(unsafe.Add(a, uint32(u+al)))
	if am == 0 {
		goto o
	}
	bo = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, aj, -2147483646, 0)
	a = m.M
	k = bo
O:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if k == 0 {
		j = aa
		goto a
	}
	bq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[290])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if as == 0 {
		goto P
	}
	bs = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	l = bs
Q:
	if l == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	at = b + 68
	au = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[291])))
	D = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[289])))
	if D != bu {
		goto S
	}
	av = 24
T:
	aw = *(*int32)(unsafe.Add(a, uint32(v+av)))
	if aw == 0 {
		goto r
	}
	bx = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, at, -2147483646, 0)
	a = m.M
	E = bx
U:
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
	if E != 0 {
		w = E
		goto V
	}
R:
	az = m.G1
	Fn9872(m, az+26048, 408, az+2403)
	a = m.M
	w = 0
V:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		g = w
		h = c
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		g = w
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = w
	h = c
	goto c
G:
	be = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = be
	goto H
I:
	bi = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	e = bi
	goto J
o:
	bp = m.Env.PyObject_VectorcallDict(m, u, aj, int32(-2147483646), int32(0))
	a = m.M
	k = bp
	goto O
M:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if bm&8 == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)+28))
	al = bn
	goto N
P:
	bt = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	l = bt
	goto Q
r:
	by = m.Env.PyObject_VectorcallDict(m, v, at, int32(-2147483646), int32(0))
	a = m.M
	E = by
	goto U
S:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if bv&8 == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+28))
	av = bw
	goto T
E:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 407
	if aE == 0 {
		aI = aF
		aJ = f
		goto m
	}
	x = aF
	goto e
}
func Fn10086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aX, b, c, L, N, f, O, P, Q, G, H, R, S, aY, aZ int32
	var a0, w, T, s, t, x, U, a1, a2, a3, y, a4, a5, a6, z, V int32
	var W, a7, X, a8, Y, a9, ba, h, bb, bc, u, A, Z, bd, B, aa int32
	var be, i, bf, bg, I, J, ab, ac, ad, ae, q, af, v, ag, g, ah int32
	var ai, aj, ak, bh, bi, bj, l, al, d, am, an, e, K, bk, ao, bl int32
	var bm, ap, bn, bo, bp, bq, aq, C, ar, as, at, au, av, aw, n, ax int32
	var ay, az, aA, aB, aC, aD, aE, br, bs, bt, bu, D, E, aF, j, k int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, o, F, aQ, aR, aS, aT int32
	var aU, aV, aW, p int32
	_, _, _ = a3, a6, bu
	r = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == r {
		p = r
		goto a
	}
	L = 1
	if L < l2 {
		goto z
	}
	N = L
A:
	f = m.Env.PyTuple_FromArray(m, l1+4, N+-1)
	a = m.M
	if f != 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		p = r
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		aW = r
		goto j
	}
	p = r
a:
	m.G0 = b + 80
	return p
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = aW
	goto a
B:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	if l3 == Q {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G <= -1 {
		goto b
	}
	if G == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	S = 0
	aY = m.G1
	aZ = Fn10079(m, l3, l1+l2<<2, b+68, c, b+64, S, G, aY+27604, 1)
	a = m.M
	if aZ < S {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = a0
E:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if x != 0 {
		goto F
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 54463
	a1 = m.G19
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, U+48262, b+32)
	a = m.M
G:
	aP = m.G1
	Fn10033(m, aP+27511, 15, aP+1388)
	a = m.M
H:
	o = 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		p = o
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		p = o
		goto a
	}
	aW = o
	goto j
z:
	N = l2
	goto A
b:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aO = m.G1
	Fn10033(m, aO+27511, 13, aO+1388)
	a = m.M
	p = 0
	goto a
F:
	a7 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[292])))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if Y == 0 {
		goto I
	}
	a9 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, x, X)
	a = m.M
	h = a9
J:
	if h == 0 {
		goto G
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[293])))
	u = m.Env.PyNumber_Add(m, bc, h)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		goto K
	}
	if 1073741823 < A {
		goto p
	}
	Z = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bd = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if B != 0 {
		goto L
	}
	aC = 0
	aD = 16
	aE = bd + 14581
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	br = m.G1
	bs = m.G19
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+48262, b+48)
	a = m.M
	D = aC
	E = aD
h:
	aF = m.G1
	Fn10033(m, aF+27511, E, aF+1388)
	a = m.M
	j = D
	k = 0
e:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if j == 0 {
		o = k
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		o = k
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		o = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	goto d
D:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 27604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 89434
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, y+88888, b)
	a = m.M
	goto b
k:
	if l2 < 1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	s = w
	goto E
I:
	ba = m.Env.PyObject_GetAttr(m, x, X)
	a = m.M
	h = ba
	goto J
f:
	aB = m.G1
	Fn10033(m, aB+27511, 18, aB+1388)
	a = m.M
	j = g
	k = 0
	goto e
r:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
c:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if d == 0 {
		goto f
	}
	goto r
K:
	if 1073741823 < A {
		goto t
	}
	av = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aw = m.G1
	Fn10033(m, aw+27511, 15, aw+1388)
	a = m.M
	goto H
L:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		i = B
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = be
O:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = m.G28
	if bf == bg {
		goto P
	}
	q = 0
	af = b + 72
	v = i
	ag = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	g = Fn10059(m, v, af, ag)
	a = m.M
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
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if g != 0 {
		goto R
	}
	D = 0
	E = 16
	goto h
P:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
S:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
T:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	q = J
	af = b + 68
	v = I
	ag = 3
	goto Q
R:
	bh = m.Env.PyObject_SetAttr(m, s, u, g)
	a = m.M
	if bh == -1 {
		D = g
		E = 17
		goto h
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bj == 0 {
		aC = g
		aD = 18
		aE = bi + 54463
		goto M
	}
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		D = g
		E = 18
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = s
	d = m.Env.PyNumber_Add(m, l, f)
	a = m.M
	if d == 0 {
		n = l
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	e = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	if ao == 0 {
		goto V
	}
	bl = m.G1
	bm = m.Env.Py_EnterRecursiveCall(m, bl+9520)
	a = m.M
	if bm != 0 {
		n = e
		goto c
	}
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, K, d, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ap != 0 {
		C = ap
		goto x
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		n = e
		goto c
	}
	bo = m.G1
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+36487)
	a = m.M
	n = e
	goto c
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		j = g
		k = C
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		j = g
		k = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = g
	k = C
	goto e
V:
	aq = m.Env.PyObject_Call(m, K, d, e)
	a = m.M
	if aq == 0 {
		n = e
		goto c
	}
	C = aq
	goto x
}
