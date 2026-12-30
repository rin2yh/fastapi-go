//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p111"
	"unsafe"
)

func Fn1182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+99579, b)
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
	Fn942(m, aR+91061, 360, aR+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+99579, b+32)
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
	Fn942(m, aI+91061, 362, aI+1742)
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
	a0 = Fn1153(m, l3, L, b+64, b+56, l2, s, aZ+91776)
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
	aV = Fn1153(m, l3, L, b+64, b+56, l2, s, aU+91776)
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
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn945(m, H)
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
	bl = m.G23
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
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+99579, b)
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
	Fn942(m, aR+90856, 499, aR+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+99579, b+32)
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
	Fn942(m, aI+90856, 501, aI+1742)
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
	a0 = Fn1153(m, l3, L, b+64, b+56, l2, s, aZ+91776)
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
	aV = Fn1153(m, l3, L, b+64, b+56, l2, s, aU+91776)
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
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn945(m, H)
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
	bl = m.G23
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
func Fn1204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+99579, b)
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
	Fn942(m, aR+90799, 541, aR+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+99579, b+32)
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
	Fn942(m, aI+90799, 543, aI+1742)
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
	a0 = Fn1153(m, l3, L, b+64, b+56, l2, s, aZ+91776)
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
	aV = Fn1153(m, l3, L, b+64, b+56, l2, s, aU+91776)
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
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Z = Fn945(m, H)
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
	bl = m.G23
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
func Fn1214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, d, bq, i, n, W, br, bs, bt, X, bu, bv, Y, Z, B, bw int32
	var aa, b, G, ab, k, bx, by, ac, bz, H, ad, I, ae, J, af, K int32
	var ag, ah, bA, bB, bC, ai, aj, ak, al, am, c, an, ao, bD, bE, ap int32
	var aq, C, ar, bF, as, L, at, au, t, bG, bH, bI, bJ, N, av, aw int32
	var bK, bL, bM, D, ax, O, ay, az, P, aA, u, v, aB, aC, e, aD int32
	var aE, bN, Q, j, w, aF, bO, bP, aG, aH, aI, aJ, aK, x, y, E int32
	var aL, aM, F, aN, aO, bQ, R, aP, bR, bS, bT, aQ, aR, S, bU, T int32
	var bV, aS, z, bW, o, aT, aU, aV, bX, aW, aX, aY, aZ, bY, a0, bZ int32
	var a1, b0, a2, b1, b2, b3, b4, b5, b6, b7, a3, a4, a5, a6, a7, b8 int32
	var a8, a9, b9, ca, cb, U, ba, bb, f, g, h, bc, p, A, q, r int32
	var s, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, V, cc, bn, l, bo int32
	_, _, _, _, _, _ = bt, bJ, bM, bT, b7, cb
	bp = m.G0
	d = bp - 96
	m.G0 = d
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bq != 0 {
		bo = 0
		goto B
	}
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != 0 {
		goto C
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 93017
	br = m.G39
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, W+7102, d)
	a = m.M
b:
	V = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cc == V {
		l = V
		goto c
	}
	bn = m.G1
	Fn1165(m)
	a = m.M
	Fn942(m, bn+25400, 623, bn+1742)
	a = m.M
	l = V
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn961(m, l0)
	a = m.M
	bo = l
B:
	m.G0 = d + 96
	return bo
C:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = m.G31
	if X == bu {
		goto D
	}
	bv = m.G32
	if X != bv {
		goto E
	}
D:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		Z = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	Z = 0
F:
	b = n
	G = Z
	ab = 0
G:
	k = ab
H:
	if G != 0 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = m.G31
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bx != by {
		goto J
	}
	if ac <= k {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bz+k<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad < 1073741824 {
		J = H
		af = ad
		goto l
	}
	K = H
m:
	c = K
	an = k + 1
K:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G32
	if ao == bD {
		goto L
	}
	bE = m.G31
	if ao != bE {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap != 2 {
		t = ap
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		as = aq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = bF
N:
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if at <= 1073741823 {
		az = C
		P = L
		aA = at
		goto o
	}
	u = C
	v = L
p:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		x = u
		y = v
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aI = c
		aJ = u
		aK = v
		goto q
	}
	x = u
	y = v
e:
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	if E == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	if F == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if R != 0 {
		goto O
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP + 3967
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aP+54049, d+16)
	a = m.M
	aQ = 0
	f = aQ
	g = b
	h = aQ
a:
	bc = 0
	p = f
	A = g
	q = h
	r = bc
	s = bc
r:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto s
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if p == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if q == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if s == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
t:
	bb = 0
	f = bb
	g = ba
	h = bb
	goto a
E:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if aa == 0 {
		ba = B
		goto t
	}
	b = B
	G = aa
	ab = -1
	goto G
k:
	f = U
	g = b
	h = 0
	goto a
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	a7 = 0
	b8 = Fn952(m)
	a = m.M
	if b8 != 0 {
		f = a7
		g = b
		h = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a4
	a8 = m.G1
	if j != 0 {
		goto P
	}
	a9 = 20997
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a8 + a9
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, a8+42843, d+80)
	a = m.M
	f = a7
	g = b
	h = j
	goto a
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b3
	b4 = m.G1
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, b4+58385, d+32)
	a = m.M
	a3 = 0
	f = a3
	g = b
	h = a3
	goto a
R:
	bY = m.G9
	a0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < a0 {
		goto S
	}
	bZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(bZ))) = a0 + 1
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = m.G9
	if 1073741823 < a1 {
		l = b0
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	b1 = m.G9
	if a2 != 0 {
		l = b1
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b2 = m.G9
	l = b2
	goto c
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
x:
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		l = ak
		goto c
	}
	am = m.G10
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	l = am
	goto c
I:
	ag = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ag != 0 {
		c = ag
		an = k
		goto K
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	bA = m.G27
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = Fn972(m, ah, bB)
	a = m.M
	if bC == 0 {
		ba = b
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
	K = J
	goto m
J:
	if ac <= k {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16+k<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		K = I
		goto m
	}
	J = I
	af = ae
	goto l
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	x = aJ
	y = aK
	goto e
M:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		U = c
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bN)+112))
	j = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto T
	}
	a4 = 0
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
	u = az
	v = P
	goto p
U:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
V:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= ay {
		u = D
		v = O
		goto p
	}
	az = D
	P = O
	aA = ay
	goto o
n:
	if t < 3 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2
	bG = m.G1
	bH = m.G26
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+99663, d+48)
	a = m.M
	f = c
	g = b
	h = 0
	goto a
L:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au == 2 {
		goto U
	}
	t = au
	goto n
W:
	N = 0
	if t < N {
		f = c
		g = b
		h = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = t
	av = m.G1
	if t == 1 {
		goto X
	}
	aw = 20997
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = av + aw
	bK = m.G26
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, av+42843, d+64)
	a = m.M
	f = c
	g = b
	h = N
	goto a
X:
	aw = 100125
	goto Y
T:
	w = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w == 0 {
		a4 = 1
		goto u
	}
	aF = 0
	bO = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bP = Fn1215(m, bO)
	a = m.M
	if bP < aF {
		p = aF
		A = b
		q = j
		r = w
		s = e
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		x = j
		y = w
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		x = j
		y = w
		goto e
	}
	aI = e
	aJ = j
	aK = w
	goto q
O:
	aR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	if S == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bU == 0 {
		goto w
	}
	T = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = m.G5
	z = m.Env.PySlice_New(m, bV, aS, aS)
	a = m.M
	if z == T {
		U = T
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, R, z)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if o == 0 {
		U = T
		goto k
	}
	aV = 0
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aW = m.Env.PySequence_Contains(m, o, bX)
	a = m.M
	if !(aV <= aW) {
		aX = 0
		p = o
		A = b
		q = aX
		r = aX
		s = aV
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aW != 1 {
		k = an
		goto H
	}
	goto R
P:
	a9 = 100125
	goto Q
}
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, R, aW, s, S, B, T, C, U, aX, aY, D, V, E, W int32
	var t, aZ, a0, a1, a2, a3, X, F, G, Y, a4, Z, aa, H, g, h int32
	var a5, a6, a7, a8, ab, d, c, ac, a9, ad, ae, af, ba, I, bb, k int32
	var ag, ah, bc, bd, be, ai, e, bf, bg, J, K, aj, ak, al, am, i int32
	var l, an, ao, ap, u, aq, ar, as, at, au, av, aw, bh, bi, L, N int32
	var ax, ay, az, aA, n, aB, j, aC, aD, aE, aF, aG, aH, aI, o, p int32
	var aJ, O, aK, bj, P, Q, v, aL, f, w, aM, aN, x, aO, aP, q int32
	var y, bk, bl, bm, z, aQ, aR, A, aS, aT, aU, r int32
	var bn int64
	_, _ = a1, bm
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bn = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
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
	S = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+99579, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn942(m, aU+49439, 903, aU+1742)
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 20997
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+99579, b+32)
	a = m.M
	goto c
A:
	q = g + 2
	goto a
B:
	q = g + 3
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
C:
	a9 = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch a9 + 1 {
	case 0:
		o = c
		p = 905
		goto b
	case 1:
		goto D
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= 1073741823 {
		goto E
	}
	f = c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		r = f
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
n:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto F
	}
	F = l2
	G = b + 72 + l2<<2
	Y = X
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 == 0 {
		q = F
		goto a
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto G
	}
	H = Z
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 == 0 {
		q = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 0 {
		goto I
	}
	q = g + 1
	goto a
x:
	a2 = m.G1
	a3 = Fn1153(m, l3, S, b+56, b+72, l2, s, a2+49986)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aX = m.G1
	aY = Fn1153(m, l3, S, b+56, b+72, l2, s, aX+49986)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a8 == 0 {
		goto B
	}
	ab = g + 4
	if ab != 2 {
		g = ab
		h = h + 16
		goto H
	}
	goto f
o:
	if 1073741823 < P {
		f = v
		goto h
	}
	aL = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		f = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = v
	goto h
p:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bj
	Q = O
	v = aK
	goto o
b:
	aJ = m.G1
	Fn942(m, aJ+49439, p, aJ+1742)
	a = m.M
	O = o
	aK = 0
	goto p
D:
	af = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if k == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		e = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	e = k
q:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G23
	if bf == bg {
		goto O
	}
	i = 0
	l = e
	an = b + 60
	ao = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ap = 0
	u = Fn931(m, l, an, ao, ap)
	a = m.M
	if i == ap {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if u != 0 {
		goto Q
	}
	o = c
	p = 907
	goto b
E:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	P = ae
	Q = c
	v = c
	goto o
N:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto s
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ah, bd)
	a = m.M
	if be != 0 {
		goto R
	}
	o = c
	p = 907
	goto b
s:
	ai = Fn945(m, I)
	a = m.M
	if ai != 0 {
		e = ai
		goto q
	}
	o = c
	p = 907
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
O:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	i = K
	l = J
	an = b + 56
	ao = 2
	goto P
Q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
U:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G23
	if bh == bi {
		goto V
	}
	n = d
	aB = -2147483647
	j = 0
	aC = b + 60
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aD = 0
	aE = Fn931(m, n, aC, aB, aD)
	a = m.M
	if j == aD {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aE == 0 {
		goto X
	}
	O = u
	aK = aE
	goto p
V:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	n = L
	aB = 2
	j = N
	aC = b + 56
	goto W
X:
	o = u
	p = 908
	goto b
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, R, aW, s, S, B, T, C, U, aX, aY, D, V, E, W int32
	var t, aZ, a0, a1, a2, a3, X, F, G, Y, a4, Z, aa, H, g, h int32
	var a5, a6, a7, a8, ab, d, c, ac, a9, ad, ae, af, ba, I, bb, k int32
	var ag, ah, bc, bd, be, ai, e, bf, bg, J, K, aj, ak, al, am, i int32
	var l, an, ao, ap, u, aq, ar, as, at, au, av, aw, bh, bi, L, N int32
	var ax, ay, az, aA, n, aB, j, aC, aD, aE, aF, aG, aH, aI, o, p int32
	var aJ, O, aK, bj, P, Q, v, aL, f, w, aM, aN, x, aO, aP, q int32
	var y, bk, bl, bm, z, aQ, aR, A, aS, aT, aU, r int32
	var bn int64
	_, _ = a1, bm
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bn = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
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
	S = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+99579, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn942(m, aU+49400, 947, aU+1742)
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 20997
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+99579, b+32)
	a = m.M
	goto c
A:
	q = g + 2
	goto a
B:
	q = g + 3
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
C:
	a9 = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch a9 + 1 {
	case 0:
		o = c
		p = 949
		goto b
	case 1:
		goto D
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= 1073741823 {
		goto E
	}
	f = c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		r = f
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
n:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto F
	}
	F = l2
	G = b + 72 + l2<<2
	Y = X
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 == 0 {
		q = F
		goto a
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto G
	}
	H = Z
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 == 0 {
		q = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 0 {
		goto I
	}
	q = g + 1
	goto a
x:
	a2 = m.G1
	a3 = Fn1153(m, l3, S, b+56, b+72, l2, s, a2+49986)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aX = m.G1
	aY = Fn1153(m, l3, S, b+56, b+72, l2, s, aX+49986)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a8 == 0 {
		goto B
	}
	ab = g + 4
	if ab != 2 {
		g = ab
		h = h + 16
		goto H
	}
	goto f
o:
	if 1073741823 < P {
		f = v
		goto h
	}
	aL = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		f = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = v
	goto h
p:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bj
	Q = O
	v = aK
	goto o
b:
	aJ = m.G1
	Fn942(m, aJ+49400, p, aJ+1742)
	a = m.M
	O = o
	aK = 0
	goto p
D:
	af = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if k == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		e = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	e = k
q:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G23
	if bf == bg {
		goto O
	}
	i = 0
	l = e
	an = b + 60
	ao = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ap = 0
	u = Fn931(m, l, an, ao, ap)
	a = m.M
	if i == ap {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if u != 0 {
		goto Q
	}
	o = c
	p = 951
	goto b
E:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	P = ae
	Q = c
	v = c
	goto o
N:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto s
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ah, bd)
	a = m.M
	if be != 0 {
		goto R
	}
	o = c
	p = 951
	goto b
s:
	ai = Fn945(m, I)
	a = m.M
	if ai != 0 {
		e = ai
		goto q
	}
	o = c
	p = 951
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
O:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	i = K
	l = J
	an = b + 56
	ao = 2
	goto P
Q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
U:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G23
	if bh == bi {
		goto V
	}
	n = d
	aB = -2147483647
	j = 0
	aC = b + 60
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aD = 0
	aE = Fn931(m, n, aC, aB, aD)
	a = m.M
	if j == aD {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aE == 0 {
		goto X
	}
	O = u
	aK = aE
	goto p
V:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	n = L
	aB = 2
	j = N
	aC = b + 56
	goto W
X:
	o = u
	p = 952
	goto b
}
func Fn1483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1363(m, l0)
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
	Fn1468(m)
	a = m.M
	Fn1341(m, bx+25400, 454, bx+2240)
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
	b7 = m.G31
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
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+25810)
	a = m.M
	goto a
K:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = ai + 93017
		bE = m.G39
		bF = *(*int32)(unsafe.Add(a, uint32(bE)))
		bG = m.Env.PyErr_Format(m, bF, ai+7102, g)
		a = m.M
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = m.G31
	if aj == bH {
		goto L
	}
	bI = m.G32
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
	bP = m.G31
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
	bR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[14])))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[15])))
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
	b0 = m.G23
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
	e = Fn1347(m, l, F, E)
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
	bW = m.G18
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aJ, bX)
	a = m.M
	if bY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aK = Fn1353(m, X)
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
	bT = m.G27
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = Fn1374(m, aI, bU)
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
	b2 = m.G31
	if aT == b2 {
		goto ab
	}
	b3 = m.G32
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
	b9 = m.G27
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn1374(m, a7, ca)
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
func Fn1767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bC = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 63340
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 100125
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+99579, c)
	a = m.M
d:
	aD = m.G1
	Fn1535(m, aD+63322, 697, aD+1545)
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
	Fn1535(m, az+63322, k, az+1545)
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
	aQ = m.G9
	if f == aQ {
		goto n
	}
	aR = m.G10
	if f == aR {
		goto n
	}
	aS = m.G5
	if f != aS {
		goto w
	}
n:
	aT = m.G9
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
	Z = m.G9
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		h = b
		goto e
	}
	ab = m.G9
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
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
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
	aH = Fn1673(m, l3, l1+l2<<2, c+56, A, c+52, l2, y, aG+63340, A)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s + 63340
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s + 100125
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+99579, c+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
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
	aZ = m.G34
	if n != aZ {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G34
	if ag != a0 {
		goto F
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a1 = m.G9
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
	aW = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, ae, aX)
	a = m.M
	if aY != 0 {
		goto G
	}
	k = 700
	goto f
s:
	af = Fn1538(m, B)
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
	bB = m.G10
	j = bB
	goto i
k:
	bA = m.G9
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
	bf = m.G14
	if n != bf {
		goto J
	}
	bg = m.G9
	if d == b {
		e = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = m.G14
	if bh != bi {
		goto c
	}
	bj = m.G10
	bk = m.G9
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
	be = m.G10
	e = be
	goto a
E:
	a5 = m.G12
	if n != a5 {
		goto I
	}
	a6 = m.G9
	if d == b {
		e = a6
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = m.G12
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
	a8 = m.G9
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
	a2 = m.G12
	if ag != a2 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(C) {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = m.G9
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
	bb = m.G34
	if ai != bb {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(I) {
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G9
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
	bm = m.G13
	if n != bm {
		goto U
	}
	bn = m.G9
	if d == b {
		e = bn
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = m.G13
	if ar != bo {
		goto V
	}
	bp = Fn1768(m, d, b)
	a = m.M
	e = bp
	goto a
K:
	aq = bk
	goto L
U:
	bs = m.G36
	if n != bs {
		goto c
	}
	bt = m.G9
	if d == b {
		e = bt
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = m.G36
	if as != bu {
		goto W
	}
	bv = Fn1770(m, d, b)
	a = m.M
	e = bv
	goto a
V:
	bq = m.G36
	if ar != bq {
		goto c
	}
	br = Fn1769(m, d, b)
	a = m.M
	e = br
	goto a
W:
	bw = m.G13
	if as != bw {
		goto c
	}
	bx = Fn1771(m, d, b)
	a = m.M
	e = bx
	goto a
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 27180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+99579, b)
	a = m.M
b:
	aL = m.G1
	Fn1806(m, aL+27157, 60, aL+1136)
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
	Fn1782(m, w)
	a = m.M
	Fn1782(m, y)
	a = m.M
	aI = m.G1
	Fn1806(m, aI+27157, x, aI+1136)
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
	F = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[23])))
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
	bd = m.G34
	if ai == bd {
		goto g
	}
	be = m.G34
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
	bk = m.G36
	if G == bk {
		goto q
	}
	if bj&134217728 != 0 {
		goto q
	}
	bl = m.G36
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[24])))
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
	a1 = m.G18
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, X, a2)
	a = m.M
	if a3 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	Y = Fn1809(m, D)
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
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
	if aU&16 == 0 {
		goto z
	}
	aW = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[25])))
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
	aP = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, B, aO+27180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 27180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+99579, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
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
	ba = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ag, bb)
	a = m.M
	if bc == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ah = Fn1809(m, F)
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[27])))
	h = Fn1799(m, bs)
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
	bq = m.G14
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
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[28])))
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
	by = m.G23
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
	q = Fn1802(m, p, aC, aD)
	a = m.M
	Fn1782(m, K)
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
	Fn1843(m, q, r, r)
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
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 26104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 20997
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+99579, b)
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
	Fn1806(m, ba+26081, 203, ba+1136)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 26104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 20997
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, I+99579, b+32)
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
	an = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[31])))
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
	Fn1782(m, aW)
	a = m.M
	Fn1782(m, a1)
	a = m.M
	Fn1782(m, aY)
	a = m.M
	Fn1782(m, aZ)
	a = m.M
	Fn1782(m, aX)
	a = m.M
	a2 = m.G1
	Fn1806(m, a2+26081, a0, a2+1136)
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
	bj = Fn1933(m, l3, ad, b+64, b+56, l2, y, bi+26104)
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
	be = Fn1933(m, l3, ad, b+64, b+56, l2, y, bd+26104)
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
	ar = Fn1981(m, f, g)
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
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[27])))
	e = Fn1799(m, bu)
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
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[32])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[31])))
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
	bF = m.G23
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
	i = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[33])))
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
	Fn1782(m, C)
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
	Fn1843(m, t, u, u)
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
func Fn2983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bp = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 42920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+99579, b)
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
	Fn2794(m, aT+42882, 707, aT+779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 42920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+99579, b+32)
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
	s = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[36])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37])))
	k = m.Env.PyNumber_Add(m, bd, ag)
	a = m.M
	if k == 0 {
		goto J
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[38])))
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
	a1 = Fn2901(m, l3, V, b+64, b+80, l2, q, a0+42920)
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
	aW = Fn2901(m, l3, V, b+64, b+80, l2, q, aV+42920)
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
	Fn2794(m, aF+42882, e, aF+779)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[37])))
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
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bm = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 48926
	a3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	ac = i + 4790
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
	ae = i + 20997
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+99579, b)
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
	Fn3334(m, ah+48912, 605, ah+2103)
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
	Fn3334(m, aL+48912, 623, aL+2103)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[44])))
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
	bc = m.G34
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
	a7 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ai, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn3337(m, J)
	a = m.M
	if aj == 0 {
		goto a
	}
	c = aj
	goto j
f:
	aa = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[43])))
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
	aU = Fn3419(m, l3, l1+l2<<2, b+56, b+72, l2, D, aT+48926, S)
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
	s = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 48926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+99579, b+32)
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
	w = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[41])))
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
	ac = i + 5543
	goto B
C:
	ad = 1
	goto D
E:
	ae = i + 100125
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41])))
	bf = m.G12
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
	bl = m.G23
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
	e = Fn3320(m, p, au, av)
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
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aX, b, aY, y, z, O, aZ, a0, i, A, P, B, Q, j, a1 int32
	var R, S, a2, a3, a4, T, U, C, V, D, u, n, W, X, a5, E int32
	var a6, o, Y, Z, a7, a8, a9, aa, f, ba, bb, F, G, ab, ac, ad int32
	var ae, k, p, af, ag, q, ah, ai, aj, ak, al, bc, H, bd, r, am int32
	var an, be, bf, bg, ao, c, bh, ap, bi, aq, bj, bk, g, v, ar, bl int32
	var bm, I, J, as, at, au, av, s, aw, l, ax, d, ay, az, aA, aB int32
	var aC, aD, bn, bo, e, aE, K, aF, aG, aH, aI, aJ, bp, bq, aK, aL int32
	var L, aM, aN, aO, aP, aQ, w, aR, aS, aT, h, x, aU, aV, aW, t int32
	var br int64
	_ = a4
	N = 0
	aX = m.G0
	b = aX - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	aY = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	if l3 == N {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59162
	a1 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if -1 < l2 {
		goto x
	}
	R = j + 5543
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if -1 < l2 {
		goto z
	}
	S = j + 20997
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, j+99579, b)
	a = m.M
b:
	aW = m.G1
	Fn3694(m, aW+59154, 60, aW+993)
	a = m.M
	t = 0
c:
	m.G0 = b + 32
	return t
n:
	X = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[46])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[47])))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, E, a6)
	a = m.M
	if o == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
	f = o
o:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = m.G23
	if ba == bb {
		goto C
	}
	k = 0
	p = f
	af = b + 28
	ag = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	q = Fn3692(m, p, af, ag)
	a = m.M
	if k == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if q == 0 {
		goto f
	}
	al = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[46])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[48])))
	bd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bc, H, bd)
	a = m.M
	if r == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		c = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	c = r
q:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[49])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto F
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	g = bj
G:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto H
	}
	if 1073741823 < v {
		goto r
	}
	ar = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G23
	if bl == bm {
		goto I
	}
	s = g
	aw = b + 28
	l = 0
	ax = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = Fn3692(m, s, aw, ax)
	a = m.M
	if l == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
K:
	aD = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bo, b+24, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto h
	}
	K = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		aG = K
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF
L:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
M:
	aJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	aK = m.Env.PyObject_VectorcallMethod(m, bq, b+24, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto i
	}
	L = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		aN = L
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM
N:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if aK == 0 {
		goto a
	}
	w = aK
O:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		h = w
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		h = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = w
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x == 0 {
		t = h
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		t = h
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		t = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = h
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	W = n
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
	n = u
	goto d
P:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= V {
		n = C
		goto d
	}
	D = V
	u = C
	goto k
Q:
	if i == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	switch l2 {
	case 0:
		goto R
	case 1:
		goto P
	default:
		goto w
	}
m:
	aZ = m.G1
	a0 = Fn3734(m, l3, l1+l2<<2, b+24, b+20, l2, y, aZ+59162)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 < 0 {
		goto Q
	}
	if i != 0 {
		W = i
		goto n
	}
	A = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if P < 1073741824 {
		D = P
		u = A
		goto k
	}
	n = A
	goto d
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	goto m
R:
	B = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if Q < 1073741824 {
		D = Q
		u = B
		goto k
	}
	n = B
	goto d
x:
	R = j + 4790
	goto y
z:
	S = j + 100125
	goto A
f:
	aT = m.G1
	Fn3694(m, aT+59154, 70, aT+993)
	a = m.M
	h = 0
	goto j
B:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto T
	}
	a7 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aa = Fn3696(m, E)
	a = m.M
	if aa == 0 {
		goto f
	}
	f = aa
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
U:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
V:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	k = G
	p = F
	af = b + 24
	ag = 2
	goto D
a:
	aQ = m.G1
	Fn3694(m, aQ+59154, 71, aQ+993)
	a = m.M
	w = 0
	goto O
E:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto W
	}
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, an, bf)
	a = m.M
	if bg == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ao = Fn3696(m, H)
	a = m.M
	if ao == 0 {
		goto a
	}
	c = ao
	goto q
F:
	bk = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	g = bk
	goto G
H:
	if 1073741823 < v {
		goto a
	}
	aP = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
I:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
X:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
Y:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	s = I
	aw = b + 24
	l = J
	ax = 2
	goto J
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aN, b, aO, z, A, J, aP, aQ, i, q, aR, aS, aT, r, K int32
	var f, j, aU, aV, aW, s, aX, aY, aZ, L, N, O, P, Q, t, B int32
	var a0, a1, a2, R, S, a3, a4, d, T, U, V, W, X, a5, a6, u int32
	var Y, C, Z, aa, ab, ac, ad, ae, a7, D, a8, n, af, ag, a9, ba int32
	var bb, ah, e, bc, ai, bd, aj, be, bf, g, v, ak, bg, bh, E, F int32
	var al, am, an, ao, ap, k, o, aq, G, h, ar, as, at, au, w, bi int32
	var av, bj, aw, bk, bl, ax, x, ay, az, aA, aB, bm, aC, bn, bo, aD int32
	var aE, aF, aG, aH, H, aI, c, aJ, l, y, aK, aL, aM, p int32
	var bp int64
	_, _ = aT, aZ
	I = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aO = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == I {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn3764(m, aM+72260, 491, aM+1116)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		p = l
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		p = l
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = l
	goto c
a:
	aJ = m.G1
	Fn3764(m, aJ+72260, c, aJ+1116)
	a = m.M
	l = 0
	goto d
u:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	if B != a0 {
		goto w
	}
	R = 24
x:
	S = *(*int32)(unsafe.Add(a, uint32(t+R)))
	if S == 0 {
		goto j
	}
	a3 = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, P, -2147483646, 0)
	a = m.M
	d = a3
y:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	V = 492
	if d == 0 {
		c = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto e
	}
	C = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		aa = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z
A:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if u == 0 {
		c = V
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	ae = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a7, D, a8)
	a = m.M
	if n == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		e = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	e = n
m:
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[60])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto C
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	g = be
D:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto E
	}
	if 1073741823 < v {
		goto n
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = m.G23
	if bg == bh {
		goto F
	}
	ap = b + 68
	k = 0
	o = g
	aq = -2147483648
G:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn3757(m, o, ap, aq, G)
	a = m.M
	if k == G {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	w = 493
	if h == 0 {
		c = w
		goto a
	}
	bi = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if aw == 0 {
		goto H
	}
	bk = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, f, av, h)
	a = m.M
	ax = bk
I:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax < 0 {
		goto J
	}
	if 1073741823 < x {
		goto p
	}
	ay = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[62])))
	aB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[63])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if aC == 0 {
		goto K
	}
	bn = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, f, aB, aA)
	a = m.M
	aD = bn
L:
	if 0 <= aD {
		goto M
	}
	c = 494
	goto a
N:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto u
	}
	aU = m.G1
	aV = m.G6
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+41105)
	a = m.M
	c = 492
	goto a
h:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto g
i:
	aP = m.G1
	aQ = Fn3804(m, l3, l1+l2<<2, b+64, b+60, l2, z, aP+76841)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < 0 {
		goto N
	}
	if l2 != 0 {
		f = i
		goto g
	}
	if i != 0 {
		f = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+99579, b+32)
	a = m.M
	goto b
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto i
j:
	a4 = m.Env.PyObject_VectorcallDict(m, t, P, int32(-2147483646), int32(0))
	a = m.M
	d = a4
	goto y
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if a1&8 == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	R = a2
	goto x
B:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto q
	}
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ag, ba)
	a = m.M
	if bb != 0 {
		goto Q
	}
	c = 493
	goto a
q:
	ah = Fn3770(m, D)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	c = 493
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bf = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	g = bf
	goto D
E:
	H = 493
	if 1073741823 < v {
		c = H
		goto a
	}
	aI = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = H
	goto a
F:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
R:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
S:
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
	ap = b + 64
	k = F
	o = E
	aq = 1
	goto G
H:
	bl = m.Env.PyObject_SetAttr(m, f, av, h)
	a = m.M
	ax = bl
	goto I
J:
	if 1073741823 < x {
		c = w
		goto a
	}
	aH = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = w
	goto a
K:
	bo = m.Env.PyObject_SetAttr(m, f, aB, aA)
	a = m.M
	aD = bo
	goto L
M:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		l = aE
		goto d
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	l = aG
	goto d
}
func Fn5025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aY, b, aZ, D, E, T, a0, a1, l, x, a2, a3, a4, y, U int32
	var i, a5, V, a6, W, a7, z, a8, a9, ba, X, Y, bb, n, Z, aa int32
	var bc, ab, ac, ad, bd, ae, be, af, bf, bg, f, ag, ah, ai, bh, bi int32
	var aj, c, ak, F, al, am, an, ao, ap, aq, ar, bj, bk, bl, bm, as int32
	var at, au, bn, G, av, bo, bp, d, bq, br, aw, ax, ay, H, az, I int32
	var aA, e, bs, bt, o, bu, bv, p, J, bw, aB, K, aC, aD, aE, aF int32
	var q, bx, aG, L, N, O, by, bz, P, aH, aI, aJ, aK, aL, aM, A int32
	var B, aN, bA, bB, r, bC, aO, aP, bD, bE, j, aQ, k, aR, aS, s int32
	var Q, R, t, u, aT, aU, h, g, C, aV, aW, aX, v, w int32
	var bF int64
	_, _ = a4, ba
	S = 0
	aY = m.G0
	b = aY - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aZ = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == S {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 5719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 100125
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, z+99579, b)
	a = m.M
b:
	aX = m.G1
	Fn4880(m, aX+5691, 45, aX+1518)
	a = m.M
	v = 0
	w = b
e:
	m.G0 = w + 64
	return v
o:
	if n != 0 {
		goto A
	}
	A = 0
	B = 47
g:
	aN = m.G1
	Fn4880(m, aN+5691, B, aN+1518)
	a = m.M
	Q = 0
	R = A
B:
	if R == 0 {
		h = Q
		g = b
		goto c
	}
	t = Q
	u = R
p:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		h = t
		g = b
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		h = t
		g = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	g = b
c:
	C = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if C == 0 {
		v = h
		w = g
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		v = h
		w = g
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		v = h
		w = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = h
	w = g
	goto e
C:
	bb = m.Env.PyObject_GetAttr(m, i, V)
	a = m.M
	n = bb
	goto o
D:
	if l == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[65])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto C
	}
	a7 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, i, V)
	a = m.M
	n = a7
	goto o
m:
	if l2 != 1 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	i = y
	goto h
n:
	a0 = m.G1
	a1 = Fn5020(m, l3, l1+l2<<2, b+56, b+52, l2, D, a0+5719)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 < 0 {
		goto D
	}
	if l2 != 0 {
		i = l
		goto h
	}
	if l != 0 {
		i = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 100125
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+99579, b+32)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto n
f:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	if s == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	Q = k
	R = c
	goto B
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		k = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
	k = j
	goto f
r:
	bE = m.G10
	j = bE
	goto d
s:
	bD = m.G9
	if aP < 1 {
		j = bD
		goto d
	}
	goto r
j:
	bC = m.G9
	if r == 0 {
		j = bC
		goto d
	}
	if p&2 != 0 {
		goto G
	}
	aO = r
H:
	aP = aO
	goto s
I:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	r = bA - bB
	goto j
A:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bc = m.G5
	if n != bc {
		goto J
	}
	ab = m.G9
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		h = ab
		g = b
		goto c
	}
	ad = m.G9
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	h = ad
	g = b
	goto c
J:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if af == 0 {
		goto K
	}
	bf = m.T0[af].(func(*base.Module, int32, int32) int32)(m, i, ae)
	a = m.M
	f = bf
L:
	ag = 49
	if f != 0 {
		goto M
	}
	A = 0
	B = ag
	goto g
K:
	bg = m.Env.PyObject_GetAttr(m, i, ae)
	a = m.M
	f = bg
	goto L
M:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
N:
	ai = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aj = 0
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto k
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		am = F
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto k
	}
	am = al
O:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if c == 0 {
		A = aj
		B = ag
		goto g
	}
	ao = m.Env.PyObject_Size(m, c)
	a = m.M
	if ao == -1 {
		goto a
	}
	if ao < 6 {
		goto P
	}
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq <= 1073741823 {
		goto Q
	}
	t = ap
	u = c
	goto p
a:
	A = c
	B = 50
	goto g
P:
	bj = m.G9
	if c == bj {
		goto u
	}
	bk = m.G10
	if c == bk {
		goto u
	}
	bl = m.G5
	if c != bl {
		goto R
	}
u:
	bm = m.G9
	at = base.B2i32(c == bm)
S:
	if at == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	d = c
l:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G12
	if bq != br {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		e = d
		goto V
	}
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	az = d
	I = ax
W:
	if 1073741823 < I {
		goto v
	}
	aA = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	e = az
V:
	bs = m.G5
	bt = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[68])))
	if e == bs {
		goto w
	}
	bu = m.G5
	if o == bu {
		goto w
	}
	bv = m.G9
	if e == o {
		k = bv
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p != J {
		goto X
	}
	q = int32(uint32(p) >> 3)
Y:
	bx = m.G9
	if q == 0 {
		j = bx
		goto d
	}
	if q == 1 {
		goto I
	}
	aG = q<<2 + 8
	L = e + aG
	N = q
	O = o + aG
Z:
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	P = by - bz
	if uint32(N) < 2 {
		r = P
		goto j
	}
	aH = -4
	if P == 0 {
		L = L + aH
		N = N + -1
		O = O + aH
		goto Z
	}
	r = P
	goto j
Q:
	ar = m.G10
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	u = c
	goto p
R:
	as = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if as < 0 {
		goto a
	}
	at = as
	goto S
T:
	bn = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[66])))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		d = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[66])))
	d = bp
	goto l
x:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
aa:
	if 1073741823 < H {
		goto a
	}
	aL = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto a
	}
	aM = d
	goto x
U:
	ay = m.Env.PyNumber_Long(m, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		goto aa
	}
	az = ay
	I = H
	goto W
w:
	aI = m.Env.PyObject_RichCompare(m, e, o, int32(1))
	a = m.M
	if aI != 0 {
		k = aI
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK == 0 {
		aM = e
		goto x
	}
	goto a
X:
	bw = m.G9
	aB = 3
	K = p & aB
	aC = J & aB
	if uint32(aC) < uint32(K) {
		j = bw
		goto d
	}
	if uint32(K) < uint32(aC) {
		goto r
	}
	aD = 3
	aE = int32(uint32(p) >> (uint(aD) % 32))
	aF = (aE - int32(uint32(J)>>(uint(aD)%32))) * (1 - K)
	if aF != 0 {
		aP = aF
		goto s
	}
	q = aE
	goto Y
G:
	aO = 0 - r
	goto H
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aO, b, O, C, D, P, E, Q, F, R, G, aP, aQ, S, aR int32
	var T, aS, U, p, aT, H, aU, q, V, I, J, W, K, X, aV, Y int32
	var aW, Z, i, aX, aa, ab, aY, aZ, a0, f, ac, e, g, ad, a1, ae int32
	var a2, af, a3, a4, h, ag, a5, ah, ai, a6, aj, a7, ak, a8, a9, c int32
	var L, d, al, am, ba, bb, an, r, ao, bc, bd, be, bf, s, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, bg, bh, bi, bj, t, N, j, k int32
	var l, az, n, u, aA, aB, v, aC, aD, w, aE, aF, aG, x, bk, bl int32
	var bm, y, aH, aI, z, aJ, aK, A, aL, aM, aN, o int32
	var bn, bo int64
	_, _, _ = aX, a0, bm
	B = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == B {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto g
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
		goto o
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 7727
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 20997
	aX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aa = i + 4790
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 2 {
		goto C
	}
	ab = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, i+99579, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aN = m.G1
	Fn5423(m, aN+7641, 372, aN+1681)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 7727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+99579, b+32)
	a = m.M
	goto g
a:
	ac = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = m.Env.PySequence_Contains(m, e, g)
	a = m.M
	if ac <= ad {
		goto E
	}
	N = 373
q:
	j = 0
	k = ac
	l = N
d:
	Fn5398(m, j)
	a = m.M
	Fn5398(m, k)
	a = m.M
	az = m.G1
	Fn5423(m, az+7641, l, az+1681)
	a = m.M
	n = 0
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		o = n
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		o = n
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = n
	goto c
l:
	switch l2 + -2 {
	case 0:
		I = B
		goto r
	case 1:
		goto G
	default:
		goto z
	}
m:
	G = 0
	aP = m.G1
	aQ = Fn5541(m, l3, l1+l2<<2, b+64, G, b+80, l2, C, aP+7727, G)
	a = m.M
	if aQ < G {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		p = S
		goto H
	}
	aR = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < T {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = T + 1
I:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	p = U
H:
	if 1 < uint32(l2) {
		f = p
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aT == 0 {
		aG = l2
		goto p
	}
	H = l2 + 1
	if H == 2 {
		f = p
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+80+H<<2)))
	if aU == 0 {
		aG = H
		goto p
	}
	f = p
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto n
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto o
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		f = I
		goto a
	}
	aV = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Y {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = Y + 1
O:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	f = Z
	goto a
G:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	I = q
	goto r
A:
	aa = i + 5543
	goto B
C:
	ab = 2
	goto D
E:
	if ad != 0 {
		goto e
	}
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[71])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto Q
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	h = a3
R:
	ag = 374
	if h == 0 {
		N = ag
		goto q
	}
	a5 = m.Env.PyObject_SetItem(m, h, g, f)
	a = m.M
	if 0 <= a5 {
		goto S
	}
	j = h
	k = 0
	l = ag
	goto d
e:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto s
	}
	bg = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	t = bg
t:
	if t != 0 {
		n = t
		goto F
	}
	N = 377
	goto q
Q:
	a4 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	h = a4
	goto R
S:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	a6 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ak == 0 {
		goto T
	}
	a8 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = a8
U:
	L = 375
	if c != 0 {
		goto V
	}
	j = 0
	k = 0
	l = L
	goto d
T:
	a9 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = a9
	goto U
V:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		j = c
		k = 0
		l = L
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G31
	if ba != bb {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an <= r {
		goto v
	}
	if r <= an>>1 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bc+r<<2))) = d
f:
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
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
aa:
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
	goto f
x:
	j = c
	k = d
	l = L
	goto d
Y:
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	if s != 0 {
		goto aa
	}
	goto x
v:
	bd = m.Env.PyList_Append(m, c, d)
	a = m.M
	if bd < 0 {
		goto x
	}
	goto f
s:
	if aw == 0 {
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if bh != 0 {
		bi = Fn5431(m, e, g)
		a = m.M
		t = bi
		goto t
	}
ab:
	bj = Fn5432(m, e, g)
	a = m.M
	t = bj
	goto t
}
func Fn5685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, ac, a7, w, ad, L, ae, N, af, O, a8, a9, P, ag, Q int32
	var ah, x, ba, bb, bc, R, bd, be, ai, S, T, aj, bf, ak, al, U int32
	var k, l, bg, bh, bi, bj, am, bk, c, y, bl, an, bm, bn, bo, ao int32
	var bp, bq, ap, br, aq, ar, as, at, g, au, av, bs, bt, V, W, aw int32
	var ax, bu, z, A, q, X, Y, ay, d, az, aA, Z, e, f, bv, aa int32
	var aB, aC, aD, ab, aE, aF, aG, bw, B, C, D, aH, aI, h, i, j int32
	var E, aJ, aK, r, s, t, F, aL, aM, aN, aO, aP, aQ, aR, aS, n int32
	var o, p, aT, aU, aV, aW, G, aX, aY, H, aZ, a0, u, I, bx, by int32
	var bz, J, a1, a2, K, a3, a4, a5, v int32
	var bA int64
	_, _, _ = bc, bo, bz
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ac = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	bA = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	if l3 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto p
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 49287
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 20997
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, x+99579, b+16)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	a5 = m.G1
	Fn5423(m, a5+49247, 669, a5+1681)
	a = m.M
	v = 0
d:
	m.G0 = b + 112
	return v
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 49287
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 20997
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, I+99579, b+48)
	a = m.M
	goto b
A:
	u = k + 2
	goto a
B:
	u = k + 3
	goto a
e:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	bl = m.G5
	if c != bl {
		goto C
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 15672
	bm = m.G4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, an+99830, b)
	a = m.M
	h = y
	i = 0
	j = 670
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		r = h
		s = i
		t = j
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		r = h
		s = i
		t = j
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		r = h
		s = i
		t = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	r = h
	s = i
	t = j
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aN = m.G1
	Fn5423(m, aN+49247, t, aN+1681)
	a = m.M
	n = r
	o = 0
	p = s
r:
	if n == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		v = o
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		v = o
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		v = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = o
	goto d
s:
	ai = (2 - l2) & 3
	if ai == 0 {
		U = l2
		goto D
	}
	S = l2
	T = b + 88 + l2<<2
	aj = ai
E:
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if bf == 0 {
		u = S
		goto a
	}
	ak = S + 1
	al = aj + -1
	if al != 0 {
		S = ak
		T = T + 4
		aj = al
		goto E
	}
	U = ak
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = U
	l = b + 88 + U<<2
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if bg == 0 {
		u = k
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bh != 0 {
		goto G
	}
	u = k + 1
	goto a
x:
	R = 0
	bd = m.G1
	be = Fn5541(m, l3, ad, b+72, R, b+88, l2, w, bd+49287, R)
	a = m.M
	if be < R {
		goto b
	}
	goto s
p:
	if l2 != 2 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto e
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	O = 0
	a8 = m.G1
	a9 = Fn5541(m, l3, ad, b+72, O, b+88, l2, w, a8+49287, O)
	a = m.M
	if a9 < O {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	goto q
G:
	bi = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bi == 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bj == 0 {
		goto B
	}
	am = k + 4
	if am != 2 {
		k = am
		l = l + 16
		goto F
	}
	goto e
L:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		n = f
		o = aQ
		p = e
		goto r
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	n = f
	o = aS
	p = e
	goto r
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G11
	bq = m.G1
	if ao == bp {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[76])))
	br = m.G33
	if ao != br {
		goto N
	}
M:
	aq = m.Env.PyDict_Size(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		q = c
		X = 1
		Y = aq
		goto u
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + as
	q = c
	X = as
	Y = aq
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if q != 0 {
		d = q
		az = X
		aA = Y
		goto v
	}
	ay = 0
O:
	r = 0
	s = ay
	t = 670
	goto f
v:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	e = Z
	f = Z
P:
	bv = Fn5580(m, d, aA, b+108, b+104, b+100, az)
	a = m.M
	switch bv + 1 {
	case 0:
		B = f
		C = e
		D = 670
		goto Q
	case 1:
		goto L
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	bw = m.Env.PyObject_SetItem(m, bk, aa, ab)
	a = m.M
	if aG <= bw {
		e = ab
		f = aa
		goto P
	}
	B = aa
	C = ab
	D = 671
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		h = B
		i = C
		j = D
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		h = B
		i = C
		j = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = B
	i = C
	j = D
	goto i
w:
	d = g
	az = at
	aA = 0
	goto v
N:
	if ap == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	at = 0
	g = m.Env.PyObject_VectorcallMethod(m, ap, b+72, int32(-2147483647), at)
	a = m.M
	if g != 0 {
		goto S
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	ay = au
	goto O
g:
	q = z
	X = 0
	Y = A
	goto u
R:
	bu = m.Env.PyObject_GetIter(m, c)
	a = m.M
	z = bu
	A = 0
	goto g
S:
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = m.G32
	if av == bs {
		goto w
	}
	bt = m.G31
	if av == bt {
		goto w
	}
	V = m.Env.PyObject_GetIter(m, g)
	a = m.M
	W = 0
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		z = V
		A = W
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		z = V
		A = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = V
	A = W
	goto g
}
func Fn6156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+99579, b)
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
	Fn6036(m, aG+73421, 46, aG+816)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, o+99579, b+32)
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
	Fn6036(m, at+73421, d, at+816)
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
	aO = Fn6142(m, l3, E, b+64, b+80, l2, l, aN+76841)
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
	aJ = Fn6142(m, l3, E, b+64, b+80, l2, l, aI+76841)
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
	bv = m.G10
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
	bx = m.G10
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
func Fn6312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bB = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 20997
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+99579, b)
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
	Fn6196(m, aQ+38978, 93, aQ+1207)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 20997
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, y+99579, b+32)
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
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[90])))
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
	Fn6196(m, aG+38978, g, aG+1207)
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
	aZ = Fn6296(m, l3, Q, b+56, b+72, l2, t, aY+39019)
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
	aU = Fn6296(m, l3, Q, b+56, b+72, l2, t, aT+39019)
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
	a9 = m.G9
	if d == a9 {
		goto p
	}
	ba = m.G10
	if d == ba {
		goto p
	}
	bb = m.G5
	if d != bb {
		goto M
	}
p:
	bc = m.G9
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
	I = m.G9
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
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[91])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[91])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[92])))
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
	bo = m.G9
	if f == bo {
		goto t
	}
	bp = m.G10
	if f == bp {
		goto t
	}
	bq = m.G5
	if f != bq {
		goto V
	}
t:
	br = m.G9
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
	L = m.G9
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
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[93])))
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
	bw = m.G10
	bx = m.G9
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
func Fn7620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, s, P, C, Q, D, R, aU, aV, E, S, F, T int32
	var t, aW, aX, aY, aZ, a0, U, G, H, V, a1, W, X, I, i, j int32
	var a2, a3, a4, a5, Y, Z, a6, a7, J, a8, l, aa, ab, a9, ba, bb int32
	var ac, d, bc, ad, bd, ae, be, bf, g, u, af, bg, bh, n, o, ag int32
	var ah, K, L, ai, aj, c, e, v, w, bi, ak, al, bj, h, am, f int32
	var an, ao, ap, aq, ar, as, at, au, bk, bl, av, aw, N, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, k, aI, p, x, aJ, aK, y, aL int32
	var aM, q, z, bm, bn, bo, A, aN, aO, B, aP, aQ, aR, r int32
	var bp int64
	_, _ = aY, bo
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bp = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	P = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 31847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+99579, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aR = m.G1
	Fn7374(m, aR+31778, 199, aR+1651)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 31847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 20997
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+99579, b+32)
	a = m.M
	goto c
y:
	q = i + 2
	goto a
z:
	q = i + 3
	goto a
f:
	Z = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[96])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97])))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a7, J, a8)
	a = m.M
	if l == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		d = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
	d = l
p:
	bc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[98])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ae == 0 {
		goto B
	}
	be = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	g = be
C:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto D
	}
	if 1073741823 < u {
		goto q
	}
	af = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = m.G23
	if bg == bh {
		goto E
	}
	c = 0
	e = g
	v = b + 64 | 4
	w = -2147483647
i:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	ak = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	al = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	h = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[100])))
	if h == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
G:
	f = m.Env.PyObject_Vectorcall(m, e, v, w, h)
	a = m.M
	if c == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
H:
	au = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	av = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto k
	}
	N = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		ay = N
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax
I:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if av != 0 {
		p = av
		goto J
	}
	k = 206
b:
	aI = m.G1
	Fn7374(m, aI+31778, k, aI+1651)
	a = m.M
	p = 0
J:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		r = p
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
t:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto K
	}
	G = l2
	H = b + 56 + l2<<2
	V = U
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a1 == 0 {
		q = G
		goto a
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto L
	}
	I = W
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		q = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a3 != 0 {
		goto N
	}
	q = i + 1
	goto a
v:
	aZ = m.G1
	a0 = Fn7584(m, l3, P, b+64, b+56, l2, s, aZ+31847)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto t
n:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aU = m.G1
	aV = Fn7584(m, l3, P, b+64, b+56, l2, s, aU+31847)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto o
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 == 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a5 == 0 {
		goto z
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto M
	}
	goto f
g:
	k = 200
	goto b
A:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto S
	}
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ac = Fn7381(m, J)
	a = m.M
	if ac == 0 {
		goto g
	}
	d = ac
	goto p
B:
	bf = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	g = bf
	goto C
u:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto g
D:
	aF = 200
	if 1073741823 < u {
		k = aF
		goto b
	}
	aG = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		k = aF
		goto b
	}
	aH = d
	goto u
E:
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
U:
	K = 2
	L = b + 64
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		c = o
		e = n
		v = L
		w = K
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		c = o
		e = n
		v = L
		w = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = o
	e = n
	v = L
	w = K
	goto i
F:
	if c == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aC = 200
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		k = aC
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE == 0 {
		aH = e
		goto u
	}
	k = aC
	goto b
}
func Fn8823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aU, b, aV, D, E, R, aW, aX, j, t, aY, aZ, a0, u, S int32
	var f, h, a1, F, k, a2, T, G, v, a3, a4, a5, U, V, W, H int32
	var X, a6, w, c, d, Y, a7, I, a8, o, Z, aa, a9, ba, bb, ab int32
	var g, bc, bd, J, K, ac, ad, ae, af, n, p, ag, ah, q, ai, aj int32
	var ak, al, am, x, an, ao, ap, aq, ar, as, r, be, l, i, bf, at int32
	var bg, bh, bi, bj, bk, L, au, av, N, bl, aw, O, ax, bm, bn, P int32
	var bo, y, ay, z, az, aA, aB, aC, A, aD, aE, aF, aG, aH, aI, aJ int32
	var B, aK, aL, aM, aN, aO, aP, aQ, e, C, aR, aS, aT, s int32
	var bp int64
	_, _ = a0, a5
	Q = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aV = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == Q {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 43453
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, v+99579, b)
	a = m.M
b:
	aT = m.G1
	Fn8768(m, aT+43443, 188, aT+2674)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
s:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if o == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		g = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	g = o
t:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bd = m.G23
	if bc == bd {
		goto B
	}
	n = 0
	p = g
	ag = b + 60
	ah = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	q = Fn8760(m, p, ag, ah)
	a = m.M
	if n == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+92))
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = w
	if x == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		e = q
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		e = q
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		s = e
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		s = e
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		s = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = e
	goto c
D:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
E:
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
F:
	a6 = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	w = k
	c = H
	d = a6
	goto s
G:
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
	goto b
j:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	F = a1
H:
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	if k == 0 {
		goto I
	}
	a2 = m.G5
	if k != a2 {
		goto D
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if T != 0 {
		F = T
		goto H
	}
	G = 0
	w = G
	c = G
	d = G
	goto s
q:
	if l2 != 1 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	f = u
	goto j
r:
	aW = m.G1
	aX = Fn8824(m, l3, l1+l2<<2, b+56, b+52, l2, D, aW+43453)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < 0 {
		goto G
	}
	if l2 != 0 {
		f = j
		goto j
	}
	if j != 0 {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 43453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+99579, b+32)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto r
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	be = m.G54
	if r == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	if l != i {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	z = r
M:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
N:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = w
	if A == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d != 0 {
		goto O
	}
	e = f
	goto a
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, aa, ba)
	a = m.M
	if bb == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn8770(m, I)
	a = m.M
	if ab == 0 {
		goto g
	}
	g = ab
	goto t
B:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	n = K
	p = J
	ag = b + 56
	ah = 2
	goto C
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = w
	if B == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if c == 0 {
		goto o
	}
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
	if d == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aQ = m.G1
	Fn8768(m, aQ+43443, 190, aQ+2674)
	a = m.M
	e = 0
	goto a
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	if at&67108864 == 0 {
		goto S
	}
	bg = Fn8825(m, l, i)
	a = m.M
	P = bg
w:
	if P == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+88))
	y = bo
x:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = ay
	if y == ay {
		goto k
	}
	z = y
	goto M
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if -1 < bi {
		goto e
	}
	if -1 < at {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bj&1073741824 == 0 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bk&64 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if L == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if au < 1 {
		goto d
	}
	av = au
	N = L + 16
U:
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if bl == i {
		y = r
		goto x
	}
	aw = av + -1
	if aw == 0 {
		goto d
	}
	av = aw
	N = N + 4
	goto U
e:
	bn = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	P = bn
	goto w
T:
	O = l
V:
	if O == 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O)+128))
	if ax != i {
		O = ax
		goto V
	}
	y = r
	goto x
W:
	bm = m.G21
	P = base.B2i32(i == bm)
	goto w
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aH <= 1073741823) {
		e = f
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = f
	goto a
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 11483
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+99579, b)
	a = m.M
a:
	aZ = m.G1
	Fn8917(m, aZ+11474, 78, aZ+2374)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
q:
	ad = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[107])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[109])))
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
	bn = m.G23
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
	x = Fn8911(m, q, ao, ap)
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
	O = m.G9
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
	a3 = Fn9042(m, l3, l1+l2<<2, b+56, b+52, l2, D, a2+11483)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+99579, b+32)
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
	T = m.G10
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
	bf = m.G18
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, af, bg)
	a = m.M
	if bh == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ag = Fn8930(m, K)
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
	Fn8917(m, aO+11474, 80, aO+2374)
	a = m.M
	h = 0
	goto d
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	if ay&67108864 == 0 {
		goto V
	}
	bq = Fn8935(m, l, g)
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
	bw = m.G21
	S = base.B2i32(g == bw)
	goto x
}
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aR, b, aS, B, C, L, aT, aU, g, t, aV, aW, aX, u, N int32
	var v, O, aY, D, aZ, l, P, w, a0, a1, a2, Q, R, S, a3, a4 int32
	var a5, T, U, e, a6, a7, E, F, V, W, X, Y, h, n, Z, aa int32
	var x, ab, ac, ad, ae, af, ag, ah, a8, G, a9, o, ai, aj, ba, bb int32
	var bc, ak, c, al, bd, H, be, p, am, an, bf, bg, bh, ao, f, bi int32
	var ap, bj, aq, bk, bl, i, ar, as, bm, bn, I, J, at, au, av, aw int32
	var j, q, ax, ay, bo, bp, y, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, r, aK, aL, z, aM, aN, d, aO, k, A, aP, aQ, s int32
	var bq int64
	_, _ = aX, a2
	K = 0
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aS = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == K {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 15262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 100125
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+99579, b)
	a = m.M
b:
	U = m.G1
	Fn8917(m, U+15253, 285, U+2374)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = k
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		s = k
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = k
	goto c
a:
	aO = m.G1
	Fn8917(m, aO+15253, d, aO+2374)
	a = m.M
	k = 0
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G23
	if a6 == a7 {
		goto B
	}
	h = 0
	n = e
	Z = b + 68
	aa = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn8911(m, n, Z, aa)
	a = m.M
	if h == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if x != 0 {
		goto D
	}
	d = 286
	goto a
E:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto l
	}
	a3 = m.G18
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, S, a4)
	a = m.M
	if a5 != 0 {
		goto F
	}
	d = 286
	goto a
G:
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[107])))
	D = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[111])))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, D, aZ)
	a = m.M
	if l == 0 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
	goto e
i:
	if l2 != 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto g
j:
	aT = m.G1
	aU = Fn9042(m, l3, l1+l2<<2, b+64, b+60, l2, B, aT+15262)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU < 0 {
		goto G
	}
	if l2 != 0 {
		v = g
		goto g
	}
	if g != 0 {
		v = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 15262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+99579, b+32)
	a = m.M
	goto b
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto j
l:
	T = Fn8930(m, D)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	d = 286
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
B:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	h = F
	n = E
	Z = b + 64
	aa = 2
	goto C
D:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ah = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[107])))
	G = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[112])))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a8, G, a9)
	a = m.M
	if o == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		c = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
	c = o
o:
	al = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[107])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[108])))
	be = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bd, H, be)
	a = m.M
	if p == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		f = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	f = p
p:
	bi = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[113])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aq == 0 {
		goto N
	}
	bk = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	i = bk
O:
	if i == 0 {
		r = f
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
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G23
	if bm == bn {
		goto P
	}
	j = 0
	q = c
	ax = b + 64 | 4
	ay = -2147483645
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	y = Fn8911(m, q, ax, ay)
	a = m.M
	if j == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if y != 0 {
		goto R
	}
	d = 287
	goto a
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	ba = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aj, bb)
	a = m.M
	if bc != 0 {
		goto S
	}
	d = 287
	goto a
u:
	ak = Fn8930(m, G)
	a = m.M
	if ak != 0 {
		c = ak
		goto o
	}
	d = 287
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
q:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	z = 287
	if r == 0 {
		d = z
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		d = z
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = z
	goto a
w:
	r = 0
	goto q
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto T
	}
	bf = m.G18
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, an, bg)
	a = m.M
	if bh == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ao = Fn8930(m, H)
	a = m.M
	if ao == 0 {
		goto w
	}
	f = ao
	goto p
N:
	bl = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	i = bl
	goto O
P:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
U:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	j = J
	q = I
	ax = b + 64
	ay = 4
	goto Q
R:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		k = aH
		goto d
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	k = aJ
	goto d
}
func Fn9550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 25623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 100125
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+99579, b)
	a = m.M
a:
	ad = m.G1
	Fn9343(m, ad+25613, 904, ad+2269)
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[118])))
	c = Fn9340(m, h, ba)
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
	bc = m.G23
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
	d = Fn9355(m, l, C, D)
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
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	u = Fn9349(m, t+799796, be, e, bf, bg, bh)
	a = m.M
	if u == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G23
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
	w = Fn9355(m, v, aw, ax)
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
	Fn9343(m, ag+25613, I, ag+2269)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[119])))
	h = Fn9339(m, a8, b+56, 1)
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
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[117])))
	if T < 1 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if a1 != 12 {
		goto u
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117]))) = V
	p = *(*int32)(unsafe.Add(a, uint32(U+915940+V<<2)+3188))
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
	aX = Fn9435(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aW+25623, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 25623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 100125
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, y+99579, b+32)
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
	Fn9343(m, aL+25613, 929, aL+2269)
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
	Fn9343(m, aK+25613, 929, aK+2269)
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
	Fn9343(m, aH+25613, 927, aH+2269)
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
func Fn10467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 7529
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+99579, b)
	a = m.M
c:
	aR = m.G1
	Fn10278(m, aR+7519, 406, aR+2424)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[126])))
	e = Fn10395(m, j, a7, E)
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
	a8 = m.G9
	if e == a8 {
		goto m
	}
	a9 = m.G10
	if e == a9 {
		goto m
	}
	ba = m.G5
	if e != ba {
		goto A
	}
m:
	bb = m.G9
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
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[127])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[128])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[125])))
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
	aV = Fn10378(m, l3, l1+l2<<2, b+64, b+76, l2, B, aU+7529)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 7529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+99579, b+32)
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
	Fn10253(m, n)
	a = m.M
	Fn10253(m, o)
	a = m.M
	aM = m.G1
	Fn10278(m, aM+7519, p, aM+2424)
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
	bO = m.G18
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aK, bP)
	a = m.M
	if bQ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	aL = Fn10284(m, N)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[125])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[129])))
	f = Fn10395(m, k, bm, H)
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
	bn = m.G9
	if f == bn {
		goto t
	}
	bo = m.G10
	if f == bo {
		goto t
	}
	bp = m.G5
	if f != bp {
		goto N
	}
t:
	bq = m.G9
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
	br = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[127])))
	I = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[130])))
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ah, bf)
	a = m.M
	if bg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn10284(m, F)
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
	aw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[125])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
	g = Fn10395(m, l, bB, K)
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
	bC = m.G9
	if g == bC {
		goto w
	}
	bD = m.G10
	if g == bD {
		goto w
	}
	bE = m.G5
	if g != bE {
		goto U
	}
w:
	bF = m.G9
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
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[127])))
	if aC != 0 {
		goto W
	}
	bH = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[132])))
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
	bt = m.G18
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, au, bu)
	a = m.M
	if bv == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	av = Fn10284(m, I)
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
	N = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[133])))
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
	bJ = m.G18
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aH, bK)
	a = m.M
	if bL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aI = Fn10284(m, L)
	a = m.M
	if aI == 0 {
		goto r
	}
	h = aI
	d = c
	goto a
}
func Fn10798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, a8, b, c, a9, ba, U, bb, bc, bd, V, be, W, D, bf, X int32
	var bg, bh, e, n, Y, Z, bi, bj, d, aa, E, ab, ac, ad, ae, bk int32
	var af, bl, bm, bn, ag, bo, bp, ah, bq, ai, aj, ak, al, i, am, br int32
	var bs, F, G, an, ao, bt, s, t, o, H, I, ap, aq, bu, bv, bw int32
	var ar, as, at, au, av, aw, g, J, K, bx, u, by, ax, ay, v, bz int32
	var az, aA, aB, L, aC, bA, h, bB, bC, w, N, aD, aE, aF, aG, j int32
	var p, aH, aI, O, q, aJ, aK, aL, aM, x, aN, aO, bD, P, bE, r int32
	var Q, aP, bF, aQ, R, aR, bG, aS, bH, y, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, k, l, a1, a2, f, z, a3, a4, A, a5, a6, S, bI, a7 int32
	var B, T int32
	_ = bn
	C = 0
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a9 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		T = C
	}
m:
	m.G0 = b + 32
	return T
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10635(m, l0)
	a = m.M
	T = B
	goto m
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	S = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == S {
		B = S
		goto b
	}
	a7 = m.G1
	Fn10800(m)
	a = m.M
	Fn10624(m, a7+15672, f, a7+2289)
	a = m.M
	B = S
	goto b
f:
	if l == 0 {
		f = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		f = k
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
n:
	k = 177
	l = a0
	goto f
g:
	bx = Fn10790(m, g, K, b+28, b+20, b+24, J)
	a = m.M
	switch bx + 1 {
	case 0:
		k = 174
		l = g
		goto f
	case 1:
		goto z
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by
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
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bz
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aC {
		h = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = bA
A:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = m.G23
	if bB == bC {
		goto B
	}
	j = 0
	p = h
	aH = -2147483648
	aI = b + 16
C:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = Fn10622(m, p, aI, aH, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if j == O {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q != 0 {
		goto D
	}
	k = 175
	l = g
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	g = ar
	J = as
	K = at
	goto g
r:
	ar = i
	as = al
	at = 0
	goto p
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	if l2 == aq {
		a0 = ap
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ap
	J = bv
	K = bw
	goto g
x:
	ba = m.G5
	if l2 == ba {
		goto E
	}
	U = 173
	if l2 == 0 {
		f = U
		goto a
	}
	bb = m.G1
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+25810)
	a = m.M
	f = U
	goto a
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[134])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if X == V {
		goto F
	}
	bg = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	e = bg
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = 174
	if e == 0 {
		f = n
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bj, b+12, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if d == ae {
		f = n
		goto a
	}
	bk = m.G5
	if d != bk {
		goto J
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 15672
	bl = m.G4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, af+99830, b)
	a = m.M
	f = n
	goto a
F:
	bh = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	e = bh
	goto G
J:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G11
	bp = m.G1
	if ag == bo {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[136])))
	bq = m.G33
	if ag != bq {
		goto L
	}
K:
	ai = m.Env.PyDict_Size(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto M
	}
	o = d
	H = 1
	I = ai
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		f = n
		goto a
	}
	ar = o
	as = H
	at = I
	goto p
L:
	if ah == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	al = 0
	i = m.Env.PyObject_VectorcallMethod(m, ah, b+12, int32(-2147483647), al)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = n
	goto a
M:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + ak
	o = d
	H = ak
	I = ai
	goto s
c:
	o = s
	H = 0
	I = t
	goto s
N:
	bt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	s = bt
	t = 0
	goto c
O:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G32
	if am == br {
		goto r
	}
	bs = m.G31
	if am == bs {
		goto r
	}
	F = m.Env.PyObject_GetIter(m, i)
	a = m.M
	G = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		s = F
		t = G
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		s = F
		t = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = F
	t = G
	goto c
z:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		B = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	B = aZ
	goto b
u:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		a0 = g
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		aQ = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = bF
P:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aQ
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bH
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto m
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
R:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
S:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	j = w
	p = N
	aH = 1
	aI = b + 12
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	if x == 0 {
		P = q
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		P = q
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = bD
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bE = m.G5
	if P == bE {
		goto g
	}
	goto u
	goto u
}
func Fn10820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, N, aR, O, z, A, P, B, Q, C, aS, aT, R, q, S int32
	var D, aU, r, aV, aW, aX, s, T, U, t, V, E, F, W, u, X int32
	var c, aY, Y, aZ, a0, j, a1, Z, aa, ab, a2, a3, a4, v, ac, ad int32
	var ae, G, H, af, ag, ah, ai, aj, ak, k, o, I, d, al, am, an int32
	var ao, a5, l, a6, J, e, a7, ap, K, aq, L, ar, a8, f, g, h int32
	var a9, as, ba, at, bb, bc, i, bd, au, av, aw, ax, ay, az, aA, aB int32
	var be, bf, bg, w, aC, aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, x int32
	var aM, aN, y, aO, aP, p int32
	var bh int64
	_, _, _ = aX, a1, a4
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bh = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 46211
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	Z = j + 4790
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 1 {
		goto A
	}
	aa = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	if l2 < 1 {
		goto C
	}
	ab = j + 20997
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, j+99579, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ae = m.G1
	Fn10624(m, ae+46132, 311, ae+2289)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
p:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn10622(m, o, ak, aj, I)
	a = m.M
	if k == I {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if d != 0 {
		goto E
	}
	aI = 312
F:
	aJ = m.G1
	Fn10624(m, aJ+46132, aI, aJ+2289)
	a = m.M
	n = 0
r:
	if d == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		p = n
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		p = n
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		p = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = n
	goto c
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
H:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
I:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aj = 1
	ak = b + 56
	k = H
	o = G
	goto p
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G23
	if aZ == a0 {
		goto G
	}
	aj = -2147483648
	ak = b + 60
	k = 0
	o = c
	goto p
m:
	switch l2 + -1 {
	case 0:
		E = 0
		goto t
	case 1:
		goto K
	default:
		goto x
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	C = 0
	aS = m.G1
	aT = Fn10751(m, l3, l1+l2<<2, b+56, C, b+72, l2, z, aS+46211, C)
	a = m.M
	if aT < C {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		D = R
		goto L
	}
	q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	D = q
L:
	if l2 != 0 {
		c = D
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU != 0 {
		c = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 46211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+99579, b+32)
	a = m.M
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto n
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto o
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if E != 0 {
		c = E
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(O)+8))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto d
K:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	E = t
	goto t
y:
	Z = j + 5543
	goto z
A:
	aa = 1
	goto B
C:
	ab = j + 100125
	goto D
E:
	a5 = m.G5
	if d == a5 {
		goto a
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	J = a6
S:
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	if e == 0 {
		goto T
	}
	a7 = m.G5
	if e != a7 {
		goto U
	}
T:
	ap = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ap != 0 {
		J = ap
		goto S
	}
	K = 0
	f = K
	g = K
	h = K
V:
	a9 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[134])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if at == 0 {
		goto W
	}
	bb = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	i = bb
X:
	if i == 0 {
		goto u
	}
	bd = m.Env.PyObject_DelItem(m, i, aY)
	a = m.M
	if bd < 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if f == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		n = aF
		goto r
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	n = aH
	goto r
Y:
	Fn10754(m, l, f, g, h)
	a = m.M
	aI = 315
	goto F
U:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
Z:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
aa:
	a8 = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	f = L
	g = e
	h = a8
	goto V
W:
	bc = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	i = bc
	goto X
u:
	Fn10594(m, i)
	a = m.M
	be = m.G38
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = Fn10752(m, l, bf)
	a = m.M
	if bg == 0 {
		goto Y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aC
	if w == aC {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	Fn10754(m, l, f, g, h)
	a = m.M
	goto a
}
func Fn10831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, a8, b, c, a9, ba, U, bb, bc, bd, V, be, W, D, bf, X int32
	var bg, bh, e, n, Y, Z, bi, bj, d, aa, E, ab, ac, ad, ae, bk int32
	var af, bl, bm, bn, ag, bo, bp, ah, bq, ai, aj, ak, al, i, am, br int32
	var bs, F, G, an, ao, bt, s, t, o, H, I, ap, aq, bu, bv, bw int32
	var ar, as, at, au, av, aw, g, J, K, bx, u, by, ax, ay, v, bz int32
	var az, aA, aB, L, aC, bA, h, bB, bC, w, N, aD, aE, aF, aG, j int32
	var p, aH, aI, O, q, aJ, aK, aL, aM, x, aN, aO, bD, P, bE, r int32
	var Q, aP, bF, aQ, R, aR, bG, aS, bH, y, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, k, l, a1, a2, f, z, a3, a4, A, a5, a6, S, bI, a7 int32
	var B, T int32
	_ = bn
	C = 0
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a9 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		T = C
	}
m:
	m.G0 = b + 32
	return T
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10635(m, l0)
	a = m.M
	T = B
	goto m
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	S = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == S {
		B = S
		goto b
	}
	a7 = m.G1
	Fn10800(m)
	a = m.M
	Fn10624(m, a7+15672, f, a7+2289)
	a = m.M
	B = S
	goto b
f:
	if l == 0 {
		f = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		f = k
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
n:
	k = 370
	l = a0
	goto f
g:
	bx = Fn10790(m, g, K, b+28, b+20, b+24, J)
	a = m.M
	switch bx + 1 {
	case 0:
		k = 367
		l = g
		goto f
	case 1:
		goto z
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = by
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
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aC {
		h = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = bA
A:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = m.G23
	if bB == bC {
		goto B
	}
	j = 0
	p = h
	aH = -2147483648
	aI = b + 16
C:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = Fn10622(m, p, aI, aH, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if j == O {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q != 0 {
		goto D
	}
	k = 368
	l = g
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	g = ar
	J = as
	K = at
	goto g
r:
	ar = i
	as = al
	at = 0
	goto p
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	if l2 == aq {
		a0 = ap
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ap
	J = bv
	K = bw
	goto g
x:
	ba = m.G5
	if l2 == ba {
		goto E
	}
	U = 366
	if l2 == 0 {
		f = U
		goto a
	}
	bb = m.G1
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+25810)
	a = m.M
	f = U
	goto a
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[134])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if X == V {
		goto F
	}
	bg = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	e = bg
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = 367
	if e == 0 {
		f = n
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bj, b+12, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if d == ae {
		f = n
		goto a
	}
	bk = m.G5
	if d != bk {
		goto J
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 15672
	bl = m.G4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, af+99830, b)
	a = m.M
	f = n
	goto a
F:
	bh = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	e = bh
	goto G
J:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G11
	bp = m.G1
	if ag == bo {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[136])))
	bq = m.G33
	if ag != bq {
		goto L
	}
K:
	ai = m.Env.PyDict_Size(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto M
	}
	o = d
	H = 1
	I = ai
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		f = n
		goto a
	}
	ar = o
	as = H
	at = I
	goto p
L:
	if ah == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	al = 0
	i = m.Env.PyObject_VectorcallMethod(m, ah, b+12, int32(-2147483647), al)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = n
	goto a
M:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + ak
	o = d
	H = ak
	I = ai
	goto s
c:
	o = s
	H = 0
	I = t
	goto s
N:
	bt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	s = bt
	t = 0
	goto c
O:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = m.G32
	if am == br {
		goto r
	}
	bs = m.G31
	if am == bs {
		goto r
	}
	F = m.Env.PyObject_GetIter(m, i)
	a = m.M
	G = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		s = F
		t = G
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		s = F
		t = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = F
	t = G
	goto c
z:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		B = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	B = aZ
	goto b
u:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		a0 = g
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		aQ = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = bF
P:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aQ
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		aS = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bH
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto m
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
R:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
S:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	j = w
	p = N
	aH = 1
	aI = b + 12
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if x == 0 {
		P = q
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		P = q
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = bD
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bE = m.G5
	if P == bE {
		goto g
	}
	goto u
	goto u
}
func Fn11145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, a5, w, a6, S, b, i, T, a7, U, V, W, X, x, Y, Z int32
	var a8, a9, n, ba, bb, aa, ab, ac, ad, bc, bd, be, bf, A, ae, o int32
	var B, af, bg, q, ag, ah, bh, bi, ai, aj, ak, y, al, am, j, an int32
	var bj, bk, ao, C, ap, bl, bm, aq, ar, bn, bo, bp, bq, br, bs, bt int32
	var bu, e, as, at, bv, bw, au, r, c, D, av, aw, ax, bx, by, bz int32
	var bA, bB, bC, bD, bE, ay, az, bF, s, t, p, u, aA, aB, bG, bH int32
	var aC, aD, aE, E, aF, aG, d, bI, bJ, bK, aH, F, aI, aJ, aK, bL int32
	var bM, bN, bO, bP, aL, G, bQ, bR, v, aM, k, bS, aN, l, aO, bT int32
	var aP, aQ, aR, aS, aT, aU, z, aV, aW, aX, aY, aZ, H, I, J, K int32
	var L, N, O, bU, bV, bW, bX, f, g, h, a0, a1, P int32
	var bY, bZ float64
	var b0, b1, a2, a3, b2, b3, a4, Q int64
	_ = bX
	R = 0
	a5 = m.G0
	w = a5 - 16
	m.G0 = w
	a6 = m.G1
	S = 737
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto x
	}
	H = R
	I = S
	J = a6 + 93012
i:
	K = 0
	L = H
	N = I
	O = J
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	bU = m.G1
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, bU+54049, w)
	a = m.M
	f = K
	g = L
	h = N
a:
	Fn10863(m, f)
	a = m.M
	Fn10863(m, g)
	a = m.M
	a0 = 0
	Fn10863(m, a0)
	a = m.M
	a1 = m.G1
	Fn10885(m, a1+11075, h, a1+2805)
	a = m.M
	P = a0
k:
	m.G0 = w + 16
	return P
x:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	a7 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == 0 {
		K = i
		L = R
		N = S
		O = a7 + 92552
		goto j
	}
	V = Fn11146(m, U, l1, i)
	a = m.M
	if V == 0 {
		f = i
		g = 0
		h = 737
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if x == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a9 == 0 {
		H = 0
		I = 738
		J = a8 + 92558
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = m.G12
	if ba != bb {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aa&1 == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		o = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	o = n
m:
	B = 0
	af = 738
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = Fn11085(m, bg, o, B)
	a = m.M
	if q == B {
		f = B
		g = o
		h = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[140])))
	ai = Fn11147(m, q, bi)
	a = m.M
	if ai != 0 {
		goto B
	}
	f = q
	g = 0
	h = af
	goto a
o:
	if A != 0 {
		o = A
		goto m
	}
	ae = 0
	f = ae
	g = ae
	h = 738
	goto a
z:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[139])))
	bf = m.Env.PyNumber_And(m, n, be)
	a = m.M
	A = bf
	goto o
A:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa&2 == 0 {
		ad = ac
		goto C
	}
	ad = 1073741824 - ac
C:
	bc = m.Env.PyLong_FromLong(m, ad&255)
	a = m.M
	A = bc
	goto o
B:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	if y == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = m.G12
	bk = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141])))
	if an != bj {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if C&1 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
F:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[142])))
	r = bm
	c = j
G:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		p = r
		u = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	p = r
	u = c
q:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[140])))
	aC = Fn11147(m, p, bH)
	a = m.M
	if aC != 0 {
		goto I
	}
	f = p
	g = 0
	h = 739
	goto a
b:
	if s != 0 {
		p = s
		u = t
		goto q
	}
	f = 0
	g = t
	h = 739
	goto a
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw != 0 {
		goto K
	}
	az = ay
L:
	bF = m.Env.PyLong_FromLong(m, az+1)
	a = m.M
	s = bF
	t = c
	goto b
M:
	bC = m.G34
	if at != bC {
		goto N
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bD = m.Env.PyFloat_FromDouble(m, base.F64_add(bZ, float64(1)))
	a = m.M
	s = bD
	t = e
	goto b
c:
	if e != 0 {
		goto O
	}
	as = 0
	f = as
	g = as
	h = 739
	goto a
D:
	bs = m.G34
	if an != bs {
		goto P
	}
	bY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bt = m.Env.PyFloat_FromDouble(m, base.F64_mul(bY, float64(1.34775813e+08)))
	a = m.M
	e = bt
	goto c
E:
	if C&-8 != 8 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C&2 != 0 {
		goto R
	}
	ar = aq
S:
	bn = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ar)*134775813)
	a = m.M
	e = bn
	goto c
Q:
	bo = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, j, ao)
	a = m.M
	e = br
	goto c
R:
	ar = 0 - aq
	goto S
P:
	bu = m.Env.PyNumber_Multiply(m, j, ao)
	a = m.M
	e = bu
	goto c
O:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G12
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[142])))
	if at != bv {
		goto M
	}
	r = au
	c = e
	goto G
H:
	aw = D & 2
	ax = int32(uint32(D) >> 3)
	if ax == 1 {
		goto J
	}
	if ax != 2 {
		goto T
	}
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a2 = b0<<30 | b1
	if aw != 0 {
		goto U
	}
	a3 = a2
V:
	bx = m.Env.PyLong_FromLongLong(m, a3+1)
	a = m.M
	s = bx
	t = c
	goto b
T:
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	s = bB
	t = c
	goto b
U:
	a3 = 0 - a2
	goto V
N:
	bE = m.Env.PyNumber_Add(m, e, au)
	a = m.M
	s = bE
	t = e
	goto b
K:
	az = 0 - ay
	goto L
I:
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G12
	bK = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[143])))
	if bI != bJ {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F&1 == 0 {
		goto W
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		k = d
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	k = d
u:
	bS = m.G1
	aN = 740
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		goto X
	}
	H = k
	I = aN
	J = bS + 92426
	goto i
d:
	if v != 0 {
		k = v
		goto u
	}
	aM = 0
	f = aM
	g = aM
	h = 740
	goto a
Y:
	bR = m.Env.PyLong_FromLong(m, int32(uint32(G)>>24))
	a = m.M
	v = bR
	goto d
g:
	bQ = m.Env.PyNumber_Rshift(m, d, aH)
	a = m.M
	v = bQ
	goto d
W:
	aJ = F & 2
	aK = int32(uint32(F) >> 3)
	if aK == 1 {
		goto Z
	}
	if aK != 2 {
		goto aa
	}
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	a4 = b2<<30 | b3
	if aJ != 0 {
		goto ab
	}
	Q = a4
ac:
	if Q < 0 {
		goto g
	}
	bL = m.Env.PyLong_FromLongLong(m, int64(uint64(Q)>>24))
	a = m.M
	v = bL
	goto d
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ != 0 {
		goto ad
	}
	G = aL
ae:
	if 0 <= G {
		goto Y
	}
	goto g
aa:
	bM = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+48))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	bP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	v = bP
	goto d
ab:
	Q = 0 - a4
	goto ac
ad:
	G = 0 - aL
	goto ae
X:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
af:
	bT = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		K = l
		L = k
		N = aN
		O = bT + 92552
		goto j
	}
	aQ = Fn11146(m, aP, k, l)
	a = m.M
	if aQ == 0 {
		f = l
		g = k
		h = 740
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	if z == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		P = aX
		goto k
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	P = aZ
	goto k
}
func Fn11155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, H, aL, s, I, y, J, z, K, aM, aN, A, L, B, N int32
	var t, aO, aP, aQ, aR, aS, O, C, D, P, aT, Q, R, E, i, j int32
	var aU, aV, aW, aX, S, aY, T, k, c, aZ, U, a0, a1, l, V, W int32
	var a2, X, Y, a3, a4, f, Z, aa, p, a5, ab, a6, ac, a7, a8, d int32
	var ad, a9, ba, ae, n, af, F, ag, ah, ai, u, aj, ak, al, am, bb int32
	var an, bc, ao, bd, be, e, ap, aq, bf, bg, ar, as, G, at, au, av int32
	var o, aw, ax, ay, az, g, aA, h, aB, aC, aD, aE, q, v, bh, bi int32
	var bj, w, aF, aG, x, aH, aI, aJ, r int32
	var bk int64
	_, _ = aQ, bj
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bk = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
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
	I = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 13637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+99579, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aJ = m.G1
	Fn10885(m, aJ+13614, 771, aJ+2805)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 13637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+99579, b+32)
	a = m.M
	goto c
w:
	q = i + 2
	goto b
x:
	q = i + 3
	goto b
f:
	aY = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[146])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if U == 0 {
		goto y
	}
	a0 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	l = a0
z:
	if l != 0 {
		goto A
	}
	g = 772
a:
	aA = m.G1
	Fn10885(m, aA+13614, g, aA+2805)
	a = m.M
	h = 0
g:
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
	if k == 0 {
		r = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		r = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = h
	goto e
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto B
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
C:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		q = C
		goto b
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto C
	}
	E = Q
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
D:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		q = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto E
	}
	q = i + 1
	goto b
t:
	aR = m.G1
	aS = Fn11038(m, l3, I, b+56, b+72, l2, s, aR+13637)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aM = m.G1
	aN = Fn11038(m, l3, I, b+56, b+72, l2, s, aM+13637)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
E:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto x
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto D
	}
	goto f
y:
	a1 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	l = a1
	goto z
A:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	a2 = m.G5
	if l != a2 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
K:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	p = 773
	if f == 0 {
		g = p
		goto a
	}
	a5 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[146])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ac == 0 {
		goto L
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	d = a7
M:
	if d != 0 {
		goto N
	}
	o = 0
q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if o == 0 {
		g = p
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		g = p
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		g = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
	goto a
J:
	bb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[146])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ao == 0 {
		goto O
	}
	bd = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	e = bd
P:
	ap = 774
	if e == 0 {
		g = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ar = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	G = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		au = G
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto i
	}
	au = at
R:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if ar != 0 {
		h = ar
		goto g
	}
	g = ap
	goto a
L:
	a8 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	d = a8
	goto M
N:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ae = 0
	n = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto j
	}
	F = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ah = F
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
T:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if n == 0 {
		o = ae
		goto q
	}
	u = Fn11085(m, f, n, 0)
	a = m.M
	if u == 0 {
		o = n
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		h = u
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		h = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = u
	goto g
O:
	be = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	e = be
	goto P
}
func Fn11405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ab = k + 4790
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto C
	}
	ac = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, k+99579, b)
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
	Fn11290(m, aW+74290, 312, aW+2615)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 20997
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+99579, b+32)
	a = m.M
	goto e
b:
	ad = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[152])))
	N = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[153])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[154])))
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
	bj = m.G23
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
	e = Fn11284(m, n, ao, ap)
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
	au = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[155])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[156])))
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
	Fn11290(m, aI+74290, f, aI+2615)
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
	aZ = Fn11373(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, aY+76841, H)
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
	p = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[151])))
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
	s = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[151])))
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
	ab = k + 5543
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
	bb = m.G18
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, af, bc)
	a = m.M
	if bd == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ag = Fn11297(m, N)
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
