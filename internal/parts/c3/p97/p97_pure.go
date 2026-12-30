//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p96"
	"unsafe"
)

func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, c, B, ar, d, as, at, au, av, C int32
	var aw, D, p, E, q, r, F, G, s, H, ax, g, I, t, u, J int32
	var ay, K, v, f, az, aA, aB, k, w, L, x, N, aC, O, y, P int32
	var aD, Q, h, z, aE, A, aF, R, S, T, l, U, V, aG, aH, aI int32
	var W, aJ, aK, aL, i, X, Y, aM, Z, aa, ab, n, ac, ad, j, ae int32
	var af, aN, ag, ah, ai, o, aj, ak, e int32
	_ = aL
	al = m.G0
	b = al - 32
	m.G0 = b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	if am == 0 {
		goto o
	}
	ao = m.G1
	ap = m.G22
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+46668)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	ar = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l1 == d {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if au&64 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if -1 < C {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aw&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aF = Fn577(m, c)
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
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aF {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aj = Fn561(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 1 {
		goto w
	}
	e = ak
	goto a
e:
	Fn578(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	if aH != aI {
		goto x
	}
	W = Fn574(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	e = j
	goto a
f:
	aE = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aE
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	ax = m.G18
	g = base.B2i32(d == ax)
	goto b
z:
	u = d + 16
	J = t
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ay {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aB&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aD = m.G18
	if f == aD {
		h = k
		goto d
	}
	goto c
L:
	Fn566(m, l0)
	a = m.M
	goto e
x:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	aL = m.Env.PyObject_GetOptionalAttr(m, c, aK, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	ab = 0
	n = Fn539(m, i, b|4, aa+base.B2i32(l3 != ab)|-2147483648, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = n
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	ag = 0
	ah = Fn560(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 1 {
		e = ai
		goto a
	}
	Fn562(m, ah, ai, 0)
	a = m.M
	e = ag
	goto a
w:
	Fn562(m, aj, ak, 0)
	a = m.M
	e = o
	goto a
}
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cc, b, cd, aj, ak, aE, al, ce, cf, x, T, cg, ch, ci, U int32
	var aF, E, aG, V, aH, cj, aI, aJ, J, ck, W, cl, cm, cn, aK, aL int32
	var am, co, aM, aN, aO, aP, aQ, aR, c, aS, cp, X, cq, aT, cr, aU int32
	var cs, ct, i, aV, Y, aW, cu, aX, aY, F, cv, cw, aZ, a0, a1, a2 int32
	var s, a3, a4, cx, K, cy, cz, cA, cB, cC, q, a5, a6, a7, a8, cD int32
	var cE, an, cF, cG, cH, L, Z, a9, ao, ba, bb, cI, cJ, bc, G, bd int32
	var be, bf, cK, cL, e, bg, bh, cM, bi, ap, cN, bj, cO, cP, r, cQ int32
	var bk, cR, bl, cS, cT, f, bm, aq, bn, bo, ar, cU, bp, bq, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, aa, c6, ab, as, br, d, N int32
	var c7, c8, c9, bs, h, at, bt, da, bu, db, au, dc, bv, av, dd, de int32
	var bw, df, dg, dh, di, bx, t, by, bz, dj, bA, dk, bB, dl, dm, y int32
	var bC, bD, g, bE, bF, aw, dn, bG, bH, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, ac, dz, ax, ad, bI, o, dA, dB, dC, p, bJ, ay int32
	var dD, dE, dF, bK, dG, dH, dI, bL, az, aA, aB, aC, bM, ae, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, af, ag, ah, bX, O, P, H, Q int32
	var R, bY, bZ, j, k, l, n, b0, b1, z, A, B, b2, b3, u, v int32
	var w, b4, C, I, D, b5, b6, b7, b8, ai, b9, ca, S int32
	var dJ, cb int64
	_, _, _, _, _ = ci, ck, cn, cv, cJ
	aD = 0
	cc = m.G0
	b = cc - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	cd = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(cd)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	if l3 == aD {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto c
	}
	if aj == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 104833
	cl = m.G12
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, W+104287, b)
	a = m.M
c:
	aR = m.G1
	Fn543(m, aR+87263, 394, aR+1637)
	a = m.M
	S = 0
d:
	m.G0 = b + 96
	return S
e:
	if D == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto h
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		S = C
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		S = C
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ca
	if ca != 0 {
		S = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	S = C
	goto d
a:
	b4 = m.G1
	Fn543(m, b4+87263, w, b4+1637)
	a = m.M
	C = 0
	I = u
	D = v
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		X = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aS + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = cp
N:
	cq = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[5])))
	cr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aU == 0 {
		goto O
	}
	cs = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, X, aT)
	a = m.M
	i = cs
P:
	if i != 0 {
		goto Q
	}
	u = c
	v = 0
	w = 395
	goto a
r:
	am = 0
	co = *(*int32)(unsafe.Add(a, uint32(V)+152))
	aM = m.T0[co].(func(*base.Module, int32, int32) int32)(m, V, am)
	a = m.M
	if aM != 0 {
		c = aM
		goto q
	}
	aN = 394
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		u = aO
		v = am
		w = aN
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	u = aQ
	v = am
	w = aN
	goto a
R:
	if x == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
i:
	aG = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	if aH < 1 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if cj != 12 {
		goto r
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4]))) = aJ
	J = *(*int32)(unsafe.Add(a, uint32(aI+875540+aJ<<2)+2096))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ck = m.Env.PyObject_Init(m, J, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	c = J
	goto q
n:
	if l2 != 1 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aF + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	E = U
	goto i
o:
	al = 0
	ce = m.G1
	cf = Fn672(m, l3, l1+l2<<2, b+64, al, b+60, l2, aj, ce+87816, al)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cf < al {
		goto R
	}
	if l2 != 0 {
		E = x
		goto i
	}
	if x != 0 {
		E = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 104833
	cg = m.G12
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, T+104287, b+32)
	a = m.M
	goto c
L:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto o
O:
	ct = m.Env.PyObject_GetAttr(m, X, aT)
	a = m.M
	i = ct
	goto P
Q:
	aV = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	if aW < 1 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if cu != 20 {
		goto s
	}
	aX = m.G1
	aY = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[7]))) = aY
	F = *(*int32)(unsafe.Add(a, uint32(aX+875540+aY<<2)+2132))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(F))) = cb
	cv = m.Env.PyObject_Init(m, F, Y)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	s = F
U:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
W:
	cx = m.G2
	K = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	cC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	q = Fn698(m, cy, cx+177, cz, s, cA, cB, cC)
	a = m.M
	if q == 0 {
		L = s
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto t
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+60)))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(cE)
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	if cD == an {
		goto X
	}
	cF = m.G1
	cG = m.G22
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+46668)
	a = m.M
	bd = an
Y:
	j = bd
	k = q
	l = 0
	n = 395
b:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		z = j
		A = l
		B = n
		goto k
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		z = j
		A = l
		B = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = j
	A = l
	B = n
k:
	if z == 0 {
		u = c
		v = A
		w = B
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		u = c
		v = A
		w = B
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		u = c
		v = A
		w = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = c
	v = A
	w = B
	goto a
f:
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if P == 0 {
		z = O
		A = Q
		B = R
		goto k
	}
	j = O
	k = P
	l = Q
	n = R
	goto b
g:
	bX = 0
	O = bX
	P = af
	H = ag
	Q = bX
	R = ah
	goto f
Z:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[12])))
	e = m.Env.PyUnicode_Join(m, cL, G)
	a = m.M
	if e != 0 {
		goto aa
	}
	af = 0
	ag = G
	ah = 395
	goto g
X:
	cI = m.G5
	cJ = Fn561(m, q, cI, b+64)
	a = m.M
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(bc)
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G != 0 {
		goto Z
	}
	bd = bc
	goto Y
j:
	Z = 395
	a9 = m.G1
	Fn543(m, a9+26473, Z, a9+1637)
	a = m.M
	ao = 0
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		af = ao
		ag = i
		ah = Z
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bb
	if bb != 0 {
		af = ao
		ag = i
		ah = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	af = ao
	ag = i
	ah = Z
	goto g
s:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+152))
	aZ = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, Y, 0)
	a = m.M
	if aZ != 0 {
		s = aZ
		goto U
	}
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		L = a0
		goto j
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	L = a2
	goto j
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	cM = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[13])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bj == 0 {
		goto ab
	}
	cO = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ap, bi)
	a = m.M
	r = cO
ac:
	if r != 0 {
		goto ad
	}
	u = c
	v = e
	w = 396
	goto a
ab:
	cP = m.Env.PyObject_GetAttr(m, ap, bi)
	a = m.M
	r = cP
	goto ac
ad:
	cQ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14])))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bl == 0 {
		goto ae
	}
	cS = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, r, bk)
	a = m.M
	f = cS
af:
	bm = 396
	aq = 0
	if f == aq {
		j = aq
		k = r
		l = e
		n = bm
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cU = m.G27
	if ar != cU {
		goto ag
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp <= 1073741823 {
		goto ah
	}
	d = f
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto ai
	}
	c7 = m.G1
	c8 = m.G6
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+43478)
	a = m.M
	j = aq
	k = d
	l = e
	n = bm
	goto b
ae:
	cT = m.Env.PyObject_GetAttr(m, r, bk)
	a = m.M
	f = cT
	goto af
z:
	O = 0
	P = bU
	H = bV
	Q = e
	R = bW
	goto f
A:
	if 1073741823 < as {
		d = ab
		goto l
	}
	br = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		d = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = ab
	goto l
ag:
	cV = m.G28
	if ar != cV {
		goto aj
	}
	cW = m.G28
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+44))
	cY = m.T0[cX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aa = cY
B:
	if aa != 0 {
		goto ak
	}
	bU = 0
	bV = f
	bW = 396
	goto z
ah:
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	ab = f
	as = bq
	goto A
aj:
	cZ = m.G29
	if ar == cZ {
		c0 = m.G29
		c1 = *(*int32)(unsafe.Add(a, uint32(c0)+44))
		c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aa = c2
		goto B
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	c5 = m.Env.PyObject_Format(m, f, c4)
	a = m.M
	aa = c5
	goto B
ak:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aa
	as = c6
	goto A
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bs + 1
al:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		bT = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bt {
		bu = at
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bt + 1
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = da
am:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bu
	db = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[16])))
	dc = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bv == 0 {
		goto an
	}
	av = 396
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+11065)
	a = m.M
	if de != 0 {
		j = h
		k = d
		l = e
		n = av
		goto b
	}
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, au, h, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bw != 0 {
		t = bw
		goto D
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		j = h
		k = d
		l = e
		n = av
		goto b
	}
	dg = m.G1
	dh = m.G19
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+43629)
	a = m.M
	j = h
	k = d
	l = e
	n = av
	goto b
C:
	O = 0
	P = d
	H = bT
	Q = e
	R = 396
	goto f
D:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	dj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[17])))
	dk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bB == 0 {
		goto ao
	}
	dl = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, t, bA)
	a = m.M
	y = dl
ap:
	if y == 0 {
		bT = t
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	g = Fn539(m, y, b+64|4, -2147483648, 0)
	a = m.M
	if g != 0 {
		goto aq
	}
	j = y
	k = d
	l = e
	n = 396
	goto b
an:
	bx = m.Env.PyObject_Call(m, au, h, int32(0))
	a = m.M
	if bx != 0 {
		t = bx
		goto D
	}
	j = h
	k = d
	l = e
	n = 396
	goto b
ao:
	dm = m.Env.PyObject_GetAttr(m, t, bA)
	a = m.M
	y = dm
	goto ap
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dn = m.G27
	if aw != dn {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if bG <= 1073741823 {
		goto as
	}
	o = g
m:
	dA = m.G5
	if e != dA {
		p = e
		goto at
	}
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[18])))
	p = dC
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ + 1
au:
	ay = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	dG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	az = 25
	aA = 31
	aB = 2
	aC = 7
	bM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ae = Fn666(m, b+64, 6, dG+dH+dI+4, bL<<(uint(az)%32)>>(uint(aA)%32)+int32(uint32(bL)>>(uint(aB)%32))&aC|(bK<<(uint(az)%32)>>(uint(aA)%32)+int32(uint32(bK)>>(uint(aB)%32))&aC)|(bM<<(uint(az)%32)>>(uint(aA)%32)+int32(uint32(bM)>>(uint(aB)%32))&aC))
	a = m.M
	if ae != 0 {
		goto av
	}
	O = o
	P = d
	H = p
	Q = e
	R = 396
	goto f
H:
	if 1073741823 < ax {
		o = ad
		goto m
	}
	bI = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		o = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = ad
	goto m
ar:
	do = m.G28
	if aw != do {
		goto aw
	}
	dp = m.G28
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ac = dr
I:
	if ac != 0 {
		goto ax
	}
	bU = d
	bV = g
	bW = 396
	goto z
as:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	ax = bH
	ad = g
	goto H
aw:
	ds = m.G29
	if aw == ds {
		dt = m.G29
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ac = dv
		goto I
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[15])))
	dy = m.Env.PyObject_Format(m, g, dx)
	a = m.M
	ac = dy
	goto I
ax:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = dz
	ad = ac
	goto H
av:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto K
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		C = ae
		I = c
		D = e
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		C = ae
		I = c
		D = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = ae
	I = c
	D = e
	goto e
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cl, b, aE, L, aF, aj, aG, ak, aH, al, aI, cm, cn, am, aJ int32
	var an, aK, ao, aL, N, co, cp, cq, cr, cs, aM, aN, ap, aq, ct, ar int32
	var as, p, q, cu, cv, cw, cx, aO, aP, at, aQ, c, cy, cz, r, aR int32
	var cA, cB, d, au, z, aS, aT, aU, cC, cD, A, B, aV, aW, av, aw int32
	var aX, aY, O, h, j, P, g, aZ, a0, a1, a2, cE, a3, cF, a4, cG int32
	var cH, f, a5, a6, ax, cI, cJ, s, a7, ay, a8, a9, ba, e, bb, bc int32
	var bd, cK, be, bf, bg, bh, cL, bi, bj, bk, bl, bm, cM, cN, Q, C int32
	var bn, bo, bp, bq, cO, br, az, cP, bs, D, k, bt, bu, E, bv, R int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, cQ, cR, aA, aB, bF, bG, bH int32
	var bI, t, bJ, F, bK, S, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var T, G, U, V, W, bV, bW, X, Y, Z, aa, bX, bY, H, ab, I int32
	var bZ, aC, b0, u, v, b1, w, x, y, b2, b3, l, n, o, b4, b5 int32
	var b6, b7, i, ac, b8, b9, ad, ca, cb, ae, cc, cd, J, af, cS, cT int32
	var cU, ag, ce, cf, ah, cg, ch, ai, ci, cj, ck, K int32
	var cV, cW int64
	_, _ = cq, cU
	aD = 0
	cl = m.G0
	b = cl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == aD {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto w
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 69755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 21920
	co = m.G12
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, N+104287, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	ck = m.G1
	Fn868(m, ck+69736, 96, ck+2649)
	a = m.M
	K = 0
f:
	m.G0 = b + 96
	return K
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 69755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21920
	cS = m.G12
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, af+104287, b+32)
	a = m.M
	goto d
S:
	J = q + 2
	goto b
T:
	J = q + 3
	goto b
U:
	J = l2 + aq
	goto b
g:
	aP = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cy = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[24])))
	r = Fn854(m, cz, b+64, 1)
	a = m.M
	if r != 0 {
		goto V
	}
	aR = m.G1
	Fn868(m, aR+69736, 99, aR+2649)
	a = m.M
	i = 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		K = i
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cc {
		K = i
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cd
	if cd != 0 {
		K = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	K = i
	goto f
z:
	aM = 3
	aN = l2 & aM
	if aN == aM {
		as = l2
		goto W
	}
	ap = b + 80 + l2<<2
	aq = 0
X:
	ct = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ct == 0 {
		goto U
	}
	ar = aq + 1
	if aN^ar != 3 {
		ap = ap + 4
		aq = ar
		goto X
	}
	as = l2 + ar
W:
	if uint32(l2) < 3 {
		goto g
	}
	p = b + 80 + as<<2
	q = as
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if cu == 0 {
		J = q
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cv != 0 {
		goto Z
	}
	J = q + 1
	goto b
P:
	cr = m.G1
	cs = Fn1009(m, l3, aF, b+64, b+80, l2, L, cr+69755)
	a = m.M
	if cs < 0 {
		goto d
	}
	goto z
w:
	if l2 != 3 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto g
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	cm = m.G1
	cn = Fn1009(m, l3, aF, b+64, b+80, l2, L, cm+69755)
	a = m.M
	if cn < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto z
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto x
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto y
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cw == 0 {
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cx == 0 {
		goto T
	}
	aO = q + 4
	if aO != 3 {
		p = p + 16
		q = aO
		goto Y
	}
	goto g
V:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[23])))
	d = Fn855(m, r, cB)
	a = m.M
	if d != 0 {
		goto ag
	}
	au = 0
	T = au
	G = r
	U = 99
	V = au
	W = au
A:
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if V == 0 {
		H = T
		ab = U
		I = W
		goto m
	}
	X = T
	Y = U
	Z = V
	aa = W
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bX {
		H = X
		ab = Y
		I = aa
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bY
	if bY != 0 {
		H = X
		ab = Y
		I = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = X
	ab = Y
	I = aa
m:
	bZ = m.G1
	Fn868(m, bZ+69736, ab, bZ+2649)
	a = m.M
	aC = 0
	if d == aC {
		l = H
		n = aC
		o = I
		goto n
	}
	w = H
	x = aC
	y = I
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		l = w
		n = x
		o = y
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		l = w
		n = x
		o = y
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = w
	n = x
	o = y
n:
	if l == 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if o == 0 {
		i = n
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		i = n
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		i = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = n
	goto h
a:
	b1 = m.G1
	Fn868(m, b1+69736, v, b1+2649)
	a = m.M
	w = g
	x = 0
	y = u
	goto o
C:
	u = 0
	v = b0
	goto a
ai:
	X = g
	Y = 104
	Z = c
	aa = e
	goto ah
ag:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	if z == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G21
	if cC == cD {
		goto ak
	}
	O = b + 68
	h = 0
	j = d
	P = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	g = Fn878(m, j, O, P)
	a = m.M
	if h == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if g != 0 {
		goto al
	}
	b0 = 101
	goto C
ak:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
am:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
an:
	av = 2
	aw = b + 64
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		O = aw
		h = B
		j = A
		P = av
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		O = aw
		h = B
		j = A
		P = av
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = aw
	h = B
	j = A
	P = av
	goto r
al:
	cE = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[25])))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a4 == 0 {
		goto ao
	}
	cG = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, g, a3)
	a = m.M
	f = cG
ap:
	a5 = 102
	if f == 0 {
		b0 = a5
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a6 + 1
aq:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	s = m.Env.PyObject_VectorcallMethod(m, cJ, b+64, int32(-2147483647), ax)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto t
	}
	ay = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		a9 = ay
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8
ar:
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if s == 0 {
		u = ax
		v = a5
		goto a
	}
	e = m.Env.PySet_New(m, s)
	a = m.M
	if e != 0 {
		goto as
	}
	bb = 0
	T = g
	G = s
	U = 102
	V = bb
	W = bb
	goto A
ao:
	cH = m.Env.PyObject_GetAttr(m, g, a3)
	a = m.M
	f = cH
	goto ap
as:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	cK = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[27])))
	bf = m.Env.PySet_Contains(m, e, be)
	a = m.M
	if -1 < bf {
		bh = bf
		goto G
	}
	bg = Fn1010(m, e, be)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto G
	}
	u = e
	v = 103
	goto a
G:
	if bh == 1 {
		goto H
	}
	cL = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[28])))
	bj = m.Env.PySet_Contains(m, e, bi)
	a = m.M
	if -1 < bj {
		bl = bj
		goto I
	}
	bk = Fn1010(m, e, bi)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto I
	}
	u = e
	v = 103
	goto a
at:
	T = g
	G = C
	U = 104
	V = Q
	W = e
	goto A
c:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		w = g
		x = bS
		y = e
		goto o
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	w = g
	x = bU
	y = e
	goto o
J:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto c
au:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
av:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G21
	if cQ == cR {
		goto aw
	}
	t = 0
	bJ = b + 68
	F = c
	bK = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	S = Fn878(m, F, bJ, bK)
	a = m.M
	if t == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if S != 0 {
		goto ay
	}
	u = e
	v = 106
	goto a
H:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
az:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G21
	if cM != cN {
		goto aA
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bn + 1
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	cO = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[29])))
	if br == 0 {
		goto at
	}
	D = C
	k = br
	bt = b + 64
	bu = 2
	E = Q
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bv + 1
aE:
	R = m.Env.PyObject_Vectorcall(m, E, bt, bu, k)
	a = m.M
	if D == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if R != 0 {
		goto aF
	}
	u = e
	v = 104
	goto a
I:
	if bl != 1 {
		goto au
	}
	goto H
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	cP = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[29])))
	if bs == az {
		goto ai
	}
	D = az
	k = bs
	bt = b + 68
	bu = -2147483647
	E = c
	goto aD
aF:
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bD
	if bD == 0 {
		bR = R
		goto J
	}
	goto c
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bF + 1
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bG {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bG + 1
aH:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	t = aB
	bJ = b + 64
	F = aA
	bK = 2
	goto ax
ay:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto c
	}
	bR = S
	goto J
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b2, b, aj, ak, i, X, b3, Y, Z, al, aa, am, an, ao, b4 int32
	var b5, ap, b6, aq, b7, ar, p, as, ab, ac, at, b8, au, av, ad, q int32
	var r, b9, ca, cb, cc, aw, H, ax, cd, ce, cf, cg, ch, ae, ci, cj int32
	var ck, cl, l, cm, cn, co, e, ay, f, az, aA, I, af, cp, cq, cr int32
	var aB, aC, cs, ct, g, aD, aE, cu, aF, cv, aG, cw, cx, d, aH, aI int32
	var n, aJ, j, aK, aL, cy, aM, cz, cA, aN, cB, cC, cD, cE, aO, J int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, cF, cG, o, aX, aY, cH, aZ, cI int32
	var a0, cJ, cK, a1, a2, a3, a4, cL, a5, cM, a6, cN, cO, a7, cP, a8 int32
	var c, a9, cQ, cR, s, ag, ba, bb, bc, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, K, c0, c1, c2, bd, be, c3, t, w, x, y, bf, bg, L, bh int32
	var bi, N, c4, ah, bj, c5, c6, bk, k, c7, bl, c8, bm, c9, da, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, z, A, B, bw, bx, by, bz, bA int32
	var u, v, C, D, bB, bC, h, bD, E, O, bE, bF, P, bG, bH, Q int32
	var bI, bJ, R, bK, bL, bM, bN, F, S, db, dc, dd, T, bO, bP, U int32
	var bQ, bR, V, bS, bT, W, bU, bV, bW, bX, bY, G int32
	var bZ, de, df, dg, dh, b0, b1 int64
	var di float64
	_, _, _, _ = ch, cl, c2, dd
	ai = 0
	bZ = 0
	b2 = m.G0
	b = b2 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	aj = 2
	if aj < l2 {
		goto M
	}
	ak = aj
N:
	i = m.Env.PyTuple_FromArray(m, l1+8, ak+-2)
	a = m.M
	if i == 0 {
		G = ai
		goto d
	}
	X = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	de = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = df
	if l3 == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
O:
	an = 2
	if l2 < an {
		goto S
	}
	ao = an
T:
	b4 = m.G1
	b5 = Fn2599(m, l3, l1+l2<<2, b+96, b+128, ao, Y, b4+80351)
	a = m.M
	if b5 < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ap != 0 {
		p = ap
		goto U
	}
	b6 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aq {
		goto V
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aq + 1
V:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	p = ar
U:
	if 1 < l2 {
		goto h
	}
	as = (2 - l2) & 3
	if as == 0 {
		ad = l2
		goto W
	}
	ab = l2
	ac = b + 128 + l2<<2
	at = as
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b8 == 0 {
		F = ab
		goto f
	}
	au = ab + 1
	av = at + -1
	if av != 0 {
		ab = au
		ac = ac + 4
		at = av
		goto X
	}
	ad = au
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = ad
	r = b + 128 + ad<<2
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b9 == 0 {
		F = q
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ca != 0 {
		goto Z
	}
	F = q + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 21920
	db = m.G12
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, S+104287, b+64)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if T == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if W == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bY = m.G1
	Fn2558(m, bY+77756, 39, bY+1687)
	a = m.M
	G = ai
d:
	m.G0 = b + 144
	return G
M:
	ak = l2
	goto N
aa:
	F = q + 2
	goto f
ab:
	F = q + 3
	goto f
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bM {
		G = E
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		G = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = E
	goto d
a:
	bD = m.G1
	Fn2558(m, bD+77756, h, bD+1687)
	a = m.M
	E = 0
	goto l
q:
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		h = D
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h = D
	goto a
b:
	if u == 0 {
		h = v
		goto a
	}
	C = u
	D = v
	goto q
x:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	u = by
	v = bz
	goto b
r:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		u = z
		v = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		u = z
		v = A
		goto b
	}
	by = z
	bz = A
	bA = B
	goto x
y:
	z = bu
	A = 42
	B = bv
	goto r
s:
	c7 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[33])))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bm == 0 {
		goto ac
	}
	c9 = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, e, bl, k)
	a = m.M
	bn = c9
ad:
	bo = 0
	if bo <= bn {
		goto ae
	}
	z = bo
	A = 45
	B = k
	goto r
t:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto af
	}
	C = L
	D = 45
	goto q
u:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		u = w
		v = x
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		u = w
		v = x
		goto b
	}
	by = w
	bz = x
	bA = y
	goto x
c:
	if t != 0 {
		L = t
		goto t
	}
	w = 0
	x = 45
	y = c
	goto u
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb != 0 {
		goto ah
	}
	be = bd
ai:
	c3 = m.Env.PyLong_FromLong(m, be+1)
	a = m.M
	t = c3
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21920
	c0 = m.G12
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, K+104287, b)
	a = m.M
	goto g
ak:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto al
	}
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+43478)
	a = m.M
	h = 42
	goto a
v:
	if l2 < 2 {
		goto aj
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 80351
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	cj = m.G12
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ae+96090, b+32)
	a = m.M
	goto e
S:
	ao = l2
	goto T
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H != 0 {
		goto ak
	}
	ax = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	cf = m.G12
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, ax+96090, b+48)
	a = m.M
	goto e
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cb == 0 {
		goto aa
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cc == 0 {
		goto ab
	}
	aw = q + 4
	if aw != 2 {
		q = aw
		r = r + 16
		goto Y
	}
	goto h
al:
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
am:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	az = b + 100
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	af = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[36])))
	if af != cp {
		goto an
	}
	aB = 24
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(I+aB)))
	if aC == 0 {
		goto A
	}
	cs = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, az, -2147483646, 0)
	a = m.M
	g = cs
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if g != 0 {
		goto aq
	}
	h = 42
	goto a
A:
	ct = m.Env.PyObject_VectorcallDict(m, I, az, int32(-2147483646), int32(0))
	a = m.M
	g = ct
	goto ap
an:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cq&8 == 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aB = cr
	goto ao
aq:
	cu = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[37])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aG == 0 {
		goto ar
	}
	cw = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	d = cw
as:
	if d != 0 {
		goto at
	}
	bu = 0
	bv = g
	goto y
ar:
	cx = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	d = cx
	goto as
at:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n == 0 {
		C = d
		D = 42
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	j = m.Env.PyNumber_Add(m, n, i)
	a = m.M
	if j == 0 {
		bu = d
		bv = n
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if aM == 0 {
		goto av
	}
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+11065)
	a = m.M
	if cA != 0 {
		goto E
	}
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, d, j, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aN != 0 {
		J = aN
		goto F
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto E
	}
	cC = m.G1
	cD = m.G19
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+43629)
	a = m.M
E:
	w = d
	x = 42
	y = j
	goto u
F:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
aw:
	aW = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	o = m.Env.PyObject_VectorcallMethod(m, cG, b+96, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto J
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if o != 0 {
		goto ax
	}
	h = 43
	goto a
av:
	aO = m.Env.PyObject_Call(m, d, j, int32(0))
	a = m.M
	if aO != 0 {
		J = aO
		goto F
	}
	w = d
	x = 42
	y = j
	goto u
ax:
	cH = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[40])))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if a0 == 0 {
		goto ay
	}
	cJ = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, o)
	a = m.M
	a1 = cJ
az:
	a2 = 0
	if a2 <= a1 {
		goto aA
	}
	z = a2
	A = 43
	B = o
	goto r
ay:
	cK = m.Env.PyObject_SetAttr(m, e, aZ, o)
	a = m.M
	a1 = cK
	goto az
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto K
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	cL = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[34])))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if a6 == 0 {
		goto aB
	}
	cN = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, e, a5, H)
	a = m.M
	a7 = cN
aC:
	if 0 <= a7 {
		goto aD
	}
	h = 44
	goto a
aB:
	cO = m.Env.PyObject_SetAttr(m, e, a5, H)
	a = m.M
	a7 = cO
	goto aC
aD:
	cP = m.G5
	if p == cP {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		k = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 + 1
	k = p
	goto s
aE:
	c = Fn2600(m, H, 0)
	a = m.M
	if c == 0 {
		h = 45
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G28
	cR = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[41])))
	if a9 != cQ {
		goto aF
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag&1 == 0 {
		goto aG
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		L = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ba + 1
	L = s
	goto t
aF:
	cX = m.G29
	if a9 != cX {
		goto aH
	}
	di = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = m.Env.PyFloat_FromDouble(m, base.F64_add(di, float64(1)))
	a = m.M
	t = cY
	goto c
aG:
	bb = ag & 2
	bc = int32(uint32(ag) >> 3)
	if bc == 1 {
		goto ag
	}
	if bc != 2 {
		goto aI
	}
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	b0 = dg<<30 | dh
	if bb != 0 {
		goto aJ
	}
	b1 = b0
aK:
	cS = m.Env.PyLong_FromLongLong(m, b1+1)
	a = m.M
	t = cS
	goto c
aI:
	cT = m.G28
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	t = cW
	goto c
aJ:
	b1 = 0 - b0
	goto aK
aH:
	cZ = m.Env.PyNumber_Add(m, c, s)
	a = m.M
	t = cZ
	goto c
ah:
	be = 0 - bd
	goto ai
af:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	c4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[42])))
	bj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bj {
		bk = ah
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bj + 1
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[42])))
	bk = c6
aL:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bk
	k = N
	goto s
ac:
	da = m.Env.PyObject_SetAttr(m, e, bl, k)
	a = m.M
	bn = da
	goto ad
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		E = br
		goto l
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	E = bt
	goto l
}
func Fn2818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cn, b, C, T, U, az, V, co, cp, s, cq, aA, cr, aB, W int32
	var aC, cs, aD, ct, aE, X, aF, cu, aG, cv, aH, Y, aI, cw, aJ, cx int32
	var aK, Z, aL, cy, aM, cz, aN, aa, aO, cA, aP, cB, aQ, ab, aR, cC int32
	var aS, cD, aT, ac, aU, cE, cF, cG, aV, ad, aW, aX, ae, D, cH, aY int32
	var cI, cJ, af, cK, cL, aZ, t, cM, a0, a1, cN, cO, cP, a2, a3, E int32
	var a4, a5, F, a6, a7, G, a8, a9, H, ba, bb, I, bc, bd, J, be int32
	var bf, bg, bh, cQ, cR, ag, bi, cS, cT, bj, cU, cV, ah, cW, cX, bk int32
	var cY, cZ, ai, c0, c1, bl, c2, c3, aj, c4, c5, o, ak, d, al, am int32
	var an, ao, ap, bm, c6, aq, c7, v, bn, bo, c8, c9, da, bp, c, db int32
	var dc, dd, de, bq, br, bs, bt, bu, df, ar, dg, w, bv, bw, dh, di int32
	var dj, bx, j, dk, dl, as, at, by, bz, bA, bB, x, bC, u, bD, au int32
	var k, bE, bF, bG, bH, y, p, e, dm, dn, do, av, aw, bI, bJ, bK int32
	var bL, l, f, bM, bN, bO, dp, q, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, z, K, bZ, b0, b1, g, n, h, i, b2, b3, b4, b5, b6 int32
	var b7, r, b8, A, L, b9, ca, N, cb, cc, O, cd, ce, P, cf, cg int32
	var Q, ch, ci, R, cj, ck, S, cl, cm, B int32
	var ax, dq, dr, ds, dt int64
	_ = cP
	ay = 0
	cn = m.G0
	b = cn - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	C = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == ay {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T <= -1 {
		goto c
	}
	if T == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 72698
	cM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	if -1 < l2 {
		goto O
	}
	a0 = t + 5883
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if -1 < l2 {
		goto Q
	}
	a1 = t + 21920
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	cN = m.G12
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, t+104287, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if E == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bg = m.G1
	Fn2648(m, bg+72672, 1875, bg+2613)
	a = m.M
	B = 0
e:
	m.G0 = b + 112
	return B
l:
	bm = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[47])))
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[48])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c6, aq, c7)
	a = m.M
	if v == 0 {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		c = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bn + 1
	c = v
y:
	db = m.G9
	if d == db {
		goto z
	}
	dc = m.G10
	if d == dc {
		goto z
	}
	dd = m.G5
	if d != dd {
		goto T
	}
z:
	de = m.G9
	bs = base.B2i32(d == de)
U:
	if bs == 0 {
		goto V
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		p = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bt + 1
	p = d
d:
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto W
	}
	g = 0
	n = c
	h = 1908
	i = p
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if i == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if g == 0 {
		r = h
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		r = h
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		r = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = h
b:
	b8 = m.G1
	Fn2648(m, b8+72672, r, b8+2613)
	a = m.M
	A = 0
X:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if L == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if P == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Q == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		B = A
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		B = A
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cm
	if cm != 0 {
		B = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = A
	goto e
B:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	if 1073741823 < ag {
		goto Y
	}
	cT = m.G5
	bj = ag + 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = bj
	ah = bj
Z:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cW
	if 1073741823 < ah {
		goto aa
	}
	cX = m.G5
	bk = ah + 1
	*(*int32)(unsafe.Add(a, uint32(cX))) = bk
	ai = bk
ab:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0
	if 1073741823 < ai {
		goto ac
	}
	c1 = m.G5
	bl = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = bl
	aj = bl
ad:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	if 1073741823 < aj {
		goto ae
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aj + 1
ae:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	ak = o
	d = bi
	al = o
	am = o
	an = o
	ao = o
	ap = o
	goto l
C:
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ag = cR
	bi = bh
	goto B
af:
	if s == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
w:
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
		goto N
	}
x:
	V = 0
	co = m.G1
	cp = Fn2754(m, l3, l1+l2<<2, b+64, V, b+32, l2, T, co+72698, V)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cp < V {
		goto af
	}
	if s != 0 {
		W = s
		goto ai
	}
	cq = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aA {
		goto aj
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aA + 1
aj:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	W = aB
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC != 0 {
		X = aC
		goto ak
	}
	cs = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aD {
		goto al
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aD + 1
al:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	X = aE
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aF != 0 {
		Y = aF
		goto am
	}
	cu = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aG {
		goto an
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG + 1
an:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	Y = aH
am:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI != 0 {
		Z = aI
		goto ao
	}
	cw = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aJ {
		goto ap
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aJ + 1
ap:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	Z = aK
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != 0 {
		aa = aL
		goto aq
	}
	cy = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aM {
		goto ar
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aM + 1
ar:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aa = aN
aq:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		ab = aO
		goto as
	}
	cA = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aP {
		goto at
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aP + 1
at:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	ab = aQ
as:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		ak = aR
		d = W
		al = X
		am = Y
		an = Z
		ao = aa
		ap = ab
		goto l
	}
	cC = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aS {
		goto au
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aS + 1
au:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	ak = aT
	d = W
	al = X
	am = Y
	an = Z
	ao = aa
	ap = ab
	goto l
M:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	goto x
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	if 1073741823 < ae {
		goto aw
	}
	cH = m.G5
	aY = ae + 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = aY
	af = aY
ax:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK
	if 1073741823 < af {
		bh = D
		goto C
	}
	cL = m.G5
	aZ = af + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = aZ
	ag = aZ
	bi = D
	goto B
ag:
	cG = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if aV < 1073741824 {
		goto ay
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	bh = ad
	goto C
ah:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
az:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ae = cF
	D = ac
	goto D
ay:
	aW = m.G5
	aX = aV + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	ae = aX
	D = aW
	goto D
aw:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	af = cJ
	goto ax
O:
	a0 = t + 5130
	goto P
Q:
	a1 = t + 104833
	goto R
Y:
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ah = cV
	goto Z
aa:
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ai = cZ
	goto ab
ac:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aj = c3
	goto ad
S:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto E
	}
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bo, c9)
	a = m.M
	if da != 0 {
		goto aA
	}
	r = 1907
	goto b
E:
	bp = Fn2664(m, aq)
	a = m.M
	if bp != 0 {
		c = bp
		goto y
	}
	r = 1907
	goto b
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
T:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bq <= br {
		bs = br
		goto U
	}
	g = bq
	n = c
	h = 1908
	i = 0
	goto a
t:
	b1 = 0
	g = b1
	n = c
	h = 1908
	i = b1
	goto a
V:
	bu = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[47])))
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[49])))
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, df, ar, dg)
	a = m.M
	if w == 0 {
		goto aB
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		j = w
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
	j = w
F:
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dl = m.G21
	if dk == dl {
		goto aC
	}
	x = j
	bC = b + 68
	u = 0
	bD = -2147483648
aD:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	k = Fn2650(m, x, bC, bD, au)
	a = m.M
	if u == au {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto G
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if k == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		p = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	if y == 1073741823 {
		p = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		p = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = k
	goto d
aB:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aE
	}
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bw, di)
	a = m.M
	if dj == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bx = Fn2664(m, ar)
	a = m.M
	if bx == 0 {
		goto t
	}
	j = bx
	goto F
aC:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < by {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = by + 1
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bz + 1
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	x = as
	bC = b + 64
	u = at
	bD = 1
	goto aD
W:
	dm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = p
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = m.G21
	if dn == do {
		goto aH
	}
	l = c
	f = 0
	bM = b + 64 | 4
	bN = -2147483648
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	bO = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[51])))
	if q == 0 {
		goto aJ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bP + 1
aK:
	bQ = m.Env.PyObject_Vectorcall(m, l, bM, bN, q)
	a = m.M
	if f == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto J
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if bQ != 0 {
		A = bQ
		goto X
	}
	r = 1907
	goto b
aH:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + 1
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ + 1
aM:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	l = av
	f = aw
	bM = b + 64
	bN = 1
	goto aI
aJ:
	z = 0
	K = 1907
	if f == z {
		g = e
		n = l
		h = K
		i = z
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		g = e
		n = l
		h = K
		i = z
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		g = e
		n = l
		h = K
		i = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	n = l
	h = K
	i = z
	goto a
}
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bV, b, bW, S, T, ac, bX, bY, o, E, bZ, b0, b1, F, ad int32
	var g, U, b2, ae, b3, af, b4, G, b5, b6, b7, ag, ah, b8, j, b9 int32
	var ai, aj, p, ca, ak, al, am, c, cb, an, ao, q, ap, aq, ar, H int32
	var cc, r, as, cd, I, V, at, au, av, aw, A, u, ax, ay, az, B int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, C, ce, W, s, cf, aJ, X int32
	var aK, Y, aL, cg, J, d, e, aM, aN, ch, ci, f, aO, aP, aQ, cj int32
	var ck, cl, cm, aR, aS, aT, aU, cn, co, v, aV, aW, K, aX, aY, aZ int32
	var a0, a1, a2, a3, cp, a4, cq, a5, cr, a6, a7, a8, w, x, k, y int32
	var cs, a9, ct, cu, cv, ba, cw, cx, cy, cz, h, bb, bc, bd, be, cA int32
	var cB, cC, cD, cE, Z, bf, bg, cF, L, t, bh, N, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, O, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, cG, cH, bE, cI, cJ, cK, cL, z, bF, bG, bH, bI, cM int32
	var cN, aa, bJ, bK, cO, cP, i, P, bL, bM, n, Q, bN, bO, bP, bQ int32
	var bR, l, R, bS, bT, bU, D int32
	var cQ int64
	_, _ = b1, b7
	ab = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bW = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == ab {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 104833
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, G+104287, b)
	a = m.M
b:
	bU = m.G1
	Fn3370(m, bU+109, 112, bU+2398)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j != 0 {
		goto U
	}
	n = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto g
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	bR = m.G1
	Fn3370(m, bR+109, 123, bR+2398)
	a = m.M
	l = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		D = l
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		D = l
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		D = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = l
	goto d
V:
	b8 = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	j = b8
	goto A
W:
	if o == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
i:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	b2 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[53])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if af == U {
		goto V
	}
	b4 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	j = b4
	goto A
y:
	if l2 != 1 {
		goto T
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	g = F
	goto i
z:
	bX = m.G1
	bY = Fn3425(m, l3, l1+l2<<2, b+56, b+52, l2, S, bX+121)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto W
	}
	if l2 != 0 {
		g = o
		goto i
	}
	if o != 0 {
		g = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 104833
	bZ = m.G12
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+104287, b+32)
	a = m.M
	goto b
S:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
U:
	b9 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[54])))
	p = m.Env.X_PyType_Lookup(m, ai, aj)
	a = m.M
	if p == 0 {
		goto Z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ca)+136))
	if ak != 0 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		c = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	c = p
B:
	cb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[55])))
	q = m.Env.X_PyType_Lookup(m, an, ao)
	a = m.M
	if q == 0 {
		goto ab
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+136))
	if aq != 0 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	as = ap
ae:
	cd = m.G21
	if as == cd {
		goto af
	}
	A = r
	u = 0
	ax = b + 60
	ay = -2147483648
ag:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	B = Fn3384(m, A, ax, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if u == az {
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
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	if B == aE {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto D
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = ce
ah:
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	if s == 0 {
		goto ai
	}
	cf = m.G5
	if s != cf {
		goto aj
	}
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aJ != 0 {
		W = aJ
		goto ah
	}
	X = 0
	J = X
	d = X
	e = X
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
al:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	f = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483647), aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	if f == aQ {
		goto f
	}
	cj = m.G9
	if f == cj {
		goto G
	}
	ck = m.G10
	if f == ck {
		goto G
	}
	cl = m.G5
	if f != cl {
		goto am
	}
G:
	cm = m.G9
	aS = base.B2i32(f == cm)
an:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	cn = m.G9
	co = m.G10
	if aS != 0 {
		goto ao
	}
	v = cn
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = J
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	if K == aX {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	cp = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[57])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+64))
	if a5 != 0 {
		goto ar
	}
	cr = m.Env.PyObject_Call(m, c, a4, int32(0))
	a = m.M
	z = cr
I:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if z == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		l = v
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		l = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = v
	goto c
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		n = i
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		n = i
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = i
	goto e
o:
	i = 0
	goto a
Z:
	cO = m.G4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetObject(m, cP, aj)
	a = m.M
	goto o
aa:
	am = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, p, j, ai)
	a = m.M
	if am == 0 {
		goto o
	}
	c = am
	goto B
k:
	aa = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		i = aa
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		i = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aa
	goto a
ab:
	cM = m.G4
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.Env.PyErr_SetObject(m, cN, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto k
ac:
	H = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, q, j, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	if H == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	r = H
	as = cc
	goto ae
af:
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
as:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto K
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	A = I
	u = V
	ax = b + 56
	ay = 1
	goto ag
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK + 1
au:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + 1
av:
	cg = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	J = s
	d = Y
	e = cg
	goto ak
ar:
	cG = m.G1
	cH = m.Env.Py_EnterRecursiveCall(m, cG+11065)
	a = m.M
	if cH != 0 {
		goto L
	}
	bE = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bE != 0 {
		z = bE
		goto I
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI != 0 {
		goto L
	}
	cJ = m.G1
	cK = m.G19
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetString(m, cL, cJ+43629)
	a = m.M
L:
	z = 0
	goto I
f:
	a8 = m.G1
	Fn3370(m, a8+109, 124, a8+2398)
	a = m.M
	Fn3371(m, C, b+76, b+72, b+68)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	y = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if y == 0 {
		t = k
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+64))
	if a9 != 0 {
		goto aw
	}
	ct = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = ct
M:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if h == 0 {
		t = k
		goto p
	}
	cA = m.G9
	if h == cA {
		goto P
	}
	cB = m.G10
	if h == cB {
		goto P
	}
	cC = m.G5
	if h != cC {
		goto ax
	}
P:
	cD = m.G9
	Z = base.B2i32(h == cD)
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto Q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if Z < 0 {
		t = k
		goto p
	}
	if Z != 0 {
		goto az
	}
	cF = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3423(m, cF, w, x, k)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	t = L
p:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	if N == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		i = t
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		i = t
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = t
	goto a
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
am:
	aR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aR < 0 {
		goto aA
	}
	aS = aR
	goto an
ao:
	v = co
	goto ap
az:
	if w == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto s
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(C)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = J
	if O == 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto v
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		l = bB
		goto c
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	l = bD
	goto c
aw:
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+11065)
	a = m.M
	if cv != 0 {
		goto R
	}
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ba != 0 {
		h = ba
		goto M
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto R
	}
	cx = m.G1
	cy = m.G19
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+43629)
	a = m.M
R:
	h = 0
	goto M
ax:
	cE = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Z = cE
	goto ay
}
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, ai, bS, F, aj, R, ak, S, al, bT, bU, T, am, U, an int32
	var G, bV, bW, bX, bY, bZ, ao, V, W, ap, b0, aq, ar, X, q, r int32
	var b1, b2, b3, b4, as, f, at, s, H, b5, b6, g, c, b7, au, Y int32
	var b8, b9, ca, cb, y, Z, av, aw, cc, ax, cd, ce, cf, cg, ch, ay int32
	var ci, az, cj, z, ck, aA, aB, A, aC, aD, aE, aF, aG, cl, cm, cn int32
	var co, cp, cq, cr, aH, aI, aJ, e, cs, aK, ct, aL, cu, cv, t, aa int32
	var cw, cx, aM, aN, cy, aO, cz, aP, cA, cB, i, aQ, cC, cD, j, aR int32
	var ab, aS, aT, aU, cE, cF, cG, cH, aV, aW, aX, aY, cI, aZ, cJ, a0 int32
	var cK, cL, d, a1, a2, cM, a3, cN, a4, cO, cP, h, a5, cQ, a6, cR int32
	var a7, cS, cT, u, cU, cV, B, a8, a9, ba, bb, bc, bd, cW, cX, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, k, ac, cY, bn, I, ad, cZ, c0 int32
	var c1, bo, bp, c2, c3, J, K, bq, l, br, ae, bs, bt, bu, bv, af int32
	var bw, bx, by, bz, ag, C, ah, bA, bB, bC, n, o, bD, v, w, bE int32
	var bF, x, p, bG, bH, L, bI, bJ, N, bK, bL, D, O, c4, c5, c6 int32
	var P, bM, bN, Q, bO, bP, bQ, E int32
	var c7 int64
	_, _, _ = bX, cp, c6
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	c7 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 44680
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 21920
	bV = m.G12
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, G+104287, b+16)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bQ = m.G1
	Fn4200(m, bQ+44668, 277, bQ+784)
	a = m.M
	E = 0
f:
	m.G0 = b + 96
	return E
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 44680
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 21920
	c4 = m.G12
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, O+104287, b+48)
	a = m.M
	goto d
R:
	D = q + 2
	goto b
S:
	D = q + 3
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
T:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = 0
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[60])))
	g = Fn4187(m, b6, H, H)
	a = m.M
	if g == H {
		goto U
	}
	c = Fn4196(m, f, 0)
	a = m.M
	if c != 0 {
		goto V
	}
	n = f
	o = 280
a:
	bD = m.G1
	Fn4200(m, bD+44668, o, bD+784)
	a = m.M
	v = n
	w = 0
k:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		x = v
		p = w
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		x = v
		p = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = v
	p = w
l:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		E = p
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		E = p
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		E = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = p
	goto f
t:
	ao = (2 - l2) & 3
	if ao == 0 {
		X = l2
		goto W
	}
	V = l2
	W = b + 72 + l2<<2
	ap = ao
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b0 == 0 {
		D = V
		goto b
	}
	aq = V + 1
	ar = ap + -1
	if ar != 0 {
		V = aq
		W = W + 4
		ap = ar
		goto X
	}
	X = aq
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = X
	r = b + 72 + X<<2
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b1 == 0 {
		D = q
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b2 != 0 {
		goto Z
	}
	D = q + 1
	goto b
O:
	bY = m.G1
	bZ = Fn4280(m, l3, aj, b+80, b+72, l2, F, bY+44680)
	a = m.M
	if bZ < 0 {
		goto d
	}
	goto t
q:
	if l2 != 2 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto g
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	bT = m.G1
	bU = Fn4280(m, l3, aj, b+80, b+72, l2, F, bT+44680)
	a = m.M
	if bU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
P:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto r
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b4 == 0 {
		goto S
	}
	as = q + 4
	if as != 2 {
		q = as
		r = r + 16
		goto Y
	}
	goto g
u:
	n = f
	o = 281
	goto a
n:
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	bC = m.G1
	Fn4200(m, bC+44668, ah, bC+784)
	a = m.M
	v = ag
	w = 0
	goto k
c:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if A == 0 {
		e = f
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if aF == 0 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 0 {
		goto af
	}
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	cm = m.G1
	cn = m.G12
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, cm+61493, b)
	a = m.M
	goto u
y:
	A = 1
	goto c
U:
	aB = m.G1
	Fn4200(m, aB+44668, 279, aB+784)
	a = m.M
	x = f
	p = H
	goto l
V:
	b7 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[61])))
	if c == au {
		goto y
	}
	Y = 0
	b8 = m.G5
	if c == b8 {
		A = Y
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G27
	if b9 != ca {
		goto ag
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb != 1 {
		A = Y
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = y & 32
	av = int32(uint32(y)>>2) & 7
	if av == 1 {
		goto ah
	}
	if av != 2 {
		goto ai
	}
	if Z == 0 {
		goto aj
	}
	if y&64 != 0 {
		goto ak
	}
	aw = 28
al:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+aw))))
	z = cc
h:
	if z == 34 {
		goto y
	}
	A = Y
	goto c
ag:
	ck = m.Env.PyObject_RichCompare(m, c, au, int32(2))
	a = m.M
	aA = Fn4288(m, ck)
	a = m.M
	if 0 <= aA {
		A = aA
		goto c
	}
	ag = f
	C = c
	ah = 280
	goto n
ai:
	if Z == 0 {
		goto am
	}
	if y&64 != 0 {
		goto an
	}
	ay = 28
ao:
	az = c + ay
ap:
	cj = *(*int32)(unsafe.Add(a, uint32(az)))
	z = cj
	goto h
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	z = ch
	goto h
ah:
	if Z == 0 {
		goto aq
	}
	if y&64 != 0 {
		goto ar
	}
	ax = 28
as:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	z = cd
	goto h
ak:
	aw = 20
	goto al
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	z = cf
	goto h
ar:
	ax = 20
	goto as
am:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = ci
	goto ap
an:
	ay = 20
	goto ao
x:
	cs = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[62])))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aL == 0 {
		goto at
	}
	cu = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, s, aK)
	a = m.M
	t = cu
au:
	aa = 283
	if t == 0 {
		n = e
		o = aa
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if cx&268435456 == 0 {
		k = e
		goto A
	}
	cy = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[63])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aP == 0 {
		goto av
	}
	cA = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	i = cA
aw:
	if i == 0 {
		n = e
		o = aa
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = m.Env.PyObject_VectorcallMethod(m, cD, b+80, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto o
	}
	ab = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		aT = ab
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS
ay:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		n = e
		o = aa
		goto a
	}
	cE = m.G9
	if j == cE {
		goto B
	}
	cF = m.G10
	if j == cF {
		goto B
	}
	cG = m.G5
	if j != cG {
		goto az
	}
B:
	cH = m.G9
	aW = base.B2i32(j == cH)
aA:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aW != 0 {
		k = e
		goto A
	}
	cI = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[63])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a0 == 0 {
		goto aB
	}
	cK = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	d = cK
aC:
	a1 = 284
	if d == 0 {
		n = e
		o = a1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
aD:
	cM = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[63])))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if a4 == 0 {
		goto aE
	}
	cO = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, g, a3)
	a = m.M
	h = cO
aF:
	if h == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a5 + 1
aG:
	cQ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[62])))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a7 == 0 {
		goto aH
	}
	cS = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, s, a6)
	a = m.M
	u = cS
aI:
	if u == 0 {
		l = h
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	B = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if B == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	be = m.Env.PyObject_VectorcallMethod(m, cX, b+80, int32(-2147483645), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if be == 0 {
		n = e
		o = a1
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	k = be
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cY
	bn = b + 84
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
	ad = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[69])))
	if ad != cZ {
		goto aJ
	}
	bo = 24
aK:
	bp = *(*int32)(unsafe.Add(a, uint32(I+bo)))
	if bp == 0 {
		goto M
	}
	c2 = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, bn, -2147483646, 0)
	a = m.M
	J = c2
aL:
	if J != 0 {
		goto aM
	}
	n = k
	o = 285
	goto a
af:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[70])))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, cr)
	a = m.M
	if aH == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto N
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	e = aH
	goto x
at:
	cv = m.Env.PyObject_GetAttr(m, s, aK)
	a = m.M
	t = cv
	goto au
E:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto p
	}
	ae = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		bt = ae
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
aN:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if l == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto i
	}
	af = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		bx = af
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw
aO:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bz = m.G1
	Fn4200(m, bz+44668, 284, bz+784)
	a = m.M
	v = e
	w = 0
	goto k
D:
	l = 0
	goto E
av:
	cB = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	i = cB
	goto aw
az:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto aA
	}
	ag = e
	C = j
	ah = 283
	goto n
aB:
	cL = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	d = cL
	goto aC
aE:
	cP = m.Env.PyObject_GetAttr(m, g, a3)
	a = m.M
	h = cP
	goto aF
aH:
	cT = m.Env.PyObject_GetAttr(m, s, a6)
	a = m.M
	u = cT
	goto aI
M:
	c3 = m.Env.PyObject_VectorcallDict(m, I, bn, int32(-2147483646), int32(0))
	a = m.M
	J = c3
	goto aL
aJ:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if c0&8 == 0 {
		goto M
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	bo = c1
	goto aK
aM:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		ag = k
		C = J
		ah = 285
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = k
	v = k
	w = K
	goto k
}
func Fn4586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cs, b, ct, am, an, aL, cu, aM, cv, o, Q, cw, cx, cy, R int32
	var aN, S, cz, aO, aP, aQ, T, cA, cB, cC, aR, aS, p, cD, ao, q int32
	var cE, aT, ap, aU, aq, aV, cF, r, e, f, aW, cG, cH, j, cI, cJ int32
	var c, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, s, cK, ar, t, cL int32
	var a6, as, a7, a8, H, cM, u, k, cN, a9, cO, cP, cQ, cR, cS, at int32
	var ba, bb, au, cT, bc, av, bd, cU, cV, aw, cW, U, be, V, bf, bg int32
	var cX, bh, cY, bi, W, bj, bk, bl, bm, cZ, bn, c0, bo, c1, c2, bp int32
	var X, bq, br, bs, bt, c3, bu, bv, c4, bw, bx, ax, by, c5, v, g int32
	var h, bz, c6, c7, I, J, bA, bB, ay, az, bC, bD, l, w, Y, Z int32
	var bE, x, bF, bG, bH, bI, c8, bJ, bK, bL, bM, bN, bO, c9, da, bP int32
	var K, db, y, n, dc, bQ, dd, de, df, dg, dh, aA, bR, aB, bS, di int32
	var bT, aC, bU, dj, dk, aD, dl, aa, bV, ab, bW, bX, dm, bY, dn, bZ int32
	var ac, b0, b1, b2, b3, b4, b5, aE, b6, b7, ad, b8, b9, ca, cb, L int32
	var N, ae, cc, cd, aF, ce, do, cf, cg, aG, ch, ci, cj, ck, aH, aI int32
	var aJ, C, D, E, F, dp, af, ag, ah, ai, aj, ak, cl, cm, z, A int32
	var B, cn, co, i, d, al, cp, cq, cr, O, P int32
	var dq int64
	_, _ = cy, cC
	aK = 0
	cs = m.G0
	b = cs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	ct = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	if l3 == aK {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 66549
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 104833
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, T+104287, b)
	a = m.M
b:
	cr = m.G1
	Fn4346(m, cr+66542, 985, cr+2225)
	a = m.M
	O = 0
	P = b
e:
	m.G0 = P + 64
	return O
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if al == 0 {
		O = i
		P = d
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cp {
		O = i
		P = d
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cq
	if cq != 0 {
		O = i
		P = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	O = i
	P = d
	goto e
S:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ao = cD
T:
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if q == 0 {
		goto U
	}
	cE = m.G5
	if q != cE {
		goto V
	}
U:
	aT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if aT != 0 {
		ao = aT
		goto T
	}
	ap = 0
	r = ap
	e = ap
	f = ap
W:
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
	j = Fn4343(m, cH, b+56, 1)
	a = m.M
	if j == 0 {
		goto f
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[72])))
	c = Fn4349(m, j, cJ)
	a = m.M
	if c == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if f == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j != 0 {
		goto Y
	}
	a5 = 991
Z:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ar = cK
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	if t == 0 {
		goto ab
	}
	cL = m.G5
	if t != cL {
		goto ac
	}
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a6 != 0 {
		ar = a6
		goto aa
	}
	as = 0
	v = as
	g = as
	h = as
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = m.G21
	if c6 != c7 {
		l = 0
		w = c
		Y = b + 60
		Z = -2147483647
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bA + 1
af:
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
ag:
	ay = 2
	az = b + 56
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		l = J
		w = I
		Y = az
		Z = ay
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		l = J
		w = I
		Y = az
		Z = ay
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = J
	w = I
	Y = az
	Z = ay
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bE = 0
	x = Fn4371(m, w, Y, Z, bE)
	a = m.M
	if l == bE {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	c8 = m.G1
	if x == 0 {
		goto ah
	}
	if h == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	c9 = m.G5
	if x == c9 {
		goto c
	}
	da = m.G1
	bP = Fn4550(m, x, 2, 0)
	a = m.M
	if bP != 0 {
		ai = x
		aj = bP
		ak = c
		goto ai
	}
	C = x
	D = da + 2225
	E = 1000
	F = c
d:
	dp = m.G1
	Fn4346(m, dp+66542, E, D)
	a = m.M
	af = C
	ag = 0
	ah = F
K:
	if ah == 0 {
		z = af
		A = ag
		B = b
		goto t
	}
	ai = af
	aj = ag
	ak = ah
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		z = ai
		A = aj
		B = b
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		z = ai
		A = aj
		B = b
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = ai
	A = aj
	B = b
t:
	if z == 0 {
		i = A
		d = B
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		i = A
		d = B
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		i = A
		d = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	d = B
	goto a
aj:
	if o == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	cz = m.G5
	if S != cz {
		goto S
	}
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		i = aO
		d = b
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	i = aQ
	d = b
	goto a
G:
	if l2 != 1 {
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = R
	goto u
H:
	cu = m.G1
	aM = 0
	cv = Fn4490(m, l3, l1+l2<<2, b+56, b+52, l2, am, cu+66549, aM)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv < aM {
		goto aj
	}
	if l2 != 0 {
		S = o
		goto u
	}
	if o != 0 {
		S = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 66549
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 104833
	cw = m.G12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, Q+104287, b+32)
	a = m.M
	goto b
Q:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto H
V:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
am:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
an:
	cF = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	e = cF
	f = aq
	goto W
v:
	C = 0
	D = aH
	E = aI
	F = aJ
	goto d
L:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	aH = ch
	aI = ci
	aJ = cj
	goto v
ao:
	ce = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	do = m.G1
	cf = do + 2225
	cg = 991
	aG = 0
	if ce != 0 {
		C = aG
		D = cf
		E = cg
		F = aG
		goto d
	}
	ch = cf
	ci = cg
	cj = aG
	ck = e
	goto L
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + 1
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = by + 1
aq:
	c5 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	v = t
	g = c5
	h = ax
	goto ad
f:
	H = *(*int32)(unsafe.Add(a, uint32(p)+88))
	cM = m.G3
	if H == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	if u != k {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
	V = H
as:
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	cX = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bh {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = bh + 1
at:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	if W == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cZ = m.G5
	if e == 0 {
		i = cZ
		d = b
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = m.G5
	if 1073741823 < bn {
		i = c0
		d = b
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	c1 = m.G5
	if bo != 0 {
		i = c1
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c2 = m.G5
	i = c2
	d = b
	goto a
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
Y:
	a5 = 0
	goto Z
g:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = r
	if X == 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	c3 = m.G1
	bu = 991
	bv = 0
	if e != 0 {
		goto au
	}
	aH = c3 + 2225
	aI = bu
	aJ = bv
	goto v
ar:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if a9&67108864 == 0 {
		goto av
	}
	cO = Fn4368(m, u, k)
	a = m.M
	aw = cO
M:
	if aw == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)+88))
	U = cW
N:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = be
	if U == be {
		goto w
	}
	V = U
	goto as
av:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if -1 < cQ {
		goto h
	}
	if -1 < a9 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cR&1073741824 == 0 {
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cS&64 == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if at == 0 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if ba < 1 {
		goto g
	}
	bb = ba
	au = at + 16
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if cT == k {
		U = H
		goto N
	}
	bc = bb + -1
	if bc == 0 {
		goto g
	}
	bb = bc
	au = au + 4
	goto ax
h:
	cV = m.Env.PyErr_GivenExceptionMatches(m, u, k)
	a = m.M
	aw = cV
	goto M
aw:
	av = u
ay:
	if av == 0 {
		goto az
	}
	bd = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bd != k {
		av = bd
		goto ay
	}
	U = H
	goto N
az:
	cU = m.G18
	aw = base.B2i32(k == cU)
	goto M
au:
	c4 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if bw <= 1073741823 {
		goto ao
	}
	aH = c4 + 2225
	aI = bu
	aJ = bv
	goto v
aA:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6 + 1
	af = aF
	ag = aF
	ah = c
	goto K
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = v
	if ad == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if x != 0 {
		goto aB
	}
	L = 996
aC:
	if x != 0 {
		goto aD
	}
	N = c8 + 2225
aE:
	ae = 0
	if g == ae {
		C = ae
		D = N
		E = L
		F = c
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		C = ae
		D = N
		E = L
		F = c
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd == 0 {
		ch = N
		ci = L
		cj = c
		ck = g
		goto L
	}
	C = ae
	D = N
	E = L
	F = c
	goto d
c:
	aE = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if b6 <= 1073741823 {
		goto aA
	}
	af = aE
	ag = aE
	ah = c
	goto K
ah:
	K = *(*int32)(unsafe.Add(a, uint32(s)+88))
	db = m.G34
	if K == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	if y != n {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	ab = K
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	dm = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bY {
		goto aH
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bY + 1
aH:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = v
	if ac == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if g == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dc)+84))
	if bQ&67108864 == 0 {
		goto aI
	}
	dd = Fn4368(m, y, n)
	a = m.M
	aD = dd
O:
	if aD == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+88))
	aa = dl
P:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bV
	if aa == bV {
		goto D
	}
	ab = aa
	goto aG
aI:
	de = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+84))
	if -1 < df {
		goto j
	}
	if -1 < bQ {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if dg&1073741824 == 0 {
		goto j
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dh&64 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aA == 0 {
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if bR < 1 {
		goto i
	}
	aB = aA + 16
	bS = bR
aK:
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if di == n {
		aa = K
		goto P
	}
	bT = bS + -1
	if bT == 0 {
		goto i
	}
	aB = aB + 4
	bS = bT
	goto aK
j:
	dk = m.Env.PyErr_GivenExceptionMatches(m, y, n)
	a = m.M
	aD = dk
	goto O
aJ:
	aC = y
aL:
	if aC == 0 {
		goto aM
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bU != n {
		aC = bU
		goto aL
	}
	aa = K
	goto P
aM:
	dj = m.G18
	aD = base.B2i32(n == dj)
	goto O
aB:
	L = a5
	goto aC
aD:
	N = 0
	goto aE
}
func Fn4894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, X, cv, Y, Z, aF, aa, aG, ab, aH, ac, aI, cw, cx, aJ int32
	var cy, A, aK, B, aL, cz, aM, cA, aN, C, cB, ad, cC, ae, D, aO int32
	var aP, E, aQ, af, ag, ah, aR, ai, aS, cD, F, aT, aj, cE, aU, cF int32
	var aV, t, cG, aW, aX, cH, cI, cJ, i, o, p, e, aY, j, cK, ak int32
	var n, cL, aZ, al, a0, am, a1, cM, G, f, g, a2, cN, cO, u, a3 int32
	var a4, a5, H, a6, a7, a8, a9, ba, bb, l, an, bc, q, bd, r, be int32
	var k, c, bf, cP, ao, cQ, v, bg, bh, cR, cS, cT, bi, d, cU, cV int32
	var cW, cX, bj, cY, bk, ap, bl, aq, ar, bm, bn, as, bo, cZ, w, bp int32
	var at, au, bq, c0, br, av, s, c1, c2, c3, I, aw, bs, ax, bt, c4 int32
	var bu, ay, bv, c5, bw, x, az, c6, J, bx, by, c7, c8, K, bz, bA int32
	var bB, bC, bD, bE, aA, bF, bG, c9, da, y, bH, bI, aB, bJ, bK, aC int32
	var bL, bM, aD, bN, bO, bP, L, bQ, bR, bS, bT, bU, bV, bW, aE, bX int32
	var N, bY, bZ, b0, b1, b2, b3, O, b4, b5, P, b6, b7, Q, b8, b9 int32
	var ca, h, cb, cc, cd, ce, cf, cg, R, ch, ci, cj, S, db, dc, dd int32
	var T, ck, cl, U, cm, cn, V, co, cp, W, cq, cr, cs, z int32
	var ct, de, df int64
	_, _, _, _ = cG, cJ, c8, dd
	cu = m.G0
	b = cu - 128
	m.G0 = b
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	X = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	de = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	if l3 == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto h
	}
	if Y == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 59996
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	cG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aW = t + 5130
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 2 {
		goto ac
	}
	aX = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	cH = m.G12
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, t+104287, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	cs = m.G1
	Fn4766(m, cs+59982, 483, cs+922)
	a = m.M
	z = 0
g:
	m.G0 = b + 128
	return z
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
	if cl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 59996
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 21920
	db = m.G12
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, S+104287, b+32)
	a = m.M
	goto h
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ak = cK
ae:
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	if n == 0 {
		goto af
	}
	cL = m.G5
	if n != cL {
		goto ag
	}
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aZ != 0 {
		ak = aZ
		goto ae
	}
	al = 0
	G = al
	f = al
	g = al
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	u = m.Env.PyObject_VectorcallMethod(m, cO, b+64, int32(-2147483644), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if u == 0 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = G
	if H == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		h = u
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		h = u
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb == 0 {
		bW = u
		goto K
	}
	h = u
a:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if p == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto M
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		z = h
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		z = h
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		z = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	z = h
	goto g
D:
	ae = 0
	switch l2 + -2 {
	case 0:
		af = ae
		ag = ae
		goto N
	case 1:
		aP = ae
		goto O
	case 2:
		goto ak
	default:
		goto Z
	}
E:
	cw = m.G1
	cx = Fn4845(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cw+59996)
	a = m.M
	if cx < 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ != 0 {
		B = aJ
		goto al
	}
	cy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[78])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = A
al:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		C = aL
		goto an
	}
	cz = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aM {
		goto ao
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aM + 1
ao:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	C = aN
an:
	if 1 < uint32(l2) {
		i = B
		o = C
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cB == 0 {
		cj = l2
		goto I
	}
	ad = l2 + 1
	if ad == 2 {
		i = B
		o = C
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b+96+ad<<2)))
	if cC == 0 {
		cj = ad
		goto I
	}
	i = B
	o = C
	goto b
F:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto E
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto F
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto G
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	goto H
N:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	if af != 0 {
		aj = af
		goto av
	}
	cD = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[78])))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aj = F
av:
	if ag != 0 {
		i = aj
		o = ag
		goto b
	}
	cE = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aU {
		goto ax
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aU + 1
ax:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	i = aj
	o = aV
	goto b
O:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	af = E
	ag = aP
	goto N
ak:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	aP = D
	goto O
aa:
	aW = t + 5883
	goto ab
ac:
	aX = 2
	goto ad
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
aA:
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
aB:
	cM = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	G = n
	f = am
	g = cM
	goto ah
o:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = G
	if N == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if O == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	ca = m.G1
	Fn4766(m, ca+59982, aE, ca+922)
	a = m.M
	h = 0
	goto a
K:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = bW
	goto a
aj:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	if l != 0 {
		goto aC
	}
	bc = 0
	k = bc
	c = bc
v:
	bf = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[79])))
	ao = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[80])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ao, cQ)
	a = m.M
	if v == 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		d = v
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bg + 1
	d = v
P:
	if c == d {
		J = 1
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto x
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cW&64 == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+84))
	if -1 < bj {
		goto Q
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cY&64 == 0 {
		goto Q
	}
	bk = 1
	if c == d {
		w = bk
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if 1 <= bl {
		goto aF
	}
	bp = 0
aG:
	J = bp
w:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if c7 == k {
		goto S
	}
	c8 = m.Env.PyException_SetTraceback(m, l, k)
	a = m.M
S:
	K = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l
	if K == 0 {
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto z
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto A
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if J != 0 {
		goto aH
	}
	aE = 502
	goto o
aC:
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bd + 1
aI:
	r = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	if r == 0 {
		k = 0
		c = q
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		k = r
		c = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
	k = r
	c = q
	goto v
aD:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aJ
	}
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bh, cS)
	a = m.M
	if cT == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bi = Fn4790(m, ao)
	a = m.M
	if bi != 0 {
		d = bi
		goto P
	}
aK:
	aE = 503
	goto o
x:
	c6 = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	J = c6
	goto w
Q:
	if bj&67108864 == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= at {
		goto aL
	}
	az = 0
T:
	J = az
	goto w
c:
	bp = w
	goto aG
aE:
	as = c
aM:
	if as == 0 {
		goto aN
	}
	bo = *(*int32)(unsafe.Add(a, uint32(as)+128))
	if bo != d {
		as = bo
		goto aM
	}
	w = bk
	goto c
aF:
	aq = ap + 16
	ar = bl + -1
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = base.B2i32(bm == d)
	if bm == d {
		w = bn
		goto c
	}
	if ar != 0 {
		aq = aq + 4
		ar = ar + -1
		goto aO
	}
	w = bn
	goto c
aN:
	cZ = m.G18
	w = base.B2i32(d == cZ)
	goto c
aL:
	au = d + 16
	bq = at
aP:
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c == c0 {
		goto aQ
	}
	br = bq + -1
	if br != 0 {
		au = au + 4
		bq = br
		goto aP
	}
	av = 0
aR:
	s = *(*int32)(unsafe.Add(a, uint32(d+16+av<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if c3&64 == 0 {
		goto d
	}
	I = 1
	if c == s {
		x = I
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aw == 0 {
		goto aS
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bs < 1 {
		goto d
	}
	ax = aw + 16
	bt = bs
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c4 == s {
		x = I
		goto e
	}
	bu = bt + -1
	if bu == 0 {
		goto d
	}
	ax = ax + 4
	bt = bu
	goto aT
aQ:
	az = 1
	goto T
e:
	az = x
	goto T
aU:
	x = 0
	goto e
d:
	bw = av + 1
	if bw != at {
		av = bw
		goto aR
	}
	goto aU
aS:
	ay = c
aV:
	if ay == 0 {
		goto aW
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bv != s {
		ay = bv
		goto aV
	}
	x = I
	goto e
aW:
	c5 = m.G18
	if s == c5 {
		x = I
		goto e
	}
	goto d
aH:
	bF = m.G1
	Fn4766(m, bF+59982, 502, bF+922)
	a = m.M
	Fn4767(m, j, b+116, b+120, b+124)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	y = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483644), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto U
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if y == 0 {
		aE = 504
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = G
	if L == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if g == 0 {
		h = y
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		h = y
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		h = y
		goto a
	}
	bW = y
	goto K
}
func Fn6102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, b, aT, cS, R, aU, aq, aV, ar, aW, as, cT, cU, at, aX, au int32
	var aY, S, cV, cW, cX, av, cY, cZ, aZ, aw, ax, a0, c0, a1, a2, ay int32
	var z, A, c1, c2, c3, c4, a3, a4, l, a5, c, c5, a6, c6, a7, c7 int32
	var c8, f, p, az, a8, a9, c9, da, ba, bb, bc, T, db, bd, dc, aA int32
	var U, V, W, be, X, e, D, bf, n, g, h, dd, de, bg, df, aB int32
	var bh, aC, bi, bj, aD, aE, bk, bl, dg, dh, di, bm, bn, bo, bp, bq int32
	var br, bs, dj, bt, dk, bu, dl, dm, bv, bw, bx, by, dn, bz, do, bA int32
	var dp, dq, w, bB, dr, bC, bD, bE, bF, bG, bH, bI, bJ, bK, Y, d int32
	var bL, ds, dt, bM, bN, Z, bO, du, bP, aF, bQ, bR, E, dv, dw, dx int32
	var dy, aG, bS, bT, dz, dA, dB, aa, bU, aH, bV, bW, aI, bX, F, G int32
	var bY, bZ, j, b0, b1, dC, aJ, x, H, b2, dD, dE, b3, b4, b5, b6 int32
	var b7, i, k, b8, b9, ca, cb, aK, cc, o, cd, ce, dF, aL, dG, dH int32
	var cf, cg, aM, aN, ch, ci, cj, dI, ck, cl, dJ, dK, dL, cm, cn, co int32
	var ab, cp, ac, ad, ae, af, I, aO, aP, aQ, aR, aS, cq, cr, J, K int32
	var L, N, O, cs, ct, ag, ah, ai, aj, ak, cu, q, r, y, s, t int32
	var u, v, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, B, cH int32
	var C, al, cI, cJ, am, cK, cL, P, an, dM, dN, dO, ao, cM, cN, ap int32
	var cO, cP, cQ, Q int32
	var dP int64
	_, _, _, _, _ = cX, dy, dB, dL, dO
	cR = m.G0
	b = cR - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aT = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cS
	dP = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dP
	if l3 == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto c
	}
	if R == 0 {
		goto z
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto A
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 91374
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 21920
	cV = m.G12
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, S+104287, b+48)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	cQ = m.G1
	Fn5898(m, cQ+91244, 350, cQ+1745)
	a = m.M
	Q = 0
e:
	m.G0 = b + 128
	return Q
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 91374
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 21920
	dM = m.G12
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, an+104287, b+80)
	a = m.M
	goto c
aa:
	P = z + 2
	goto a
ab:
	P = z + 3
	goto a
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a5 = 0
	c = m.Env.PyList_New(m, a5)
	a = m.M
	if c != 0 {
		goto ac
	}
	B = 351
b:
	cH = m.G1
	Fn5898(m, cH+91244, B, cH+1745)
	a = m.M
	C = a5
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == 0 {
		Q = C
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		Q = C
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		Q = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = C
	goto e
C:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		ay = l2
		goto ad
	}
	aw = l2
	ax = b + 120 + l2<<2
	a0 = aZ
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c0 == 0 {
		P = aw
		goto a
	}
	a1 = aw + 1
	a2 = a0 + -1
	if a2 != 0 {
		aw = a1
		ax = ax + 4
		a0 = a2
		goto ae
	}
	ay = a1
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	z = ay
	A = b + 120 + ay<<2
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c1 == 0 {
		P = z
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c2 != 0 {
		goto ag
	}
	P = z + 1
	goto a
X:
	av = 0
	cY = m.G1
	cZ = Fn6017(m, l3, aU, b+104, av, b+120, l2, R, cY+91374, av)
	a = m.M
	if cZ < av {
		goto c
	}
	goto C
z:
	if l2 != 2 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	goto f
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = 0
	cT = m.G1
	cU = Fn6017(m, l3, aU, b+104, as, b+120, l2, R, cT+91374, as)
	a = m.M
	if cU < as {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto A
ag:
	c3 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c3 == 0 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c4 == 0 {
		goto ab
	}
	a3 = z + 4
	if a3 != 2 {
		z = a3
		A = A + 16
		goto af
	}
	goto f
ac:
	c5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[84])))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a7 == 0 {
		goto al
	}
	c7 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	f = c7
am:
	p = 351
	az = 0
	if f != 0 {
		goto an
	}
	a8 = 0
	ag = a8
	ah = a8
	ai = c
	aj = p
	ak = az
m:
	cu = 0
	q = ag
	r = ah
	y = ai
	s = aj
	t = ak
	u = cu
	v = cu
g:
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if q == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if t == 0 {
		B = s
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		B = s
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		B = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = s
	goto b
al:
	c8 = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	f = c8
	goto am
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G32
	if a9 == c9 {
		goto ao
	}
	da = m.G31
	if a9 != da {
		goto ap
	}
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba <= 1073741823 {
		goto aq
	}
	X = 0
	e = f
	D = 0
r:
	bf = 0
	n = X
	g = bf
	h = bf
s:
	if D != 0 {
		goto ar
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G32
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dd != de {
		goto as
	}
	if bg <= n {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(df+n<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bh < 1073741824 {
		bj = bh
		aD = aB
		goto E
	}
	aE = aB
F:
	Y = n + 1
	d = aE
at:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = m.G31
	if bL == ds {
		goto au
	}
	dt = m.G32
	if bL != dt {
		goto av
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM != 2 {
		E = bM
		goto G
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		bP = bN
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO + 1
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = du
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bQ <= 1073741823 {
		bW = Z
		aI = aF
		bX = bQ
		goto H
	}
	F = Z
	G = aF
I:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		i = F
		k = G
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		b5 = F
		b6 = d
		b7 = G
		goto J
	}
	i = F
	k = G
i:
	if h == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto u
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aK = 0
	cc = Fn6103(m, i, a4)
	a = m.M
	if cc < aK {
		goto K
	}
	if cc == 0 {
		n = Y
		g = k
		h = i
		goto s
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cd + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = i
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ce {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ce + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF <= aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dG+aL<<2))) = o
	n = Y
	g = k
	h = i
	goto s
L:
	if 1073741823 < aA {
		X = U
		e = V
		D = W
		goto r
	}
	be = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		X = U
		e = V
		D = W
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = U
	e = V
	D = W
	goto r
ap:
	T = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if T != 0 {
		goto aA
	}
	ag = f
	ah = 0
	ai = c
	aj = p
	ak = az
	goto m
aq:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	bc = 0
	aA = bb
	U = bc
	V = f
	W = bc
	goto L
aA:
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if bd == 0 {
		ag = f
		ah = T
		ai = c
		aj = p
		ak = az
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = dc
	U = -1
	V = T
	W = bd
	goto L
M:
	if K == 0 {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = J
	r = e
	y = c
	s = p
	t = L
	u = N
	v = O
	goto g
v:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	J = aO
	K = aP
	L = aQ
	N = aR
	O = aS
	goto M
w:
	if h == 0 {
		J = ac
		K = g
		L = ad
		N = ae
		O = af
		goto M
	}
	I = h
	aO = ac
	aP = g
	aQ = ad
	aR = ae
	aS = af
	goto v
j:
	cp = 0
	ac = d
	ad = cp
	ae = ab
	af = cp
	goto w
O:
	co = 0
	ac = co
	ad = co
	ae = cm
	af = cn
	goto w
P:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	dI = Fn6026(m)
	a = m.M
	if dI != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ck = m.G1
	if x != 0 {
		goto aC
	}
	cl = 21920
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck + cl
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ck+45284, b+32)
	a = m.M
aB:
	cm = x
	cn = 0
	goto O
aE:
	aN = 0
	I = i
	aO = aN
	aP = k
	aQ = aK
	aR = aN
	aS = aN
	goto v
h:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto R
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if h == 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[84])))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if bu == 0 {
		goto aF
	}
	dl = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, l, bt, c)
	a = m.M
	bv = dl
aG:
	bw = 0
	if bv < bw {
		bH = bw
		bI = c
		bJ = p
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	dn = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[85])))
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bA == 0 {
		goto aH
	}
	dp = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l, bz)
	a = m.M
	w = dp
aI:
	if w != 0 {
		goto aJ
	}
	B = 352
	goto b
ar:
	bk = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bk != 0 {
		Y = n
		d = bk
		goto at
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto h
	}
	dg = m.G23
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = Fn5933(m, bl, dh)
	a = m.M
	if di != 0 {
		goto aK
	}
	bm = 0
	cm = bm
	cn = bm
	goto O
E:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bj + 1
	aE = aD
	goto F
as:
	if bg <= n {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		aE = aC
		goto F
	}
	bj = bi
	aD = aC
	goto E
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aF:
	dm = m.Env.PyObject_SetAttr(m, l, bt, c)
	a = m.M
	bv = dm
	goto aG
S:
	bK = 0
	ag = bH
	ah = bK
	ai = bI
	aj = bJ
	ak = bK
	goto m
aH:
	dq = m.Env.PyObject_GetAttr(m, l, bz)
	a = m.M
	w = dq
	goto aI
aJ:
	bB = 0
	dr = m.Env.PyObject_DelItem(m, w, a4)
	a = m.M
	if !(bB <= dr) {
		bH = bB
		bI = w
		bJ = 352
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		C = bE
		goto B
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	C = bG
	goto B
J:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	i = b5
	k = b7
	goto i
av:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aL
	}
	ab = 0
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bX + 1
	F = bW
	G = aI
	goto I
aM:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU + 1
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741824 <= bV {
		F = aa
		G = aH
		goto I
	}
	bW = aa
	aI = aH
	bX = bV
	goto H
G:
	if E < 3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dv = m.G1
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, dv+104371, b)
	a = m.M
	ab = 0
	goto j
au:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bR == 2 {
		goto aM
	}
	E = bR
	goto G
aO:
	aG = 0
	if E < aG {
		ab = aG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	bS = m.G1
	if E == 1 {
		goto aP
	}
	bT = 21920
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	dz = m.G22
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bS+45284, b+16)
	a = m.M
	ab = aG
	goto j
aP:
	bT = 104833
	goto aQ
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	dC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	x = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if x == 0 {
		ch = 0
		goto P
	}
	H = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if H == 0 {
		ch = 1
		goto P
	}
	b2 = 0
	dD = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dE = Fn6023(m, dD, 2)
	a = m.M
	if !(b2 <= dE) {
		ac = b2
		ad = j
		ae = x
		af = H
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		i = x
		k = H
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		i = x
		k = H
		goto i
	}
	b5 = x
	b6 = j
	b7 = H
	goto J
K:
	goto aE
az:
	dH = m.Env.PyList_Append(m, c, o)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	aM = 0
	if dH == aM {
		n = Y
		g = k
		h = i
		goto s
	}
	I = i
	aO = o
	aP = k
	aQ = aK
	aR = aM
	aS = aM
	goto v
aC:
	cl = 104833
	goto aD
}
func Fn6110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, aN, cA, K, aO, ai, aP, aj, aQ, ak, cB, cC, al, aR, am int32
	var aS, L, cD, cE, cF, an, cG, cH, aT, ao, ap, aU, cI, aV, aW, aq int32
	var v, w, cJ, cK, cL, cM, aX, aY, l, aZ, c, a0, cN, a1, cO, a2 int32
	var cP, cQ, f, a3, a4, cR, cS, a5, a6, a7, N, cT, a8, ar, as, a9 int32
	var cU, at, O, P, Q, ba, R, e, x, bb, n, g, h, cV, cW, bc int32
	var cX, au, bd, av, be, bf, aw, ax, bg, bh, cY, cZ, c0, ay, bi, bj int32
	var bk, bl, bm, bn, bo, c1, c2, S, bp, bq, br, bs, bt, bu, bv, c3 int32
	var az, T, bw, U, d, bx, c4, c5, by, bz, V, bA, c6, bB, aA, bC int32
	var bD, y, c7, c8, c9, da, aB, bE, bF, db, dc, dd, W, bG, aC, bH int32
	var aD, bI, bJ, z, A, bK, bL, j, bM, bN, de, aE, u, B, bO, df int32
	var dg, bP, bQ, bR, bS, bT, i, k, bU, bV, bW, bX, aF, bY, aG, dh int32
	var aH, bZ, di, X, dj, b0, b1, b2, dk, b3, b4, dl, dm, dn, Y, b5 int32
	var b6, b7, b8, Z, aa, ab, ac, aI, aJ, C, aK, aL, aM, b9, ca, D int32
	var E, F, G, H, cb, cc, p, q, r, s, t, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, o, ad, cq, cr, ae, cs, ct, I int32
	var af, do, dp, dq, ag, cu, cv, ah, cw, cx, cy, J int32
	var dr int64
	_, _, _, _, _ = cF, da, dd, dn, dq
	cz = m.G0
	b = cz - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cA
	dr = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	if l3 == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto c
	}
	if K == 0 {
		goto y
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto z
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 5539
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 21920
	cD = m.G12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, L+104287, b+48)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	cy = m.G1
	Fn5898(m, cy+5504, 363, cy+1745)
	a = m.M
	J = 0
e:
	m.G0 = b + 128
	return J
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 5539
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 21920
	do = m.G12
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, af+104287, b+80)
	a = m.M
	goto c
X:
	I = v + 2
	goto a
Y:
	I = v + 3
	goto a
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aZ = 0
	c = m.Env.PyList_New(m, aZ)
	a = m.M
	if c != 0 {
		goto Z
	}
	a0 = m.G1
	Fn5898(m, a0+5504, 364, a0+1745)
	a = m.M
	o = aZ
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		J = o
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		J = o
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		J = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	J = o
	goto e
A:
	aT = (2 - l2) & 3
	if aT == 0 {
		aq = l2
		goto aa
	}
	ao = l2
	ap = b + 120 + l2<<2
	aU = aT
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cI == 0 {
		I = ao
		goto a
	}
	aV = ao + 1
	aW = aU + -1
	if aW != 0 {
		ao = aV
		ap = ap + 4
		aU = aW
		goto ab
	}
	aq = aV
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = aq
	w = b + 120 + aq<<2
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cJ == 0 {
		I = v
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cK != 0 {
		goto ad
	}
	I = v + 1
	goto a
U:
	an = 0
	cG = m.G1
	cH = Fn6017(m, l3, aO, b+104, an, b+120, l2, K, cG+5539, an)
	a = m.M
	if cH < an {
		goto c
	}
	goto A
y:
	if l2 != 2 {
		goto W
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	goto f
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = 0
	cB = m.G1
	cC = Fn6017(m, l3, aO, b+104, ak, b+120, l2, K, cB+5539, ak)
	a = m.M
	if cC < ak {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aP + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto z
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cL == 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cM == 0 {
		goto Y
	}
	aX = v + 4
	if aX != 2 {
		v = aX
		w = w + 16
		goto ac
	}
	goto f
Z:
	cN = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[84])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a2 == 0 {
		goto ai
	}
	cP = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	f = cP
aj:
	if f != 0 {
		goto ak
	}
	a3 = 0
	ar = a3
	as = a3
B:
	a9 = 0
	p = ar
	q = as
	r = 0
	s = a9
	t = a9
g:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if p == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cp = m.G1
	Fn5898(m, cp+5504, 364, cp+1745)
	a = m.M
	o = 0
	goto b
ai:
	cQ = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	f = cQ
	goto aj
h:
	bb = 0
	n = R
	g = bb
	h = bb
s:
	if x != 0 {
		goto al
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G32
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cV != cW {
		goto am
	}
	if bc <= n {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cX+n<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if bd < 1073741824 {
		bf = bd
		aw = au
		goto D
	}
	ax = au
E:
	U = n + 1
	d = ax
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G31
	if bx == c4 {
		goto ao
	}
	c5 = m.G32
	if bx != c5 {
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 2 {
		y = by
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		bB = bz
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bA + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = c6
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bC <= 1073741823 {
		aD = aA
		bI = V
		bJ = bC
		goto G
	}
	z = aA
	A = V
H:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		i = z
		k = A
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL == 0 {
		bR = z
		bS = d
		bT = A
		goto I
	}
	i = z
	k = A
j:
	if h == 0 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aF = 0
	bY = Fn6025(m, k, aY)
	a = m.M
	if aF <= bY {
		goto ar
	}
	aG = 0
	aI = i
	aJ = aF
	C = k
	aK = aG
	aL = aG
	aM = aG
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	D = aJ
	E = aI
	F = aK
	G = aL
	H = aM
as:
	if E == 0 {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	p = D
	q = e
	r = F
	s = G
	t = H
	goto g
L:
	if 1073741823 < at {
		R = O
		e = P
		x = Q
		goto h
	}
	ba = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		R = O
		e = P
		x = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = O
	e = P
	x = Q
	goto h
at:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	at = cU
	O = -1
	P = N
	Q = a8
	goto L
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = m.G32
	if a4 == cR {
		goto au
	}
	cS = m.G31
	if a4 != cS {
		goto av
	}
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 <= 1073741823 {
		goto aw
	}
	R = 0
	e = f
	x = 0
	goto h
av:
	N = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if N != 0 {
		goto ax
	}
	ar = f
	as = 0
	goto B
aw:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	a7 = 0
	at = a6
	O = a7
	P = f
	Q = a7
	goto L
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	if a8 != 0 {
		goto at
	}
	ar = f
	as = N
	goto B
v:
	if h == 0 {
		D = Z
		E = g
		F = aa
		G = ab
		H = ac
		goto as
	}
	aI = g
	aJ = Z
	C = h
	aK = aa
	aL = ab
	aM = ac
	goto J
M:
	Z = 0
	aa = b6
	ab = b7
	ac = b8
	goto v
k:
	b5 = 0
	Z = d
	aa = b5
	ab = b5
	ac = Y
	goto v
ay:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dk = Fn6026(m)
	a = m.M
	if dk != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0
	b3 = m.G1
	if u != 0 {
		goto aA
	}
	b4 = 21920
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b3 + b4
	dl = m.G22
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, b3+45284, b+32)
	a = m.M
az:
	b6 = u
	b7 = 0
	b8 = 0
	goto M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto O
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if h == 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	S = m.Env.PyObject_VectorcallMethod(m, c2, b+104, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if S == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt <= 1073741823 {
		goto aE
	}
	o = c
	goto b
al:
	bg = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bg != 0 {
		U = n
		d = bg
		goto an
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto i
	}
	cY = m.G23
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn5933(m, bh, cZ)
	a = m.M
	if c0 != 0 {
		goto aF
	}
	ay = 0
	b6 = ay
	b7 = ay
	b8 = ay
	goto M
D:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bf + 1
	ax = aw
	goto E
am:
	if bc <= n {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < be {
		ax = av
		goto E
	}
	bf = be
	aw = av
	goto D
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
R:
	if 1073741823 < az {
		o = T
		goto b
	}
	bw = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		o = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = T
	goto b
aD:
	bv = m.G1
	Fn5898(m, bv+5504, 365, bv+1745)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	az = c3
	T = 0
	goto R
aE:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	az = bu
	T = c
	goto R
S:
	goto ay
I:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	i = bR
	k = bT
	goto j
ap:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aG
	}
	Y = 0
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	z = aD
	A = bI
	goto H
aH:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
aI:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= bH {
		z = aC
		A = W
		goto H
	}
	aD = aC
	bI = W
	bJ = bH
	goto G
F:
	if y < 3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c7 = m.G1
	c8 = m.G22
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+104371, b)
	a = m.M
	Y = 0
	goto k
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 2 {
		goto aH
	}
	y = bD
	goto F
aJ:
	aB = 0
	if y < aB {
		Y = aB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	bE = m.G1
	if y == 1 {
		goto aK
	}
	bF = 21920
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE + bF
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bE+45284, b+16)
	a = m.M
	Y = aB
	goto k
aK:
	bF = 104833
	goto aL
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(de)+112))
	u = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		b0 = 0
		goto S
	}
	B = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if B == 0 {
		b0 = 1
		goto S
	}
	bO = 0
	df = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dg = Fn6023(m, df, 2)
	a = m.M
	if !(bO <= dg) {
		Z = bO
		aa = u
		ab = j
		ac = B
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		i = B
		k = u
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		i = B
		k = u
		goto j
	}
	bR = B
	bS = j
	bT = u
	goto I
ar:
	if bY == 0 {
		n = U
		g = i
		h = k
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dh <= aH {
		goto aM
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(di+aH<<2))) = i
	n = U
	g = i
	h = k
	goto s
aM:
	X = 0
	dj = m.Env.PyList_Append(m, c, i)
	a = m.M
	if dj == X {
		n = U
		g = i
		h = k
		goto s
	}
	aI = i
	aJ = aF
	C = k
	aK = X
	aL = X
	aM = X
	goto J
aA:
	b4 = 104833
	goto aB
}
func Fn6122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, ap, bP, G, aq, S, ar, T, as, U, bQ, bR, V, at, W int32
	var au, H, bS, bT, bU, X, bV, bW, av, Y, Z, aw, bX, ax, ay, aa int32
	var u, v, bY, bZ, b0, b1, az, b2, aA, b3, f, b4, aB, b5, b6, g int32
	var b7, b8, b9, ca, aC, aD, aE, aF, aG, aH, aI, aJ, cb, aK, cc, aL int32
	var cd, ce, h, aM, aN, aO, cf, cg, w, aP, ab, aQ, aR, aS, d, aT int32
	var aU, ch, aV, ci, aW, cj, ck, i, cl, cm, cn, co, aX, aY, aZ, a0 int32
	var cp, a1, cq, a2, cr, cs, c, z, ct, a3, cu, cv, ac, a4, cw, a5 int32
	var a6, cx, a7, cy, A, ad, a8, ae, a9, ba, bb, bc, B, af, bd, ag int32
	var ah, ai, cz, cA, aj, be, cB, ak, bf, cC, bg, bh, l, cD, cE, cF int32
	var cG, cH, I, bi, bj, cI, cJ, cK, bk, cL, cM, bl, cN, cO, cP, cQ int32
	var cR, bm, cS, cT, cU, cV, n, cW, cX, cY, cZ, c0, J, bn, bo, bp int32
	var bq, br, bs, c1, c2, C, bt, K, o, c3, c4, c5, c6, c7, L, bu int32
	var bv, al, am, q, e, bw, bx, c8, c9, D, by, r, j, p, bz, bA int32
	var bB, an, s, t, bC, bD, ao, bE, k, N, bF, bG, O, bH, bI, E int32
	var P, da, db, dc, Q, bJ, bK, R, bL, bM, bN, F int32
	var dd int64
	var de, df, x, y float64
	_, _ = bU, dc
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	dd = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	if l3 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto i
	}
	if G == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto t
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 43320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 21920
	bS = m.G12
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+104287, b)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	bN = m.G1
	Fn5898(m, bN+43284, 466, bN+1745)
	a = m.M
	F = 0
k:
	m.G0 = b + 80
	return F
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 43320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 21920
	da = m.G12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, P+104287, b+32)
	a = m.M
	goto i
M:
	E = u + 2
	goto h
N:
	E = u + 3
	goto h
l:
	b2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[89])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aB == 0 {
		goto O
	}
	b5 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, f, aA)
	a = m.M
	g = b5
P:
	if g != 0 {
		goto Q
	}
	ao = 468
u:
	bE = m.G1
	Fn5898(m, bE+43284, ao, bE+1745)
	a = m.M
	k = 0
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		F = k
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		F = k
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		F = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = k
	goto k
v:
	av = (2 - l2) & 3
	if av == 0 {
		aa = l2
		goto R
	}
	Y = l2
	Z = b + 72 + l2<<2
	aw = av
S:
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bX == 0 {
		E = Y
		goto h
	}
	ax = Y + 1
	ay = aw + -1
	if ay != 0 {
		Y = ax
		Z = Z + 4
		aw = ay
		goto S
	}
	aa = ax
R:
	if uint32(l2+1) < 3 {
		goto l
	}
	u = aa
	v = b + 72 + aa<<2
T:
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if bY == 0 {
		E = u
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bZ != 0 {
		goto U
	}
	E = u + 1
	goto h
J:
	X = 0
	bV = m.G1
	bW = Fn6017(m, l3, aq, b+56, X, b+72, l2, G, bV+43320, X)
	a = m.M
	if bW < X {
		goto i
	}
	goto v
s:
	if l2 != 2 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto l
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = 0
	bQ = m.G1
	bR = Fn6017(m, l3, aq, b+56, U, b+72, l2, G, bQ+43320, U)
	a = m.M
	if bR < U {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto v
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto t
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b0 == 0 {
		goto M
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b1 == 0 {
		goto N
	}
	az = u + 4
	if az != 2 {
		u = az
		v = v + 16
		goto T
	}
	goto l
O:
	b6 = m.Env.PyObject_GetAttr(m, f, aA)
	a = m.M
	g = b6
	goto P
Q:
	b7 = m.G9
	if g == b7 {
		goto w
	}
	b8 = m.G10
	if g == b8 {
		goto w
	}
	b9 = m.G5
	if g != b9 {
		goto Z
	}
w:
	ca = m.G9
	aE = base.B2i32(g == ca)
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aE != 0 {
		goto ab
	}
	aH = m.G9
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		k = aH
		goto e
	}
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	k = aJ
	goto e
f:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		k = s
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		k = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto e
c:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	bB = m.G1
	Fn5898(m, bB+43284, r, bB+1745)
	a = m.M
	an = 0
	if p == an {
		k = an
		goto e
	}
	s = an
	t = p
	goto f
Z:
	aC = 0
	aD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aC <= aD {
		aE = aD
		goto aa
	}
	r = 468
	j = g
	p = aC
	goto c
ab:
	cb = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[90])))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aL == 0 {
		goto ac
	}
	cd = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, f, aK)
	a = m.M
	h = cd
ad:
	aM = 472
	if h == 0 {
		ao = aM
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
ae:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	w = m.Env.PyObject_VectorcallMethod(m, cg, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto p
	}
	ab = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		aR = ab
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ
af:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if w == 0 {
		ao = aM
		goto u
	}
	d = Fn6084(m, w, b3)
	a = m.M
	if d != 0 {
		goto ag
	}
	r = 472
	j = w
	p = 0
	goto c
ac:
	ce = m.Env.PyObject_GetAttr(m, f, aK)
	a = m.M
	h = ce
	goto ad
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	ch = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[92])))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aW == 0 {
		goto ah
	}
	cj = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, f, aV)
	a = m.M
	i = cj
ai:
	if i == 0 {
		goto A
	}
	cl = m.G9
	if i == cl {
		goto B
	}
	cm = m.G10
	if i == cm {
		goto B
	}
	cn = m.G5
	if i != cn {
		goto aj
	}
B:
	co = m.G9
	aY = base.B2i32(i == co)
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if aY == 0 {
		goto al
	}
	cp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[92])))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a2 == 0 {
		goto am
	}
	cr = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	c = cr
an:
	if c == 0 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G29
	if z != ct {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G29
	if a3 != cu {
		goto ap
	}
	de = *(*float64)(unsafe.Add(a, uint32(d)+8))
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_gt(de, df) == 0 {
		goto b
	}
	e = 1
a:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	c8 = m.G10
	c9 = m.G9
	if e != 0 {
		goto aq
	}
	D = c8
ar:
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		s = D
		t = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
	s = D
	t = d
	goto f
ah:
	ck = m.Env.PyObject_GetAttr(m, f, aV)
	a = m.M
	i = ck
	goto ai
d:
	if 0 <= q {
		e = q
		goto a
	}
	r = 473
	j = c
	p = d
	goto c
q:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	q = am
	goto d
E:
	o = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if o != 0 {
		goto as
	}
	r = 473
	j = c
	p = d
	goto c
m:
	e = base.B2i32(0 < K)
	goto a
r:
	if C == 0 {
		e = af
		goto a
	}
	if A&2 != 0 {
		goto at
	}
	bt = C
au:
	K = bt
	goto m
b:
	e = 0
	goto a
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = c1 - c2
	goto r
A:
	bs = m.G1
	Fn5898(m, bs+43284, 473, bs+1745)
	a = m.M
	s = 0
	t = d
	goto f
aj:
	aX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto ak
	}
	r = 473
	j = i
	p = d
	goto c
al:
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		s = bp
		t = d
		goto f
	}
	br = m.G10
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	s = br
	t = d
	goto f
am:
	cs = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	c = cs
	goto an
F:
	e = base.B2i32(0 < bk)
	goto a
g:
	n = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if n != 0 {
		goto aw
	}
	r = 473
	j = c
	p = d
	goto c
ao:
	cx = m.G28
	if z != cx {
		goto ax
	}
	if d == c {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G28
	if a7 != cy {
		goto ay
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != ad {
		goto az
	}
	B = int32(uint32(A) >> 3)
aA:
	af = 0
	if B == af {
		e = af
		goto a
	}
	if B == 1 {
		goto av
	}
	bd = B<<2 + 8
	ag = B
	ah = d + bd
	ai = c + bd
aB:
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = cz - cA
	if uint32(ag) < 2 {
		C = aj
		goto r
	}
	be = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + be
		ai = ai + be
		goto aB
	}
	C = aj
	goto r
ap:
	cv = m.G28
	if a3 != cv {
		goto g
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ac) {
		goto aC
	}
	a4 = 1
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_gt(x, base.F64_convert_i32_s(cw*(a4-ac&3))) == 0 {
		goto b
	}
	e = a4
	goto a
aC:
	if uint64(base.I64_reinterpret_f64(x)<<1) < 18437736874454810624 {
		goto aD
	}
	if base.F64_gt(x, float64(0)) == 0 {
		goto b
	}
	e = 1
	goto a
aD:
	a5 = ac & 3
	if base.F64_ge(x, float64(0)) == 0 {
		goto aE
	}
	a6 = 1
	if uint32(a6) < uint32(a5) {
		e = a6
		goto a
	}
	if base.F64_lt(x, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto E
aE:
	if a5 == 0 {
		goto b
	}
	if base.F64_gt(x, float64(-1.073741824e+09)) == 0 {
		goto E
	}
	e = 1
	goto a
ax:
	cI = m.G27
	if z != cI {
		goto aF
	}
	if d == c {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = m.G27
	if cJ != cK {
		goto g
	}
	bk = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if bk != -1 {
		goto F
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto F
	}
	r = 473
	j = c
	p = d
	goto c
ay:
	cB = m.G29
	if a7 != cB {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ak) {
		goto aG
	}
	bf = 1
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(y, base.F64_convert_i32_s(cC*(bf-ak&3))) != 0 {
		e = bf
		goto a
	}
	goto b
az:
	a8 = 3
	ae = A & a8
	a9 = ad & a8
	if !(uint32(ae) <= uint32(a9)) {
		K = -1
		goto m
	}
	if !(uint32(a9) <= uint32(ae)) {
		K = 1
		goto m
	}
	ba = 3
	bb = int32(uint32(A) >> (uint(ba) % 32))
	bc = (bb - int32(uint32(ad)>>(uint(ba)%32))) * (1 - ae)
	if bc != 0 {
		K = bc
		goto m
	}
	B = bb
	goto aA
aG:
	if uint64(base.I64_reinterpret_f64(y)<<1) < 18437736874454810624 {
		goto aH
	}
	if base.F64_lt(y, float64(0)) == 0 {
		goto b
	}
	e = 1
	goto a
aH:
	bg = ak & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto aI
	}
	bh = 1
	if uint32(bh) < uint32(bg) {
		goto b
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		e = bh
		goto a
	}
aJ:
	l = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if l != 0 {
		goto aK
	}
	r = 473
	j = c
	p = d
	goto c
aI:
	if bg == 0 {
		e = 1
		goto a
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aJ
aK:
	cD = m.G9
	if l == cD {
		goto G
	}
	cE = m.G10
	if l == cE {
		goto G
	}
	cF = m.G5
	if l != cF {
		goto aL
	}
G:
	cG = m.G9
	I = base.B2i32(l == cG)
aM:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		q = I
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj == 0 {
		al = l
		am = I
		goto q
	}
	q = I
	goto d
aL:
	cH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	I = cH
	goto aM
aF:
	cM = m.G35
	if z != cM {
		goto aN
	}
	if d == c {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G35
	if bl != cN {
		goto aO
	}
	cO = Fn6123(m, d, c)
	a = m.M
	e = cO
	goto a
aN:
	cR = m.G36
	if z != cR {
		goto g
	}
	if d == c {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G36
	if bm != cS {
		goto aP
	}
	cT = Fn6125(m, d, c)
	a = m.M
	e = cT
	goto a
aO:
	cP = m.G36
	if bl != cP {
		goto g
	}
	cQ = Fn6124(m, d, c)
	a = m.M
	e = cQ
	goto a
aP:
	cU = m.G35
	if bm != cU {
		goto g
	}
	cV = Fn6126(m, d, c)
	a = m.M
	e = cV
	goto a
aw:
	cW = m.G9
	if n == cW {
		goto H
	}
	cX = m.G10
	if n == cX {
		goto H
	}
	cY = m.G5
	if n != cY {
		goto aQ
	}
H:
	cZ = m.G9
	J = base.B2i32(n == cZ)
aR:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		q = J
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		q = J
		goto d
	}
	al = n
	am = J
	goto q
aQ:
	c0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	J = c0
	goto aR
at:
	bt = 0 - C
	goto au
as:
	c3 = m.G9
	if o == c3 {
		goto I
	}
	c4 = m.G10
	if o == c4 {
		goto I
	}
	c5 = m.G5
	if o != c5 {
		goto aS
	}
I:
	c6 = m.G9
	L = base.B2i32(o == c6)
aT:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		q = L
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		q = L
		goto d
	}
	al = o
	am = L
	goto q
aS:
	c7 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	L = c7
	goto aT
aq:
	D = c9
	goto ar
}
func Fn7505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, cB, b, ad, v, cC, ae, r, cD, aA, af, aB, ag, aC, cE, K int32
	var c, d, aD, aE, cF, ah, cG, C, aF, aG, cH, cI, cJ, aH, g, cK int32
	var aI, cL, aJ, cM, cN, e, aK, aL, cO, cP, w, x, aM, aN, ai, aj int32
	var aO, aP, L, l, s, N, aQ, y, aR, aS, aT, aU, aV, aW, O, aX int32
	var aY, aZ, a0, a1, a2, D, P, a3, a4, f, a5, Q, a6, a7, a8, a9 int32
	var ba, R, bb, bc, S, bd, cQ, T, t, n, cR, be, cS, cT, cU, cV int32
	var cW, ak, bf, al, bg, cX, bh, am, bi, cY, cZ, an, U, c0, ao, c1 int32
	var E, bj, bk, c2, c3, c4, bl, h, c5, bm, c6, bn, c7, c8, i, bo int32
	var bp, bq, c9, da, ap, aq, br, bs, bt, bu, bv, z, F, bw, db, dc int32
	var o, bx, by, bz, bA, ar, bB, bC, dd, as, de, G, bD, bE, df, dg int32
	var dh, bF, j, di, bG, dj, bH, dk, dl, k, bI, bJ, bK, dm, dn, at int32
	var au, bL, bM, bN, bO, bP, bQ, A, H, V, bR, bS, bT, bU, bV, bW int32
	var bX, av, bY, bZ, aw, b0, b1, ax, b2, b3, b4, W, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, I, ce, p, q, B, J, cf, X, cg, ch, ci int32
	var cj, ck, cl, Y, cm, cn, Z, co, cp, aa, cq, cr, cs, ct, cu, cv int32
	var cw, ay, ab, ac, cx, cy, cz, cA, u int32
	az = 0
	cB = m.G0
	b = cB - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	ad = b + 16
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ae = cC
U:
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r == 0 {
		goto V
	}
	cD = m.G5
	if r != cD {
		goto W
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aA != 0 {
		ae = aA
		goto U
	}
	af = 0
	K = af
	c = af
	d = af
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[93])))
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[94])))
	cG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ah, cG)
	a = m.M
	if C == aD {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		g = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
	g = C
A:
	cK = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[95])))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aJ == 0 {
		goto Z
	}
	cM = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	e = cM
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		f = g
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = m.G21
	if cO == cP {
		goto ab
	}
	L = ad
	l = 0
	s = e
	N = -2147483648
f:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	y = Fn7374(m, s, L, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if l == aQ {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	if y == aV {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+92))
	O = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = K
	if O == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		u = y
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		u = y
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		cz = c
		cA = y
		goto D
	}
	u = y
b:
	m.G0 = b + 32
	return u
W:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ae:
	cE = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	K = r
	c = cE
	d = ag
	goto X
D:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	u = cA
	goto b
a:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == a5 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	if f == a8 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	bd = *(*int32)(unsafe.Add(a, uint32(v)+88))
	cQ = m.G69
	T = 36
	if bd == S {
		I = T
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	n = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if t == n {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	if be&67108864 == 0 {
		goto af
	}
	cS = Fn7506(m, t, n)
	a = m.M
	an = cS
E:
	if an == 0 {
		I = T
		goto c
	}
m:
	U = m.G1
	Fn7376(m, U+31788, 36, U+1905)
	a = m.M
	Fn7507(m, v, b+28, b+20, b+24)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93])))
	ao = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if E == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		h = E
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
	h = E
F:
	c5 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[97])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bn == 0 {
		goto ah
	}
	c7 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	i = c7
ai:
	bo = 40
	if i != 0 {
		goto aj
	}
	p = S
	q = h
	B = 0
	J = bo
d:
	cf = *(*int32)(unsafe.Add(a, uint32(v)+92))
	X = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = K
	if X == 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto p
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Y == 0 {
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cw = m.G1
	Fn7376(m, cw+31788, J, cw+1905)
	a = m.M
	ay = 0
	if B == ay {
		u = ay
		goto b
	}
	ab = ay
	ac = B
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		u = ab
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		u = ab
		goto b
	}
	cz = ac
	cA = ab
	goto D
Y:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto G
	}
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aG, cI)
	a = m.M
	if cJ != 0 {
		goto al
	}
	f = 0
	goto a
G:
	aH = Fn7379(m, ah)
	a = m.M
	if aH != 0 {
		g = aH
		goto A
	}
	f = 0
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
Z:
	cN = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	e = cN
	goto aa
ab:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
am:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	ai = 1
	aj = b + 12
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		L = aj
		l = w
		s = x
		N = ai
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		L = aj
		l = w
		s = x
		N = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = aj
	l = w
	s = x
	N = ai
	goto f
ac:
	D = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P == D {
		f = D
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		f = D
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	if a4 != 0 {
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = D
	goto a
c:
	ce = 0
	p = S
	q = ce
	B = ce
	J = I
	goto d
af:
	cT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+84))
	if -1 < cU {
		goto e
	}
	if -1 < be {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cV&1073741824 == 0 {
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if cW&64 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ak == 0 {
		goto ao
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if bf < 1 {
		I = T
		goto c
	}
	al = ak + 16
	bg = bf
ap:
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if cX == n {
		goto m
	}
	bh = bg + -1
	if bh == 0 {
		I = T
		goto c
	}
	al = al + 4
	bg = bh
	goto ap
e:
	cZ = m.Env.PyErr_GivenExceptionMatches(m, t, n)
	a = m.M
	an = cZ
	goto E
ao:
	am = t
aq:
	if am == 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)+128))
	if bi != n {
		am = bi
		goto aq
	}
	goto m
ar:
	cY = m.G18
	an = base.B2i32(n == cY)
	goto E
H:
	I = 40
	goto c
ag:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto as
	}
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bk, c3)
	a = m.M
	if c4 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bl = Fn7379(m, ao)
	a = m.M
	if bl == 0 {
		goto H
	}
	h = bl
	goto F
ah:
	c8 = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	i = c8
	goto ai
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G21
	if c9 == da {
		goto at
	}
	bv = ad
	z = 0
	F = i
	bw = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	o = Fn7374(m, F, bv, bw)
	a = m.M
	if z == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	ar = 0
	if o != 0 {
		goto av
	}
	bB = 0
	p = bB
	q = ar
	B = bB
	J = bo
	goto d
at:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < br {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = br + 1
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bs + 1
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bv = b + 12
	z = aq
	F = ap
	bw = 2
	goto au
av:
	bC = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93])))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94])))
	de = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dd, as, de)
	a = m.M
	if G == 0 {
		goto ay
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		j = G
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bD + 1
	j = G
L:
	di = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[99])))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bH == 0 {
		goto az
	}
	dk = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, j, bG)
	a = m.M
	k = dk
aA:
	bI = 41
	if k == 0 {
		p = j
		q = ar
		B = o
		J = bI
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dn = m.G21
	if dm == dn {
		goto aB
	}
	bP = -2147483647
	bQ = ad
	A = 0
	H = k
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	V = Fn7374(m, H, bQ, bP)
	a = m.M
	if A == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	if V != 0 {
		goto aD
	}
	cc = 0
	cd = bI
aE:
	p = 0
	q = cc
	B = o
	J = cd
	goto d
O:
	cc = ar
	cd = 41
	goto aE
ay:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aF
	}
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bE, dg)
	a = m.M
	if dh == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bF = Fn7379(m, as)
	a = m.M
	if bF == 0 {
		goto O
	}
	j = bF
	goto L
az:
	dl = m.Env.PyObject_GetAttr(m, j, bG)
	a = m.M
	k = dl
	goto aA
aB:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bL + 1
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bM + 1
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bP = 2
	bQ = b + 12
	A = au
	H = at
	goto aC
aD:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bX + 1
aI:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	W = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	if W == b5 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	if d == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	ab = o
	ac = o
	goto ak
}
func Fn8791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, cc, b, e, cd, ce, an, cf, cg, ch, S, ao, ci, cj, ap, ck int32
	var cl, cm, d, N, cn, y, co, cp, T, cq, cr, cs, ct, f, cu, cv int32
	var cw, cx, cy, U, aq, ar, z, as, at, au, cz, V, cA, A, av, aw int32
	var cB, cC, cD, ax, cE, cF, cG, ay, B, cH, cI, g, cJ, cK, s, n int32
	var az, aA, aB, aC, aD, cL, aE, W, aF, cM, aG, aH, aI, o, C, aJ int32
	var aK, D, aL, aM, aN, aO, aP, aQ, aR, aS, cN, X, cO, E, aT, aU int32
	var cP, cQ, cR, aV, aW, aX, Y, Z, aY, aZ, h, cS, cT, aa, ab, a0 int32
	var a1, a2, a3, p, a4, j, a5, ac, cU, cV, q, a6, F, a7, a8, a9 int32
	var ba, bb, bc, bd, cW, k, cX, cY, ad, ae, be, bf, bg, bh, t, G int32
	var bi, bj, cZ, c0, c1, bk, H, bl, bm, bn, bo, bp, bq, br, bs, af int32
	var bt, bu, bv, bw, c2, O, bx, by, bz, u, v, r, bA, bB, P, Q int32
	var bC, bD, i, c3, c4, ag, ah, bE, bF, bG, bH, bI, I, bJ, w, ai int32
	var J, bK, bL, bM, bN, bO, c5, l, c6, c7, aj, ak, bP, bQ, bR, bS int32
	var K, x, bT, bU, c8, c9, da, bV, L, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, al, b4, b5, b6, b7, db, R, b8, b9, c, dc, ca, dd, cb int32
	am = 0
	cc = m.G0
	b = cc - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cd {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
		cb = am
	}
P:
	m.G0 = b + 32
	return cb
h:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cb = dd
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8491(m, l0)
	a = m.M
	goto h
a:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dc == 0 {
		goto b
	}
	ca = m.G1
	Fn8688(m)
	a = m.M
	Fn8478(m, ca+64293, c, ca+2303)
	a = m.M
	goto b
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
d:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		goto b
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = b7 + 1
	goto b
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = m.G21
	if c3 == c4 {
		goto R
	}
	bI = b + 4
	I = i
	bJ = -2147483648
	w = 0
S:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	J = Fn8476(m, I, bI, bJ, ai)
	a = m.M
	if w == ai {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if J != 0 {
		goto T
	}
	c = 645
	goto a
r:
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		c = Q
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = Q
	goto a
c:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if u == 0 {
		c = v
		goto a
	}
	P = u
	Q = v
	goto r
U:
	bz = 655
	if j == 0 {
		P = p
		Q = bz
		goto r
	}
	u = p
	v = bz
	r = j
	goto c
V:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
e:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		goto b
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bw + 1
	goto b
m:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = m.G21
	if cS == cT {
		goto W
	}
	p = h
	a4 = b + 4
	j = 0
	a5 = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	ac = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	q = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[103])))
	if q == 0 {
		goto U
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a6 + 1
Y:
	F = m.Env.PyObject_Vectorcall(m, p, a4, a5, q)
	a = m.M
	if j == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if F != 0 {
		goto Z
	}
	c = 655
	goto a
aa:
	u = 0
	v = 653
	r = g
	goto c
ab:
	Y = 653
	Z = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY <= 1073741823 {
		goto ac
	}
	u = Z
	v = Y
	r = s
	goto c
v:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		c = N
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = N
	goto a
O:
	if l2 != 0 {
		goto e
	}
	c = 656
	goto a
ad:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[104])))
	ay = m.Env.PySequence_Contains(m, cF, cG)
	a = m.M
	if 0 <= ay {
		goto ae
	}
	c = 652
	goto a
N:
	if l2 != 0 {
		goto d
	}
	c = 646
	goto a
M:
	ce = m.G5
	if l2 == ce {
		goto af
	}
	an = 643
	if l2 == 0 {
		c = an
		goto a
	}
	cf = m.G1
	cg = m.G12
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+57674)
	a = m.M
	c = an
	goto a
af:
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ci = m.G11
	cj = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[100])))
	if ao == ci {
		goto ag
	}
	ck = m.G33
	if ao != ck {
		goto ah
	}
ag:
	cl = Fn8720(m, S, ap)
	a = m.M
	d = cl
ai:
	N = 644
	if d == 0 {
		c = N
		goto a
	}
	cn = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[105])))
	co = m.G5
	if y != co {
		goto aj
	}
	cp = m.G5
	if d != cp {
		goto f
	}
	z = 1
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if z == 0 {
		goto ad
	}
	au = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[106])))
	V = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[107])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cz, V, cA)
	a = m.M
	if A == 0 {
		goto ak
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		i = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = av + 1
	i = A
	goto j
ah:
	cm = m.Env.PyObject_GetItem(m, S, ap)
	a = m.M
	d = cm
	goto ai
f:
	f = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	cu = m.G9
	if f == cu {
		goto x
	}
	cv = m.G10
	if f == cv {
		goto x
	}
	cw = m.G5
	if f != cw {
		goto al
	}
x:
	cx = m.G9
	U = base.B2i32(f == cx)
am:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if U < 0 {
		goto v
	}
	z = U
	goto g
aj:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G29
	if T == cq {
		goto f
	}
	cr = m.G28
	if T != cr {
		goto an
	}
	if d != y {
		goto f
	}
	z = 1
	goto g
an:
	cs = m.G27
	if T != cs {
		goto f
	}
	if d == y {
		z = 1
		goto g
	}
	ct = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(ct != 0)
	goto g
al:
	cy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	U = cy
	goto am
ak:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto z
	}
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aw, cC)
	a = m.M
	if cD != 0 {
		goto ao
	}
	c = 645
	goto a
z:
	ax = Fn8485(m, V)
	a = m.M
	if ax != 0 {
		i = ax
		goto j
	}
	c = 645
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ae:
	if ay != 1 {
		goto ap
	}
	B = 653
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[108])))
	g = Fn8475(m, cI)
	a = m.M
	if g == 0 {
		c = B
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cK = m.G21
	if cJ != cK {
		goto aq
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aA + 1
as:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	aD = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[103])))
	if aE == 0 {
		goto ab
	}
	aH = 1
	aI = b
	o = aE
	C = s
	aJ = n
at:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
au:
	D = m.Env.PyObject_Vectorcall(m, C, aI, aH, o)
	a = m.M
	Fn8439(m, aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if D == 0 {
		c = B
		goto a
	}
	aP = 0
	Fn8513(m, D, aP, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		c = B
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = B
	goto a
ap:
	aS = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[106])))
	X = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[109])))
	cO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, X, cO)
	a = m.M
	if E == 0 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		h = E
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aT + 1
	h = E
	goto m
aq:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	aF = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[103])))
	if aG == W {
		goto aa
	}
	aH = -2147483648
	aI = b + 4
	o = aG
	C = g
	aJ = W
	goto at
av:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto D
	}
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aU, cQ)
	a = m.M
	if cR != 0 {
		goto aw
	}
	c = 655
	goto a
D:
	aV = Fn8485(m, X)
	a = m.M
	if aV != 0 {
		h = aV
		goto m
	}
	c = 655
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ac:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		u = Z
		v = Y
		r = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = Z
	v = Y
	r = s
	goto c
W:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0 + 1
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1 + 1
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	p = aa
	a4 = b
	j = ab
	a5 = 2
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		k = F
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = cW
az:
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cY = m.G21
	if cX == cY {
		goto aA
	}
	t = 0
	G = k
	bi = -2147483645
	bj = b | 4
aB:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c1
	bk = 0
	H = Fn8476(m, G, bj, bi, bk)
	a = m.M
	if t == bk {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bp = 656
	if H == 0 {
		c = bp
		goto a
	}
	bq = Fn8687(m, l0, H, b+28)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if bq == 1 {
		goto V
	}
	if bq != 0 {
		c = bp
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	t = ae
	G = ad
	bi = 4
	bj = b
	goto aB
R:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bE + 1
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF + 1
aF:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bI = b
	I = ag
	bJ = 1
	w = ah
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		l = J
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bO + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	l = c5
aG:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c7 = m.G21
	if c6 == c7 {
		goto aH
	}
	K = l
	x = 0
	bT = -2147483645
	bU = b | 4
aI:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = da
	bV = 0
	L = Fn8476(m, K, bU, bT, bV)
	a = m.M
	if x == bV {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	b0 = 646
	if L == 0 {
		c = b0
		goto a
	}
	b1 = Fn8687(m, l0, L, b+28)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	if b1 == 1 {
		goto Q
	}
	if b1 != 0 {
		c = b0
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto d
aH:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP + 1
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ + 1
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	K = aj
	x = ak
	bT = 4
	bU = b
	goto aI
}
func Fn9458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cg, b, ch, ah, ai, aD, aj, ci, cj, w, R, ck, cl, cm, S int32
	var aE, s, aF, o, aG, T, cn, co, cp, aH, aI, cq, aJ, cr, aK, cs int32
	var ct, f, aL, aM, aN, cu, aO, cv, aP, cw, cx, C, cy, cz, p, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, cA, cB, aY, aZ, a0, I, cC, a1, cD int32
	var U, ak, V, W, a2, X, d, J, a3, r, g, q, cE, cF, a4, cG int32
	var al, a5, am, a6, an, a7, ao, a8, a9, cH, cI, cJ, ba, bb, bc, bd int32
	var x, c, be, bf, bg, bh, cK, cL, h, bi, bj, D, ap, cM, cN, cO int32
	var cP, bk, bl, y, bm, bn, bo, cQ, cR, u, bp, bq, K, aq, e, br int32
	var bs, cS, ar, bt, bu, Y, bv, cT, cU, bw, bx, cV, cW, L, by, bz int32
	var cX, bA, bB, cY, bC, bD, cZ, c0, E, bE, bF, c1, bG, bH, c2, c3 int32
	var c4, bI, c5, bJ, c6, c7, F, c8, Z, c9, da, db, dc, N, bK, bL int32
	var bM, dd, bN, de, bO, bP, bQ, bR, bS, as, bT, O, bU, bV, bW, bX int32
	var bY, bZ, b0, G, b1, i, j, k, l, n, b2, b3, at, au, av, aw int32
	var ax, b4, ay, az, aA, H, b5, b6, aa, ab, ac, b7, df, ad, ae, aB int32
	var af, b8, z, A, B, b9, ca, cb, cc, t, v, ag, cd, ce, cf, P int32
	var Q int32
	var dg int64
	_, _ = cm, cp
	aC = 0
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	ch = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == aC {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto b
	}
	if ah == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 14909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 104833
	cn = m.G12
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, T+104287, b)
	a = m.M
b:
	cf = m.G1
	Fn9364(m, cf+14893, 183, cf+2775)
	a = m.M
	P = b
	Q = 0
f:
	m.G0 = P + 80
	return Q
e:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if ag == 0 {
		P = t
		Q = v
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		P = t
		Q = v
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce
	if ce != 0 {
		P = t
		Q = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	P = t
	Q = v
	goto f
Q:
	cq = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[111])))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aK == 0 {
		goto R
	}
	cs = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, s, aJ)
	a = m.M
	f = cs
S:
	aL = 0
	aM = 185
	if f == aL {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
U:
	cu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aP == 0 {
		goto V
	}
	cw = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, s, aO)
	a = m.M
	C = cw
W:
	if C == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, cz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p != 0 {
		goto Y
	}
T:
	aW = 0
	aa = aW
	ab = aW
	ac = aM
h:
	b7 = m.G1
	Fn9364(m, b7+14893, ac, b7+2775)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = aa
	ae = ab
	aB = df
	af = aL
Z:
	if 1073741823 < aB {
		z = ad
		A = ae
		B = af
		goto i
	}
	b8 = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		z = ad
		A = ae
		B = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	z = ad
	A = ae
	B = af
i:
	if A == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if z == 0 {
		t = b
		v = B
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		t = b
		v = B
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		t = b
		v = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = b
	v = B
	goto e
aa:
	if w == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
k:
	aF = 0
	o = m.Env.PyList_New(m, aF)
	a = m.M
	if o != 0 {
		goto Q
	}
	aG = m.G1
	Fn9364(m, aG+14893, 184, aG+2775)
	a = m.M
	t = b
	v = aF
	goto e
q:
	if l2 != 1 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	s = S
	goto k
r:
	aj = 0
	ci = m.G1
	cj = Fn9426(m, l3, l1+l2<<2, b+64, aj, b+60, l2, ah, ci+14909, aj)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cj < aj {
		goto aa
	}
	if l2 != 0 {
		s = w
		goto k
	}
	if w != 0 {
		s = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 14909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 104833
	ck = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, R+104287, b+32)
	a = m.M
	goto b
O:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto r
R:
	ct = m.Env.PyObject_GetAttr(m, s, aJ)
	a = m.M
	f = ct
	goto S
l:
	if H == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	aa = az
	ab = ay
	ac = aA
	goto h
v:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	if b4 != 0 {
		ay = at
		az = au
		aA = aw
		H = ax
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ay = at
	az = au
	aA = aw
	H = ax
	goto l
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		ay = i
		az = j
		aA = l
		H = n
		goto l
	}
	b3 = b2
	at = i
	au = j
	av = k
	aw = l
	ax = n
	goto v
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	G = 0
	b1 = 185
	if I == G {
		aa = G
		ab = G
		ac = b1
		goto h
	}
	i = G
	j = G
	k = I
	l = b1
	n = G
	goto a
y:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	i = bU
	j = bW
	k = bX
	l = bY
	n = 0
	goto a
X:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		aa = bR
		ab = bR
		ac = aM
		goto h
	}
	as = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	bT = 185
	O = 0
	if as != 0 {
		b3 = as
		at = O
		au = O
		av = f
		aw = bT
		ax = O
		goto v
	}
	bU = O
	bV = f
	bW = O
	bX = f
	bY = bT
	goto y
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cA = m.G32
	if aX == cA {
		goto ad
	}
	cB = m.G31
	if aX != cB {
		goto ae
	}
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if aY <= 1073741823 {
		goto af
	}
	X = 0
	d = p
	J = 0
n:
	a3 = 0
	r = X
	g = a3
	q = a3
c:
	if J != 0 {
		goto ag
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G32
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cE != cF {
		goto ah
	}
	if a4 <= r {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cG+r<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a5 < 1073741824 {
		an = al
		a7 = a5
		goto z
	}
	ao = al
A:
	x = r + 1
	c = ao
ai:
	if q == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
aj:
	bh = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	D = 0
	ap = 186
	if h == D {
		i = c
		j = g
		k = d
		l = ap
		n = D
		goto a
	}
	cM = m.G9
	if h == cM {
		goto C
	}
	cN = m.G10
	if h == cN {
		goto C
	}
	cO = m.G5
	if h != cO {
		goto ak
	}
C:
	cP = m.G9
	bl = base.B2i32(h == cP)
al:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if bl != 0 {
		goto am
	}
	if 1073741823 < y {
		goto D
	}
	bm = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
an:
	bo = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if u == 0 {
		i = c
		j = g
		k = d
		l = ap
		n = D
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	if K == 1073741823 {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	if K == 0 {
		aq = u
		goto F
	}
	e = u
d:
	if g == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	cS = m.G5
	if e == cS {
		goto ao
	}
	ar = 0
	bt = m.Env.PySequence_Contains(m, o, e)
	a = m.M
	if ar <= bt {
		goto ap
	}
	i = c
	j = e
	k = d
	l = 187
	n = ar
	goto a
V:
	cx = m.Env.PyObject_GetAttr(m, s, aO)
	a = m.M
	C = cx
	goto W
G:
	if 1073741823 < ak {
		X = U
		d = V
		J = W
		goto n
	}
	a2 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		X = U
		d = V
		J = W
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	X = U
	d = V
	J = W
	goto n
ae:
	I = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if I == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	if a1 == 0 {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	U = -1
	ak = cD
	V = I
	W = a1
	goto G
af:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	a0 = 0
	U = a0
	ak = aZ
	V = p
	W = a0
	goto G
aq:
	c4 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[111])))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bJ == 0 {
		goto ar
	}
	c6 = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, s, bI)
	a = m.M
	F = c6
as:
	c8 = m.G5
	if F != 0 {
		goto at
	}
	i = c
	j = c8
	k = d
	l = 196
	n = D
	goto a
g:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if bc <= 1073741823 {
		goto au
	}
	z = g
	A = q
	B = o
	goto i
ag:
	a8 = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a8 != 0 {
		x = r
		c = a8
		goto ai
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto g
	}
	cH = m.G23
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn9456(m, a9, cI)
	a = m.M
	if cJ != 0 {
		goto av
	}
	i = q
	j = g
	k = d
	l = 185
	n = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
	ao = an
	goto A
ah:
	if a4 <= r {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		ao = am
		goto A
	}
	an = am
	a7 = a6
	goto z
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
au:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	ad = g
	ae = q
	aB = bd
	af = o
	goto Z
ak:
	bk = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto al
	}
	i = c
	j = g
	k = d
	l = ap
	n = h
	goto a
F:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = aq
	goto d
am:
	if 1073741823 < y {
		e = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	if y == 1073741823 {
		e = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		e = h
		goto d
	}
	aq = h
	goto F
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aw:
	bx = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	cX = m.G5
	if L != 0 {
		goto ax
	}
	i = c
	j = cX
	k = d
	l = 191
	n = D
	goto a
ap:
	if bt != 0 {
		r = x
		g = e
		q = c
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bu <= Y {
		goto J
	}
	if Y <= bu>>1 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y + 1
	cT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(cT+Y<<2))) = e
	r = x
	g = e
	q = c
	goto c
J:
	cU = m.Env.PyList_Append(m, o, e)
	a = m.M
	if cU != -1 {
		r = x
		g = e
		q = c
		goto c
	}
	i = c
	j = e
	k = d
	l = 189
	n = ar
	goto a
ax:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	cY = m.G5
	if L != cY {
		r = x
		g = e
		q = c
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
az:
	bD = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	c1 = m.G5
	if E == 0 {
		i = c
		j = c1
		k = d
		l = 192
		n = D
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c2 = m.G5
	if E != c2 {
		r = x
		g = e
		q = c
		goto c
	}
aA:
	goto aq
M:
	c3 = m.G5
	if E != c3 {
		r = x
		g = e
		q = c
		goto c
	}
	goto aA
ar:
	c7 = m.Env.PyObject_GetAttr(m, s, bI)
	a = m.M
	F = c7
	goto as
at:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	N = Fn9359(m, dc, b+68, -2147483646)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bM = 195
	dd = m.G5
	if N == 0 {
		i = c
		j = dd
		k = d
		l = bM
		n = Z
		goto a
	}
	Fn9439(m, N)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	de = m.G5
	if 1073741823 < bN {
		i = c
		j = de
		k = d
		l = bM
		n = Z
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	bP = 195
	bQ = m.G5
	if bO == 0 {
		bU = c
		bV = N
		bW = bQ
		bX = d
		bY = bP
		goto y
	}
	i = c
	j = bQ
	k = d
	l = bP
	n = Z
	goto a
}
func Fn10284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, aa, ab, ac, bZ, b0, b1, ad, ae, b2, b3, D, af, b4, z int32
	var ag, b5, b6, b7, R, ah, ai, f, aj, t, ak, S, b8, al, b9, am int32
	var ca, E, cb, cc, cd, an, ce, j, cf, ao, ap, o, cg, aq, ar, as int32
	var c, ch, at, au, p, av, aw, ax, F, ci, q, ay, cj, G, T, az int32
	var aA, aB, aC, A, u, aD, aE, aF, B, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, C, ck, U, r, cl, aP, V, aQ, W, aR, cm, H, d, e int32
	var cn, aS, co, aT, cp, cq, g, aU, cr, cs, I, aV, X, aW, aX, aY int32
	var aZ, a0, J, a1, a2, a3, a4, a5, a6, a7, ct, a8, cu, a9, cv, ba int32
	var v, k, w, x, cw, bb, cx, cy, cz, bc, cA, cB, cC, cD, h, bd int32
	var be, bf, bg, cE, cF, cG, cH, cI, Y, bh, bi, cJ, K, s, bj, L int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, cK, cL, bG, cM, cN, cO, cP, y, bH int32
	var bI, bJ, bK, cQ, cR, Z, bL, bM, cS, cT, i, O, bN, bO, l, P int32
	var bP, bQ, bR, bS, bT, n, bU, bV, bW, bX, Q int32
	_, _ = b7, cd
	bY = m.G0
	b = bY - 64
	m.G0 = b
	if l3 == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto y
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if bZ&4 == ab {
		goto Q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ad = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	z = ad
e:
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 65224
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, ag+104789, b+32)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b:
	an = m.G1
	Fn10080(m, an+65086, 879, an+2360)
	a = m.M
	Q = 0
f:
	m.G0 = b + 64
	return Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j != 0 {
		goto R
	}
	l = 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bT = m.G1
	Fn10080(m, bT+65086, 884, bT+2360)
	a = m.M
	n = 0
c:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		Q = n
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		Q = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Q = n
	goto f
S:
	ce = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	j = ce
	goto z
y:
	if l2 != 2 {
		goto T
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
U:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
V:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	b8 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[120])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if am == S {
		goto S
	}
	ca = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	j = ca
	goto z
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	b2 = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if b2 == ae {
		goto b
	}
	b3 = m.Env.PyDict_Next(m, l3, b+60, b+40, int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b3 != 1 {
		z = D
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		z = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = b4
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 65224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21920
	cb = m.G12
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, E+104287, b)
	a = m.M
	goto b
R:
	cf = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[121])))
	o = m.Env.X_PyType_Lookup(m, ao, ap)
	a = m.M
	if o == 0 {
		goto W
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cg)+136))
	if aq != 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
	c = o
B:
	ch = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[122])))
	p = m.Env.X_PyType_Lookup(m, at, au)
	a = m.M
	if p == 0 {
		goto Y
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+136))
	if aw != 0 {
		goto Z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	q = p
	ay = av
ab:
	cj = m.G21
	if ay == cj {
		goto ac
	}
	A = q
	u = 0
	aD = b + 44
	aE = -2147483648
ad:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	B = Fn10092(m, A, aD, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if u == aF {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	if B == aK {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(C)+92))
	U = ck
ae:
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	if r == 0 {
		goto af
	}
	cl = m.G5
	if r != cl {
		goto ag
	}
af:
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aP != 0 {
		U = aP
		goto ae
	}
	V = 0
	H = V
	d = V
	e = V
ah:
	cn = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[123])))
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aT == 0 {
		goto ai
	}
	cp = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, f, aS)
	a = m.M
	g = cp
aj:
	if g == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	I = m.Env.PyObject_VectorcallMethod(m, cs, b+40, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV < 1073741824 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
k:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	if I == aZ {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = H
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	if J == a1 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ct = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[125])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	if a9 != 0 {
		goto am
	}
	cv = m.Env.PyObject_Call(m, c, a8, int32(0))
	a = m.M
	y = cv
G:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if y == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		n = I
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		n = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = I
	goto c
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		l = i
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		l = i
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = i
	goto d
o:
	i = 0
	goto a
W:
	cS = m.G4
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetObject(m, cT, ap)
	a = m.M
	goto o
X:
	as = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, o, j, ao)
	a = m.M
	if as == 0 {
		goto o
	}
	c = as
	goto B
j:
	Z = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		i = Z
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		i = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = Z
	goto a
Y:
	cQ = m.G4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetObject(m, cR, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto j
Z:
	F = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, p, j, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	if F == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = F
	ay = ci
	goto ab
ac:
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
an:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto I
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	A = G
	u = T
	aD = b + 40
	aE = 1
	goto ad
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ + 1
ap:
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
aq:
	cm = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	H = r
	d = W
	e = cm
	goto ah
ai:
	cq = m.Env.PyObject_GetAttr(m, f, aS)
	a = m.M
	g = cq
	goto aj
am:
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+11065)
	a = m.M
	if cL != 0 {
		goto J
	}
	bG = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		y = bG
		goto G
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM != 0 {
		goto J
	}
	cN = m.G1
	cO = m.G19
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+43629)
	a = m.M
J:
	y = 0
	goto G
F:
	ba = m.G1
	Fn10080(m, ba+65086, 885, ba+2360)
	a = m.M
	Fn10081(m, C, b+60, b+52, b+56)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	x = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	if x == 0 {
		s = k
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if bb != 0 {
		goto ar
	}
	cx = m.Env.PyObject_Call(m, c, x, int32(0))
	a = m.M
	h = cx
K:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if h == 0 {
		s = k
		goto p
	}
	cE = m.G9
	if h == cE {
		goto N
	}
	cF = m.G10
	if h == cF {
		goto N
	}
	cG = m.G5
	if h != cG {
		goto as
	}
N:
	cH = m.G9
	Y = base.B2i32(h == cH)
at:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto O
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	if Y < 0 {
		s = k
		goto p
	}
	if Y != 0 {
		goto au
	}
	cJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, cJ, v, k, w)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	s = K
p:
	bj = *(*int32)(unsafe.Add(a, uint32(C)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = H
	if L == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		i = s
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		i = s
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = s
	goto a
al:
	X = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aX = X
aw:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
av:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW
	goto aw
au:
	if v == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = H
	if N == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto w
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		n = bD
		goto c
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	n = bF
	goto c
ar:
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+11065)
	a = m.M
	if cz != 0 {
		goto P
	}
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, x, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bc != 0 {
		h = bc
		goto K
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto P
	}
	cB = m.G1
	cC = m.G19
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+43629)
	a = m.M
P:
	h = 0
	goto K
as:
	cI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Y = cI
	goto at
}
func Fn10286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bU, b, bV, S, T, ae, U, bW, bX, o, D, bY, bZ, b0, E int32
	var af, l, V, b1, ag, b2, ah, b3, F, b4, b5, b6, ai, aj, b7, i int32
	var b8, ak, al, p, b9, am, an, ao, c, ca, ap, aq, q, ar, as, at int32
	var G, cb, r, au, cc, H, W, av, aw, ax, ay, z, u, az, aA, aB int32
	var A, aC, aD, aE, aF, aG, aH, aI, aJ, aK, B, cd, X, s, ce, aL int32
	var Y, aM, Z, aN, cf, I, d, e, cg, aO, ch, aP, ci, cj, f, aQ int32
	var aR, ck, cl, J, aS, aa, aT, aU, aV, aW, aX, K, aY, aZ, a0, a1 int32
	var a2, a3, a4, cm, a5, cn, a6, co, a7, v, j, w, x, cp, a8, cq int32
	var cr, cs, a9, ct, cu, cv, cw, g, ba, bb, bc, bd, cx, cy, cz, cA int32
	var cB, ab, be, bf, cC, L, t, bg, N, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, O, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var cD, cE, bD, cF, cG, cH, cI, y, bE, bF, bG, bH, cJ, cK, ac, bI int32
	var bJ, cL, cM, h, P, bK, bL, n, Q, bM, bN, bO, bP, bQ, k, R int32
	var bR, bS, bT, C int32
	var cN int64
	_, _ = b0, b6
	ad = 0
	bU = m.G0
	b = bU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bV = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == ad {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 104833
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+104287, b)
	a = m.M
b:
	bT = m.G1
	Fn10080(m, bT+53901, 895, bT+2360)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto S
	}
	n = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	bQ = m.G1
	Fn10080(m, bQ+53901, 900, bQ+2360)
	a = m.M
	k = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		C = k
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		C = k
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bS
	if bS != 0 {
		C = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = k
	goto d
T:
	b7 = m.Env.PyObject_GetAttr(m, l, ag)
	a = m.M
	i = b7
	goto A
U:
	if o == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	b1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[120])))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if ah == V {
		goto T
	}
	b3 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l, ag)
	a = m.M
	i = b3
	goto A
y:
	if l2 != 1 {
		goto R
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	l = E
	goto h
z:
	U = 0
	bW = m.G1
	bX = Fn10172(m, l3, l1+l2<<2, b+56, U, b+52, l2, S, bW+54610, U)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bX < U {
		goto U
	}
	if l2 != 0 {
		l = o
		goto h
	}
	if o != 0 {
		l = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 104833
	bY = m.G12
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, D+104287, b+32)
	a = m.M
	goto b
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
S:
	b8 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[121])))
	p = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if p == 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	if am != 0 {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		c = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	c = p
B:
	ca = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[122])))
	q = m.Env.X_PyType_Lookup(m, ap, aq)
	a = m.M
	if q == 0 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+136))
	if as != 0 {
		goto aa
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	au = ar
ac:
	cc = m.G21
	if au == cc {
		goto ad
	}
	z = r
	u = 0
	az = b + 60
	aA = -2147483648
ae:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	A = Fn10092(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if u == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if A == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(B)+92))
	X = cd
af:
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	if s == 0 {
		goto ag
	}
	ce = m.G5
	if s != ce {
		goto ah
	}
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aL != 0 {
		X = aL
		goto af
	}
	Y = 0
	I = Y
	d = Y
	e = Y
ai:
	cg = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[123])))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aP == 0 {
		goto aj
	}
	ci = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l, aO)
	a = m.M
	f = ci
ak:
	if f == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
al:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	J = m.Env.PyObject_VectorcallMethod(m, cl, b+56, int32(-2147483647), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS < 1073741824 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
k:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	if J == aW {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = I
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	if K == aY {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	cm = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[125])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if a6 != 0 {
		goto an
	}
	co = m.Env.PyObject_Call(m, c, a5, int32(0))
	a = m.M
	y = co
G:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if y == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		k = J
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		k = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = J
	goto c
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		n = h
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		n = h
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = h
	goto e
o:
	h = 0
	goto a
X:
	cL = m.G4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetObject(m, cM, al)
	a = m.M
	goto o
Y:
	ao = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, p, i, ak)
	a = m.M
	if ao == 0 {
		goto o
	}
	c = ao
	goto B
j:
	ac = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		h = ac
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = ac
	goto a
Z:
	cJ = m.G4
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetObject(m, cK, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
aa:
	G = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, i, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	if G == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r = G
	au = cb
	goto ac
ad:
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto I
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	z = H
	u = W
	az = b + 56
	aA = 1
	goto ae
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aM + 1
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ar:
	cf = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	I = s
	d = Z
	e = cf
	goto ai
aj:
	cj = m.Env.PyObject_GetAttr(m, l, aO)
	a = m.M
	f = cj
	goto ak
an:
	cD = m.G1
	cE = m.Env.Py_EnterRecursiveCall(m, cD+11065)
	a = m.M
	if cE != 0 {
		goto J
	}
	bD = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		y = bD
		goto G
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF != 0 {
		goto J
	}
	cG = m.G1
	cH = m.G19
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+43629)
	a = m.M
J:
	y = 0
	goto G
F:
	a7 = m.G1
	Fn10080(m, a7+53901, 901, a7+2360)
	a = m.M
	Fn10081(m, B, b+76, b+68, b+72)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if x == 0 {
		t = j
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+64))
	if a8 != 0 {
		goto as
	}
	cq = m.Env.PyObject_Call(m, c, x, int32(0))
	a = m.M
	g = cq
K:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if g == 0 {
		t = j
		goto p
	}
	cx = m.G9
	if g == cx {
		goto N
	}
	cy = m.G10
	if g == cy {
		goto N
	}
	cz = m.G5
	if g != cz {
		goto at
	}
N:
	cA = m.G9
	ab = base.B2i32(g == cA)
au:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if ab < 0 {
		t = j
		goto p
	}
	if ab != 0 {
		goto av
	}
	cC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, cC, v, j, w)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	t = L
p:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = I
	if N == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		h = t
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		h = t
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = t
	goto a
am:
	aa = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = aa
ax:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
aw:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT
	goto ax
av:
	if v == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bt = *(*int32)(unsafe.Add(a, uint32(B)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = I
	if O == 0 {
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		k = bA
		goto c
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	k = bC
	goto c
as:
	cr = m.G1
	cs = m.Env.Py_EnterRecursiveCall(m, cr+11065)
	a = m.M
	if cs != 0 {
		goto P
	}
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, x, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		g = a9
		goto K
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct != 0 {
		goto P
	}
	cu = m.G1
	cv = m.G19
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.Env.PyErr_SetString(m, cw, cu+43629)
	a = m.M
P:
	g = 0
	goto K
at:
	cB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ab = cB
	goto au
}
func Fn11955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bZ, c, b0, ab, ac, ap, b1, b2, s, D, b3, b4, b5, E, aq int32
	var d, b6, ar, b7, as, b8, F, b9, ca, cb, at, au, cc, j, av, aw int32
	var G, cd, ax, ce, ay, cf, cg, t, az, aA, ch, H, ci, cj, ck, aB int32
	var e, aC, aD, cl, aE, cm, aF, cn, co, k, I, cp, aG, cq, aH, cr int32
	var cs, q, aI, aJ, aK, ct, J, cu, cv, cw, aL, r, aM, aN, aO, cx int32
	var cy, aP, cz, cA, ad, aQ, aR, aS, aT, ae, aU, aV, aW, aX, b, cB int32
	var cC, aY, cD, aZ, cE, cF, v, a0, a1, cG, cH, a2, cI, a3, cJ, cK int32
	var f, a4, cL, cM, cN, cO, a5, a6, a7, a8, a9, cP, K, cQ, ba, cR int32
	var cS, l, af, cT, ag, cU, bb, cV, cW, cX, cY, g, bc, bd, be, L int32
	var bf, cZ, c0, c1, bg, c2, c3, w, bh, bi, c4, c5, bj, c6, bk, c7 int32
	var c8, n, ah, c9, ai, da, bl, db, dc, dd, de, h, bm, bn, bo, N int32
	var bp, df, dg, bq, O, dh, P, br, di, dj, bs, bt, bu, bv, bw, dk int32
	var bx, dl, by, dm, dn, o, aj, do, ak, dp, bz, dq, dr, ds, dt, i int32
	var bA, bB, bC, Q, bD, du, dv, bE, bF, bG, R, dw, S, bH, dx, dy int32
	var dz, dA, bI, p, T, U, bJ, bK, V, W, X, bL, bM, bN, bO, bP int32
	var bQ, bR, al, am, an, bS, x, y, z, A, B, bT, Y, Z, bU, bV int32
	var u, aa, bW, bX, bY, C int32
	var dB int64
	_, _ = b5, cb
	ao = 0
	bZ = m.G0
	c = bZ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	b0 = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dB
	if l3 == ao {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto b
	}
	if ab == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 87816
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 104833
	b9 = m.G12
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+104287, c)
	a = m.M
b:
	bY = m.G1
	Fn11626(m, bY+87589, 1550, bY+2932)
	a = m.M
	C = 0
d:
	m.G0 = c + 80
	return C
n:
	av = 1551
	aw = 0
	if j != 0 {
		goto R
	}
	G = 0
	x = G
	y = G
	z = G
	A = G
	B = av
e:
	Fn11604(m, z)
	a = m.M
	Fn11604(m, y)
	a = m.M
	Fn11604(m, A)
	a = m.M
	bT = m.G1
	Fn11626(m, bT+87589, B, bT+2932)
	a = m.M
	if x == 0 {
		u = aw
		goto g
	}
	Y = x
	Z = aw
S:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		u = Z
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		u = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	u = Z
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aa == 0 {
		C = u
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		C = u
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		C = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	C = u
	goto d
T:
	cc = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	j = cc
	goto n
U:
	if s == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
h:
	b6 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[129])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if as == 0 {
		goto T
	}
	b8 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	j = b8
	goto n
l:
	if l2 != 1 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	d = E
	goto h
m:
	b1 = m.G1
	b2 = Fn11780(m, l3, l1+l2<<2, c+64, c+60, l2, ab, b1+87816)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b2 < 0 {
		goto U
	}
	if l2 != 0 {
		d = s
		goto h
	}
	if s != 0 {
		d = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 87816
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D + 104833
	b3 = m.G12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, D+104287, c+32)
	a = m.M
	goto b
P:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	goto m
R:
	cd = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[130])))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if ay == 0 {
		goto X
	}
	cf = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, j, ax)
	a = m.M
	t = cf
Y:
	if t == 0 {
		bQ = j
		bR = av
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ch = m.G1
	H = m.Env.PyObject_Str(m, t)
	a = m.M
	if H == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[131])))
	cj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ck = m.G27
	if cj == ck {
		e = H
		goto Z
	}
	aB = Fn11862(m, H, ci)
	a = m.M
	if aB == 0 {
		goto q
	}
	e = aB
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	cl = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[129])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aF == 0 {
		goto aa
	}
	cn = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	k = cn
ab:
	I = 1552
	if k == 0 {
		bQ = e
		bR = I
		goto o
	}
	cp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[132])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aH == 0 {
		goto ac
	}
	cr = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, k, aG)
	a = m.M
	q = cr
ad:
	if q != 0 {
		goto ae
	}
	aI = 0
	x = aI
	y = k
	z = e
	A = aI
	B = I
	goto e
X:
	cg = m.Env.PyObject_GetAttr(m, j, ax)
	a = m.M
	t = cg
	goto Y
i:
	bS = 0
	x = bS
	y = bS
	z = al
	A = am
	B = an
	goto e
o:
	al = bQ
	am = 0
	an = bR
	goto i
s:
	x = 0
	y = bN
	z = bO
	A = bP
	B = 1551
	goto e
t:
	bN = bL
	bO = 0
	bP = bM
	goto s
q:
	bL = t
	bM = 0
	goto t
aa:
	co = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	k = co
	goto ab
ac:
	cs = m.Env.PyObject_GetAttr(m, k, aG)
	a = m.M
	q = cs
	goto ad
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	ct = m.G1
	J = m.Env.PyObject_Str(m, q)
	a = m.M
	if J == 0 {
		al = e
		am = q
		an = I
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[131])))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cw = m.G27
	if cv == cw {
		r = J
		goto af
	}
	aL = Fn11862(m, J, cu)
	a = m.M
	if aL == 0 {
		al = e
		am = q
		an = I
		goto i
	}
	r = aL
af:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	aO = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = r
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aR = 25
	aS = 31
	aT = 7
	ae = Fn11863(m, c+64, 4, cz+cA+ad, aQ<<(uint(aR)%32)>>(uint(aS)%32)+int32(uint32(aQ)>>(uint(ad)%32))&aT|(aP<<(uint(aR)%32)>>(uint(aS)%32)+int32(uint32(aP)>>(uint(ad)%32))&aT))
	a = m.M
	if ae == 0 {
		bN = r
		bO = e
		bP = 0
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		bL = 0
		bM = ae
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ae
	cC = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[135])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aZ == 0 {
		goto ag
	}
	cE = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	v = cE
ah:
	if v != 0 {
		goto ai
	}
	p = 1553
a:
	T = 0
	U = p
j:
	V = 0
	W = T
	X = U
k:
	x = b
	y = V
	z = 0
	A = W
	B = X
	goto e
ag:
	cF = m.Env.PyObject_GetAttr(m, d, aY)
	a = m.M
	v = cF
	goto ah
y:
	V = bJ
	W = 0
	X = bK
	goto k
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	cG = m.G5
	if v == cG {
		goto aj
	}
	cH = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[136])))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a3 == 0 {
		goto ak
	}
	cJ = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	f = cJ
al:
	a4 = 1554
	if f == 0 {
		p = a4
		goto a
	}
	cL = m.G9
	if f == cL {
		goto A
	}
	cM = m.G10
	if f == cM {
		goto A
	}
	cN = m.G5
	if f != cN {
		goto am
	}
A:
	cO = m.G9
	a7 = base.B2i32(f == cO)
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if a7 == 0 {
		goto ao
	}
	cQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[135])))
	if K == 0 {
		goto ap
	}
	cR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	l = cR
aq:
	af = 1555
	if l == 0 {
		p = af
		goto a
	}
	cT = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[137])))
	cU = m.G5
	if ag == cU {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+84))
	cW = m.G27
	if bb == cW {
		goto C
	}
	if cV&268435456 == 0 {
		goto C
	}
ar:
	cX = m.Env.PyNumber_Remainder(m, ag, l)
	a = m.M
	g = cX
as:
	if g == 0 {
		bJ = l
		bK = af
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if be <= L {
		goto E
	}
	if L <= be>>1 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cZ+L<<2))) = g
au:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto c
	}
	bw = g
av:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c:
	dk = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[138])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if by == 0 {
		goto aw
	}
	dm = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, bx)
	a = m.M
	o = dm
ax:
	aj = 1558
	if o == 0 {
		p = aj
		goto a
	}
	do = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[139])))
	dp = m.G5
	if ak == dp {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bz)+84))
	dr = m.G27
	if bz == dr {
		goto F
	}
	if dq&268435456 == 0 {
		goto F
	}
ay:
	ds = m.Env.PyNumber_Remainder(m, ak, o)
	a = m.M
	i = ds
az:
	if i == 0 {
		bJ = o
		bK = aj
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC <= Q {
		goto H
	}
	if Q <= bC>>1 {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q + 1
	du = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(du+Q<<2))) = i
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[140])))
	if bG <= R {
		goto I
	}
	if R <= bG>>1 {
		goto I
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bH + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dx+R<<2))) = S
aD:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[141])))
	bI = m.Env.PyUnicode_Join(m, dA, b)
	a = m.M
	if bI == 0 {
		goto aE
	}
	Y = b
	Z = bI
	goto S
J:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt == 0 {
		bw = h
		goto av
	}
	goto c
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dh = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[142])))
	if bq <= O {
		goto K
	}
	if O <= bq>>1 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(di+O<<2))) = P
	goto f
ak:
	cK = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	f = cK
	goto al
am:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a6 < a5 {
		V = f
		W = a5
		X = a4
		goto k
	}
	a7 = a6
	goto an
ao:
	c1 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[143])))
	if K == 0 {
		goto aG
	}
	c2 = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, bg)
	a = m.M
	w = c2
aH:
	if w != 0 {
		goto aI
	}
	p = 1556
	goto a
ap:
	cS = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	l = cS
	goto aq
C:
	cY = m.Env.PyUnicode_Format(m, ag, l)
	a = m.M
	g = cY
	goto as
E:
	c0 = m.Env.PyList_Append(m, b, g)
	a = m.M
	if c0 != -1 {
		goto au
	}
	T = g
	U = af
	goto j
aG:
	c3 = m.Env.PyObject_GetAttr(m, d, bg)
	a = m.M
	w = c3
	goto aH
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	c4 = m.G5
	if w == c4 {
		goto c
	}
	c5 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[143])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bk == 0 {
		goto aJ
	}
	c7 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	n = c7
aK:
	ah = 1557
	if n == 0 {
		p = ah
		goto a
	}
	c9 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[144])))
	da = m.G5
	if ai == da {
		goto aL
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	dc = m.G27
	if bl == dc {
		goto M
	}
	if db&268435456 == 0 {
		goto M
	}
aL:
	dd = m.Env.PyNumber_Remainder(m, ai, n)
	a = m.M
	h = dd
aM:
	if h == 0 {
		T = n
		U = ah
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto N
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bo <= N {
		goto O
	}
	if N <= bo>>1 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bp + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N + 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(df+N<<2))) = h
	goto J
aJ:
	c8 = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	n = c8
	goto aK
M:
	de = m.Env.PyUnicode_Format(m, ai, n)
	a = m.M
	h = de
	goto aM
O:
	dg = m.Env.PyList_Append(m, b, h)
	a = m.M
	if dg != -1 {
		goto J
	}
	V = h
	W = 0
	X = ah
	goto k
K:
	dj = m.Env.PyList_Append(m, b, P)
	a = m.M
	if dj != -1 {
		goto f
	}
	p = 1560
	goto a
aw:
	dn = m.Env.PyObject_GetAttr(m, d, bx)
	a = m.M
	o = dn
	goto ax
F:
	dt = m.Env.PyUnicode_Format(m, ak, o)
	a = m.M
	i = dt
	goto az
H:
	dv = m.Env.PyList_Append(m, b, i)
	a = m.M
	if dv == -1 {
		T = i
		U = aj
		goto j
	}
	goto aB
I:
	dy = m.Env.PyList_Append(m, b, S)
	a = m.M
	if dy != -1 {
		goto aD
	}
	p = 1561
	goto a
aE:
	p = 1562
	goto a
}
func Fn11967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, az, cn, N, aA, ad, aB, ae, aC, co, cp, af, aD, ag, aE int32
	var O, cq, cr, cs, ct, cu, aF, ah, ai, aG, cv, aH, aI, aj, q, r int32
	var cw, cx, cy, cz, aJ, c, aK, P, cA, cB, aL, cC, aM, cD, cE, h int32
	var cF, ak, cG, aN, cH, cI, cJ, cK, s, aO, aP, aQ, aR, cL, cM, z int32
	var aS, aT, aU, Q, aV, aW, aX, al, t, aY, aZ, a0, k, a1, cN, am int32
	var cO, A, a2, a3, cP, cQ, cR, a4, l, a5, a6, a7, a8, a9, ba, bb int32
	var cS, cT, R, d, bc, bd, cU, an, cV, B, be, bf, cW, cX, cY, bg int32
	var i, cZ, ao, c0, bh, c1, c2, c3, c4, n, bi, bj, bk, c5, o, bl int32
	var c6, c7, S, bm, bn, bo, bp, bq, br, bs, bt, bu, c8, ap, c9, C int32
	var bv, bw, da, db, dc, bx, j, by, aq, dd, bz, bA, D, de, bB, bC int32
	var bD, bE, bF, bG, bH, df, dg, dh, di, dj, bI, ar, as, at, p, E int32
	var dk, bJ, dl, bK, dm, dn, bL, do, bM, dp, bN, dq, dr, ds, dt, bO int32
	var bP, bQ, bR, au, bS, bT, bU, bV, bW, F, av, aw, T, ax, ay, bX int32
	var bY, bZ, b0, U, V, W, X, b1, b2, G, H, I, u, v, w, b3 int32
	var b4, b5, b6, b7, e, f, g, b8, J, x, y, b9, ca, cb, cc, Y int32
	var cd, ce, Z, cf, cg, K, aa, du, dv, dw, ab, ch, ci, ac, cj, ck int32
	var cl, L int32
	var dx int64
	_, _, _ = cs, dj, dw
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	az = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	dx = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto n
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto o
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 7620
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 21920
	cq = m.G12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, O+104287, b+16)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	cl = m.G1
	Fn11626(m, cl+7604, 1699, cl+2932)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 7620
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa + 21920
	du = m.G12
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, aa+104287, b+48)
	a = m.M
	goto c
U:
	K = q + 2
	goto b
V:
	K = q + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
W:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if cA&8 != 0 {
		goto X
	}
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[147])))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aM == 0 {
		goto Y
	}
	cD = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, P, aL)
	a = m.M
	h = cD
Z:
	if h != 0 {
		goto aa
	}
	e = c
	f = 0
	g = 1702
a:
	b8 = m.G1
	Fn11626(m, b8+7604, g, b8+2932)
	a = m.M
	J = e
	x = 0
	y = f
p:
	if y == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		L = x
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		L = x
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		L = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = x
	goto e
r:
	aF = (2 - l2) & 3
	if aF == 0 {
		aj = l2
		goto ab
	}
	ah = l2
	ai = b + 72 + l2<<2
	aG = aF
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cv == 0 {
		K = ah
		goto b
	}
	aH = ah + 1
	aI = aG + -1
	if aI != 0 {
		ah = aH
		ai = ai + 4
		aG = aI
		goto ac
	}
	aj = aH
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = aj
	r = b + 72 + aj<<2
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if cw == 0 {
		K = q
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cx != 0 {
		goto ae
	}
	K = q + 1
	goto b
R:
	ct = m.G1
	cu = Fn11780(m, l3, aA, b+80, b+72, l2, N, ct+7620)
	a = m.M
	if cu < 0 {
		goto c
	}
	goto r
n:
	if l2 != 2 {
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto f
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	co = m.G1
	cp = Fn11780(m, l3, aA, b+80, b+72, l2, N, co+7620)
	a = m.M
	if cp < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
S:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto o
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cy == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cz == 0 {
		goto V
	}
	aJ = q + 4
	if aJ != 2 {
		q = aJ
		r = r + 16
		goto ad
	}
	goto f
s:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = c
	f = b6
	g = b7
	goto a
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		e = c
		f = v
		g = w
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		e = c
		f = v
		g = w
		goto a
	}
	b5 = u
	b6 = v
	b7 = w
	goto s
h:
	if G == 0 {
		e = c
		f = H
		g = I
		goto a
	}
	u = G
	v = H
	w = I
	goto g
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		G = U
		H = V
		I = X
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		G = U
		H = V
		I = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = U
	H = V
	I = X
	goto h
X:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aY = 1704
	aZ = 0
	a0 = m.Env.PyObject_Size(m, c)
	a = m.M
	if a0 == -1 {
		e = c
		f = aZ
		g = aY
		goto a
	}
	k = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if k == 0 {
		e = c
		f = aZ
		g = aY
		goto a
	}
	a1 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[148])))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[149])))
	cO = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cN, am, cO)
	a = m.M
	if A == 0 {
		goto aj
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		l = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
	l = A
u:
	a5 = 0
	a6 = Fn11853(m, k, l)
	a = m.M
	if a5 <= a6 {
		goto ak
	}
	a7 = 0
	F = a7
	av = l
	aw = a5
	T = k
	ax = a7
	ay = 1704
al:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if F == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if ax == 0 {
		G = av
		H = aw
		I = ay
		goto h
	}
	U = av
	V = aw
	W = ax
	X = ay
	goto t
Y:
	cE = m.Env.PyObject_GetAttr(m, P, aL)
	a = m.M
	h = cE
	goto Z
aa:
	cF = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[150])))
	cG = m.G5
	if ak == cG {
		goto am
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	cI = m.G27
	if aN == cI {
		goto w
	}
	if cH&268435456 == 0 {
		goto w
	}
am:
	cJ = m.Env.PyNumber_Remainder(m, ak, h)
	a = m.M
	s = cJ
an:
	if s != 0 {
		goto ao
	}
	aO = 0
	U = aO
	V = aO
	W = h
	X = 1702
	goto t
w:
	cK = m.Env.PyUnicode_Format(m, ak, h)
	a = m.M
	s = cK
	goto an
ao:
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
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	cL = m.G12
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	z = Fn11635(m, cM, b+84, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	aU = 1702
	if z == 0 {
		e = c
		f = aR
		g = aU
		goto a
	}
	Q = 0
	Fn11676(m, z, Q, Q, Q)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		e = c
		f = Q
		g = aU
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	aX = 1702
	al = 0
	if aW == al {
		b5 = z
		b6 = al
		b7 = aX
		goto s
	}
	e = c
	f = al
	g = aX
	goto a
z:
	F = bS
	av = 0
	aw = bT
	T = bU
	ax = bV
	ay = bW
	goto al
A:
	au = 0
	bS = au
	bT = au
	bU = k
	bV = au
	bW = 1704
	goto z
aj:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto ap
	}
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, a3, cQ)
	a = m.M
	if cR == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a4 = Fn11645(m, am)
	a = m.M
	if a4 == 0 {
		goto A
	}
	l = a4
	goto u
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if a6 != 0 {
		goto aq
	}
	p = c
	E = 0
ar:
	dk = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[151])))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bK == 0 {
		goto as
	}
	dm = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, t, bJ, p)
	a = m.M
	bL = dm
at:
	if 0 <= bL {
		goto au
	}
	e = p
	f = E
	g = 1709
	goto a
aq:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[152])))
	R = 0
	d = Fn11622(m, cT, R, R, R, R)
	a = m.M
	if d == 0 {
		e = c
		f = 0
		g = 1705
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
av:
	bd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[148])))
	an = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[149])))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cU, an, cV)
	a = m.M
	if B == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		i = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = be + 1
	i = B
D:
	cZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[153])))
	c0 = m.G5
	if ao == c0 {
		goto ax
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	c2 = m.G27
	if bh == c2 {
		goto E
	}
	if c1&268435456 == 0 {
		goto E
	}
ax:
	c3 = m.Env.PyNumber_Remainder(m, ao, i)
	a = m.M
	n = c3
ay:
	if n != 0 {
		goto az
	}
	ar = i
	as = 0
	at = 1707
F:
	bS = ar
	bT = d
	bU = d
	bV = as
	bW = at
	goto z
G:
	bI = 0
	ar = bI
	as = bI
	at = 1707
	goto F
aw:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aA
	}
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bf, cX)
	a = m.M
	if cY == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bg = Fn11645(m, an)
	a = m.M
	if bg == 0 {
		goto G
	}
	i = bg
	goto D
E:
	c4 = m.Env.PyUnicode_Format(m, ao, i)
	a = m.M
	n = c4
	goto ay
az:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	o = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[155])))
	if o == 0 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bl + 1
aC:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[156])))
	S = m.Env.PyObject_VectorcallMethod(m, c7, b+80, int32(-2147483646), o)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if S != 0 {
		goto aD
	}
	e = c
	f = d
	g = 1706
	goto a
m:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(by)+56))
	if aq == 0 {
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if dd == 0 {
		goto L
	}
	bz = 1708
	bA = m.G5
	D = m.Env.PySlice_New(m, bA, j, bA)
	a = m.M
	if D == 0 {
		u = j
		v = d
		w = bz
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bB = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if bB == 0 {
		u = j
		v = d
		w = bz
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	p = bB
	E = d
	goto ar
aB:
	ar = 0
	as = n
	at = 1706
	goto F
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	bu = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[148])))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[149])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ap, c9)
	a = m.M
	if C == 0 {
		goto aE
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		j = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bv + 1
	j = C
	goto m
aE:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto Q
	}
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bw, db)
	a = m.M
	if dc != 0 {
		goto aF
	}
	e = c
	f = d
	g = 1708
	goto a
Q:
	bx = Fn11645(m, ap)
	a = m.M
	if bx != 0 {
		j = bx
		goto m
	}
	e = c
	f = d
	g = 1708
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
L:
	df = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	dg = m.G1
	dh = m.G12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+61493, b)
	a = m.M
	u = j
	v = d
	w = 1708
	goto g
as:
	dn = m.Env.PyObject_SetAttr(m, t, bJ, p)
	a = m.M
	bL = dn
	goto at
au:
	do = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[157])))
	dp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bN == 0 {
		goto aG
	}
	dq = m.G9
	dr = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, t, bM, dq)
	a = m.M
	bO = dr
aH:
	if 0 <= bO {
		goto aI
	}
	e = p
	f = E
	g = 1710
	goto a
aG:
	ds = m.G9
	dt = m.Env.PyObject_SetAttr(m, t, bM, ds)
	a = m.M
	bO = dt
	goto aH
aI:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		J = p
		x = bP
		y = E
		goto p
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	J = p
	x = bR
	y = E
	goto p
}
