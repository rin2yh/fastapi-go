//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p113"
	"unsafe"
)

func Fn1491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, N, a2, u, O, C, P, D, Q, a3, a4, E, R, F, S int32
	var v, a5, a6, a7, a8, a9, T, G, H, U, ba, V, W, I, o, p int32
	var bb, bc, bd, be, X, Y, bf, h, bg, J, bh, r, Z, aa, bi, bj int32
	var bk, ab, c, bl, ac, bm, ad, bn, bo, e, bp, ae, bq, af, br, bs int32
	var d, bt, ag, bu, ah, bv, bw, f, bx, by, K, L, ai, aj, ak, al int32
	var i, g, am, an, bz, n, ao, w, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, l, j, k, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, q, x, aS, aT, y, aU, aV, s int32
	var z, bA, bB, bC, A, aW, aX, B, aY, aZ, a0, t int32
	var bD int64
	_, _ = a7, bC
	a1 = m.G0
	b = a1 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bD = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto m
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto n
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21920
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+104287, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a0 = m.G1
	Fn1222(m, a0+94992, 594, a0+1806)
	a = m.M
	t = 0
f:
	m.G0 = b + 96
	return t
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21920
	bA = m.G12
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+104287, b+32)
	a = m.M
	goto d
D:
	s = o + 2
	goto b
E:
	s = o + 3
	goto b
g:
	Y = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bg, J, bh)
	a = m.M
	if r == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		c = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
	c = r
o:
	bl = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ad == 0 {
		goto G
	}
	bn = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, h, ac)
	a = m.M
	e = bn
H:
	if e == 0 {
		goto p
	}
	bp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[5])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if af == 0 {
		goto I
	}
	br = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	d = br
J:
	if d == 0 {
		goto p
	}
	bt = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[6])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ah == 0 {
		goto K
	}
	bv = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	f = bv
L:
	if f != 0 {
		goto M
	}
	l = c
	j = d
	k = 0
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if e == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a:
	aR = m.G1
	Fn1222(m, aR+94992, 596, aR+1806)
	a = m.M
	q = 0
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = q
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		t = q
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		t = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = q
	goto f
s:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto N
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
O:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		s = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto O
	}
	I = V
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = I
	p = b + 56 + I<<2
P:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if bb == 0 {
		s = o
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bc != 0 {
		goto Q
	}
	s = o + 1
	goto b
A:
	a8 = m.G1
	a9 = Fn1434(m, l3, O, b+64, b+56, l2, u, a8+96072)
	a = m.M
	if a9 < 0 {
		goto d
	}
	goto s
m:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto g
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a3 = m.G1
	a4 = Fn1434(m, l3, O, b+64, b+56, l2, u, a3+96072)
	a = m.M
	if a4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bd == 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if be == 0 {
		goto E
	}
	X = o + 4
	if X != 2 {
		o = X
		p = p + 16
		goto P
	}
	goto g
F:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, aa, bj)
	a = m.M
	if bk == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn1225(m, J)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto o
G:
	bo = m.Env.PyObject_GetAttr(m, h, ac)
	a = m.M
	e = bo
	goto H
p:
	aI = 0
	l = c
	j = aI
	k = aI
	goto c
I:
	bs = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	d = bs
	goto J
K:
	bw = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	f = bw
	goto L
M:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G21
	if bx == by {
		goto W
	}
	i = c
	g = 0
	am = b + 64 | 4
	an = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bz = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[7])))
	if n == 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
Z:
	w = m.Env.PyObject_Vectorcall(m, i, am, an, n)
	a = m.M
	if g == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if w == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = aD
		goto r
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = aF
	goto r
W:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto z
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	i = K
	g = L
	am = b + 64
	an = 2
	goto X
Y:
	if g == 0 {
		l = i
		j = d
		k = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		l = i
		j = d
		k = f
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		l = i
		j = d
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = i
	j = d
	k = f
	goto c
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, d, b, bK, bL, am, bM, bN, bO, r, an, ao, bP, bQ, e, ap int32
	var aq, ar, bR, bS, as, at, au, H, bT, av, bU, I, J, K, V, aw int32
	var ax, ay, az, aA, aB, bV, bW, A, s, h, t, i, bX, bY, aC, bZ int32
	var W, aD, X, aE, Y, aF, Z, aG, aH, b0, b1, b2, u, aI, aJ, aK int32
	var aL, aM, aa, c, ab, g, aN, b3, b4, aO, aP, L, aQ, b5, aR, ac int32
	var aS, aT, B, b6, b7, b8, b9, aU, aV, ca, cb, cc, N, aW, ad, aX int32
	var aY, ae, aZ, C, D, a0, a1, f, a2, a3, cd, af, j, E, ce, cf int32
	var a4, a5, a6, a7, a8, F, G, O, a9, ba, P, bb, bc, cg, ch, ag int32
	var bd, ci, be, Q, bf, bg, R, ah, bh, cj, bi, ai, bj, ck, bk, S int32
	var bl, bm, bn, bo, bp, bq, br, cl, bs, bt, cm, cn, co, k, l, aj int32
	var ak, bu, bv, n, o, p, bw, bx, by, bz, v, w, x, y, z, bA int32
	var bB, bC, bD, bE, bF, bG, bH, q, al, cp, bI, T, U int32
	_, _, _ = b9, cc, co
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bK {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		U = 0
	}
h:
	m.G0 = d + 48
	return U
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1830(m, l0)
	a = m.M
	U = T
	goto h
a:
	al = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == al {
		T = al
		goto d
	}
	bI = m.G1
	Fn2002(m)
	a = m.M
	Fn1817(m, bI+85865, q, bI+1609)
	a = m.M
	T = al
	goto d
i:
	if w == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if z == 0 {
		q = v
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		q = v
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		q = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = v
	goto a
q:
	v = bw
	w = bx
	x = by
	y = bz
	z = 0
	goto i
b:
	bw = n
	bx = o
	by = p
	bz = 0
	goto q
c:
	aj = 414
	ak = 0
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		n = aj
		o = l
		p = ak
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		n = aj
		o = l
		p = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = aj
	o = l
	p = ak
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G31
	if aN == b3 {
		goto J
	}
	b4 = m.G32
	if aN != b4 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		B = aO
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = b5
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aS <= 1073741823 {
		aY = L
		ae = ac
		aZ = aS
		goto t
	}
	C = L
	D = ac
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		F = C
		G = D
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a6 = c
		a7 = C
		a8 = D
		goto v
	}
	F = C
	G = D
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if O == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if P == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = m.G5
	if cg != ch {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		be = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = ci
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	U = be
	goto h
f:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		T = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	T = aM
	goto d
O:
	aG = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aG != 0 {
		aa = A
		c = aG
		ab = s
		g = h
		goto r
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		u = h
		goto f
	}
	b0 = m.G23
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = Fn1842(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto P
	}
	n = 414
	o = h
	p = 0
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G32
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bX != bY {
		goto Q
	}
	if aC <= t {
		u = i
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bZ+t<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD < 1073741824 {
		Y = W
		aF = aD
		goto y
	}
	Z = W
z:
	aa = t + 1
	c = Z
	ab = 0
	g = i
	goto r
g:
	if s != 0 {
		goto O
	}
	t = A
	i = h
	goto x
A:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = bW
	s = bV
	h = aB
	goto g
I:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if l2 != 0 {
		aB = az
		goto A
	}
	n = 418
	o = az
	p = aA
	goto b
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if l2 != 0 {
		aB = ax
		goto A
	}
	n = 416
	o = ax
	p = ay
	goto b
G:
	bL = m.G5
	if l2 == bL {
		goto R
	}
	am = 412
	if l2 == 0 {
		q = am
		goto a
	}
	bM = m.G1
	bN = m.G12
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+27013)
	a = m.M
	q = am
	goto a
R:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
S:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ao
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	e = m.Env.PyObject_VectorcallMethod(m, bQ, d+40, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if e == 0 {
		q = 414
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G32
	if ar == bR {
		goto T
	}
	bS = m.G31
	if ar != bS {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	t = 0
	i = e
	goto x
C:
	if 1073741823 < V {
		A = I
		s = J
		h = K
		goto g
	}
	aw = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		A = I
		s = J
		h = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = I
	s = J
	h = K
	goto g
U:
	H = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if H != 0 {
		goto W
	}
	k = e
	l = 0
	goto c
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	I = au
	J = au
	K = e
	V = at
	goto C
W:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av == 0 {
		k = e
		l = H
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	I = -1
	J = av
	K = H
	V = bU
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
	Z = Y
	goto z
Q:
	if aC <= t {
		u = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+t<<2+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		Z = X
		goto z
	}
	Y = X
	aF = aE
	goto y
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = h
	goto f
D:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bq = 414
	br = 0
	cl = Fn1963(m)
	a = m.M
	if cl != 0 {
		bw = bq
		bx = g
		by = j
		bz = br
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	bs = m.G1
	if j != 0 {
		goto X
	}
	bt = 21920
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bs + bt
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bs+45284, d+32)
	a = m.M
	v = bq
	w = g
	x = j
	y = br
	z = 0
	goto i
v:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	F = a7
	G = a8
	goto e
K:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		k = c
		l = g
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	j = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j != 0 {
		goto Z
	}
	bn = 0
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
	C = aY
	D = ae
	goto u
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		C = N
		D = ad
		goto u
	}
	aY = N
	ae = ad
	aZ = aX
	goto t
s:
	if B < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	b6 = m.G1
	b7 = m.G22
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+104371, d)
	a = m.M
	k = c
	l = g
	goto c
J:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	B = aT
	goto s
ac:
	if B < 0 {
		k = c
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	aU = m.G1
	if B == 1 {
		goto ad
	}
	aV = 21920
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU + aV
	ca = m.G22
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aU+45284, d+16)
	a = m.M
	k = c
	l = g
	goto c
ad:
	aV = 104833
	goto ae
Z:
	E = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		bn = 1
		goto D
	}
	ce = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cf = Fn1957(m, ce)
	a = m.M
	if !(0 <= cf) {
		v = 414
		w = g
		x = j
		y = E
		z = f
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		F = j
		G = E
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		F = j
		G = E
		goto e
	}
	a6 = f
	a7 = j
	a8 = E
	goto v
M:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R == 0 {
		n = 418
		o = g
		p = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		bi = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = cj
af:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bi
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		bk = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = ck
ag:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	U = R
	goto h
X:
	bt = 104833
	goto Y
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, a4, H, I, U, a5, a6, k, z, a7, a8, a9, A, V int32
	var c, W, J, s, ba, K, l, bb, X, L, B, bc, bd, be, Y, Z int32
	var aa, N, ab, bf, o, O, p, P, ac, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, t, bq, br, ad, ae, bs, bt, u, af, C, ag, ah, ai int32
	var aj, ak, al, q, am, bu, an, bv, bw, bx, by, bz, Q, v, bA, e int32
	var ao, ap, bB, aq, bC, ar, bD, bE, d, as, at, bF, au, bG, bH, bI int32
	var bJ, bK, R, S, av, aw, ax, ay, r, az, aA, D, bL, bM, n, aB int32
	var w, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, g, h, x int32
	var E, aN, aO, F, aP, aQ, G, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var bN, i, j, a0, a1, a2, y int32
	var bO int64
	_, _, _, _ = a9, be, bi, bI
	T = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	a4 = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	if l3 == T {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 28803
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 104833
	bc = m.G12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+104287, b+48)
	a = m.M
a:
	a2 = m.G1
	Fn2089(m, a2+28757, 489, a2+1200)
	a = m.M
	y = 0
c:
	m.G0 = b + 128
	return y
q:
	P = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if P != 0 {
		goto z
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 20921
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, ac+57119, b+16)
	a = m.M
r:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	am = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if am == q {
		an = q
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = bu
A:
	bv = m.G12
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.G34
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn2127(m, an, by, bw)
	a = m.M
	if bz != 0 {
		goto B
	}
	ao = 491
C:
	ap = 0
	f = ap
	g = ap
	h = q
	x = ao
d:
	Fn2228(m, s, p, O, o)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aZ = m.G1
	Fn2089(m, aZ+28757, x, aZ+1200)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = bN
	j = 0
e:
	if i == 0 {
		y = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		y = j
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		y = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = j
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
E:
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
F:
	bf = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	o = bf
	O = l
	p = N
	goto q
G:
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
l:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)+92))
	K = ba
H:
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	if l == 0 {
		goto I
	}
	bb = m.G5
	if l != bb {
		goto D
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if X != 0 {
		K = X
		goto H
	}
	L = 0
	o = L
	O = L
	p = L
	goto q
o:
	if l2 != 1 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	c = A
	goto l
p:
	a5 = m.G1
	a6 = Fn2217(m, l3, l1+l2<<2, b+104, b+100, l2, H, a5+28803)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		c = k
		goto l
	}
	if k != 0 {
		c = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 28803
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z + 104833
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+104287, b+80)
	a = m.M
	goto a
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto p
z:
	bj = m.G5
	if P == bj {
		bk = m.G1
		bl = m.G12
		bm = *(*int32)(unsafe.Add(a, uint32(bl)))
		m.Env.PyErr_SetString(m, bm, bk+61101)
		a = m.M
		goto r
	}
	bn = m.Env.PyDict_GetItemRef(m, P, c, b+104)
	a = m.M
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+87)))
	if bp&4 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	t = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if t == 0 {
		goto b
	}
	bq = m.G34
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetObject(m, br, t)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+92))
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = O
	if C == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if o == 0 {
		i = c
		j = u
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		i = c
		j = u
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		i = c
		j = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = c
	j = u
	goto e
L:
	bs = m.G34
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetObject(m, bt, c)
	a = m.M
	goto b
M:
	bB = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[10])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ar == 0 {
		goto N
	}
	bD = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	d = bD
O:
	if d != 0 {
		goto P
	}
	f = 0
	g = e
	h = q
	x = v
	goto d
B:
	Q = m.G1
	Fn2089(m, Q+28757, 491, Q+1200)
	a = m.M
	Fn2227(m, s, b+124, b+120, b+116)
	a = m.M
	v = 493
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	e = Fn2082(m, bA)
	a = m.M
	if e != 0 {
		goto M
	}
	ao = v
	goto C
N:
	bE = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	d = bE
	goto O
P:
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
	bF = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bF == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = au + 20937
		bG = m.G13
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, au+57119, b)
		a = m.M
		f = d
		g = 0
		h = q
		x = v
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G21
	if bJ == bK {
		goto Q
	}
	r = d
	az = -2147483648
	aA = b + 108
	D = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[12])))
	if n == 0 {
		aH = r
		aI = D
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
T:
	w = m.Env.PyObject_Vectorcall(m, r, aA, az, n)
	a = m.M
	Fn2065(m, D)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	aG = 0
	if w != 0 {
		goto U
	}
	aH = aG
	aI = 0
S:
	f = aH
	g = 0
	h = aI
	x = v
	goto d
Q:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
V:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
W:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	r = R
	az = 1
	aA = b + 104
	D = S
	goto R
U:
	aJ = 0
	Fn2126(m, w, aJ, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	aM = 0
	f = aG
	g = aM
	h = aM
	x = v
	goto d
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aZ, b, W, t, X, G, Y, H, Z, I, aa, a0, a1, J, ab int32
	var K, ac, L, ad, u, a2, a3, a4, a5, a6, ae, af, N, O, a7, P int32
	var Q, j, k, a8, a9, ba, bb, ag, R, e, ah, S, bc, ai, bd, aj int32
	var be, bf, f, ak, v, bg, al, bh, am, bi, bj, c, w, an, bk, bl int32
	var bm, bn, T, ao, ap, h, aq, bo, ar, bp, as, bq, br, g, at, o int32
	var U, d, bs, bt, bu, bv, au, av, aw, ax, ay, az, aA, aB, bw, bx int32
	var x, aC, aD, aE, aF, i, aG, l, n, aH, y, p, q, aI, aJ, aK int32
	var aL, z, aM, aN, A, aO, aP, B, aQ, aR, r, C, by, bz, bA, D int32
	var aS, aT, E, aU, aV, F, aW, aX, aY, s int32
	var bB, bC int64
	_, _ = a4, bA
	V = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == V {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto o
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 63562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21920
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+104287, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aY = m.G1
	Fn2089(m, aY+63539, 512, aY+1200)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 63562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21920
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+104287, b+32)
	a = m.M
	goto d
D:
	r = k + 2
	goto c
E:
	r = k + 3
	goto c
F:
	r = l2 + O
	goto c
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[15])))
	bd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto H
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, R, ai)
	a = m.M
	f = be
I:
	ak = 0
	v = 513
	if f == ak {
		goto h
	}
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto J
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	c = bi
K:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto L
	}
	if 1073741823 < w {
		goto r
	}
	an = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bk = m.G9
	if c == bk {
		goto s
	}
	bl = m.G10
	if c == bl {
		goto s
	}
	bm = m.G5
	if c != bm {
		goto M
	}
s:
	bn = m.G9
	ap = base.B2i32(c == bn)
N:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 0 {
		goto O
	}
	if 1073741823 < h {
		goto t
	}
	aq = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bo = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if as == 0 {
		goto P
	}
	bq = m.T0[as].(func(*base.Module, int32, int32) int32)(m, S, ar)
	a = m.M
	g = bq
Q:
	at = 0
	if g == at {
		l = at
		n = v
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	if o == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o == 0 {
		U = g
		goto u
	}
	d = g
b:
	bs = m.G9
	if d == bs {
		goto v
	}
	bt = m.G10
	if d == bt {
		goto v
	}
	bu = m.G5
	if d != bu {
		goto R
	}
v:
	bv = m.G9
	az = base.B2i32(d == bv)
S:
	if az != 0 {
		goto T
	}
	i = e
k:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
U:
	y = i
	p = d
	q = i
V:
	if p == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		s = q
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		s = q
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		s = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = q
	goto f
x:
	ae = 3
	af = l2 & ae
	if af == ae {
		Q = l2
		goto W
	}
	N = b + 80 + l2<<2
	O = 0
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a7 == 0 {
		goto F
	}
	P = O + 1
	if af^P != 3 {
		N = N + 4
		O = P
		goto X
	}
	Q = l2 + P
W:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + Q<<2
	k = Q
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == 0 {
		r = k
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a9 != 0 {
		goto Z
	}
	r = k + 1
	goto c
A:
	a5 = m.G1
	a6 = Fn2217(m, l3, X, b+64, b+80, l2, t, a5+63562)
	a = m.M
	if a6 < 0 {
		goto d
	}
	goto x
o:
	if l2 != 3 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto g
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	a0 = m.G1
	a1 = Fn2217(m, l3, X, b+64, b+80, l2, t, a0+63562)
	a = m.M
	if a1 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto x
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto p
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto q
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ba == 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bb == 0 {
		goto E
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto Y
	}
	goto g
H:
	bf = m.Env.PyObject_GetAttr(m, R, ai)
	a = m.M
	f = bf
	goto I
a:
	aH = m.G1
	Fn2089(m, aH+63539, n, aH+1200)
	a = m.M
	y = e
	p = l
	q = ak
	goto V
h:
	l = 0
	n = v
	goto a
J:
	bj = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	c = bj
	goto K
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = T
		n = v
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		l = T
		n = v
		goto a
	}
	ay = c
	goto y
L:
	if 1073741823 < w {
		goto h
	}
	av = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av == 0 {
		ay = f
		goto y
	}
	goto h
M:
	T = 0
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < T {
		goto ag
	}
	ap = ao
	goto N
u:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = U
	goto b
O:
	if 1073741823 < h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = c
		goto b
	}
	U = c
	goto u
P:
	br = m.Env.PyObject_GetAttr(m, S, ar)
	a = m.M
	g = br
	goto Q
R:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		az = au
		goto S
	}
	l = d
	n = 514
	goto a
T:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		l = d
		n = 515
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		i = x
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = x
	goto k
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aZ, b, W, t, X, G, Y, H, Z, I, aa, a0, a1, J, ab int32
	var K, ac, L, ad, u, a2, a3, a4, a5, a6, ae, af, N, O, a7, P int32
	var Q, j, k, a8, a9, ba, bb, ag, R, e, ah, S, bc, ai, bd, aj int32
	var be, bf, f, ak, v, bg, al, bh, am, bi, bj, c, w, an, bk, bl int32
	var bm, bn, T, ao, ap, h, aq, bo, ar, bp, as, bq, br, g, at, o int32
	var U, d, bs, bt, bu, bv, au, av, aw, ax, ay, az, aA, aB, bw, bx int32
	var x, aC, aD, aE, aF, i, aG, l, n, aH, y, p, q, aI, aJ, aK int32
	var aL, z, aM, aN, A, aO, aP, B, aQ, aR, r, C, by, bz, bA, D int32
	var aS, aT, E, aU, aV, F, aW, aX, aY, s int32
	var bB, bC int64
	_, _ = a4, bA
	V = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == V {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto o
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 32269
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21920
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+104287, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aY = m.G1
	Fn2089(m, aY+32246, 520, aY+1200)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 32269
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21920
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+104287, b+32)
	a = m.M
	goto d
D:
	r = k + 2
	goto c
E:
	r = k + 3
	goto c
F:
	r = l2 + O
	goto c
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[15])))
	bd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto H
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, R, ai)
	a = m.M
	f = be
I:
	ak = 0
	v = 521
	if f == ak {
		goto h
	}
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto J
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	c = bi
K:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto L
	}
	if 1073741823 < w {
		goto r
	}
	an = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bk = m.G9
	if c == bk {
		goto s
	}
	bl = m.G10
	if c == bl {
		goto s
	}
	bm = m.G5
	if c != bm {
		goto M
	}
s:
	bn = m.G9
	ap = base.B2i32(c == bn)
N:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 0 {
		goto O
	}
	if 1073741823 < h {
		goto t
	}
	aq = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bo = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if as == 0 {
		goto P
	}
	bq = m.T0[as].(func(*base.Module, int32, int32) int32)(m, S, ar)
	a = m.M
	g = bq
Q:
	at = 0
	if g == at {
		l = at
		n = v
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	if o == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o == 0 {
		U = g
		goto u
	}
	d = g
b:
	bs = m.G9
	if d == bs {
		goto v
	}
	bt = m.G10
	if d == bt {
		goto v
	}
	bu = m.G5
	if d != bu {
		goto R
	}
v:
	bv = m.G9
	az = base.B2i32(d == bv)
S:
	if az != 0 {
		goto T
	}
	i = e
k:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
U:
	y = i
	p = d
	q = i
V:
	if p == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		s = q
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		s = q
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		s = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = q
	goto f
x:
	ae = 3
	af = l2 & ae
	if af == ae {
		Q = l2
		goto W
	}
	N = b + 80 + l2<<2
	O = 0
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a7 == 0 {
		goto F
	}
	P = O + 1
	if af^P != 3 {
		N = N + 4
		O = P
		goto X
	}
	Q = l2 + P
W:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + Q<<2
	k = Q
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == 0 {
		r = k
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a9 != 0 {
		goto Z
	}
	r = k + 1
	goto c
A:
	a5 = m.G1
	a6 = Fn2217(m, l3, X, b+64, b+80, l2, t, a5+32269)
	a = m.M
	if a6 < 0 {
		goto d
	}
	goto x
o:
	if l2 != 3 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto g
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	a0 = m.G1
	a1 = Fn2217(m, l3, X, b+64, b+80, l2, t, a0+32269)
	a = m.M
	if a1 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto x
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto p
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto q
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ba == 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bb == 0 {
		goto E
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto Y
	}
	goto g
H:
	bf = m.Env.PyObject_GetAttr(m, R, ai)
	a = m.M
	f = bf
	goto I
a:
	aH = m.G1
	Fn2089(m, aH+32246, n, aH+1200)
	a = m.M
	y = e
	p = l
	q = ak
	goto V
h:
	l = 0
	n = v
	goto a
J:
	bj = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	c = bj
	goto K
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = T
		n = v
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		l = T
		n = v
		goto a
	}
	ay = c
	goto y
L:
	if 1073741823 < w {
		goto h
	}
	av = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av == 0 {
		ay = f
		goto y
	}
	goto h
M:
	T = 0
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < T {
		goto ag
	}
	ap = ao
	goto N
u:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = U
	goto b
O:
	if 1073741823 < h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = c
		goto b
	}
	U = c
	goto u
P:
	br = m.Env.PyObject_GetAttr(m, S, ar)
	a = m.M
	g = br
	goto Q
R:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		az = au
		goto S
	}
	l = d
	n = 522
	goto a
T:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		l = d
		n = 523
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		i = x
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = x
	goto k
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aZ, b, W, t, X, G, Y, H, Z, I, aa, a0, a1, J, ab int32
	var K, ac, L, ad, u, a2, a3, a4, a5, a6, ae, af, N, O, a7, P int32
	var Q, j, k, a8, a9, ba, bb, ag, R, e, ah, S, bc, ai, bd, aj int32
	var be, bf, f, ak, v, bg, al, bh, am, bi, bj, c, w, an, bk, bl int32
	var bm, bn, T, ao, ap, h, aq, bo, ar, bp, as, bq, br, g, at, o int32
	var U, d, bs, bt, bu, bv, au, av, aw, ax, ay, az, aA, aB, bw, bx int32
	var x, aC, aD, aE, aF, i, aG, l, n, aH, y, p, q, aI, aJ, aK int32
	var aL, z, aM, aN, A, aO, aP, B, aQ, aR, r, C, by, bz, bA, D int32
	var aS, aT, E, aU, aV, F, aW, aX, aY, s int32
	var bB, bC int64
	_, _ = a4, bA
	V = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == V {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto o
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 31129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21920
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+104287, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aY = m.G1
	Fn2089(m, aY+31106, 528, aY+1200)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 31129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21920
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+104287, b+32)
	a = m.M
	goto d
D:
	r = k + 2
	goto c
E:
	r = k + 3
	goto c
F:
	r = l2 + O
	goto c
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[15])))
	bd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto H
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, R, ai)
	a = m.M
	f = be
I:
	ak = 0
	v = 529
	if f == ak {
		goto h
	}
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto J
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	c = bi
K:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto L
	}
	if 1073741823 < w {
		goto r
	}
	an = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bk = m.G9
	if c == bk {
		goto s
	}
	bl = m.G10
	if c == bl {
		goto s
	}
	bm = m.G5
	if c != bm {
		goto M
	}
s:
	bn = m.G9
	ap = base.B2i32(c == bn)
N:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 0 {
		goto O
	}
	if 1073741823 < h {
		goto t
	}
	aq = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bo = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[23])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if as == 0 {
		goto P
	}
	bq = m.T0[as].(func(*base.Module, int32, int32) int32)(m, S, ar)
	a = m.M
	g = bq
Q:
	at = 0
	if g == at {
		l = at
		n = v
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	if o == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o == 0 {
		U = g
		goto u
	}
	d = g
b:
	bs = m.G9
	if d == bs {
		goto v
	}
	bt = m.G10
	if d == bt {
		goto v
	}
	bu = m.G5
	if d != bu {
		goto R
	}
v:
	bv = m.G9
	az = base.B2i32(d == bv)
S:
	if az != 0 {
		goto T
	}
	i = e
k:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
U:
	y = i
	p = d
	q = i
V:
	if p == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		s = q
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		s = q
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		s = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = q
	goto f
x:
	ae = 3
	af = l2 & ae
	if af == ae {
		Q = l2
		goto W
	}
	N = b + 80 + l2<<2
	O = 0
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a7 == 0 {
		goto F
	}
	P = O + 1
	if af^P != 3 {
		N = N + 4
		O = P
		goto X
	}
	Q = l2 + P
W:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + Q<<2
	k = Q
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == 0 {
		r = k
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a9 != 0 {
		goto Z
	}
	r = k + 1
	goto c
A:
	a5 = m.G1
	a6 = Fn2217(m, l3, X, b+64, b+80, l2, t, a5+31129)
	a = m.M
	if a6 < 0 {
		goto d
	}
	goto x
o:
	if l2 != 3 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto g
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	a0 = m.G1
	a1 = Fn2217(m, l3, X, b+64, b+80, l2, t, a0+31129)
	a = m.M
	if a1 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto x
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto p
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto q
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ba == 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bb == 0 {
		goto E
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto Y
	}
	goto g
H:
	bf = m.Env.PyObject_GetAttr(m, R, ai)
	a = m.M
	f = bf
	goto I
a:
	aH = m.G1
	Fn2089(m, aH+31106, n, aH+1200)
	a = m.M
	y = e
	p = l
	q = ak
	goto V
h:
	l = 0
	n = v
	goto a
J:
	bj = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	c = bj
	goto K
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = T
		n = v
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		l = T
		n = v
		goto a
	}
	ay = c
	goto y
L:
	if 1073741823 < w {
		goto h
	}
	av = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av == 0 {
		ay = f
		goto y
	}
	goto h
M:
	T = 0
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < T {
		goto ag
	}
	ap = ao
	goto N
u:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = U
	goto b
O:
	if 1073741823 < h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = c
		goto b
	}
	U = c
	goto u
P:
	br = m.Env.PyObject_GetAttr(m, S, ar)
	a = m.M
	g = br
	goto Q
R:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		az = au
		goto S
	}
	l = d
	n = 530
	goto a
T:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		l = d
		n = 531
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		i = x
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = x
	goto k
}
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a7, b, a8, H, I, S, a9, ba, h, v, bb, bc, bd, w, T int32
	var i, U, x, be, J, bf, n, V, y, bg, bh, bi, W, X, Y, bj int32
	var bk, bl, Z, aa, e, bm, ab, bn, bo, bp, bq, br, K, L, ac, ad int32
	var ae, af, k, o, ag, ah, bs, d, ai, aj, ak, al, am, bt, bu, bv int32
	var bw, an, ao, ap, aq, ar, as, bx, N, by, p, at, au, bz, bA, bB int32
	var av, aw, ax, ay, f, bC, az, bD, aA, bE, bF, g, z, aB, aC, aD int32
	var bG, bH, bI, bJ, bK, A, q, aE, aF, aG, aH, bL, bM, aI, O, bN int32
	var aJ, aK, j, r, aL, s, aM, t, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, P, B, Q, a0, a1, C, D, a2, a3, E, F int32
	var c, a4, l, G, a5, a6, u int32
	var bO int64
	_, _, _, _ = bd, bi, bp, bI
	R = 0
	a7 = m.G0
	b = a7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	a8 = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	if l3 == R {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 28095
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104833
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+104287, b+32)
	a = m.M
b:
	aa = m.G1
	Fn2089(m, aa+28051, 560, aa+1200)
	a = m.M
	u = 0
c:
	m.G0 = b + 112
	return u
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == 0 {
		u = l
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		u = l
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		u = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = l
	goto c
a:
	a4 = m.G1
	Fn2089(m, a4+28051, c, a4+1200)
	a = m.M
	l = 0
	goto d
e:
	bm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bm != 0 {
		goto A
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 73241
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ab+57119, b)
	a = m.M
	P = 561
	B = e
	Q = 0
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if Q == 0 {
		c = P
		goto a
	}
	C = P
	D = Q
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		c = C
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		c = C
		goto a
	}
	E = C
	F = D
f:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = E
	goto a
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto n
	}
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, Y, bk)
	a = m.M
	if bl != 0 {
		goto E
	}
	c = 561
	goto a
F:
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
g:
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	be = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	J = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if n == 0 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		e = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	e = n
	goto e
k:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	i = w
	goto g
l:
	a9 = m.G1
	ba = Fn2217(m, l3, l1+l2<<2, b+96, b+92, l2, H, a9+28095)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba < 0 {
		goto F
	}
	if l2 != 0 {
		i = h
		goto g
	}
	if h != 0 {
		i = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 28095
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 104833
	bb = m.G12
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+104287, b+64)
	a = m.M
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	goto l
n:
	Z = Fn2092(m, J)
	a = m.M
	if Z != 0 {
		e = Z
		goto e
	}
	c = 561
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	C = 563
	D = g
	goto C
A:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G21
	if bq == br {
		goto I
	}
	k = 0
	o = e
	ag = b + 100
	ah = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	bs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	d = Fn2085(m, o, ag, ah)
	a = m.M
	if k == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	am = 561
	if d == 0 {
		c = am
		goto a
	}
	bt = m.G9
	if d == bt {
		goto q
	}
	bu = m.G10
	if d == bu {
		goto q
	}
	bv = m.G5
	if d != bv {
		goto K
	}
q:
	bw = m.G9
	ao = base.B2i32(d == bw)
L:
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
	if ao == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	l = i
	goto d
I:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	k = L
	o = K
	ag = b + 96
	ah = 3
	goto J
i:
	bC = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[27])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aA == 0 {
		goto P
	}
	bE = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	g = bE
Q:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto R
	}
	if 1073741823 < z {
		goto t
	}
	aB = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aC != 0 {
		goto S
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD + 73241
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, aD+57119, b+16)
	a = m.M
	goto o
T:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		c = am
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 561
	if ax == 0 {
		E = ay
		F = d
		goto f
	}
	c = ay
	goto a
K:
	an = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if an < 0 {
		goto T
	}
	ao = an
	goto L
M:
	as = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[25])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	by = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bx, N, by)
	a = m.M
	if p == 0 {
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		f = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
	f = p
	goto i
U:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, au, bA)
	a = m.M
	if bB != 0 {
		goto V
	}
	c = 563
	goto a
u:
	av = Fn2092(m, N)
	a = m.M
	if av != 0 {
		f = av
		goto i
	}
	c = 563
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
P:
	bF = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	g = bF
	goto Q
W:
	P = 563
	B = q
	Q = A
	goto B
R:
	if z <= 1073741823 {
		goto X
	}
	c = 563
	goto a
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = m.G21
	if bJ != bK {
		goto Y
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aF + 1
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	bL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	bM = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[28])))
	if aI == 0 {
		goto W
	}
	aK = 1
	j = aI
	r = q
	aL = b + 96
	s = A
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
ac:
	t = m.Env.PyObject_Vectorcall(m, s, aL, aK, j)
	a = m.M
	if r == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aT = 563
	if t == 0 {
		c = aT
		goto a
	}
	aU = 0
	Fn2126(m, t, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		c = aT
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	aX = 563
	if aW == 0 {
		E = aX
		F = t
		goto f
	}
	c = aX
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	bN = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[28])))
	if aJ == O {
		goto o
	}
	aK = -2147483648
	j = aJ
	r = O
	aL = b + 100
	s = g
	goto ab
X:
	aY = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	aZ = 563
	if aY == 0 {
		E = aZ
		F = f
		goto f
	}
	c = aZ
	goto a
}
func Fn2529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bD, b, bE, p, ad, d, c, ae, bF, bG, bH, af, ag, ah, bI, bJ int32
	var L, ai, bK, aj, N, ak, bL, al, G, am, an, H, ao, ap, bM, k int32
	var aq, bN, I, bO, bP, q, s, bQ, bR, ar, as, r, at, bS, bT, x int32
	var au, av, bU, bV, e, aw, ax, ay, az, aA, aB, O, aC, bW, bX, bY int32
	var P, aD, bZ, b0, aE, aF, b1, aG, aH, aI, b2, b3, b4, b5, b6, b7 int32
	var b8, aJ, t, u, aK, aL, aM, y, z, A, B, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, b9, C, Q, ca, f, cb, g, cc, cd int32
	var ce, cf, aZ, cg, a0, R, a1, S, T, a2, a3, U, a4, ch, D, a5 int32
	var V, W, a6, ci, a7, X, v, cj, ck, cl, J, Y, a8, Z, a9, cm int32
	var ba, aa, bb, cn, bc, E, ab, co, ac, cp, h, bd, be, cq, bf, i int32
	var bg, j, bh, bi, bj, bk, F, bl, bm, bn, bo, l, n, o, bp, bq int32
	var br, bs, bt, bu, bv, cr, cs, w, bw, bx, ct, cu, by, bz, bA, bB int32
	var K, bC int32
	_, _ = bH, b5
	bD = m.G0
	b = bD - 64
	m.G0 = b
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bE != 0 {
		bC = 0
		goto G
	}
	if l2 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = 0
	d = m.Env.PyList_New(m, ad)
	a = m.M
	if d == ad {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c != 0 {
		goto H
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 97487
	bF = m.G38
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, ae+7505, b+16)
	a = m.M
	af = 0
	t = af
	u = af
c:
	aK = t
	aL = u
	aM = 0
I:
	y = aK
	z = aL
	A = 0
	B = aM
J:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if c == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	if y == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	if A == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto K
	}
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if Q != 0 {
		goto L
	}
	f = 0
M:
	cb = m.G23
	g = *(*int32)(unsafe.Add(a, uint32(cb)))
	if f == g {
		h = Q
		goto N
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if -1 < cd {
		goto l
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ce&64 == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if -1 < aZ {
		goto t
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cg&64 == 0 {
		goto t
	}
	a0 = 1
	if f == g {
		D = a0
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if R == 0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if 1 <= a1 {
		goto P
	}
	a5 = 0
Q:
	ac = a5
u:
	if ac == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)+88))
	h = cp
N:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = bd
	if h != 0 {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	l = bd
	n = cq
	o = bf
e:
	if n == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv + 39615
	cr = m.G6
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	w = m.Env.PyObject_CallFunction(m, cs, bv+21920, b)
	a = m.M
	if w != 0 {
		goto S
	}
	if h == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx == 0 {
		bA = h
		goto v
	}
a:
	bB = m.G1
	Fn2442(m, bB+26603, 74, bB+2094)
	a = m.M
K:
	K = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2451(m, l0)
	a = m.M
	bC = K
G:
	m.G0 = b + 64
	return bC
H:
	ag = m.Env.PyDict_Size(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
T:
	bI = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag != bI {
		goto w
	}
U:
	bJ = m.Env.PyDict_Next(m, c, b+56, b+44, b+60)
	a = m.M
	if bJ == 0 {
		goto V
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		aj = L
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj = bK
W:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		al = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	al = bL
X:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	if G == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = al
	if H == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	bM = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[29])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
Y:
	bN = m.G1
	I = 0
	bO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[30])))
	q = m.Env.PyNumber_Add(m, bO, bP)
	a = m.M
	if q == I {
		t = I
		u = k
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = m.G27
	if bQ != bR {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		r = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
	r = s
x:
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	bT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	x = m.Env.PyUnicode_Replace(m, r, bS, bT, int32(-1))
	a = m.M
	if x == 0 {
		y = I
		z = k
		A = r
		B = q
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	e = m.Env.PyObject_VectorcallMethod(m, bV, b+44, int32(-2147483645), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto B
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	O = 0
	if e != 0 {
		goto aa
	}
	t = 0
	u = O
	goto c
w:
	b6 = m.G1
	b7 = m.G6
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+39568)
	a = m.M
	aJ = 0
	t = aJ
	u = aJ
	goto c
ab:
	aI = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b2
	b3 = m.G12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+21685, b+32)
	a = m.M
	t = e
	u = O
	goto c
V:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		K = d
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		K = d
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = d
	goto p
Z:
	as = m.Env.PyObject_Str(m, s)
	a = m.M
	if as == 0 {
		aK = I
		aL = k
		aM = q
		goto I
	}
	r = as
	goto x
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G27
	if aC == bW {
		goto ac
	}
	bX = m.G5
	if e != bX {
		goto ab
	}
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY <= P {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bZ+P<<2))) = e
af:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	b1 = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag == b1 {
		goto U
	}
	goto w
ad:
	b0 = m.Env.PyList_Append(m, d, e)
	a = m.M
	if b0 != 0 {
		t = e
		u = O
		goto c
	}
	goto af
L:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f = ca
	goto M
l:
	co = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	ac = co
	goto u
t:
	if aZ&67108864 == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= V {
		goto ag
	}
	ab = 0
D:
	ac = ab
	goto u
d:
	a5 = D
	goto Q
O:
	U = f
ah:
	if U == 0 {
		goto ai
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+128))
	if a4 != g {
		U = a4
		goto ah
	}
	D = a0
	goto d
P:
	S = R + 16
	T = a1 + -1
aj:
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = base.B2i32(a2 == g)
	if a2 == g {
		D = a3
		goto d
	}
	if T != 0 {
		S = S + 4
		T = T + -1
		goto aj
	}
	D = a3
	goto d
ai:
	ch = m.G18
	D = base.B2i32(g == ch)
	goto d
ag:
	W = g + 16
	a6 = V
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if f == ci {
		goto al
	}
	a7 = a6 + -1
	if a7 != 0 {
		W = W + 4
		a6 = a7
		goto ak
	}
	X = 0
am:
	v = *(*int32)(unsafe.Add(a, uint32(g+16+X<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+84))
	if -1 < ck {
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if cl&64 == 0 {
		goto f
	}
	J = 1
	if f == v {
		E = J
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if Y == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a8 < 1 {
		goto f
	}
	Z = Y + 16
	a9 = a8
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cm == v {
		E = J
		goto g
	}
	ba = a9 + -1
	if ba == 0 {
		goto f
	}
	Z = Z + 4
	a9 = ba
	goto ao
al:
	ab = 1
	goto D
g:
	ab = E
	goto D
ap:
	E = 0
	goto g
f:
	bc = X + 1
	if bc != V {
		X = bc
		goto am
	}
	goto ap
an:
	aa = f
aq:
	if aa == 0 {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if bb != v {
		aa = bb
		goto aq
	}
	E = J
	goto g
ar:
	cn = m.G18
	if v == cn {
		E = J
		goto g
	}
	goto f
R:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + 1
as:
	j = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if j == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bh + 1
E:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
at:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bj + 1
au:
	bk = *(*int32)(unsafe.Add(a, uint32(C)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = h
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if j == 0 {
		l = 0
		n = F
		o = i
		goto e
	}
av:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		l = j
		n = F
		o = i
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		l = j
		n = F
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = j
	n = F
	o = i
	goto e
F:
	if j != 0 {
		goto av
	}
	l = 0
	n = F
	o = i
	goto e
v:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto a
S:
	m.Env.PyException_SetCause(m, w, h)
	a = m.M
	ct = m.G6
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.Env.PyErr_SetObject(m, cu, w)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto a
	}
	bA = w
	goto v
}
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, n, bc, B, o, bd, be, i, bf, S, bg, T, C, U, bh int32
	var V, bi, W, D, X, bj, Y, bk, Z, E, aa, bl, ab, bm, ac, F int32
	var ad, bn, ae, bo, af, G, ag, bp, ah, bq, ai, br, c, bs, aj, bt int32
	var ak, bu, al, bv, am, bw, an, bx, g, p, by, bz, bA, ao, ap, q int32
	var aq, ar, r, as, at, s, au, av, t, aw, ax, u, ay, az, aA, H int32
	var I, J, K, L, N, aB, bB, O, bC, j, aC, aD, bD, bE, bF, aE int32
	var e, bG, bH, P, Q, aF, aG, aH, aI, d, f, aJ, aK, aL, bI, h int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, k, v, aZ int32
	var a0, w, a1, a2, x, a3, a4, y, a5, a6, z, a7, a8, A, a9, ba int32
	var l int32
	var R, bJ, bK, bL int64
	_ = bA
	bb = m.G0
	b = bb - 96
	m.G0 = b
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	n = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bJ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B <= -1 {
		goto a
	}
	if B == 0 {
		goto p
	}
	if l2 != 0 {
		goto q
	}
	o = 0
	bd = m.G1
	be = Fn2754(m, l3, l1+l2<<2, b+64, o, b+32, o, B, bd+70692, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if be < o {
		goto x
	}
	if i != 0 {
		C = i
		goto y
	}
	bf = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < S {
		goto z
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = S + 1
z:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	C = T
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if U != 0 {
		D = U
		goto A
	}
	bh = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < V {
		goto B
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = V + 1
B:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	D = W
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if X != 0 {
		E = X
		goto C
	}
	bj = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Y {
		goto D
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y + 1
D:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	E = Z
C:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aa != 0 {
		F = aa
		goto E
	}
	bl = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ab {
		goto F
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = ab + 1
F:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	F = ac
E:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ad != 0 {
		G = ad
		goto G
	}
	bn = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ae {
		goto H
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ae + 1
H:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	G = af
G:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag != 0 {
		H = C
		I = ag
		J = D
		K = E
		L = F
		N = G
		goto r
	}
	bp = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ah {
		goto I
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ah + 1
I:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	H = C
	I = ai
	J = D
	K = E
	L = F
	N = G
r:
	aB = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[38])))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[39])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if j == 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		e = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
	e = j
s:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G21
	if bG == bH {
		goto K
	}
	d = 0
	f = e
	aJ = b + 64 | 4
	aK = -2147483648
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	aL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	h = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[41])))
	if h == 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
N:
	aN = m.Env.PyObject_Vectorcall(m, f, aJ, aK, h)
	a = m.M
	if d == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aN == 0 {
		goto b
	}
	k = aN
O:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		l = k
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		l = k
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = k
c:
	m.G0 = b + 96
	return l
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aA = m.G1
	Fn2648(m, aA+70666, 1039, aA+2613)
	a = m.M
	l = 0
	goto c
x:
	if i == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 70692
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, p+104287, b)
	a = m.M
	goto a
p:
	if l2 != 0 {
		goto q
	}
	br = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(br)))
	if c < 1073741824 {
		goto P
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
Q:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
R:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
S:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
T:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
v:
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	H = g
	I = g
	J = g
	K = g
	L = g
	N = g
	goto r
U:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	if c == 1073741819 {
		goto v
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = c + 6
	goto v
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	if c < 1073741820 {
		goto U
	}
	goto T
W:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	if c != 1073741821 {
		goto V
	}
	goto S
X:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	if c < 1073741822 {
		goto W
	}
	goto R
P:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	if c != 1073741823 {
		goto X
	}
	goto Q
b:
	aY = m.G1
	Fn2648(m, aY+70666, 1067, aY+2613)
	a = m.M
	k = 0
	goto O
J:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto Y
	}
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aD, bE)
	a = m.M
	if bF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aE = Fn2664(m, O)
	a = m.M
	if aE == 0 {
		goto b
	}
	e = aE
	goto s
K:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	d = Q
	f = P
	aJ = b + 64
	aK = 1
	goto L
M:
	if d == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
}
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, B, bf, C, D, V, E, W, F, X, G, Y, H, bg, bh int32
	var Z, bi, aa, bj, ab, I, ac, bk, ad, bl, ae, J, af, bm, ag, bn int32
	var ah, K, bo, l, bp, bq, br, n, ai, aj, g, o, ak, al, p, am int32
	var an, ao, q, ap, L, N, O, P, aq, bs, ar, bt, as, Q, bu, at int32
	var bv, au, R, bw, av, bx, aw, r, s, t, ax, by, bz, S, bA, i int32
	var ay, h, bB, az, aA, aB, bC, bD, bE, u, aC, aD, v, aE, aF, w int32
	var aG, aH, aI, aJ, bF, bG, bH, aK, d, bI, bJ, T, U, aL, aM, aN int32
	var aO, e, c, aP, aQ, aR, bK, f, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, j, x, a5, a6, y, a7, a8, z, a9, ba, A int32
	var bb, bc, k int32
	var bd, bL, bM int64
	_, _, _ = br, bB, bE
	be = m.G0
	b = be - 112
	m.G0 = b
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	B = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 72746
	bB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	az = h + 5130
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto E
	}
	aA = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto G
	}
	aB = h + 21920
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	bC = m.G12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, h+104287, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aI = m.G1
	Fn2648(m, aI+72720, 4724, aI+2613)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		k = j
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		k = j
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = j
	goto c
a:
	a4 = m.G1
	Fn2648(m, a4+72720, 4753, a4+2613)
	a = m.M
	j = 0
	goto t
l:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G21
	if bI == bJ {
		goto I
	}
	e = d
	c = 0
	aP = b + 80 | 4
	aQ = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	aR = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	f = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[46])))
	if f == 0 {
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
L:
	aT = m.Env.PyObject_Vectorcall(m, e, aP, aQ, f)
	a = m.M
	if c == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aT == 0 {
		goto a
	}
	j = aT
	goto t
M:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto N
	}
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aJ, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aK = Fn2664(m, S)
	a = m.M
	if aK == 0 {
		goto a
	}
	d = aK
	goto l
d:
	ax = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[38])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	bA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bz, S, bA)
	a = m.M
	if i == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
	d = i
	goto l
o:
	g = 0
	switch l2 + -1 {
	case 0:
		L = g
		N = g
		O = g
		goto w
	case 1:
		an = g
		ao = g
		goto x
	case 2:
		al = g
		goto y
	case 3:
		goto O
	default:
		goto B
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
p:
	H = 0
	bg = m.G1
	bh = Fn2754(m, l3, l1+l2<<2, b+80, H, b+64, l2, C, bg+72746, H)
	a = m.M
	if bh < H {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z != 0 {
		I = Z
		goto P
	}
	bi = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < aa {
		goto Q
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa + 1
Q:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	I = ab
P:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		J = ac
		goto R
	}
	bk = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ad {
		goto S
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	J = ae
R:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af != 0 {
		K = af
		goto T
	}
	bm = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ag {
		goto U
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ag + 1
U:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	K = ah
T:
	if l2 != 0 {
		r = J
		s = I
		t = K
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo != 0 {
		r = J
		s = I
		t = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 72746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	bp = m.G12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, l+104287, b+32)
	a = m.M
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	goto r
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto s
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if N != 0 {
		Q = N
		goto aa
	}
	bs = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ar {
		goto ab
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar + 1
ab:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	Q = as
aa:
	if L != 0 {
		R = L
		goto ac
	}
	bu = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < at {
		goto ad
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = at + 1
ad:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	R = au
ac:
	if O != 0 {
		r = R
		s = Q
		t = O
		goto d
	}
	bw = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < av {
		goto ae
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	r = R
	s = Q
	t = aw
	goto d
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	L = ao
	N = q
	O = an
	goto w
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	an = al
	ao = p
	goto x
O:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	al = o
	goto y
C:
	az = h + 5883
	goto D
E:
	aA = 1
	goto F
G:
	aB = h + 104833
	goto H
I:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aL + 1
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	e = T
	c = U
	aP = b + 80
	aQ = 1
	goto J
K:
	if c == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aW, b, T, q, U, D, V, E, W, F, X, aX, aY, G, Y int32
	var H, Z, I, aa, r, aZ, a0, a1, a2, a3, ab, ac, J, K, a4, L int32
	var N, h, i, a5, a6, a7, a8, ad, d, ae, j, k, a9, ba, l, n int32
	var af, ag, O, P, ah, ai, s, e, g, t, aj, c, ak, al, am, an int32
	var bb, u, ao, bc, bd, v, ap, aq, ar, as, be, bf, w, at, au, av int32
	var aw, ax, ay, az, bg, bh, x, aA, aB, aC, aD, aE, aF, aG, Q, aH int32
	var bi, y, R, aI, f, aJ, aK, aL, aM, aN, aO, o, z, bj, bk, bl int32
	var A, aP, aQ, B, aR, aS, C, aT, aU, aV, p int32
	var bm, bn int64
	_, _ = a1, bl
	S = 0
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == S {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 49977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+104287, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aV = m.G1
	Fn3081(m, aV+49944, 286, aV+843)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 49977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21920
	bj = m.G12
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, z+104287, b+32)
	a = m.M
	goto c
B:
	o = i + 2
	goto a
C:
	o = i + 3
	goto a
D:
	o = l2 + K
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
E:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G21
	if a9 == ba {
		goto F
	}
	s = b + 68
	e = 0
	g = d
	t = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = 0
	c = Fn3071(m, g, s, t, aj)
	a = m.M
	if e == aj {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if c == 0 {
		goto G
	}
	bb = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != bb {
		goto H
	}
	if 1073741823 < u {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483647), ao)
	a = m.M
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
	if v != 0 {
		goto J
	}
	Q = 302
r:
	aH = m.G1
	Fn3081(m, aH+49944, Q, aH+843)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 0
	R = bi
K:
	if 1073741823 < R {
		f = y
		goto g
	}
	aI = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		f = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = y
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if k == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if j == 0 {
		p = f
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		p = f
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = f
	goto e
t:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto L
	}
	J = b + 80 + l2<<2
	K = 0
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a4 == 0 {
		goto D
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto M
	}
	N = l2 + L
L:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + N<<2
	i = N
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 == 0 {
		o = i
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a6 != 0 {
		goto O
	}
	o = i + 1
	goto a
y:
	a2 = m.G1
	a3 = Fn3189(m, l3, U, b+64, b+80, l2, q, a2+49977)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto t
m:
	if l2 != 3 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto f
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	aX = m.G1
	aY = Fn3189(m, l3, U, b+64, b+80, l2, q, aX+49977)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto n
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto o
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a8 == 0 {
		goto C
	}
	ad = i + 4
	if ad != 3 {
		h = h + 16
		i = ad
		goto N
	}
	goto f
F:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
V:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
W:
	O = 2
	P = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		s = P
		e = n
		g = l
		t = O
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		s = P
		e = n
		g = l
		t = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = P
	e = n
	g = l
	t = O
	goto j
X:
	aG = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	y = c
	R = aG
	goto K
G:
	aF = m.G1
	Fn3081(m, aF+49944, 300, aF+843)
	a = m.M
	f = 0
	goto g
b:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
Y:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if x != 0 {
		goto Z
	}
	Q = 305
	goto r
v:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto b
H:
	if 1073741823 < u {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if w != 0 {
		goto ab
	}
	Q = 304
	goto r
J:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as == 0 {
		ax = v
		goto v
	}
	goto b
ab:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto b
	}
	ax = w
	goto v
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto X
	}
	f = c
	goto g
}
func Fn3807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bm = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 51886
	a3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	ac = i + 5130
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
	ae = i + 21920
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+104287, b)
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
	Fn3622(m, ah+51872, 605, ah+2194)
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
	Fn3622(m, aL+51872, 623, aL+2194)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[57])))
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
	bc = m.G29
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
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ai, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn3625(m, J)
	a = m.M
	if aj == 0 {
		goto a
	}
	c = aj
	goto j
f:
	aa = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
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
	aU = Fn3708(m, l3, l1+l2<<2, b+56, b+72, l2, D, aT+51886, S)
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
	s = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 51886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+104287, b+32)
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
	w = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[54])))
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
	ac = i + 5883
	goto B
C:
	ad = 1
	goto D
E:
	ae = i + 104833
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[54])))
	bf = m.G28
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
	bl = m.G21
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
	e = Fn3608(m, p, au, av)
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
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bO, g, bP, F, ak, r, s, al, bQ, bR, bS, am, bT, bU, an, ao int32
	var ap, G, aq, bV, ar, b, H, O, j, bW, bX, as, bY, P, at, Q int32
	var au, av, R, S, aw, ax, bZ, b0, b1, ay, az, I, aA, J, aB, aC int32
	var aD, b2, T, b3, y, aE, aF, b4, b5, b6, aG, h, aH, b7, U, b8 int32
	var z, aI, aJ, b9, ca, cb, aK, t, cc, cd, V, W, aL, aM, aN, aO int32
	var A, aP, u, aQ, ce, v, aR, aS, aT, aU, aV, aW, aX, cf, aY, aZ int32
	var K, a0, a1, k, l, n, a2, a3, a4, a5, a6, a7, a8, a9, cg, B int32
	var X, ch, c, ci, d, cj, ck, cl, cm, ba, cn, bb, Y, bc, Z, aa int32
	var bd, be, ab, bf, co, C, bg, ac, ad, bh, cp, bi, ae, w, cq, cr int32
	var cs, L, af, bj, ag, bk, ct, bl, ah, bm, cu, bn, D, ai, cv, aj int32
	var cw, e, bo, bp, cx, bq, f, br, i, bs, bt, bu, bv, E, bw, bx int32
	var by, bz, o, p, q, bA, bB, bC, bD, bE, bF, bG, cy, cz, x, bH int32
	var bI, cA, cB, bJ, bK, bL, bM, N, bN int32
	_ = bS
	bO = m.G0
	g = bO - 32
	m.G0 = g
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bP != 0 {
		bN = 0
		goto J
	}
	if l2 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = 0
	r = m.Env.PySet_New(m, ak)
	a = m.M
	if r == ak {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if s != 0 {
		goto K
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al + 97487
	bQ = m.G38
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, al+7505, g+16)
	a = m.M
	K = 0
i:
	a0 = K
	a1 = 0
L:
	k = 0
	l = a0
	n = a1
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if k == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == 0 {
		goto M
	}
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if X != 0 {
		goto N
	}
	c = 0
O:
	ci = m.G23
	d = *(*int32)(unsafe.Add(a, uint32(ci)))
	if c == d {
		e = X
		goto P
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+84))
	if -1 < ck {
		goto l
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cl&64 == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cm)+84))
	if -1 < ba {
		goto u
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cn&64 == 0 {
		goto u
	}
	bb = 1
	if c == d {
		C = bb
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if Y == 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if 1 <= bc {
		goto R
	}
	bg = 0
S:
	aj = bg
v:
	if aj == 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)+88))
	e = cw
P:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = bo
	if e != 0 {
		goto T
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	o = cx
	p = bq
	q = bo
e:
	if o == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 39615
	cy = m.G6
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	x = m.Env.PyObject_CallFunction(m, cz, bG+21920, g)
	a = m.M
	if x != 0 {
		goto U
	}
	if e == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI == 0 {
		bL = e
		goto w
	}
a:
	bM = m.G1
	Fn4645(m, bM+26603, 72, bM+2242)
	a = m.M
M:
	N = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4656(m, l0)
	a = m.M
	bN = N
J:
	m.G0 = g + 32
	return bN
K:
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = m.G32
	if am == bT {
		goto V
	}
	bU = m.G31
	if am != bU {
		goto W
	}
V:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an <= 1073741823 {
		goto X
	}
	b = s
	H = 0
	O = 0
x:
	j = O
q:
	if H != 0 {
		goto Y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = m.G32
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bW != bX {
		goto Z
	}
	if as <= j {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bY+j<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if at < 1073741824 {
		av = at
		R = P
		goto y
	}
	S = P
z:
	I = j + 1
	aA = S
aa:
	J = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aA
	if J == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	aD = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[58])))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[59])))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b2, T, b3)
	a = m.M
	if y == 0 {
		goto ab
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		h = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
	h = y
A:
	aH = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[58])))
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[60])))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, U, b8)
	a = m.M
	if z == 0 {
		goto ac
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		t = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aI + 1
	t = z
B:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = m.G21
	if cc == cd {
		goto ad
	}
	A = h
	aP = -2147483646
	u = 0
	aQ = g + 24
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	ce = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ce
	v = Fn4644(m, A, aQ, aP)
	a = m.M
	if u == 0 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aX = 0
	if v != 0 {
		goto af
	}
	k = aX
	l = b
	n = 0
	goto c
W:
	ap = 0
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if G != 0 {
		goto ag
	}
	a0 = 0
	a1 = ap
	goto L
X:
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	ao = 0
	b = s
	H = ao
	O = ao
	goto x
ag:
	aq = 0
	bV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	if ar == aq {
		k = aq
		l = G
		n = ap
		goto c
	}
	b = G
	H = ar
	O = -1
	goto x
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		N = r
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		N = r
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	N = r
	goto p
Y:
	aw = m.T0[H].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aw != 0 {
		I = j
		aA = aw
		goto aa
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto h
	}
	bZ = m.G23
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn4667(m, ax, b0)
	a = m.M
	if b1 == 0 {
		K = b
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
	S = R
	goto z
Z:
	if as <= j {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		S = Q
		goto z
	}
	av = au
	R = Q
	goto y
ab:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ah
	}
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aF, b5)
	a = m.M
	if b6 == 0 {
		K = b
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aG = Fn4648(m, T)
	a = m.M
	if aG == 0 {
		K = b
		goto i
	}
	h = aG
	goto A
ac:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto E
	}
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aJ, ca)
	a = m.M
	if cb != 0 {
		goto ai
	}
	k = h
	l = b
	n = 0
	goto c
E:
	aK = Fn4648(m, U)
	a = m.M
	if aK != 0 {
		t = aK
		goto B
	}
	k = h
	l = b
	n = 0
	goto c
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ad:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	A = V
	aP = 3
	u = W
	aQ = g + 20
	goto ae
af:
	cf = m.Env.PySet_Add(m, r, v)
	a = m.M
	if cf != 0 {
		k = aX
		l = b
		n = v
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		j = I
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		j = I
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = I
	goto q
N:
	ch = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c = ch
	goto O
l:
	cv = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	aj = cv
	goto v
u:
	if ba&67108864 == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ac {
		goto al
	}
	ai = 0
G:
	aj = ai
	goto v
d:
	bg = C
	goto S
Q:
	ab = c
am:
	if ab == 0 {
		goto an
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	if bf != d {
		ab = bf
		goto am
	}
	C = bb
	goto d
R:
	Z = Y + 16
	aa = bc + -1
ao:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	be = base.B2i32(bd == d)
	if bd == d {
		C = be
		goto d
	}
	if aa != 0 {
		Z = Z + 4
		aa = aa + -1
		goto ao
	}
	C = be
	goto d
an:
	co = m.G18
	C = base.B2i32(d == co)
	goto d
al:
	ad = d + 16
	bh = ac
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c == cp {
		goto aq
	}
	bi = bh + -1
	if bi != 0 {
		ad = ad + 4
		bh = bi
		goto ap
	}
	ae = 0
ar:
	w = *(*int32)(unsafe.Add(a, uint32(d+16+ae<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	if -1 < cr {
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if cs&64 == 0 {
		goto f
	}
	L = 1
	if c == w {
		D = L
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if af == 0 {
		goto as
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if bj < 1 {
		goto f
	}
	ag = af + 16
	bk = bj
at:
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ct == w {
		D = L
		goto g
	}
	bl = bk + -1
	if bl == 0 {
		goto f
	}
	ag = ag + 4
	bk = bl
	goto at
aq:
	ai = 1
	goto G
g:
	ai = D
	goto G
au:
	D = 0
	goto g
f:
	bn = ae + 1
	if bn != ac {
		ae = bn
		goto ar
	}
	goto au
as:
	ah = c
av:
	if ah == 0 {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if bm != w {
		ah = bm
		goto av
	}
	D = L
	goto g
aw:
	cu = m.G18
	if w == cu {
		D = L
		goto g
	}
	goto f
T:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = br + 1
ax:
	i = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if i == 0 {
		goto H
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
H:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bt + 1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + 1
az:
	bv = *(*int32)(unsafe.Add(a, uint32(B)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = e
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if i == 0 {
		o = E
		p = 0
		q = f
		goto e
	}
aA:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		o = E
		p = i
		q = f
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		o = E
		p = i
		q = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = E
	p = i
	q = f
	goto e
I:
	if i != 0 {
		goto aA
	}
	o = E
	p = 0
	q = f
	goto e
w:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto a
U:
	m.Env.PyException_SetCause(m, x, e)
	a = m.M
	cA = m.G6
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetObject(m, cB, x)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto a
	}
	bL = x
	goto w
}
func Fn6076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, be, b, bf, Q, R, ae, S, bg, bh, o, z, bi, bj, bk, A int32
	var af, h, bl, ag, bm, ah, bn, B, bo, bp, bq, ai, aj, br, i, ak int32
	var bs, al, bt, am, bu, bv, d, an, ao, ap, aq, c, ar, bw, bx, as int32
	var at, C, by, au, av, e, T, j, f, bz, bA, aw, bB, U, ax, V int32
	var ay, W, az, X, aA, aB, bC, bD, bE, aC, aD, aE, aF, Y, bF, aG int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, D, g, bR, aH, E int32
	var bS, bT, bU, aI, k, aJ, bV, bW, aK, bX, bY, Z, aL, aM, aN, aO int32
	var F, aP, aQ, aR, aS, aa, l, aT, aU, bZ, ab, aV, b0, b1, G, aW int32
	var aX, aY, aZ, H, I, J, K, w, L, N, a0, a1, t, u, v, a2 int32
	var a3, x, O, a4, ac, a5, a6, p, q, a7, a8, r, s, a9, ba, n int32
	var P, bb, bc, bd, y int32
	var b2 int64
	_, _ = bk, bq
	ad = 0
	be = m.G0
	b = be - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bf = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == ad {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104833
	bo = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, B+104287, b)
	a = m.M
a:
	bd = m.G1
	Fn5898(m, bd+86334, 268, bd+1745)
	a = m.M
	y = 0
b:
	m.G0 = b + 80
	return y
p:
	if i != 0 {
		goto G
	}
	ak = m.G1
	Fn5898(m, ak+86334, 269, ak+1745)
	a = m.M
	n = 0
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		y = n
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		y = n
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		y = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = n
	goto b
H:
	br = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	i = br
	goto p
I:
	if o == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
g:
	bl = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[62])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ah == 0 {
		goto H
	}
	bn = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	i = bn
	goto p
n:
	if l2 != 1 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	h = A
	goto g
o:
	S = 0
	bg = m.G1
	bh = Fn6017(m, l3, l1+l2<<2, b+64, S, b+60, l2, Q, bg+87816, S)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bh < S {
		goto I
	}
	if l2 != 0 {
		h = o
		goto g
	}
	if o != 0 {
		h = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104833
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+104287, b+32)
	a = m.M
	goto a
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto o
G:
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[63])))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == 0 {
		goto L
	}
	bu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, al)
	a = m.M
	d = bu
M:
	if d != 0 {
		goto N
	}
	an = 0
	K = an
	w = i
	L = an
	N = 269
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if K == 0 {
		x = L
		O = N
		goto h
	}
	t = K
	u = L
	v = N
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		x = u
		O = v
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		x = u
		O = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = u
	O = v
h:
	a4 = m.G1
	Fn5898(m, a4+86334, O, a4+1745)
	a = m.M
	ac = 0
	if d == ac {
		r = x
		s = ac
		goto j
	}
	p = x
	q = ac
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		r = p
		s = q
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		r = p
		s = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = p
	s = q
j:
	if r == 0 {
		n = s
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		n = s
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		n = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = s
	goto c
L:
	bv = m.Env.PyObject_GetAttr(m, i, al)
	a = m.M
	d = bv
	goto M
s:
	a6 = m.G1
	Fn5898(m, a6+86334, a5, a6+1745)
	a = m.M
	p = c
	q = aq
	goto d
N:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aq = 0
	c = m.Env.PyList_New(m, aq)
	a = m.M
	if c == 0 {
		a5 = 270
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = m.G32
	if ar == bw {
		goto O
	}
	bx = m.G31
	if ar != bx {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		at = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
	at = 0
Q:
	av = at
	e = h
	T = 0
R:
	j = av
	f = 0
u:
	if T != 0 {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G32
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bz != bA {
		goto T
	}
	if aw <= j {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bB+j<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if ax < 1073741824 {
		W = U
		az = ax
		goto v
	}
	X = U
w:
	aa = j + 1
	l = X
U:
	if f == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ <= ab {
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aV + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b0+ab<<2))) = l
	j = aa
	f = l
	goto u
f:
	K = c
	w = H
	L = I
	N = J
	goto q
x:
	H = e
	I = aX
	J = aW
	goto f
X:
	H = C
	I = 0
	J = 270
	goto f
P:
	C = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if C == 0 {
		t = c
		u = 0
		v = 270
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)+4))
	au = *(*int32)(unsafe.Add(a, uint32(by)+112))
	if au == 0 {
		goto X
	}
	av = -1
	e = C
	T = au
	goto R
y:
	aW = 270
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = e
	I = aX
	J = aW
	goto f
z:
	G = l
	goto y
l:
	bR = m.G1
	aH = 271
	E = m.Env.PyObject_Repr(m, c)
	a = m.M
	if E != 0 {
		goto Y
	}
	t = g
	u = c
	v = aH
	goto i
Z:
	bG = m.G28
	if Y != bG {
		goto aa
	}
	bH = m.G28
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	D = bJ
A:
	if D != 0 {
		g = D
		goto l
	}
	a5 = 271
	goto s
ab:
	if f != 0 {
		G = f
		goto y
	}
	H = e
	I = 0
	J = 270
	goto f
e:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G27
	if Y != bF {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto l
S:
	aA = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aA != 0 {
		aa = j
		l = aA
		goto U
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto e
	}
	bC = m.G23
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = Fn5933(m, aB, bD)
	a = m.M
	if bE == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
	X = W
	goto w
T:
	if aw <= j {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+16+j<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		X = V
		goto w
	}
	W = V
	az = ay
	goto v
aa:
	bK = m.G29
	if Y == bK {
		bL = m.G29
		bM = *(*int32)(unsafe.Add(a, uint32(bL)+44))
		bN = m.T0[bM].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		D = bN
		goto A
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[64])))
	bQ = m.Env.PyObject_Format(m, d, bP)
	a = m.M
	D = bQ
	goto A
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[64])))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bU = m.G27
	if bT == bU {
		k = E
		goto C
	}
	aI = Fn6077(m, E, bS)
	a = m.M
	if aI != 0 {
		k = aI
		goto C
	}
	t = g
	u = c
	v = aH
	goto i
C:
	aJ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = 2
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = 25
	aN = 31
	aO = 7
	F = Fn6024(m, b+64, 4, bX+bY+Z, aL<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aL)>>(uint(Z)%32))&aO|(aK<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aK)>>(uint(Z)%32))&aO))
	a = m.M
	if F == 0 {
		K = g
		w = k
		L = c
		N = 271
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(aR <= 1073741823) {
		p = c
		q = F
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		p = c
		q = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = c
	q = F
	goto d
V:
	b1 = m.Env.PyList_Append(m, c, l)
	a = m.M
	if b1 == 0 {
		j = aa
		f = l
		goto u
	}
	goto z
	goto z
}
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, Y, a5, t, Z, H, aa, I, ab, J, a6, a7, K, ac, L int32
	var ad, u, a8, a9, ba, N, bb, bc, ae, O, P, af, bd, ag, ah, Q int32
	var j, k, be, bf, bg, bh, ai, aj, l, e, bi, R, bj, n, ak, al int32
	var bk, bl, bm, am, g, an, v, ao, bn, ap, bo, aq, bp, bq, f, o int32
	var br, ar, bs, as, bt, bu, c, at, au, S, bv, av, aw, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, w, T, U, x, ax, h, bH, bI int32
	var p, ay, az, aA, bJ, bK, q, aB, aC, aD, aE, aF, aG, aH, bL, bM int32
	var y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z, aS, aT, aU, A int32
	var B, d, aV, V, bN, W, C, X, aW, i, D, aX, aY, r, E, bO int32
	var bP, bQ, F, aZ, a0, G, a1, a2, a3, s int32
	var bR int64
	_, _ = ba, bQ
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bR = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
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
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 88005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21920
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+104287, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	a3 = m.G1
	Fn5898(m, a3+87965, 638, a3+1745)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 88005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21920
	bO = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, E+104287, b+32)
	a = m.M
	goto c
B:
	r = j + 2
	goto b
C:
	r = j + 3
	goto b
f:
	aj = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[69])))
	R = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[70])))
	bj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bi, R, bj)
	a = m.M
	if n == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		g = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	g = n
m:
	an = m.Env.PyObject_IsInstance(m, l, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if an == -1 {
		goto E
	}
	if 1073741823 < v {
		goto n
	}
	ao = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if an != 0 {
		goto F
	}
	bn = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[62])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aq == 0 {
		goto G
	}
	bp = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l, ap)
	a = m.M
	f = bp
H:
	o = 640
	if f == 0 {
		d = o
		goto a
	}
	br = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[63])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if as == 0 {
		goto I
	}
	bt = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	c = bt
J:
	if c != 0 {
		goto K
	}
	z = f
L:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		d = o
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	aU = 640
	if aT != 0 {
		d = aU
		goto a
	}
	A = z
	B = aU
i:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = B
a:
	aV = m.G1
	Fn5898(m, aV+87965, d, aV+1745)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		goto M
	}
	i = 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		s = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		s = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = i
	goto e
o:
	ae = (2 - l2) & 3
	if ae == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 72 + l2<<2
	af = ae
O:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		r = O
		goto b
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		O = ag
		P = P + 4
		af = ah
		goto O
	}
	Q = ag
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 72 + Q<<2
P:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto Q
	}
	r = j + 1
	goto b
y:
	N = 0
	bb = m.G1
	bc = Fn6017(m, l3, Z, b+56, N, b+72, l2, t, bb+88005, N)
	a = m.M
	if bc < N {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto f
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	a6 = m.G1
	a7 = Fn6017(m, l3, Z, b+56, J, b+72, l2, t, a6+88005, J)
	a = m.M
	if a7 < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto l
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto C
	}
	ai = j + 4
	if ai != 2 {
		j = ai
		k = k + 16
		goto P
	}
	goto f
p:
	if 1073741823 < W {
		i = C
		goto g
	}
	aW = W + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		i = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	i = C
	goto g
D:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto q
	}
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, al, bl)
	a = m.M
	if bm != 0 {
		goto V
	}
	d = 639
	goto a
q:
	am = Fn5901(m, R)
	a = m.M
	if am != 0 {
		g = am
		goto m
	}
	d = 639
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
W:
	if 1073741823 < T {
		d = o
		goto a
	}
	aQ = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = 640
	if aQ != 0 {
		d = aR
		goto a
	}
	A = c
	B = aR
	goto i
E:
	if v <= 1073741823 {
		goto X
	}
	d = 639
	goto a
F:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = m.Env.PyObject_VectorcallMethod(m, bM, b+56, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if y != 0 {
		goto Z
	}
	d = 641
	goto a
G:
	bq = m.Env.PyObject_GetAttr(m, l, ap)
	a = m.M
	f = bq
	goto H
I:
	bu = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	c = bu
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G27
	if S != bv {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto ab
	}
	h = c
j:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[72])))
	p = m.Env.PyUnicode_Concat(m, bI, h)
	a = m.M
	if p != 0 {
		goto ac
	}
	z = h
	goto L
t:
	if 1073741823 < U {
		h = x
		goto j
	}
	ax = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		h = x
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
	goto j
aa:
	bw = m.G28
	if S != bw {
		goto ad
	}
	bx = m.G28
	by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = bz
u:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		goto W
	}
	U = T
	x = w
	goto t
ab:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	U = aw
	x = c
	goto t
ad:
	bA = m.G29
	if S == bA {
		bB = m.G29
		bC = *(*int32)(unsafe.Add(a, uint32(bB)+44))
		bD = m.T0[bC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = bD
		goto u
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[64])))
	bG = m.Env.PyObject_Format(m, c, bF)
	a = m.M
	w = bG
	goto u
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	bJ = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	q = Fn5893(m, bK, b+60, -2147483647, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q == 0 {
		d = o
		goto a
	}
	aD = 0
	Fn5932(m, q, aD, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		d = o
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	aG = 640
	if aF == 0 {
		A = q
		B = aG
		goto i
	}
	d = aG
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		i = e
		goto g
	}
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	W = aN
	C = e
	X = e
	goto p
X:
	aO = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	aP = 639
	if aO == 0 {
		A = g
		B = aP
		goto i
	}
	d = aP
	goto a
M:
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bN
	C = 0
	X = V
	goto p
}
func Fn6250(m *base.Module) int32 {
	a := m.M
	var Y, b, z, c, i, Z, aa, ab, ac, ad, ae, af, ag, A, d, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, B, r int32
	var aw, ax, ay, az, aA, C, p, aB, aC, aD, aE, aF, aG, D, f, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, E, s, aQ, aR, aS, aT, aU, F int32
	var j, aV, aW, aX, aY, aZ, a0, a1, a2, G, k, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, H, o, bb, bc, bd, be, bf, bg, bh, I, e, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, J, t, bs, bt, bu, bv, bw, K int32
	var g, bx, by, bz, bA, bB, bC, bD, bE, bF, L, u, bG, bH, bI, bJ int32
	var bK, N, l, bL, bM, bN, bO, bP, bQ, bR, bS, O, n, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, P, q, b1, b2, b3, b4, b5, b6, Q, h, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, R, v, cg, ch, ci, cj, ck, S int32
	var T, U, x, V, y, W, X, w int32
	Y = m.G0
	b = Y - 128
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	A = Fn6269(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	B = Fn6269(m, b+72, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = B
	if B == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	C = Fn6269(m, b+68, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95]))) = C
	if C == 0 {
		goto a
	}
	p = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	D = Fn6269(m, b+64, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	E = Fn6269(m, b+60, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	F = Fn6269(m, b+56, b+80, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	G = Fn6269(m, b+52, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	H = Fn6269(m, b+48, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	I = Fn6269(m, b+44, b+80, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	J = Fn6269(m, b+40, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = J
	if J == 0 {
		goto a
	}
	t = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	K = Fn6269(m, b+36, b+80, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	L = Fn6269(m, b+32, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	N = Fn6269(m, b+28, b+80, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	O = Fn6269(m, b+24, b+80, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148]))) = O
	if O == 0 {
		goto a
	}
	n = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	P = Fn6269(m, b+20, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152]))) = P
	if P == 0 {
		goto a
	}
	q = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	Q = Fn6269(m, b+16, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157]))) = Q
	if Q == 0 {
		goto a
	}
	h = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	R = Fn6269(m, b+12, b+80, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165]))) = R
	if R == 0 {
		goto a
	}
	v = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	S = Fn6269(m, b+8, b+80, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169]))) = S
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		w = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	x = 0
	if U == x {
		X = x
		goto c
	}
	w = x
b:
	m.G0 = b + 128
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = X
	goto b
a:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		w = z
		goto b
	}
	y = -1
	W = V + y
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		w = y
		goto b
	}
	X = y
	goto c
}
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, S, a2, x, T, H, U, I, V, a3, a4, J, W, K, X int32
	var y, a5, a6, a7, a8, a9, Y, L, N, Z, ba, aa, ab, O, r, s int32
	var bb, bc, bd, be, ac, k, ad, d, ae, bf, bg, e, af, ag, ah, bh int32
	var bi, bj, bk, ai, aj, ak, al, am, an, ao, bl, ap, bm, aq, bn, bo int32
	var i, z, ar, bp, bq, as, br, bs, bt, n, at, au, c, av, aw, bu int32
	var bv, bw, bx, ax, ay, o, az, by, aA, bz, aB, bA, bB, j, aC, bC int32
	var bD, aD, bE, bF, bG, p, aE, aF, l, aG, aH, t, aI, aJ, aK, u int32
	var aL, aM, aN, P, A, aO, aP, aQ, Q, R, f, aR, bH, B, C, g int32
	var h, aS, aT, q, D, aU, aV, v, E, bI, bJ, bK, F, aW, aX, G int32
	var aY, aZ, a0, w int32
	var bL int64
	_, _ = a7, bK
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bL = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto l
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 61941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21920
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, y+104287, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	a0 = m.G1
	Fn8105(m, a0+61908, 536, a0+1715)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 61941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21920
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, E+104287, b+32)
	a = m.M
	goto d
D:
	v = r + 2
	goto c
E:
	v = r + 3
	goto c
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
F:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ah = 537
	if e == 0 {
		f = ah
		goto a
	}
	bh = m.G9
	if e == bh {
		goto o
	}
	bi = m.G10
	if e == bi {
		goto o
	}
	bj = m.G5
	if e != bj {
		goto G
	}
o:
	bk = m.G9
	aj = base.B2i32(e == bk)
H:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if aj == 0 {
		goto I
	}
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		B = am
		C = d
		goto q
	}
	ao = m.G10
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	B = ao
	C = d
q:
	if C == 0 {
		q = B
		goto i
	}
	g = B
	h = C
b:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		q = g
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		q = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = g
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		w = q
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		w = q
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		w = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = q
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto J
	}
	L = l2
	N = b + 72 + l2<<2
	Z = Y
K:
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if ba == 0 {
		v = L
		goto c
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto K
	}
	O = aa
J:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = O
	s = b + 72 + O<<2
L:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if bb == 0 {
		v = r
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bc != 0 {
		goto M
	}
	v = r + 1
	goto c
A:
	a8 = m.G1
	a9 = Fn8316(m, l3, T, b+56, b+72, l2, x, a8+61941)
	a = m.M
	if a9 < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	a3 = m.G1
	a4 = Fn8316(m, l3, T, b+56, b+72, l2, x, a3+61941)
	a = m.M
	if a4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto m
M:
	bd = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bd == 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if be == 0 {
		goto E
	}
	ac = r + 4
	if ac != 2 {
		r = ac
		s = s + 16
		goto L
	}
	goto g
a:
	aR = m.G1
	Fn8105(m, aR+61908, f, aR+1715)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B = 0
	C = bH
	goto q
j:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = Q
	goto a
s:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		f = z
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	aQ = 539
	if aP != 0 {
		f = aQ
		goto a
	}
	Q = aQ
	R = A
	goto j
t:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = P
	h = d
	goto b
k:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		f = z
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	aN = 539
	if aM != 0 {
		f = aN
		goto a
	}
	Q = aN
	R = u
	goto j
R:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		f = ah
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = 537
	if aJ == 0 {
		Q = aK
		R = e
		goto j
	}
	f = aK
	goto a
G:
	ai = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ai < 0 {
		goto R
	}
	aj = ai
	goto H
I:
	bl = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[174])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aq == 0 {
		goto S
	}
	bn = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	i = bn
T:
	z = 539
	if i == 0 {
		f = z
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bp = m.G11
	bq = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[175])))
	if ar == bp {
		goto U
	}
	br = m.G33
	if ar != br {
		goto V
	}
U:
	bs = Fn8344(m, i, as)
	a = m.M
	n = bs
W:
	if n == 0 {
		u = i
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	c = Fn8410(m, k, n)
	a = m.M
	if c != 0 {
		goto X
	}
	A = n
	goto s
S:
	bo = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	i = bo
	goto T
V:
	bt = m.Env.PyObject_GetItem(m, i, as)
	a = m.M
	n = bt
	goto W
X:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bu = m.G9
	if c == bu {
		goto w
	}
	bv = m.G10
	if c == bv {
		goto w
	}
	bw = m.G5
	if c != bw {
		goto Y
	}
w:
	bx = m.G9
	ay = base.B2i32(c == bx)
Z:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay != 0 {
		goto aa
	}
	if 1073741823 < o {
		goto x
	}
	az = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	by = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[174])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aB == 0 {
		goto ab
	}
	bA = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	j = bA
ac:
	if j == 0 {
		f = z
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = m.G11
	bD = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[176])))
	if aC == bC {
		goto ad
	}
	bE = m.G33
	if aC != bE {
		goto ae
	}
ad:
	bF = Fn8344(m, j, aD)
	a = m.M
	p = bF
af:
	if p == 0 {
		u = j
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	l = Fn8410(m, k, p)
	a = m.M
	if l != 0 {
		goto ag
	}
	A = p
	goto s
Y:
	ax = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ax < 0 {
		u = c
		goto k
	}
	ay = ax
	goto Z
ae:
	bG = m.Env.PyObject_GetItem(m, j, aD)
	a = m.M
	p = bG
	goto af
aa:
	if 1073741823 < o {
		g = c
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		g = c
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		g = c
		h = d
		goto b
	}
	P = c
	goto t
ab:
	bB = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	j = bB
	goto ac
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < t {
		g = l
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	if t == 1073741823 {
		g = l
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	if t == 0 {
		P = l
		goto t
	}
	g = l
	h = d
	goto b
}
func Fn9578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, ah, bl, C, ai, S, aj, T, ak, bm, bn, U, al, V, am int32
	var D, bo, bp, bq, br, bs, an, W, X, ao, bt, ap, aq, Y, p, q int32
	var bu, bv, bw, bx, ar, c, f, as, at, by, bz, r, au, av, aw, ax int32
	var bA, ay, bB, bC, bD, az, bE, bF, aA, bG, aB, aC, aD, aE, h, aF int32
	var aG, bH, bI, Z, aa, aH, aI, bJ, E, F, u, ab, ac, g, aJ, aK int32
	var ad, d, e, bK, v, aL, aM, aN, G, aO, aP, aQ, aR, bL, aS, aT int32
	var aU, aV, aW, aX, H, I, J, aY, aZ, i, j, k, K, a0, a1, ae int32
	var af, s, t, w, L, a2, a3, a4, ag, x, y, z, a5, a6, l, n int32
	var o, a7, a8, a9, ba, N, bb, bc, O, bd, be, A, P, bM, bN, bO int32
	var Q, bf, bg, R, bh, bi, bj, B int32
	var bP int64
	_, _, _ = bq, bD, bO
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ah = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bP = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	if l3 == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto q
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto r
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 10248
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 21920
	bo = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, D+104287, b+16)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bj = m.G1
	Fn9503(m, bj+10238, 252, bj+2801)
	a = m.M
	B = 0
d:
	m.G0 = b + 112
	return B
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 10248
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 21920
	bM = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, P+104287, b+48)
	a = m.M
	goto b
F:
	A = p + 2
	goto a
G:
	A = p + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
H:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	if r != 0 {
		goto I
	}
	ae = aw
	af = 253
t:
	s = ae
	t = 0
	w = af
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	a4 = m.G1
	Fn9503(m, a4+10238, w, a4+2801)
	a = m.M
	ag = 0
	if r == ag {
		l = s
		n = ag
		o = t
		goto j
	}
	x = s
	y = ag
	z = t
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		l = x
		n = y
		o = z
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		l = x
		n = y
		o = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = x
	n = y
	o = z
j:
	if o == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		B = n
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		B = n
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		B = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = n
	goto d
v:
	an = (2 - l2) & 3
	if an == 0 {
		Y = l2
		goto J
	}
	W = l2
	X = b + 88 + l2<<2
	ao = an
K:
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if bt == 0 {
		A = W
		goto a
	}
	ap = W + 1
	aq = ao + -1
	if aq != 0 {
		W = ap
		X = X + 4
		ao = aq
		goto K
	}
	Y = ap
J:
	if uint32(l2+1) < 3 {
		goto e
	}
	p = Y
	q = b + 88 + Y<<2
L:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if bu == 0 {
		A = p
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bv != 0 {
		goto M
	}
	A = p + 1
	goto a
C:
	br = m.G1
	bs = Fn9559(m, l3, ai, b+72, b+88, l2, C, br+10248)
	a = m.M
	if bs < 0 {
		goto b
	}
	goto v
q:
	if l2 != 2 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	goto e
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	bm = m.G1
	bn = Fn9559(m, l3, ai, b+72, b+88, l2, C, bm+10248)
	a = m.M
	if bn < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	goto r
M:
	bw = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bw == 0 {
		goto F
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bx == 0 {
		goto G
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto L
	}
	goto e
I:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bA = m.G5
	if c != bA {
		goto R
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 16426
	bB = m.G4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, ay+104538, b)
	a = m.M
	i = 0
	j = ax
	k = 254
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		s = i
		t = j
		w = k
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		s = i
		t = j
		w = k
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		s = i
		t = j
		w = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	s = i
	t = j
	w = k
	goto f
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G11
	bF = m.G1
	if az == bE {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[180])))
	bG = m.G33
	if az != bG {
		goto T
	}
S:
	aB = m.Env.PyDict_Size(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		u = c
		ab = aB
		ac = 1
		goto w
	}
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + aD
	u = c
	ab = aB
	ac = aD
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		g = u
		aJ = ab
		aK = ac
		goto x
	}
	ae = 0
	af = 254
	goto t
x:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	e = ad
y:
	bK = Fn9579(m, g, aJ, b+104, b+108, b+100, aK)
	a = m.M
	switch bK + 1 {
	case 0:
		H = d
		I = e
		J = 254
		goto U
	case 1:
		goto V
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d == aN {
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
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = m.Env.PySequence_Contains(m, r, v)
	a = m.M
	if aQ <= aR {
		goto W
	}
	aX = 255
X:
	H = G
	I = v
	J = aX
U:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		i = H
		j = I
		k = J
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		i = H
		j = I
		k = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = H
	j = I
	k = J
	goto n
z:
	g = h
	aJ = 0
	aK = aE
	goto x
T:
	if aA == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aE = 0
	h = m.Env.PyObject_VectorcallMethod(m, aA, b+72, int32(-2147483647), aE)
	a = m.M
	if h != 0 {
		goto Z
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	ae = aF
	af = 254
	goto t
g:
	u = E
	ab = F
	ac = 0
	goto w
Y:
	bJ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	E = bJ
	F = 0
	goto g
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bH = m.G31
	if aG == bH {
		goto z
	}
	bI = m.G32
	if aG == bI {
		goto z
	}
	Z = m.Env.PyObject_GetIter(m, h)
	a = m.M
	aa = 0
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		E = Z
		F = aa
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		E = Z
		F = aa
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = Z
	F = aa
	goto g
V:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		x = d
		y = aU
		z = e
		goto u
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	x = d
	y = aW
	z = e
	goto u
B:
	aX = 257
	goto X
W:
	if aR == 1 {
		d = G
		e = v
		goto y
	}
	bL = m.Env.PyObject_SetItem(m, f, v, G)
	a = m.M
	if 0 <= bL {
		d = G
		e = v
		goto y
	}
	goto B
	goto B
}
func Fn9786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aY, b, aZ, C, D, N, a0, a1, h, u, a2, a3, a4, v, O int32
	var c, P, a5, E, a6, p, Q, w, a7, a8, a9, R, S, T, ba, bb int32
	var bc, U, d, bd, V, be, W, bf, bg, e, x, X, bh, bi, F, G int32
	var Y, Z, aa, ab, q, l, ac, ad, ae, i, af, ag, ah, ai, bj, bk int32
	var bl, bm, aj, bn, bo, ak, al, am, an, n, ao, ap, aq, ar, bp, H int32
	var bq, r, as, at, br, bs, bt, au, f, bu, bv, I, J, av, aw, ax int32
	var ay, s, az, o, aA, aB, j, aC, aD, aE, aF, bw, aG, bx, aH, by int32
	var bz, aI, aJ, aK, bA, aL, bB, aM, bC, bD, aN, bE, aO, bF, aP, bG int32
	var bH, K, y, z, aQ, aR, g, aS, A, aT, aU, k, B, aV, aW, aX int32
	var t int32
	var bI int64
	_, _ = a4, a9
	L = 0
	aY = m.G0
	b = aY - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aZ = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == L {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 46635
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104833
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+104287, b)
	a = m.M
b:
	aX = m.G1
	Fn9652(m, aX+46606, 144, aX+2501)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = k
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		t = k
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto c
l:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		k = A
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		k = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = A
	goto d
a:
	aS = m.G1
	Fn9652(m, aS+46606, g, aS+2501)
	a = m.M
	A = 0
	goto l
m:
	ao = Fn9787(m, i, n)
	a = m.M
	if 0 <= ao {
		goto B
	}
	y = 147
	z = n
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		g = y
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		g = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = y
	goto a
n:
	k = 0
	goto d
e:
	an = m.G1
	Fn9652(m, an+46606, 146, an+2501)
	a = m.M
	goto n
f:
	bd = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[184])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if W == 0 {
		goto D
	}
	bf = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	e = bf
E:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto F
	}
	if 1073741823 < x {
		goto o
	}
	X = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G21
	if bh == bi {
		goto G
	}
	q = e
	l = 0
	ac = b + 60
	ad = -2147483648
H:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	i = Fn9646(m, q, ac, ad)
	a = m.M
	if l == ae {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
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
	if i == 0 {
		goto e
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[185])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+56)
	a = m.M
	if bl != 0 {
		goto I
	}
	bm = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < aj {
		goto J
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = aj + 1
J:
	bo = m.G5
	n = bo
	goto m
K:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto L
	}
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, T, bb)
	a = m.M
	if bc == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	U = Fn9665(m, E)
	a = m.M
	if U == 0 {
		goto e
	}
	d = U
	goto f
M:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	P = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[182])))
	E = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[183])))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a5, E, a6)
	a = m.M
	if p == 0 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	d = p
	goto f
j:
	if l2 != 1 {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto h
k:
	a0 = m.G1
	a1 = Fn9778(m, l3, l1+l2<<2, b+56, b+52, l2, C, a0+46635)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 < 0 {
		goto M
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 46635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104833
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+104287, b+32)
	a = m.M
	goto b
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto k
D:
	bg = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	e = bg
	goto E
F:
	if 1073741823 < x {
		goto q
	}
	al = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = m.G1
	Fn9652(m, am+46606, 146, am+2501)
	a = m.M
	goto n
G:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = F
	l = G
	ac = b + 56
	ad = 1
	goto H
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		n = ak
		goto m
	}
	g = 147
	goto a
B:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if ao == 0 {
		goto t
	}
	ar = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[182])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[186])))
	bq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bp, H, bq)
	a = m.M
	if r == 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		f = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	f = r
u:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = m.G21
	if bu == bv {
		goto S
	}
	s = f
	az = b + 60
	o = 0
	aA = -2147483648
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	j = Fn9646(m, s, az, aA)
	a = m.M
	if o == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if j != 0 {
		goto U
	}
	g = 148
	goto a
t:
	bE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[187])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aP == 0 {
		goto V
	}
	bG = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	K = bG
W:
	if K != 0 {
		A = K
		goto l
	}
	g = 150
	goto a
R:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, at, bs)
	a = m.M
	if bt != 0 {
		goto X
	}
	g = 148
	goto a
w:
	au = Fn9665(m, H)
	a = m.M
	if au != 0 {
		f = au
		goto u
	}
	g = 148
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	s = I
	az = b + 56
	o = J
	aA = 1
	goto T
U:
	bw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[187])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aH == 0 {
		goto aa
	}
	by = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, j)
	a = m.M
	aI = by
ab:
	if 0 <= aI {
		goto ac
	}
	y = 148
	z = j
	goto C
aa:
	bz = m.Env.PyObject_SetAttr(m, c, aG, j)
	a = m.M
	aI = bz
	goto ab
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	bA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[185])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if aM == 0 {
		goto ad
	}
	bC = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, i)
	a = m.M
	aN = bC
ae:
	if 0 <= aN {
		goto t
	}
	g = 149
	goto a
ad:
	bD = m.Env.PyObject_SetAttr(m, c, aL, i)
	a = m.M
	aN = bD
	goto ae
V:
	bH = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	K = bH
	goto W
}
func Fn9856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aY, b, aZ, D, E, J, a0, a1, l, v, a2, a3, a4, w, K int32
	var c, a5, L, a6, N, a7, x, a8, a9, ba, O, P, bb, d, Q, bc int32
	var bd, be, bf, R, S, T, U, V, bg, F, bh, s, W, X, bi, bj int32
	var bk, Y, Z, aa, ab, i, bl, ac, bm, ad, bn, bo, f, t, ae, af int32
	var bp, q, ag, bq, br, e, ah, ai, aj, bs, bt, ak, bu, bv, bw, bx int32
	var by, bz, G, H, al, am, an, ao, j, h, ap, aq, bA, bB, ar, bC int32
	var n, as, y, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, bD int32
	var bE, z, aF, aG, aH, aI, aJ, aK, aL, aM, aN, k, o, p, aO, aP int32
	var A, B, aQ, aR, aS, aT, g, aU, r, C, aV, aW, aX, u int32
	var bF int64
	_, _, _ = a4, ba, bx
	I = 0
	aY = m.G0
	b = aY - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	aZ = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	if l3 == I {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 94104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 104833
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, x+104287, b+16)
	a = m.M
b:
	aX = m.G1
	Fn9652(m, aX+94050, 825, aX+2501)
	a = m.M
	u = 0
d:
	m.G0 = b + 112
	return u
j:
	Q = 826
	if d == 0 {
		g = Q
		goto a
	}
	bc = m.G9
	if d == bc {
		goto k
	}
	bd = m.G10
	if d == bd {
		goto k
	}
	be = m.G5
	if d != be {
		goto A
	}
k:
	bf = m.G9
	S = base.B2i32(d == bf)
B:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if S != 0 {
		goto e
	}
	V = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[182])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[189])))
	bh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bg, F, bh)
	a = m.M
	if s == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		i = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	i = s
m:
	bl = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[190])))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ad == 0 {
		goto D
	}
	bn = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	f = bn
E:
	t = 827
	if f != 0 {
		goto F
	}
	k = i
	o = 0
	p = t
c:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if o == 0 {
		g = p
		goto a
	}
	A = o
	B = p
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		g = B
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		g = B
		goto a
	}
	aS = A
	aT = B
H:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	g = aT
a:
	aU = m.G1
	Fn9652(m, aU+94050, g, aU+2501)
	a = m.M
	r = 0
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		u = r
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		u = r
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		u = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = r
	goto d
I:
	bb = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = bb
	goto j
J:
	if l == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
f:
	a5 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[188])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if N == 0 {
		goto I
	}
	a7 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = a7
	goto j
h:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	c = w
	goto f
i:
	a0 = m.G1
	a1 = Fn9778(m, l3, l1+l2<<2, b+80, b+76, l2, D, a0+94104)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a1 < 0 {
		goto J
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 94104
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 104833
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+104287, b+48)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto i
M:
	if h == 0 {
		k = e
		o = j
		p = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		k = e
		o = j
		p = t
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		k = e
		o = j
		p = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = e
	o = j
	p = t
	goto c
e:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		r = aJ
		goto o
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	r = aL
	goto o
N:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		g = Q
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	ab = 826
	if aa == 0 {
		aS = d
		aT = ab
		goto H
	}
	g = ab
	goto a
A:
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < 0 {
		goto N
	}
	S = R
	goto B
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto p
	}
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, X, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	g = 827
	goto a
p:
	Y = Fn9665(m, F)
	a = m.M
	if Y != 0 {
		i = Y
		goto m
	}
	g = 827
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
D:
	bo = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	f = bo
	goto E
F:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bp = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[191])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	e = m.Env.PyObject_VectorcallMethod(m, br, b+80, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if e == 0 {
		A = f
		B = 828
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = m.G27
	if aj == bs {
		goto Q
	}
	bt = m.G5
	if e != bt {
		ak = m.G1
		bu = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ak + 22063
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
		bv = m.G12
		bw = *(*int32)(unsafe.Add(a, uint32(bv)))
		bx = m.Env.PyErr_Format(m, bw, ak+21685, b)
		a = m.M
		k = e
		o = f
		p = 828
		goto c
	}
Q:
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = m.G21
	if by == bz {
		goto R
	}
	j = f
	h = 0
	ap = b + 80 | 4
	aq = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bA = m.G79
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	ar = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	n = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[194])))
	if n == 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
T:
	y = m.Env.PyObject_Vectorcall(m, j, ap, aq, n)
	a = m.M
	if h == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if y != 0 {
		goto U
	}
	g = 827
	goto a
R:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
W:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	j = G
	h = H
	ap = b + 80
	aq = 3
	goto S
U:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
X:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bE, b+80, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if z == 0 {
		g = 833
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn10297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, J, aY, A, B, K, C, L, D, aZ, a0, N, a1, O, a2 int32
	var P, E, a3, o, a4, a5, a6, p, Q, R, q, S, F, G, T, a7 int32
	var U, a8, V, h, a9, W, c, ba, X, bb, j, bc, Y, Z, aa, bd int32
	var be, bf, r, ab, ac, ad, bg, e, ae, af, ag, bh, bi, s, ah, H int32
	var ai, aj, ak, al, am, bj, bk, an, bl, ao, bm, bn, ap, bo, bp, bq int32
	var aq, br, ar, bs, bt, g, t, bu, as, bv, at, bw, bx, i, u, au int32
	var av, aw, ax, by, bz, ay, bA, I, bB, l, az, aA, bC, bD, bE, aB int32
	var aC, f, bF, bG, bH, bI, aD, aE, aF, aG, aH, aI, bJ, bK, v, aJ int32
	var aK, aL, aM, aN, aO, aP, w, x, aQ, aR, d, aS, k, y, aT, aU int32
	var z, aV, aW, n int32
	var bL int64
	_, _, _ = a6, bc, bf
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bL = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 44460
	bc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	Y = j + 5130
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto D
	}
	Z = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto F
	}
	aa = j + 21920
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+104287, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ad = m.G1
	Fn10080(m, ad+44443, 1085, ad+2360)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
n:
	ae = 1087
	if e == 0 {
		d = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
H:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	s = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto h
	}
	H = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		aj = H
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai
I:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if s == 0 {
		d = ae
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bj = m.G5
	if h == bj {
		goto b
	}
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[200])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ao == 0 {
		goto J
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, h)
	a = m.M
	ap = bm
K:
	if 0 <= ap {
		goto L
	}
	d = 1090
a:
	aS = m.G1
	Fn10080(m, aS+44443, d, aS+2360)
	a = m.M
	k = 0
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		n = k
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		n = k
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = k
	goto d
M:
	bg = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	e = bg
	goto n
e:
	a9 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[198])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if X == 0 {
		goto M
	}
	bb = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	e = bb
	goto n
k:
	switch l2 + -1 {
	case 0:
		F = 0
		goto q
	case 1:
		goto N
	default:
		goto A
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
l:
	D = 0
	aZ = m.G1
	a0 = Fn10172(m, l3, l1+l2<<2, b+56, D, b+72, l2, A, aZ+44460, D)
	a = m.M
	if a0 < D {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N != 0 {
		E = N
		goto O
	}
	a1 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < O {
		goto P
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = O + 1
P:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	E = P
O:
	if l2 != 0 {
		h = E
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 != 0 {
		h = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, o+104287, b+32)
	a = m.M
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto l
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		h = F
		goto e
	}
	a7 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U {
		goto T
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = U + 1
T:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	h = V
	goto e
N:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	F = q
	goto q
B:
	Y = j + 5883
	goto C
D:
	Z = 1
	goto E
F:
	aa = j + 104833
	goto G
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		d = x
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	goto a
b:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		k = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	k = aP
	goto p
J:
	bn = m.Env.PyObject_SetAttr(m, c, an, h)
	a = m.M
	ap = bn
	goto K
L:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[201])))
	if bp == 0 {
		goto s
	}
	bq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[202])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ar == 0 {
		goto V
	}
	bs = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	g = bs
W:
	t = 1091
	if g == 0 {
		d = t
		goto a
	}
	bu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[203])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if at == 0 {
		goto X
	}
	bw = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	i = bw
Y:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto Z
	}
	if 1073741823 < u {
		goto t
	}
	au = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	av = Fn10198(m, i, h)
	a = m.M
	if 0 <= av {
		goto aa
	}
	w = i
	x = 1091
	goto r
j:
	bF = m.G9
	if f == bF {
		goto u
	}
	bG = m.G10
	if f == bG {
		goto u
	}
	bH = m.G5
	if f != bH {
		goto ab
	}
u:
	bI = m.G9
	aE = base.B2i32(f == bI)
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if aE == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ad:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bK, b+56, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if v != 0 {
		goto ae
	}
	d = 1093
	goto a
Z:
	if 1073741823 < u {
		d = t
		goto a
	}
	aC = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = t
	goto a
s:
	ay = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[205])))
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[206])))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bA, I, bB)
	a = m.M
	if l == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
	f = l
	goto j
V:
	bt = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	g = bt
	goto W
X:
	bx = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	i = bx
	goto Y
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if av != 0 {
		goto s
	}
	by = m.G40
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	Fn10206(m, bz, 0)
	a = m.M
	d = 1091
	goto a
af:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aA, bD)
	a = m.M
	if bE != 0 {
		goto ag
	}
	d = 1092
	goto a
y:
	aB = Fn10099(m, I)
	a = m.M
	if aB != 0 {
		f = aB
		goto j
	}
	d = 1092
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ab:
	aD = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto ac
	}
	w = f
	x = 1092
	goto r
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
}
func Fn10341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, bf, b, e, S, T, h, U, V, bg, K, L, W, X, Y, bh int32
	var bi, i, Z, aa, ab, ac, ad, ae, af, ag, B, ah, l, ai, C, aj int32
	var bj, ak, al, n, bk, D, bl, bm, bn, am, an, N, bo, ao, ap, aq int32
	var ar, as, c, at, au, av, aw, bp, O, bq, v, ax, ay, br, bs, bt int32
	var az, f, bu, bv, bw, bx, aA, aB, aC, aD, aE, P, by, bz, E, bA int32
	var bB, w, F, aF, aG, aH, bC, Q, bD, x, aI, aJ, bE, bF, bG, aK int32
	var d, R, y, bH, bI, bJ, bK, g, bL, bM, aL, G, aM, bN, bO, bP int32
	var bQ, aN, H, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, o, p int32
	var q, r, s, t, u, aZ, z, A, a0, a1, I, a2, a3, a4, a5, a6 int32
	var a7, a8, J, bR, bS, bT, a9, ba, bb, bc, bd, k int32
	var bU, be int64
	_, _, _ = bk, bn, bT
	j = 0
	bf = m.G0
	b = bf - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == j {
		k = j
		goto b
	}
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	h = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if h != 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		k = j
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		a8 = j
		goto h
	}
	k = j
b:
	m.G0 = b + 64
	return k
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	bd = m.G1
	Fn10080(m, bd+8223, 1672, bd+2360)
	a = m.M
	k = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 8233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 104833
	bR = m.G12
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, J+104287, b+32)
	a = m.M
	goto a
h:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = a8
	goto b
C:
	bg = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto l
	}
	if l2 == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = W + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
D:
	X = 1
	if l2 < X {
		goto F
	}
	Y = X
G:
	bh = m.G1
	bi = Fn10172(m, l3, l1+l2<<2, b+56, e, b+52, Y, K, bh+8233, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi < 0 {
		goto H
	}
	if 0 < l2 {
		l = i
		goto f
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto I
	}
	aa = l2
	ab = Z
J:
	if i == 0 {
		goto k
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto J
	}
	ae = ac
I:
	if uint32(l2+6) < 7 {
		l = i
		goto f
	}
	af = ae + -1
K:
	if i == 0 {
		goto k
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto K
	}
	l = i
f:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[208])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[209])))
	if aj < 1 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bj != 20 {
		goto m
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[209]))) = al
	n = *(*int32)(unsafe.Add(a, uint32(ak+960436+al<<2)+3260))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	be = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(n))) = be
	bk = m.Env.PyObject_Init(m, n, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
O:
	aw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[205])))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[210])))
	bq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bp, O, bq)
	a = m.M
	if v == 0 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		f = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
	f = v
n:
	bu = m.G9
	if f == bu {
		goto o
	}
	bv = m.G10
	if f == bv {
		goto o
	}
	bw = m.G5
	if f != bw {
		goto Q
	}
o:
	bx = m.G9
	aC = base.B2i32(f == bx)
R:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if aC == 0 {
		goto S
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	E = 1683
	bA = m.G6
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	w = Fn10092(m, bB, b+60, -2147483647)
	a = m.M
	if w == P {
		o = c
		p = P
		q = E
		goto c
	}
	F = 0
	Fn10206(m, w, F)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		o = c
		p = F
		q = E
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		o = c
		p = F
		q = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = c
	s = F
	t = 0
	u = E
d:
	Fn10064(m, s)
	a = m.M
	Fn10064(m, t)
	a = m.M
	aZ = m.G1
	Fn10080(m, aZ+8223, u, aZ+2360)
	a = m.M
	z = r
	A = 0
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		k = A
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		k = A
		goto b
	}
	a8 = A
	goto h
A:
	T = l2
	goto B
c:
	r = o
	s = p
	t = 0
	u = q
	goto d
m:
	N = 0
	bo = *(*int32)(unsafe.Add(a, uint32(C)+152))
	ao = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, C, N)
	a = m.M
	if ao != 0 {
		c = ao
		goto L
	}
	ap = 1672
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		o = aq
		p = N
		q = ap
		goto c
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	o = as
	p = N
	q = ap
	goto c
H:
	if i == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 8233
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104833
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+104287, b)
	a = m.M
	goto a
l:
	if l2 < 1 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	l = B
	goto f
F:
	Y = l2
	goto G
t:
	aY = 0
	r = c
	s = aY
	t = aY
	u = aX
	goto d
u:
	aX = 1682
	goto t
P:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto V
	}
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ay, bs)
	a = m.M
	if bt == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	az = Fn10099(m, O)
	a = m.M
	if az == 0 {
		goto u
	}
	f = az
	goto n
Q:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aA <= aB {
		aC = aB
		goto R
	}
	r = c
	s = f
	t = aA
	u = 1682
	goto d
S:
	aH = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[205])))
	Q = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[212])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bC, Q, bD)
	a = m.M
	if x == 0 {
		goto W
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		d = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	d = x
v:
	R = 1685
	y = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	g = Fn10086(m, y+837720, bH, c, bI, bJ, bK)
	a = m.M
	if g == 0 {
		o = c
		p = d
		q = R
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G32
	if bL != bM {
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL <= G {
		goto w
	}
	if G <= aL>>1 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bN+G<<2))) = g
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		z = c
		A = aU
		goto q
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	z = c
	A = aW
	goto q
z:
	aX = 1685
	goto t
W:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto Z
	}
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aJ, bF)
	a = m.M
	if bG == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aK = Fn10099(m, Q)
	a = m.M
	if aK == 0 {
		goto z
	}
	d = aK
	goto v
X:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aN = 0
	H = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), aN)
	a = m.M
	if H == aN {
		r = c
		s = d
		t = g
		u = R
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
w:
	bO = m.Env.PyList_Append(m, d, g)
	a = m.M
	if bO < 0 {
		r = c
		s = d
		t = g
		u = R
		goto d
	}
	goto e
	goto e
}
func Fn10964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, f, bt, ai, J, K, aj, L, ak, N, al, O, am, P, an int32
	var Q, ao, R, bu, bv, ap, bw, aq, bx, ar, S, as, by, g, at, T int32
	var au, bz, av, bA, aw, U, ax, bB, ay, bC, az, V, aA, h, aB, W int32
	var bD, i, bE, bF, bG, j, aC, aD, c, k, aE, aF, l, aG, aH, aI int32
	var n, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, p, aS, X, Y, Z int32
	var aa, ab, ac, aT, bH, aU, bI, aV, ad, bJ, q, aW, ae, bK, aX, bL int32
	var aY, af, bM, aZ, bN, a0, ag, r, a1, s, t, u, v, w, bO, x int32
	var y, a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, D int32
	var bc, bd, d, bP, be, bf, bg, bQ, bR, bS, E, bh, bi, F, bj, bk int32
	var G, bl, bm, H, bn, bo, I, bp, bq, br, e int32
	var ah, bT, bU, bV int64
	_, _, _ = bG, bP, bS
	bs = m.G0
	b = bs - 128
	m.G0 = b
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	f = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bT = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 62995
	bP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	be = d + 5130
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	if l2 < 1 {
		goto E
	}
	bf = 6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	if l2 < 1 {
		goto G
	}
	bg = d + 21920
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	bQ = m.G12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, d+104287, b)
	a = m.M
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	br = m.G1
	Fn10711(m, br+62982, 1123, br+2414)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
c:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	x = Fn10965(m, bO, u, t, v, w, s)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		e = x
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		e = x
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = x
	goto b
o:
	c = 0
	switch l2 + -1 {
	case 0:
		X = c
		Y = c
		Z = c
		aa = c
		ab = c
		goto v
	case 1:
		aO = c
		aP = c
		aQ = c
		aR = c
		goto w
	case 2:
		aK = c
		aL = c
		aM = c
		goto x
	case 3:
		aH = c
		aI = c
		goto y
	case 4:
		aF = c
		goto z
	case 5:
		goto I
	default:
		goto B
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
p:
	R = 0
	bu = m.G1
	bv = Fn10842(m, l3, l1+l2<<2, b+64, R, b+96, l2, J, bu+62995, R)
	a = m.M
	if bv < R {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap != 0 {
		S = ap
		goto J
	}
	bw = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aq {
		goto K
	}
	bx = m.G10
	*(*int32)(unsafe.Add(a, uint32(bx))) = aq + 1
K:
	ar = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	S = ar
J:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		T = as
		goto L
	}
	by = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[221])))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	T = g
L:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au != 0 {
		U = au
		goto N
	}
	bz = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < av {
		goto O
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = av + 1
O:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	U = aw
N:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax != 0 {
		V = ax
		goto P
	}
	bB = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ay {
		goto Q
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ay + 1
Q:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	V = az
P:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA != 0 {
		W = aA
		goto R
	}
	h = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	W = h
R:
	if l2 != 0 {
		s = W
		t = T
		u = S
		v = U
		w = V
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bD != 0 {
		s = W
		t = T
		u = S
		v = U
		w = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 62995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	bE = m.G12
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, i+104287, b+32)
	a = m.M
	goto d
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto p
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto q
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto r
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto t
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto u
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Z != 0 {
		ad = Z
		goto aa
	}
	bH = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aU {
		goto ab
	}
	bI = m.G10
	*(*int32)(unsafe.Add(a, uint32(bI))) = aU + 1
ab:
	aV = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ad = aV
aa:
	if Y != 0 {
		ae = Y
		goto ac
	}
	bJ = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[221])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	ae = q
ac:
	if aa != 0 {
		af = aa
		goto ae
	}
	bK = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aX {
		goto af
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aX + 1
af:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	af = aY
ae:
	if ab != 0 {
		ag = ab
		goto ag
	}
	bM = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aZ {
		goto ah
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aZ + 1
ah:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	ag = a0
ag:
	if X != 0 {
		s = X
		t = ae
		u = ad
		v = af
		w = ag
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	s = r
	t = ae
	u = ad
	v = af
	w = ag
	goto c
w:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	X = aO
	Y = aR
	Z = p
	aa = aQ
	ab = aP
	goto v
x:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	aO = aK
	aP = aL
	aQ = aM
	aR = o
	goto w
y:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	aK = aH
	aL = aI
	aM = n
	goto x
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aH = aF
	aI = l
	goto y
I:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	aF = k
	goto z
C:
	be = d + 5883
	goto D
E:
	bf = 1
	goto F
G:
	bg = d + 104833
	goto H
}
func Fn10980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, V, a8, G, H, W, I, X, J, a9, ba, Y, bb, t, Z int32
	var K, bc, u, bd, be, bf, v, aa, ab, w, ac, L, N, ad, bg, x int32
	var ae, y, af, bh, bi, O, bj, l, ag, j, bk, ah, ai, aj, bl, bm int32
	var bn, z, ak, al, am, an, bo, bp, bq, ao, d, br, ap, bs, aq, bt int32
	var bu, f, A, ar, bv, bw, n, o, as, at, P, Q, au, av, c, e int32
	var B, C, bx, by, R, bz, bA, i, aw, D, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, bB, S, bC, p, aG, aH, bD, bE, bF, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, g, bG, bH, T, U, aR, aS, aT, aU, k, q int32
	var aV, aW, aX, aY, aZ, a0, a1, h, a2, r, E, a3, a4, F, a5, a6 int32
	var s int32
	var bI int64
	_, _, _ = bf, bk, bn
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	bI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5977
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	ah = j + 5130
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto F
	}
	ai = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto H
	}
	aj = j + 21920
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, j+104287, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	am = m.G1
	Fn10711(m, am+5964, 1329, am+2414)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		s = r
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		s = r
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = r
	goto c
a:
	a2 = m.G1
	Fn10711(m, a2+5964, h, a2+2414)
	a = m.M
	r = 0
	goto r
i:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = m.G21
	if bG == bH {
		goto J
	}
	k = 0
	q = g
	aV = b + 68
	aW = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aX = Fn10701(m, q, aV, aW)
	a = m.M
	if k == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if aX != 0 {
		r = aX
		goto r
	}
	h = 1333
	goto a
d:
	h = 1330
	goto a
k:
	br = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[227])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aq == 0 {
		goto L
	}
	bt = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	f = bt
M:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < A {
		goto t
	}
	ar = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G21
	if bv == bw {
		goto O
	}
	c = 0
	e = f
	B = b + 64 | 4
	C = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bx = m.G42
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	R = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	i = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[230])))
	if i == 0 {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
Q:
	D = m.Env.PyObject_Vectorcall(m, e, B, C, i)
	a = m.M
	if c == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if D == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	aF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[225])))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[231])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if p == 0 {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		g = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aG + 1
	g = p
	goto i
S:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto T
	}
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ao = Fn10718(m, O)
	a = m.M
	if ao == 0 {
		goto d
	}
	d = ao
	goto k
e:
	af = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[225])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[226])))
	bj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bi, O, bj)
	a = m.M
	if l == 0 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		d = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	d = l
	goto k
o:
	switch l2 + -1 {
	case 0:
		L = 0
		goto x
	case 1:
		goto U
	default:
		goto C
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
p:
	J = 0
	a9 = m.G1
	ba = Fn10842(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, a9+5977, J)
	a = m.M
	if ba < J {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y != 0 {
		K = Y
		goto V
	}
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[224])))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	K = t
V:
	if l2 != 0 {
		y = K
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc != 0 {
		y = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104833
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+104287, b+32)
	a = m.M
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	goto p
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto q
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		y = L
		goto e
	}
	bg = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[224])))
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = x
	goto e
U:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	L = w
	goto x
D:
	ah = j + 5883
	goto E
F:
	ai = 1
	goto G
H:
	aj = j + 104833
	goto I
L:
	bu = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	f = bu
	goto M
y:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto d
N:
	aO = 1330
	if 1073741823 < A {
		h = aO
		goto a
	}
	aP = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = aO
		goto a
	}
	aQ = d
	goto y
O:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
ad:
	P = 3
	Q = b + 64
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		c = o
		e = n
		B = Q
		C = P
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		c = o
		e = n
		B = Q
		C = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	B = Q
	C = P
	goto l
P:
	if c == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = 1330
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		h = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN == 0 {
		aQ = e
		goto y
	}
	h = aL
	goto a
R:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aH, bE)
	a = m.M
	if bF != 0 {
		goto ae
	}
	h = 1333
	goto a
z:
	aI = Fn10718(m, S)
	a = m.M
	if aI != 0 {
		g = aI
		goto i
	}
	h = 1333
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
J:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
af:
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + 1
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	k = U
	q = T
	aV = b + 64
	aW = 3
	goto K
}
func Fn11557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, B, a7, o, U, C, V, D, W, E, X, F, Y, G, a8 int32
	var a9, H, Z, I, aa, J, ab, K, ac, p, ba, bb, bc, L, bd, be int32
	var ad, ae, N, af, O, bf, ag, ah, P, g, h, bg, bh, bi, bj, ai int32
	var aj, ak, al, bk, bl, bm, bn, Q, bo, j, am, an, bp, bq, br, ao int32
	var d, bs, ap, bt, aq, bu, bv, e, q, ar, bw, bx, R, S, as, at int32
	var au, av, aw, i, k, ax, ay, c, az, aA, aB, aC, by, aD, bz, aE int32
	var bA, bB, aF, aG, aH, aI, aJ, aK, aL, aM, bC, T, r, aN, f, s int32
	var aO, aP, t, aQ, aR, u, aS, aT, v, aU, aV, l, w, bD, bE, bF int32
	var x, aW, aX, y, aY, aZ, z, a0, a1, A, a2, a3, a4, n int32
	var a5, bG, bH int64
	_, _ = bc, bF
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	B = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	bG = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto o
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	ba = m.G12
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, p+104287, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a4 = m.G1
	Fn11364(m, a4+73705, 289, a4+2380)
	a = m.M
	n = 0
e:
	m.G0 = b + 112
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21920
	bD = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+104287, b+32)
	a = m.M
	goto c
C:
	l = h + 2
	goto a
D:
	l = h + 3
	goto a
f:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[235])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[236])))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bn, Q, bo)
	a = m.M
	if j == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		d = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
	d = j
s:
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[237])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aq == 0 {
		goto F
	}
	bu = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = bu
G:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto H
	}
	if 1073741823 < q {
		goto t
	}
	ar = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = m.G21
	if bw == bx {
		goto I
	}
	aw = b + 64 | 4
	i = 0
	k = e
	ax = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ay = 0
	c = Fn11362(m, k, aw, ax, ay)
	a = m.M
	if i == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if c == 0 {
		goto k
	}
	by = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[238])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aE == 0 {
		goto K
	}
	bA = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, al)
	a = m.M
	aF = bA
L:
	aG = 0
	if aF < aG {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH <= 1073741823 {
		goto N
	}
	f = c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		n = f
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		n = f
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = f
	goto e
v:
	ad = 0
	ae = (ad - l2) & 3
	if ae == ad {
		P = l2
		goto O
	}
	N = b + 96 + l2<<2
	af = ae
	O = l2
P:
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if bf == 0 {
		l = O
		goto a
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		N = N + 4
		af = ah
		O = ag
		goto P
	}
	P = ag
O:
	if uint32(l2+-1) < 3 {
		goto f
	}
	g = b + 96 + P<<2
	h = P
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if bg == 0 {
		l = h
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bh != 0 {
		goto R
	}
	l = h + 1
	goto a
z:
	L = 0
	bd = m.G1
	be = Fn11492(m, l3, U, b+64, L, b+96, l2, o, bd+73820, L)
	a = m.M
	if be < L {
		goto c
	}
	goto v
o:
	if l2 != 4 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto f
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = 0
	a8 = m.G1
	a9 = Fn11492(m, l3, U, b+64, G, b+96, l2, o, a8+73820, G)
	a = m.M
	if a9 < G {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto v
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	goto q
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto r
R:
	bi = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bi == 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bj == 0 {
		goto D
	}
	ai = 4
	aj = h + ai
	if aj != ai {
		g = g + 16
		h = aj
		goto Q
	}
	goto f
w:
	if 1073741823 < T {
		f = r
		goto b
	}
	aN = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = r
	goto b
M:
	aM = m.G1
	Fn11364(m, aM+73705, 291, aM+2380)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	T = bC
	r = aG
	goto w
k:
	aL = m.G1
	Fn11364(m, aL+73705, 290, aL+2380)
	a = m.M
	f = 0
	goto b
E:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto aa
	}
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, an, bq)
	a = m.M
	if br == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ao = Fn11367(m, Q)
	a = m.M
	if ao == 0 {
		goto k
	}
	d = ao
	goto s
F:
	bv = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = bv
	goto G
H:
	if 1073741823 < q {
		goto x
	}
	aJ = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = m.G1
	Fn11364(m, aK+73705, 290, aK+2380)
	a = m.M
	f = 0
	goto b
I:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aw = b + 64
	i = S
	k = R
	ax = 4
	goto J
K:
	bB = m.Env.PyObject_SetAttr(m, c, aD, al)
	a = m.M
	aF = bB
	goto L
N:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	T = aI
	r = c
	goto w
}
func Fn11885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aY, c, aZ, C, D, T, a0, a1, j, s, a2, a3, a4, t, U int32
	var p, V, b, W, a5, a6, X, Y, Z, aa, a7, a8, a9, ba, E, f int32
	var bb, bc, bd, be, ab, ac, ad, ae, bf, u, af, bg, F, ag, bh, bi int32
	var ah, ai, bj, bk, bl, bm, bn, aj, G, bo, bp, H, ak, al, am, an int32
	var bq, br, bs, bt, bu, ao, I, bv, bw, q, bx, v, J, ap, by, h int32
	var bz, bA, bB, aq, e, d, bC, ar, bD, as, at, au, bE, av, aw, bF int32
	var bG, ax, bH, ay, az, bI, bJ, aA, aB, bK, aC, bL, aD, bM, aE, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, k, i, bX, aF, w, x, aG int32
	var aH, o, aI, bY, K, y, L, N, aJ, l, aK, aL, aM, g, aN, aO int32
	var aP, z, O, P, aQ, n, A, aR, aS, aT, aU, B, bZ, b0, b1, aV int32
	var r int32
	var b2, b3, b4, aW, Q, b5, b6, aX, R int64
	_, _, _ = a4, bV, b1
	S = 0
	aY = m.G0
	c = aY - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = S
	aZ = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = b2
	if l3 == S {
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
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B + 68524
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, B+104287, c+16)
	a = m.M
a:
	aV = m.G1
	Fn11626(m, aV+68516, 705, aV+2932)
	a = m.M
	r = 0
f:
	m.G0 = c + 96
	return r
B:
	if j == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
C:
	b = p
	W = 8
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = m.G28
	if a5 != a6 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X&1 == 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		f = b
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
	f = b
q:
	bb = m.G9
	if f == bb {
		goto r
	}
	bc = m.G10
	if f == bc {
		goto r
	}
	bd = m.G5
	if f != bd {
		goto G
	}
r:
	be = m.G9
	ac = base.B2i32(f == be)
H:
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
	bf = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[240])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 0 {
		goto I
	}
	bg = m.G28
	if af != bg {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F&1 == 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
K:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[241])))
	e = bi
	d = b
L:
	bC = m.G5
	if e == bC {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ar) {
		goto M
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = bD * (1 - ar&3)
	if as != 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		k = e
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
	k = e
	i = d
c:
	if k == 0 {
		aF = i
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	y = k
	L = i
	N = bX
O:
	if 1073741823 < N {
		l = y
		goto g
	}
	aJ = N + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ
	if aJ != 0 {
		l = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = y
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		g = l
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		g = l
		goto d
	}
	aM = l
P:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = aM
d:
	aN = W + -1
	if aN != 0 {
		b = g
		W = aN
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		n = g
		goto m
	}
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	z = g
	O = g
	P = aP
Q:
	if 1073741823 < P {
		n = z
		goto m
	}
	aQ = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	if aQ != 0 {
		n = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	n = z
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if A == 0 {
		r = n
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		r = n
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		r = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = n
	goto f
o:
	if l2 != 1 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = t
	p = t
	goto j
p:
	a0 = m.G1
	a1 = Fn11780(m, l3, l1+l2<<2, c+80, c+92, l2, C, a0+68524)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if a1 < 0 {
		goto B
	}
	if l2 != 0 {
		p = j
		goto j
	}
	if j != 0 {
		p = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s + 68524
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s + 104833
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+104287, c+48)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	y = d
	L = d
	N = K
	goto O
b:
	aI = m.G1
	Fn11626(m, aI+68516, o, aI+2932)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	z = 0
	O = b
	P = bY
	goto Q
v:
	if E != 0 {
		f = E
		goto q
	}
	o = 707
	goto b
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[240])))
	ba = m.Env.PyNumber_And(m, b, a9)
	a = m.M
	E = ba
	goto v
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X&2 == 0 {
		aa = Z
		goto T
	}
	aa = 1073741824 - Z
T:
	a7 = m.Env.PyLong_FromLong(m, aa&1)
	a = m.M
	E = a7
	goto v
w:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		o = w
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		o = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = w
	goto b
G:
	ab = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto H
	}
	w = 707
	x = f
	goto w
t:
	w = 708
	x = aF
	goto w
U:
	bW = m.Env.PyNumber_Xor(m, h, aq)
	a = m.M
	k = bW
	i = h
	goto c
h:
	if h != 0 {
		goto V
	}
	o = 708
	goto b
W:
	by = m.Env.PyLong_FromLong(m, int32(uint32(G)>>1))
	a = m.M
	h = by
	goto h
I:
	bp = m.G28
	if af != bp {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H&1 == 0 {
		goto X
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak <= 1073741823 {
		goto Y
	}
	g = b
	goto d
k:
	bo = m.Env.PyNumber_Rshift(m, b, u)
	a = m.M
	h = bo
	goto h
J:
	ah = F & 2
	ai = int32(uint32(F) >> 3)
	if ai == 1 {
		goto Z
	}
	if ai != 2 {
		goto aa
	}
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	aW = b3<<30 | b4
	if ah != 0 {
		goto ab
	}
	Q = aW
ac:
	if Q < 0 {
		goto k
	}
	bj = m.Env.PyLong_FromLongLong(m, int64(uint64(Q)>>1))
	a = m.M
	h = bj
	goto h
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah != 0 {
		goto ad
	}
	G = aj
ae:
	if 0 <= G {
		goto W
	}
	goto k
aa:
	bk = m.G28
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, u)
	a = m.M
	h = bn
	goto h
ab:
	Q = 0 - aW
	goto ac
ad:
	G = 0 - aj
	goto ae
x:
	if 1073741823 < J {
		g = v
		goto d
	}
	ap = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		g = v
		goto d
	}
	aM = v
	goto P
i:
	if q != 0 {
		goto af
	}
	o = 710
	goto b
ag:
	bw = m.Env.PyLong_FromLong(m, int32(uint32(I)>>1))
	a = m.M
	q = bw
	goto i
n:
	bv = m.Env.PyNumber_InPlaceRshift(m, b, u)
	a = m.M
	q = bv
	goto i
X:
	am = H & 2
	an = int32(uint32(H) >> 3)
	if an == 1 {
		goto ah
	}
	if an != 2 {
		goto ai
	}
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	aX = b5<<30 | b6
	if am != 0 {
		goto aj
	}
	R = aX
ak:
	if R < 0 {
		goto n
	}
	bq = m.Env.PyLong_FromLongLong(m, int64(uint64(R)>>1))
	a = m.M
	q = bq
	goto i
Y:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	v = b
	J = al
	goto x
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am != 0 {
		goto al
	}
	I = ao
am:
	if 0 <= I {
		goto ag
	}
	goto n
ai:
	br = m.G28
	bs = *(*int32)(unsafe.Add(a, uint32(br)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+48))
	bu = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, b, u)
	a = m.M
	q = bu
	goto i
aj:
	R = 0 - aX
	goto ak
al:
	I = 0 - ao
	goto am
af:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	v = q
	J = bx
	goto x
V:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = m.G28
	bB = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[241])))
	if bz != bA {
		goto U
	}
	e = aq
	d = h
	goto L
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)+48))
	if aA == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if aB == 0 {
		goto e
	}
	bK = m.G37
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if bK == aC {
		goto an
	}
	k = aC
	i = d
	goto c
y:
	bH = m.G28
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+48))
	if ay == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if az == 0 {
		goto l
	}
	bI = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	k = bI
	i = d
	goto c
M:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bG&1 == 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto ao
	}
	l = d
	goto g
N:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(au) {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = bE * (1 - au&3)
	if av != 0 {
		goto ap
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto aq
	}
	l = d
	goto g
ap:
	bF = m.Env.PyLong_FromSsize_t(m, av^as)
	a = m.M
	k = bF
	i = d
	goto c
aq:
	K = aw + 1
	goto u
ao:
	K = ax + 1
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 94
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 80
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, bS+104678, c)
	a = m.M
	aF = d
	goto t
an:
	bL = m.G37
	aD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aD {
		goto e
	}
	bM = m.G37
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = aE
	if aE != 0 {
		goto e
	}
	bN = m.G37
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto e
}
func Fn12142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, ab, bh, y, ac, L, ad, N, ae, O, bi, bj, P, af, Q int32
	var ag, z, bk, bl, bm, R, bn, bo, ah, S, T, ai, bp, aj, ak, U int32
	var i, j, bq, br, bs, bt, al, c, g, am, an, ao, bu, bv, q, ap int32
	var aq, bw, bx, d, ar, as, at, au, av, by, bz, aw, ax, ay, r, bA int32
	var az, bB, V, A, B, C, aA, D, e, s, f, h, bC, bD, aB, bE int32
	var W, aC, X, aD, Y, aE, Z, aF, aG, bF, bG, bH, aH, aI, aJ, E int32
	var k, aK, aL, aM, aN, bI, bJ, F, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aa, t, u, v, aZ, a0, a1, a2, a3, l, n, a4, o int32
	var p, a5, a6, G, a7, a8, H, a9, ba, w, I, bK, bL, bM, J, bb int32
	var bc, K, bd, be, bf, x int32
	var bN int64
	_, _ = bm, bM
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 10925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21920
	bk = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+104287, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bf = m.G1
	Fn12032(m, bf+10898, 165, bf+2742)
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
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 10925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21920
	bK = m.G12
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, I+104287, b+32)
	a = m.M
	goto c
G:
	w = i + 2
	goto a
H:
	w = i + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
I:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
J:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), ao)
	a = m.M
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
	if q == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if d == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G32
	if av == by {
		goto L
	}
	bz = m.G31
	if av != bz {
		goto M
	}
L:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto N
	}
	D = 0
	e = d
	s = 0
i:
	f = 0
	h = D
j:
	if s != 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G32
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC != bD {
		goto P
	}
	if aB <= h {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if aC < 1073741824 {
		Y = W
		aE = aC
		goto t
	}
	Z = W
u:
	E = h + 1
	k = Z
Q:
	if f == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aN = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, bJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if F != 0 {
		goto S
	}
	t = k
	u = 172
	v = e
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		l = t
		n = u
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		l = t
		n = u
		goto b
	}
	a1 = t
	a2 = u
	a3 = v
T:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	l = a1
	n = a2
b:
	a4 = m.G1
	Fn12032(m, a4+10898, n, a4+2742)
	a = m.M
	o = l
	p = 0
x:
	if o == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		x = p
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		x = p
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		x = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = p
	goto e
y:
	ah = (2 - l2) & 3
	if ah == 0 {
		U = l2
		goto U
	}
	S = l2
	T = b + 56 + l2<<2
	ai = ah
V:
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if bp == 0 {
		w = S
		goto a
	}
	aj = S + 1
	ak = ai + -1
	if ak != 0 {
		S = aj
		T = T + 4
		ai = ak
		goto V
	}
	U = aj
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = U
	j = b + 56 + U<<2
W:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		w = i
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto X
	}
	w = i + 1
	goto a
D:
	R = 0
	bn = m.G1
	bo = Fn12116(m, l3, ac, b+64, R, b+56, l2, y, bn+10925, R)
	a = m.M
	if bo < R {
		goto c
	}
	goto y
n:
	if l2 != 2 {
		goto F
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto f
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = 0
	bi = m.G1
	bj = Fn12116(m, l3, ac, b+64, O, b+56, l2, y, bi+10925, O)
	a = m.M
	if bj < O {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto o
X:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto H
	}
	al = i + 4
	if al != 2 {
		i = al
		j = j + 16
		goto W
	}
	goto f
s:
	l = 0
	n = 171
	goto b
z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aY = 171
	aa = 0
	if r == aa {
		l = aa
		n = aY
		goto b
	}
	t = aa
	u = aY
	v = r
	goto w
K:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	aU = 171
	aV = 0
	if aT != 0 {
		l = aV
		n = aU
		goto b
	}
	a1 = aV
	a2 = aU
	a3 = g
	goto T
B:
	if 1073741823 < V {
		D = A
		e = B
		s = C
		goto i
	}
	aA = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		D = A
		e = B
		s = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = A
	e = B
	s = C
	goto i
M:
	r = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if r == 0 {
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if az == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	V = bB
	A = -1
	B = r
	C = az
	goto B
N:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 0
	V = ax
	A = ay
	B = d
	C = ay
	goto B
g:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		o = f
		p = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
	o = f
	p = c
	goto x
O:
	aF = m.T0[s].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aF != 0 {
		E = h
		k = aF
		goto Q
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto g
	}
	bF = m.G23
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn12054(m, aG, bG)
	a = m.M
	if bH != 0 {
		goto ac
	}
	t = f
	u = 171
	v = e
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
	Z = Y
	goto u
P:
	if aB <= h {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		Z = X
		goto u
	}
	Y = X
	aE = aD
	goto t
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		f = k
		h = E
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		f = k
		h = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = k
	h = E
	goto j
}
func Fn12174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, a4, C, D, R, E, a5, a6, l, w, a7, a8, a9, x int32
	var S, j, ba, T, bb, U, bc, y, bd, be, bf, V, W, bg, d, X int32
	var bh, Y, bi, Z, bj, bk, o, bl, bm, n, aa, ab, ac, ad, ae, af int32
	var bn, ag, bo, ah, bp, bq, c, ai, br, bs, bt, aj, F, ak, al, am int32
	var an, bu, bv, bw, bx, by, ao, G, bz, ap, H, aq, ar, as, at, bA int32
	var q, I, J, z, au, e, av, bB, K, bC, r, aw, ax, bD, bE, bF int32
	var ay, az, L, aA, f, bG, aB, bH, aC, bI, bJ, g, A, aD, bK, bL int32
	var N, O, aE, aF, aG, aH, s, p, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, h, i, aU, t, u, aV, aW, aX, aY, k, B, aZ int32
	var a0, a1, v int32
	var bM, bN, bO, a2, P int64
	_, _ = a9, bf
	Q = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a4 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	if l3 == Q {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 44753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104833
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+104287, b)
	a = m.M
b:
	a1 = m.G1
	Fn12032(m, a1+44734, 413, a1+2742)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
n:
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
A:
	bh = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[250])))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if Z == 0 {
		goto B
	}
	bj = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	o = bj
C:
	if o == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	n = m.Env.PyObject_VectorcallMethod(m, bm, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if n == 0 {
		goto c
	}
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[252])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == 0 {
		goto E
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, ag)
	a = m.M
	c = bp
F:
	ai = 418
	if c != 0 {
		goto G
	}
	h = 0
	i = ai
a:
	aU = m.G1
	Fn12032(m, aU+44734, i, aU+2742)
	a = m.M
	t = h
	u = 0
H:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if t == 0 {
		k = u
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		k = u
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		k = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = k
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		v = k
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = k
	goto d
I:
	bg = m.Env.PyObject_GetAttr(m, j, T)
	a = m.M
	d = bg
	goto n
J:
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	ba = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[249])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if U == 0 {
		goto I
	}
	bc = m.T0[U].(func(*base.Module, int32, int32) int32)(m, j, T)
	a = m.M
	d = bc
	goto n
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	j = x
	goto h
m:
	E = 0
	a5 = m.G1
	a6 = Fn12116(m, l3, l1+l2<<2, b+56, E, b+52, l2, C, a5+44753, E)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < E {
		goto J
	}
	if l2 != 0 {
		j = l
		goto h
	}
	if l != 0 {
		j = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 44753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104833
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+104287, b+32)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
s:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	h = aS
	i = aT
	goto a
i:
	bG = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[253])))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aC == 0 {
		goto M
	}
	bI = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	g = bI
N:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto O
	}
	if 1073741823 < A {
		goto t
	}
	aD = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = m.G21
	if bK == bL {
		goto P
	}
	s = g
	p = 0
	aI = b + 60
	aJ = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aK = Fn12026(m, s, aI, aJ)
	a = m.M
	if p == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if aK == 0 {
		goto R
	}
	t = e
	u = aK
	goto H
S:
	if 1073741823 < I {
		h = 0
		i = ai
		goto a
	}
	az = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	L = 0
	aA = 418
	if az == L {
		aR = c
		aS = L
		aT = aA
		goto s
	}
	h = L
	i = aA
	goto a
f:
	av = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[254])))
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[255])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bB, K, bC)
	a = m.M
	if r == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		f = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	f = r
	goto i
v:
	if 1073741823 < J {
		e = z
		goto f
	}
	au = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		e = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = z
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto S
	}
	J = I
	z = q
	goto v
U:
	bA = m.Env.PyLong_FromLong(m, int32(uint32(G)>>16))
	a = m.M
	q = bA
	goto g
c:
	at = m.G1
	Fn12032(m, at+44734, 417, at+2742)
	a = m.M
	k = 0
	goto e
B:
	bk = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	o = bk
	goto C
D:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto c
	}
	H = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		ar = H
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq
V:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
E:
	bq = m.Env.PyObject_GetAttr(m, n, ag)
	a = m.M
	c = bq
	goto F
G:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G28
	bt = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[256])))
	if br != bs {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F&1 == 0 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak <= 1073741823 {
		goto X
	}
	e = c
	goto f
k:
	bz = m.Env.PyNumber_Rshift(m, c, aj)
	a = m.M
	q = bz
	goto g
W:
	am = F & 2
	an = int32(uint32(F) >> 3)
	if an == 1 {
		goto Y
	}
	if an != 2 {
		goto Z
	}
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a2 = bN<<30 | bO
	if am != 0 {
		goto aa
	}
	P = a2
ab:
	if P < 0 {
		goto k
	}
	bu = m.Env.PyLong_FromLongLong(m, int64(uint64(P)>>16))
	a = m.M
	q = bu
	goto g
X:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	J = al
	z = c
	goto v
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != 0 {
		goto ac
	}
	G = ao
ad:
	if 0 <= G {
		goto U
	}
	goto k
Z:
	bv = m.G28
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+48))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+48))
	by = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	q = by
	goto g
aa:
	P = 0 - a2
	goto ab
ac:
	G = 0 - ao
	goto ad
T:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto w
	}
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ax, bE)
	a = m.M
	if bF != 0 {
		goto ae
	}
	h = e
	i = 419
	goto a
w:
	ay = Fn12039(m, K)
	a = m.M
	if ay != 0 {
		f = ay
		goto i
	}
	h = e
	i = 419
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
M:
	bJ = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	g = bJ
	goto N
O:
	if A <= 1073741823 {
		goto af
	}
	h = e
	i = 419
	goto a
P:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	s = N
	p = O
	aI = b + 56
	aJ = 2
	goto Q
R:
	h = e
	i = 419
	goto a
af:
	aP = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	aQ = 419
	if aP != 0 {
		h = e
		i = aQ
		goto a
	}
	aR = f
	aS = e
	aT = aQ
	goto s
}
