//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p116"
	"unsafe"
)

func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, C, a3, n, D, U, a4, a5, E, V, F, G, H, W, X int32
	var I, Y, J, a6, Z, aa, a7, a8, K, ab, L, ac, a9, ad, ba, bb int32
	var ae, bc, af, bd, ag, o, ah, be, ai, bf, aj, p, ak, bg, al, bh int32
	var am, q, an, ao, N, O, bi, ap, aq, P, f, g, bj, bk, bl, bm int32
	var ar, Q, as, bn, h, bo, at, bp, au, bq, r, d, s, t, br, av int32
	var i, bs, aw, bt, u, bu, bv, bw, bx, c, R, ax, S, by, e, ay int32
	var bz, bA, az, aA, aB, aC, aD, aE, aF, T, aG, aH, aI, aJ, j, aK int32
	var aL, aM, aN, v, aO, aP, w, aQ, aR, k, x, bB, bC, bD, y, aS int32
	var aT, z, aU, aV, A, aW, aX, B, aY, aZ, a0, l int32
	var a1, bE, bF int64
	_, _ = bw, bD
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	C = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 71807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125320
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124861, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a0 = m.G1
	Fn1387(m, a0+71674, 359, a0+4222)
	a = m.M
	l = 0
e:
	m.G0 = b + 128
	return l
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 71807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+124861, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
m:
	if c == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		S = R
		goto y
	}
	ax = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	S = ax
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	by = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[3])))
	if e == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
A:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	az = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483647), e)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if az == 0 {
		goto a
	}
	j = az
B:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		l = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		l = j
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto e
C:
	bx = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	c = bx
	goto m
f:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[5])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto C
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	c = bt
	goto m
k:
	if l2 != 1 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bn = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	if h < 1073741824 {
		goto E
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
F:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
s:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	d = r
	s = r
	t = r
	goto f
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5&4 == 0 {
		goto G
	}
	E = l2 << 2
	V = l1 + E
	F = b + 64 + E
	G = 0
H:
	H = G << 2
	W = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X == 0 {
		goto I
	}
	I = b + 96 + E
	Y = X
	J = F + 4
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a6 == W {
		goto K
	}
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if aa != 0 {
		I = I + Z
		Y = aa
		J = J + Z
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a7 = m.G1
	a8 = Fn1434(m, W, b+64, F, b+124, a7+71807)
	a = m.M
	switch a8 + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto L
	}
t:
	ad = G + 1
	if ad != n {
		G = ad
		goto H
	}
M:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		o = ae
		goto N
	}
	bc = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < af {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	o = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		p = ah
		goto P
	}
	be = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ai {
		goto Q
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	p = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		q = ak
		goto R
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto S
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	q = am
R:
	if 0 < l2 {
		d = o
		s = q
		t = p
		goto f
	}
	an = (1 - l2) & 3
	if an == 0 {
		P = l2
		goto T
	}
	ao = an
	N = b + 96 + l2<<2
	O = l2
U:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if bi == 0 {
		k = O
		goto b
	}
	ap = O + 1
	aq = ao + -1
	if aq != 0 {
		ao = aq
		N = N + 4
		O = ap
		goto U
	}
	P = ap
T:
	if uint32(l2+2) < 3 {
		d = o
		s = q
		t = p
		goto f
	}
	f = b + 96 + P<<2
	g = P
V:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		k = g
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bk != 0 {
		goto W
	}
	k = g + 1
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
G:
	ba = m.G1
	bb = Fn1435(m, l3, b+64, b+96, l2, n, ba+71807, 1)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto M
L:
	L = *(*int32)(unsafe.Add(a, uint32(V+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a9<<2))) = L
	goto t
K:
	K = *(*int32)(unsafe.Add(a, uint32(V+H)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
	goto t
W:
	bl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bl == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bm == 0 {
		goto x
	}
	ar = g + 4
	if ar != 1 {
		f = f + 16
		g = ar
		goto V
	}
	d = o
	s = q
	t = p
	goto f
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if 1073741821 < h {
		goto s
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = h + 3
	goto s
E:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if h != 1073741823 {
		goto aa
	}
	goto F
a:
	aJ = m.G1
	Fn1387(m, aJ+71674, 367, aJ+4222)
	a = m.M
	j = 0
	goto B
z:
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		aH = T
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ab:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, bI, b, bJ, am, an, aF, bK, bL, p, O, bM, bN, bO, P, aG int32
	var z, aH, j, aI, Q, bP, bQ, bR, aJ, aK, bS, aL, bT, aM, bU, bV int32
	var f, aN, aO, bW, bX, aP, aQ, aR, R, bY, aS, aT, aU, bZ, ao, S int32
	var T, U, aV, V, c, A, aW, h, i, k, b0, b1, aX, b2, ap, aY int32
	var aq, aZ, a0, ar, as, a1, a2, b3, b4, b5, a3, a4, a5, a6, W, g int32
	var a7, a8, b6, a9, b7, ba, b8, b9, d, bb, ca, cb, bc, bd, be, bf int32
	var X, cc, bg, cd, Y, Z, at, aa, bh, e, ab, B, l, q, ce, cf int32
	var bi, cg, au, bj, av, bk, aw, bl, ax, bm, bn, ch, ci, cj, bo, bp int32
	var ac, bq, br, bs, ck, ay, C, az, aA, aB, aC, bt, bu, ad, ae, af int32
	var ag, ah, D, E, F, G, H, bv, bw, r, s, t, u, bx, by, I int32
	var J, K, bz, cl, aD, ai, aj, ak, bA, v, w, x, y, bB, bC, bD int32
	var bE, n, o, al, bF, bG, bH, L, N int32
	var cm int64
	_, _ = bO, bR
	aE = 0
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	bJ = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == aE {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto a
	}
	if am == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 27009
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 125320
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, Q+124861, b)
	a = m.M
a:
	bH = m.G1
	Fn1920(m, bH+26846, 58, bH+3383)
	a = m.M
	L = b
	N = 0
c:
	m.G0 = L + 80
	return N
b:
	al = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if al == 0 {
		L = n
		N = o
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		L = n
		N = o
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	if bG != 0 {
		L = n
		N = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	L = n
	N = o
	goto c
E:
	bS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[7])))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aM == 0 {
		goto F
	}
	bU = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, z, aL)
	a = m.M
	f = bU
G:
	if f != 0 {
		goto H
	}
	aN = 0
	I = aN
	J = aN
	K = 67
d:
	bz = m.G1
	Fn1920(m, bz+26846, K, bz+3383)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = cl
	ai = I
	aj = J
	ak = 0
I:
	if 1073741823 < aD {
		v = ai
		w = b
		x = aj
		y = ak
		goto g
	}
	bA = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		v = ai
		w = b
		x = aj
		y = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = ai
	w = b
	x = aj
	y = ak
g:
	if v == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	if x == 0 {
		n = w
		o = y
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		n = w
		o = y
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		n = w
		o = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = w
	o = y
	goto b
J:
	if p == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
i:
	aH = 0
	j = m.Env.PySet_New(m, aH)
	a = m.M
	if j != 0 {
		goto E
	}
	aI = m.G1
	Fn1920(m, aI+26846, 65, aI+3383)
	a = m.M
	n = b
	o = aH
	goto b
r:
	if l2 != 1 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	z = P
	goto i
s:
	bK = m.G1
	bL = Fn1966(m, l3, l1+l2<<2, b+64, b+76, l2, am, bK+27009)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL < 0 {
		goto J
	}
	if l2 != 0 {
		z = p
		goto i
	}
	if p != 0 {
		z = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 27009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 125320
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, O+124861, b+32)
	a = m.M
	goto a
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto s
F:
	bV = m.Env.PyObject_GetAttr(m, z, aL)
	a = m.M
	f = bV
	goto G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = m.G14
	if aO == bW {
		goto M
	}
	bX = m.G13
	if aO != bX {
		goto N
	}
M:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto O
	}
	V = 0
	c = f
	A = 0
j:
	aW = 0
	h = aW
	i = aW
	k = V
k:
	if A != 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G14
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 != b1 {
		goto Q
	}
	if aX <= k {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b2+k<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aY < 1073741824 {
		a0 = aY
		ar = ap
		goto t
	}
	as = ap
u:
	W = k + 1
	g = as
R:
	if h == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	b6 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[8])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ba == 0 {
		goto S
	}
	b8 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, g, a9)
	a = m.M
	d = b8
T:
	if d != 0 {
		goto U
	}
	D = 0
	E = g
	F = i
	G = 68
	H = c
v:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		r = D
		s = E
		t = F
		u = G
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		r = D
		s = E
		t = F
		u = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = D
	s = E
	t = F
	u = G
m:
	if r == 0 {
		I = s
		J = t
		K = u
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		I = s
		J = t
		K = u
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		I = s
		J = t
		K = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = s
	J = t
	K = u
	goto d
n:
	if ah == 0 {
		r = ad
		s = ae
		t = af
		u = ag
		goto m
	}
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	goto v
o:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	ad = ay
	ae = aC
	af = az
	ag = aA
	ah = aB
	goto n
x:
	if 1073741823 < ao {
		V = S
		c = T
		A = U
		goto j
	}
	aV = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		V = S
		c = T
		A = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	c = T
	A = U
	goto j
N:
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto V
	}
	aT = 0
W:
	aU = 0
	ay = 0
	C = f
	az = aU
	aA = 67
	aB = aT
	aC = aU
	goto o
O:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 0
	ao = aQ
	S = aR
	T = f
	U = aR
	goto x
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = bZ
	S = -1
	T = R
	U = aS
	goto x
V:
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	if aS != 0 {
		goto X
	}
	aT = R
	goto W
Y:
	ad = e
	ae = g
	af = ac
	ag = 69
	ah = c
	goto n
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a5 <= 1073741823 {
		goto Z
	}
	v = h
	w = b
	x = i
	y = j
	goto g
P:
	a1 = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a1 != 0 {
		W = k
		g = a1
		goto R
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto e
	}
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn1972(m, a2, b4)
	a = m.M
	if b5 != 0 {
		goto aa
	}
	D = 0
	E = h
	F = i
	G = 67
	H = c
	goto v
t:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
	as = ar
	goto u
Q:
	if aX <= k {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		as = aq
		goto u
	}
	a0 = aZ
	ar = aq
	goto t
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
Z:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	aD = a6
	ai = h
	aj = i
	ak = j
	goto I
S:
	b9 = m.Env.PyObject_GetAttr(m, g, a9)
	a = m.M
	d = b9
	goto T
U:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G14
	if bb == ca {
		goto ab
	}
	cb = m.G13
	if bb != cb {
		goto ac
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= 1073741823 {
		goto ad
	}
	e = d
	ab = 0
	B = 0
p:
	l = i
	q = ab
ae:
	if B != 0 {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = m.G14
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ce != cf {
		goto ag
	}
	if bi <= q {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cg+q<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	if bj < 1073741824 {
		aw = au
		bl = bj
		goto z
	}
	ax = au
A:
	ac = ax
	bq = q + 1
ah:
	if l == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ck = m.Env.PySet_Add(m, j, ac)
	a = m.M
	if ck != -1 {
		l = ac
		q = bq
		goto ae
	}
	goto Y
B:
	if 1073741823 < at {
		e = Y
		ab = Z
		B = aa
		goto p
	}
	bh = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		e = Y
		ab = Z
		B = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = Y
	ab = Z
	B = aa
	goto p
ac:
	bf = 68
	X = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if X != 0 {
		goto ai
	}
	ay = 0
	C = d
	az = i
	aA = bf
	aB = c
	aC = g
	goto o
ad:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	be = 0
	Y = d
	Z = be
	at = bd
	aa = be
	goto B
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if bg == 0 {
		ay = X
		C = d
		az = i
		aA = bf
		aB = c
		aC = g
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = X
	Z = -1
	at = cd
	aa = bg
	goto B
f:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		h = g
		i = l
		k = W
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		h = g
		i = l
		k = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	i = l
	k = W
	goto k
af:
	bm = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bm != 0 {
		ac = bm
		bq = q
		goto ah
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto f
	}
	ch = m.G25
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn1972(m, bn, ci)
	a = m.M
	if cj != 0 {
		goto aj
	}
	ad = e
	ae = g
	af = l
	ag = 68
	ah = c
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl + 1
	ax = aw
	goto A
ag:
	if bi <= q {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+q<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		ax = av
		goto A
	}
	aw = av
	bl = bk
	goto z
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
}
func Fn2984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, aY, H, I, R, aZ, a0, l, B, a1, a2, a3, C, S int32
	var s, T, D, U, a4, V, W, t, a5, E, a6, a7, a8, X, Y, a9 int32
	var Z, aa, ab, ac, ad, ae, c, af, ag, ba, J, bb, u, ah, ai, bc int32
	var bd, be, aj, h, bf, ak, bg, al, bh, bi, i, F, am, bj, bk, K int32
	var L, an, ao, ap, aq, o, v, ar, as, bl, g, at, au, av, aw, p int32
	var d, ax, bm, bn, bo, ay, bp, bq, br, az, bs, bt, bu, w, aA, bv int32
	var bw, bx, by, q, x, bz, bA, N, O, aB, aC, aD, aE, aF, y, r int32
	var aG, j, aH, aI, aJ, aK, aL, aM, z, aN, aO, aP, aQ, P, aR, e int32
	var f, aS, k, n, aT, aU, G, aV, aW, A int32
	var bB int64
	_, _, _ = a3, a5, a8
	Q = 0
	aX = m.G0
	b = aX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aY = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	if l3 == Q {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 43304
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 125320
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, E+124861, b)
	a = m.M
b:
	ae = m.G1
	Fn2861(m, ae+43274, 60, ae+2605)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
c:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		A = k
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		A = k
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = k
	goto e
a:
	aS = m.G1
	Fn2861(m, aS+43274, e, aS+2605)
	a = m.M
	k = 0
	n = f
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
z:
	ag = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if u == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		h = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	h = u
n:
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[14])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto B
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	i = bh
C:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto D
	}
	if 1073741823 < F {
		goto o
	}
	am = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G12
	if bj == bk {
		goto E
	}
	o = 0
	v = i
	ar = b + 60
	as = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	g = Fn2853(m, v, ar, as)
	a = m.M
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
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	p = 63
	if g == 0 {
		e = p
		f = c
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	ax = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[16])))
	bo = m.Env.PyDict_SetItem(m, d, bm, bn)
	a = m.M
	if bo < 0 {
		goto d
	}
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[18])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < 0 {
		goto d
	}
	az = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[19])))
	bt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[20])))
	bu = m.Env.PyDict_SetItem(m, d, bs, bt)
	a = m.M
	if bu < 0 {
		goto d
	}
	w = m.G1
	aA = 0
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	q = Fn2858(m, w+811856, aA, bv, c, bw, bx, by)
	a = m.M
	if q == aA {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	if x == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G12
	if bz == bA {
		goto G
	}
	aF = b + 60
	y = g
	r = 0
	aG = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	j = Fn2853(m, y, aF, aG)
	a = m.M
	if r == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if j == 0 {
		e = p
		f = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= z {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		k = j
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = j
	n = c
	goto c
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+152))
	Z = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = 60
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		e = aa
		f = ab
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	e = aa
	f = ad
	goto a
I:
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
i:
	T = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	if U < 1 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a4 != 12 {
		goto s
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11]))) = W
	t = *(*int32)(unsafe.Add(a, uint32(V+973876+W<<2)+548))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	a5 = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto m
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	s = C
	goto i
k:
	aZ = m.G1
	a0 = Fn2970(m, l3, l1+l2<<2, b+56, b+52, l2, H, aZ+43304)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < 0 {
		goto I
	}
	if l2 != 0 {
		s = l
		goto i
	}
	if l != 0 {
		s = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 43304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125320
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, B+124861, b+32)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto k
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto t
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ai, bd)
	a = m.M
	if be != 0 {
		goto L
	}
	e = 63
	f = c
	goto a
t:
	aj = Fn2864(m, J)
	a = m.M
	if aj != 0 {
		h = aj
		goto n
	}
	e = 63
	f = c
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
B:
	bi = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	i = bi
	goto C
D:
	P = 63
	if 1073741823 < F {
		e = P
		f = c
		goto a
	}
	aR = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		e = P
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = P
	f = c
	goto a
E:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
N:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	o = L
	v = K
	ar = b + 56
	as = 2
	goto F
d:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if d == 0 {
		e = p
		f = c
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = p
		f = c
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = p
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
	f = c
	goto a
G:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
O:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
P:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aF = b + 56
	y = N
	r = O
	aG = 2
	goto H
}
func Fn3313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var f, g, aT, aU, aV, aW, ad, c, d, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, ag, a7, l, J, a8, ah, K, ai, aj int32
	var ak, al, n, am, L, N, O, a9, ba, P, an, bb, Q, bc, bd, be int32
	var ao, bf, bg, bh, bi, bj, ap, bk, bl, bm, aq, bn, ar, bo, t, R int32
	var u, bp, bq, br, S, as, bs, v, bt, at, bu, bv, bw, au, bx, by int32
	var bz, bA, bB, bC, bD, av, aw, o, ax, ay, bE, bF, h, az, e, aA int32
	var aB, aC, aD, p, w, bG, bH, bI, x, aE, aF, y, aG, aH, aI, q int32
	var bJ int64
	var bK, bL, i, j float64
	_, _ = aP, bI
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 9981
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+124861, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn3199(m, aI+9972, 27, aI+2677)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 9981
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, w+124861, b+32)
	a = m.M
	goto e
w:
	p = f + 2
	goto d
x:
	p = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G10
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G10
	if ae != aY {
		goto z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.G18
	if base.F64_lt(bL, bK) == 0 {
		goto b
	}
	e = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		q = e
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = e
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = e
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = H
	g = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		p = f
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto D
	}
	p = f + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn3314(m, l3, U, b+56, E, b+72, l2, r, aQ+9981, E)
	a = m.M
	if aR < E {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn3314(m, l3, U, b+56, B, b+72, l2, r, aL+9981, B)
	a = m.M
	if aM < B {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto x
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto C
	}
	goto h
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
i:
	bF = m.G17
	h = bF
	goto k
q:
	bE = m.G18
	if ay < 0 {
		h = bE
		goto k
	}
	goto i
l:
	if o == 0 {
		goto i
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn3199(m, aw+9972, 29, aw+2677)
	a = m.M
	e = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if av != 0 {
		e = av
		goto a
	}
	goto r
b:
	bD = m.G17
	e = bD
	goto a
y:
	a6 = m.G26
	if k != a6 {
		goto K
	}
	if d == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G26
	if ag != a7 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto M
	}
	n = int32(uint32(l) >> 3)
N:
	if n == 0 {
		goto i
	}
	if n == 1 {
		goto O
	}
	am = n<<2 + 8
	L = d + am
	N = n
	O = c + am
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		o = P
		goto l
	}
	an = -4
	if P == 0 {
		L = L + an
		N = N + -1
		O = O + an
		goto P
	}
	o = P
	goto l
z:
	a0 = m.G26
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G18
	if base.F64_lt(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	e = a2
	goto a
Q:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto R
	}
	a3 = m.G18
	if base.F64_lt(i, float64(0)) == 0 {
		goto b
	}
	e = a3
	goto a
R:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	if 1 < uint32(af) {
		goto b
	}
	a4 = m.G18
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = a4
	goto a
S:
	a5 = m.G18
	if af == 0 {
		e = a5
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
O:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bB - bC
	goto l
K:
	bh = m.G27
	if k != bh {
		goto T
	}
	if d == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G27
	if bi != bj {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ap != -1 {
		goto U
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto r
	}
U:
	bl = m.G17
	bm = m.G18
	if ap < 0 {
		goto V
	}
	aq = bl
W:
	e = aq
	goto a
L:
	bb = m.G10
	if ag != bb {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G18
	if base.F64_gt(j, base.F64_convert_i32_s(bc*(1-Q&3))) == 0 {
		goto b
	}
	e = bd
	goto a
M:
	a8 = m.G18
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		h = a8
		goto k
	}
	if uint32(K) < uint32(ai) {
		goto i
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto N
X:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto Y
	}
	be = m.G18
	if base.F64_gt(j, float64(0)) == 0 {
		goto b
	}
	e = be
	goto a
Y:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	bf = m.G18
	if 1 < uint32(ao) {
		e = bf
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
Z:
	if ao == 0 {
		goto b
	}
	bg = m.G18
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bg
	goto a
T:
	bn = m.G31
	if k != bn {
		goto aa
	}
	if d == c {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G31
	if ar != bo {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ac
	}
	u = R
ad:
	if u != 0 {
		goto ae
	}
	bp = m.G18
	if t != 0 {
		goto b
	}
	e = bp
	goto a
V:
	aq = bm
	goto W
aa:
	bw = m.G32
	if k != bw {
		goto c
	}
	if d == c {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G32
	if au != bx {
		goto af
	}
	by = Fn3316(m, d, c)
	a = m.M
	e = by
	goto a
ab:
	bu = m.G32
	if ar != bu {
		goto c
	}
	bv = Fn3315(m, d, c)
	a = m.M
	e = bv
	goto a
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bq - br
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bs = m.Env.Memcmp(m, d+as, c+as, u)
	a = m.M
	v = bs
s:
	bt = m.G18
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if at < 0 {
		e = bt
		goto a
	}
	goto b
ac:
	u = t
	goto ad
ag:
	at = v
	goto ah
af:
	bz = m.G31
	if au != bz {
		goto c
	}
	bA = Fn3317(m, d, c)
	a = m.M
	e = bA
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn3339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var f, g, aT, aU, aV, aW, ad, c, d, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, ag, a7, l, J, ah, K, ai, a8, aj int32
	var ak, al, n, am, L, N, O, a9, ba, P, an, bb, Q, bc, bd, be int32
	var ao, bf, bg, bh, bi, bj, ap, bk, bl, bm, aq, bn, ar, bo, t, R int32
	var u, bp, bq, br, S, as, bs, v, bt, at, bu, bv, bw, au, bx, by int32
	var bz, bA, bB, bC, bD, av, aw, o, ax, ay, bE, bF, h, az, e, aA int32
	var aB, aC, aD, p, w, bG, bH, bI, x, aE, aF, y, aG, aH, aI, q int32
	var bJ int64
	var bK, bL, i, j float64
	_, _ = aP, bI
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 10771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+124861, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn3199(m, aI+10762, 47, aI+2677)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, w+124861, b+32)
	a = m.M
	goto e
w:
	p = f + 2
	goto d
x:
	p = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G10
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G10
	if ae != aY {
		goto z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.G18
	if base.F64_gt(bL, bK) == 0 {
		goto b
	}
	e = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		q = e
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = e
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = e
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = H
	g = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		p = f
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto D
	}
	p = f + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn3314(m, l3, U, b+56, E, b+72, l2, r, aQ+10771, E)
	a = m.M
	if aR < E {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn3314(m, l3, U, b+56, B, b+72, l2, r, aL+10771, B)
	a = m.M
	if aM < B {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto x
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto C
	}
	goto h
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
i:
	bF = m.G17
	h = bF
	goto k
q:
	bE = m.G18
	if 0 < ay {
		h = bE
		goto k
	}
	goto i
l:
	if o == 0 {
		goto i
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn3199(m, aw+10762, 49, aw+2677)
	a = m.M
	e = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if av != 0 {
		e = av
		goto a
	}
	goto r
b:
	bD = m.G17
	e = bD
	goto a
y:
	a6 = m.G26
	if k != a6 {
		goto K
	}
	if d == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G26
	if ag != a7 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto M
	}
	n = int32(uint32(l) >> 3)
N:
	if n == 0 {
		goto i
	}
	if n == 1 {
		goto O
	}
	am = n<<2 + 8
	L = d + am
	N = n
	O = c + am
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		o = P
		goto l
	}
	an = -4
	if P == 0 {
		L = L + an
		N = N + -1
		O = O + an
		goto P
	}
	o = P
	goto l
z:
	a0 = m.G26
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G18
	if base.F64_gt(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	e = a2
	goto a
Q:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto R
	}
	a3 = m.G18
	if base.F64_gt(i, float64(0)) == 0 {
		goto b
	}
	e = a3
	goto a
R:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	a4 = m.G18
	if 1 < uint32(af) {
		e = a4
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
S:
	if af == 0 {
		goto b
	}
	a5 = m.G18
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = a5
	goto a
O:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bB - bC
	goto l
K:
	bh = m.G27
	if k != bh {
		goto T
	}
	if d == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G27
	if bi != bj {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ap != -1 {
		goto U
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto r
	}
U:
	bl = m.G17
	bm = m.G18
	if 0 < ap {
		goto V
	}
	aq = bl
W:
	e = aq
	goto a
L:
	bb = m.G10
	if ag != bb {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G18
	if base.F64_lt(j, base.F64_convert_i32_s(bc*(1-Q&3))) == 0 {
		goto b
	}
	e = bd
	goto a
M:
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		goto i
	}
	a8 = m.G18
	if uint32(K) < uint32(ai) {
		h = a8
		goto k
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto N
X:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto Y
	}
	be = m.G18
	if base.F64_lt(j, float64(0)) == 0 {
		goto b
	}
	e = be
	goto a
Y:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(ao) {
		goto b
	}
	bf = m.G18
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		e = bf
		goto a
	}
	goto c
Z:
	bg = m.G18
	if ao == 0 {
		e = bg
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
T:
	bn = m.G31
	if k != bn {
		goto aa
	}
	if d == c {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G31
	if ar != bo {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ac
	}
	u = R
ad:
	if u != 0 {
		goto ae
	}
	bp = m.G18
	if t == 0 {
		goto b
	}
	e = bp
	goto a
V:
	aq = bm
	goto W
aa:
	bw = m.G32
	if k != bw {
		goto c
	}
	if d == c {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G32
	if au != bx {
		goto af
	}
	by = Fn3341(m, d, c)
	a = m.M
	e = by
	goto a
ab:
	bu = m.G32
	if ar != bu {
		goto c
	}
	bv = Fn3340(m, d, c)
	a = m.M
	e = bv
	goto a
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bq - br
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bs = m.Env.Memcmp(m, d+as, c+as, u)
	a = m.M
	v = bs
s:
	bt = m.G18
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if 0 < at {
		e = bt
		goto a
	}
	goto b
ac:
	u = t
	goto ad
ag:
	at = v
	goto ah
af:
	bz = m.G31
	if au != bz {
		goto c
	}
	bA = Fn3342(m, d, c)
	a = m.M
	e = bA
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn3376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, ag, bc, z, ah, O, ai, P, aj, Q, bd, be, R, ak, S int32
	var al, A, bf, bg, bh, T, bi, bj, am, U, V, an, bk, ao, ap, W int32
	var j, k, bl, bm, bn, bo, aq, bp, ar, p, X, as, bq, br, B, at int32
	var bs, bt, au, av, C, bu, aw, ax, d, Y, D, E, c, i, e, bv int32
	var bw, ay, bx, Z, az, aa, aA, ab, aB, ac, aC, aD, by, bz, bA, aE int32
	var aF, aG, aH, q, f, aI, aJ, aK, aL, bB, bC, l, ad, aM, aN, aO int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, aP, aQ, bL, n, r, aR, aS, aT int32
	var s, t, u, v, aU, aV, F, w, o, aW, bM, ae, G, H, af, aX int32
	var g, h, aY, aZ, I, a0, a1, J, a2, a3, x, K, bN, bO, bP, L int32
	var a4, a5, N, a6, a7, a8, y int32
	var bQ, bR, bS, a9, ba int64
	var bT float64
	_, _ = bh, bP
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ag = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bQ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto o
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 58126
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, A+124861, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	a8 = m.G1
	Fn3199(m, a8+58117, 165, a8+2677)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 58126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27635
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+124861, b+32)
	a = m.M
	goto c
B:
	x = j + 2
	goto a
C:
	x = j + 3
	goto a
f:
	bp = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[26])))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		B = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[26])))
	B = br
D:
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = m.G14
	if at == bs {
		goto E
	}
	bt = m.G13
	if at != bt {
		goto F
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		av = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
	av = 0
G:
	ax = 0
	d = p
	Y = av
H:
	D = ax
	E = 0
	c = B
j:
	i = D
	e = E
I:
	if Y != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G14
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != bw {
		goto K
	}
	if ay <= i {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bx+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if az < 1073741824 {
		ab = Z
		aB = az
		goto q
	}
	ac = Z
r:
	q = i + 1
	f = ac
L:
	if e == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if f == ar {
		goto s
	}
	aK = Fn3377(m, f, ar)
	a = m.M
	if 0 <= aK {
		goto M
	}
	aT = 169
N:
	s = aT
	t = f
	u = d
	v = c
t:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		F = s
		w = t
		o = v
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		F = s
		w = t
		o = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = s
	w = t
	o = v
l:
	aW = m.G1
	Fn3199(m, aW+58117, F, aW+2677)
	a = m.M
	if o != 0 {
		goto O
	}
	g = w
	h = 0
h:
	if g == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		y = h
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		y = h
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = h
	goto e
u:
	am = (2 - l2) & 3
	if am == 0 {
		W = l2
		goto P
	}
	U = l2
	V = b + 72 + l2<<2
	an = am
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if bk == 0 {
		x = U
		goto a
	}
	ao = U + 1
	ap = an + -1
	if ap != 0 {
		U = ao
		V = V + 4
		an = ap
		goto Q
	}
	W = ao
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = W
	k = b + 72 + W<<2
R:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if bl == 0 {
		x = j
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bm != 0 {
		goto S
	}
	x = j + 1
	goto a
y:
	T = 0
	bi = m.G1
	bj = Fn3314(m, l3, ah, b+56, T, b+72, l2, z, bi+58126, T)
	a = m.M
	if bj < T {
		goto c
	}
	goto u
o:
	if l2 != 2 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto f
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = 0
	bd = m.G1
	be = Fn3314(m, l3, ah, b+56, Q, b+72, l2, z, bd+58126, Q)
	a = m.M
	if be < Q {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto p
S:
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bn == 0 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bo == 0 {
		goto C
	}
	aq = j + 4
	if aq != 2 {
		j = aq
		k = k + 16
		goto R
	}
	goto f
v:
	if 1073741823 < ae {
		g = G
		h = H
		goto h
	}
	aX = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aX
	if aX != 0 {
		g = G
		h = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = G
	h = H
	goto h
F:
	C = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if C == 0 {
		F = 168
		w = 0
		o = B
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if aw != 0 {
		ax = -1
		d = C
		Y = aw
		goto H
	}
	s = 168
	t = 0
	u = C
	v = B
	goto t
X:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G26
	bC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[27])))
	if aL != bB {
		goto Y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad&1 == 0 {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		r = l
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
	r = l
w:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		D = q
		E = f
		c = r
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		D = q
		E = f
		c = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = q
	E = f
	c = r
	goto j
g:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto aa
	}
	g = e
	h = c
	goto h
J:
	aC = m.T0[Y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aC != 0 {
		q = i
		f = aC
		goto L
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto g
	}
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn3224(m, aD, bz)
	a = m.M
	if bA != 0 {
		goto ab
	}
	s = 168
	t = e
	u = d
	v = c
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
	ac = ab
	goto r
K:
	if ay <= i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		ac = aa
		goto r
	}
	ab = aa
	aB = aA
	goto q
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aa:
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	ae = aH
	G = e
	H = c
	af = c
	goto v
s:
	goto X
M:
	if aK == 0 {
		i = q
		e = f
		goto I
	}
	goto s
b:
	if n != 0 {
		r = n
		goto w
	}
	aT = 170
	goto N
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN != 0 {
		goto ad
	}
	aQ = aP
ae:
	bL = m.Env.PyLong_FromLong(m, aQ+1)
	a = m.M
	n = bL
	goto b
Y:
	bI = m.G10
	if aL != bI {
		goto af
	}
	bT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bJ = m.Env.PyFloat_FromDouble(m, base.F64_add(bT, float64(1)))
	a = m.M
	n = bJ
	goto b
Z:
	aN = ad & 2
	aO = int32(uint32(ad) >> 3)
	if aO == 1 {
		goto ac
	}
	if aO != 2 {
		goto ag
	}
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a9 = bR<<30 | bS
	if aN != 0 {
		goto ah
	}
	ba = a9
ai:
	bD = m.Env.PyLong_FromLongLong(m, ba+1)
	a = m.M
	n = bD
	goto b
ag:
	bE = m.G26
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	n = bH
	goto b
ah:
	ba = 0 - a9
	goto ai
af:
	bK = m.Env.PyNumber_InPlaceAdd(m, c, l)
	a = m.M
	n = bK
	goto b
ad:
	aQ = 0 - aP
	goto ae
O:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = bM
	G = w
	H = 0
	af = o
	goto v
}
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a8, b, a9, H, I, ac, J, ba, bb, q, w, bc, bd, be, x int32
	var ad, e, bf, ae, bg, af, bh, y, bi, bj, bk, ag, ah, bl, g, K int32
	var ai, u, bm, aj, bn, ak, bo, bp, r, al, am, bq, z, br, bs, bt int32
	var an, c, ao, ap, bu, aq, bv, ar, bw, bx, h, L, by, as, bz, at int32
	var bA, bB, s, au, av, bC, A, bD, bE, bF, aw, d, ax, ay, az, bG int32
	var aA, bH, N, aB, bI, bJ, bK, bL, bM, bN, aC, bO, aD, bP, bQ, B int32
	var C, f, aE, bR, O, bS, aF, bT, bU, aG, P, aH, bV, bW, bX, bY int32
	var Q, aI, t, aJ, aK, bZ, b0, p, aL, aM, R, b1, b2, b3, aN, aO int32
	var b4, b5, b6, S, T, U, V, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var W, X, aY, aZ, Y, Z, aa, a0, D, a1, a2, E, i, j, k, l int32
	var n, o, a3, a4, F, G, a5, a6, a7, v int32
	var b7 int64
	_, _, _, _ = be, bk, bH, bM
	ab = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	a9 = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ab {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 125320
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+124861, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn3199(m, a7+98384, 271, a7+2677)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
h:
	K = 272
	ai = 0
	if g != 0 {
		goto z
	}
	u = 0
	i = u
	j = u
	k = u
	l = u
	n = u
	o = K
a:
	Fn3174(m, j)
	a = m.M
	Fn3174(m, k)
	a = m.M
	Fn3174(m, l)
	a = m.M
	Fn3174(m, n)
	a = m.M
	Fn3174(m, i)
	a = m.M
	a3 = m.G1
	Fn3199(m, a3+98384, o, a3+2677)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		v = ai
		goto c
	}
	F = a4
	G = ai
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		v = G
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		v = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = G
	goto c
B:
	bl = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bl
	goto h
C:
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[29])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto B
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bh
	goto h
f:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	e = x
	goto d
g:
	J = 0
	ba = m.G1
	bb = Fn3314(m, l3, l1+l2<<2, b+80, J, b+76, l2, H, ba+99445, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < J {
		goto C
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 0 {
		e = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 125320
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124861, b+48)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
z:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[30])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto F
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	r = bo
G:
	if r == 0 {
		a1 = g
		a2 = K
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bq = m.G1
	z = m.Env.PyObject_Str(m, r)
	a = m.M
	if z == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = m.G27
	if bs == bt {
		c = z
		goto H
	}
	an = Fn3404(m, z, br)
	a = m.M
	if an == 0 {
		goto k
	}
	c = an
H:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[29])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ar == 0 {
		goto I
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bw
J:
	L = 273
	if h == 0 {
		a1 = c
		a2 = L
		goto i
	}
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[32])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto K
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	s = bA
L:
	if s == 0 {
		aY = h
		aZ = L
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bC = m.G1
	A = m.Env.PyObject_Str(m, s)
	a = m.M
	if A == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[31])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = m.G27
	if bE == bF {
		d = A
		goto M
	}
	aw = Fn3404(m, A, bD)
	a = m.M
	if aw == 0 {
		goto o
	}
	d = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	az = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	bH = m.Env.PyObject_GetOptionalAttr(m, bG, aA, b+108)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		goto N
	}
	aB = 274
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		aY = d
		aZ = aB
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bJ = m.G1
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+71504, b)
	a = m.M
	Y = d
	Z = 0
	aa = aB
q:
	a0 = 0
	i = a0
	j = c
	k = Y
	l = a0
	n = Z
	o = aa
	goto a
F:
	bp = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	r = bp
	goto G
i:
	E = 0
	i = E
	j = a1
	k = E
	l = E
	n = E
	o = a2
	goto a
k:
	D = 0
	i = D
	j = D
	k = r
	l = D
	n = D
	o = K
	goto a
I:
	bx = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bx
	goto J
K:
	bB = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	s = bB
	goto L
m:
	Y = aY
	Z = 0
	aa = aZ
	goto q
o:
	X = 0
	i = X
	j = c
	k = X
	l = s
	n = X
	o = L
	goto a
N:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[35])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto O
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	B = bP
P:
	C = 274
	if B != 0 {
		goto Q
	}
	aE = 0
R:
	i = 0
	j = c
	k = d
	l = N
	n = aE
	o = C
	goto a
O:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	B = bQ
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	bR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aF == 0 {
		goto T
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+12782)
	a = m.M
	if bU == 0 {
		goto U
	}
	aG = 0
	i = f
	j = c
	k = d
	l = aG
	n = aG
	o = C
	goto a
Q:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto S
	}
	aE = B
	goto R
e:
	i = f
	j = c
	k = d
	l = 0
	n = W
	o = C
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	p = m.Env.PyUnicode_Join(m, b0, t)
	a = m.M
	if p != 0 {
		goto V
	}
	Y = d
	Z = t
	aa = C
	goto q
T:
	Q = 0
	aI = m.Env.PyObject_Call(m, O, f, Q)
	a = m.M
	if aI == Q {
		W = Q
		goto e
	}
	t = aI
	goto r
U:
	P = 0
	aH = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, O, f, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aH != 0 {
		t = aH
		goto r
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		W = P
		goto e
	}
	bW = m.G1
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+51519)
	a = m.M
	W = P
	goto e
V:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	R = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = 25
	T = 31
	U = 2
	V = 7
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = Fn3405(m, b+80, 6, b4+b5+b6+3, aO<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aO)>>(uint(U)%32))&V|(aN<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aN)>>(uint(U)%32))&V)|(aP<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aP)>>(uint(U)%32))&V))
	a = m.M
	if aQ == 0 {
		aR = 0
		i = p
		j = c
		k = d
		l = aR
		n = aR
		o = 272
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	F = e
	G = aQ
	goto A
}
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a8, b, a9, H, I, ac, J, ba, bb, q, w, bc, bd, be, x int32
	var ad, e, bf, ae, bg, af, bh, y, bi, bj, bk, ag, ah, bl, g, K int32
	var ai, u, bm, aj, bn, ak, bo, bp, r, al, am, bq, z, br, bs, bt int32
	var an, c, ao, ap, bu, aq, bv, ar, bw, bx, h, L, by, as, bz, at int32
	var bA, bB, s, au, av, bC, A, bD, bE, bF, aw, d, ax, ay, az, bG int32
	var aA, bH, N, aB, bI, bJ, bK, bL, bM, bN, aC, bO, aD, bP, bQ, B int32
	var C, f, aE, bR, O, bS, aF, bT, bU, aG, P, aH, bV, bW, bX, bY int32
	var Q, aI, t, aJ, aK, bZ, b0, p, aL, aM, R, b1, b2, b3, aN, aO int32
	var b4, b5, b6, S, T, U, V, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var W, X, aY, aZ, Y, Z, aa, a0, D, a1, a2, E, i, j, k, l int32
	var n, o, a3, a4, F, G, a5, a6, a7, v int32
	var b7 int64
	_, _, _, _ = be, bk, bH, bM
	ab = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	a9 = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ab {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 125320
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+124861, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn3199(m, a7+98413, 302, a7+2677)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
h:
	K = 303
	ai = 0
	if g != 0 {
		goto z
	}
	u = 0
	i = u
	j = u
	k = u
	l = u
	n = u
	o = K
a:
	Fn3174(m, j)
	a = m.M
	Fn3174(m, k)
	a = m.M
	Fn3174(m, l)
	a = m.M
	Fn3174(m, n)
	a = m.M
	Fn3174(m, i)
	a = m.M
	a3 = m.G1
	Fn3199(m, a3+98413, o, a3+2677)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		v = ai
		goto c
	}
	F = a4
	G = ai
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		v = G
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		v = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = G
	goto c
B:
	bl = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bl
	goto h
C:
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[29])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto B
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bh
	goto h
f:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	e = x
	goto d
g:
	J = 0
	ba = m.G1
	bb = Fn3314(m, l3, l1+l2<<2, b+80, J, b+76, l2, H, ba+99445, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < J {
		goto C
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 0 {
		e = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 125320
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124861, b+48)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
z:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[30])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto F
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	r = bo
G:
	if r == 0 {
		a1 = g
		a2 = K
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bq = m.G1
	z = m.Env.PyObject_Str(m, r)
	a = m.M
	if z == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = m.G27
	if bs == bt {
		c = z
		goto H
	}
	an = Fn3404(m, z, br)
	a = m.M
	if an == 0 {
		goto k
	}
	c = an
H:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[29])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ar == 0 {
		goto I
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bw
J:
	L = 304
	if h == 0 {
		a1 = c
		a2 = L
		goto i
	}
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[41])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto K
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	s = bA
L:
	if s == 0 {
		aY = h
		aZ = L
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bC = m.G1
	A = m.Env.PyObject_Str(m, s)
	a = m.M
	if A == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[31])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = m.G27
	if bE == bF {
		d = A
		goto M
	}
	aw = Fn3404(m, A, bD)
	a = m.M
	if aw == 0 {
		goto o
	}
	d = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	az = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	bH = m.Env.PyObject_GetOptionalAttr(m, bG, aA, b+108)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		goto N
	}
	aB = 305
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		aY = d
		aZ = aB
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bJ = m.G1
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+71504, b)
	a = m.M
	Y = d
	Z = 0
	aa = aB
q:
	a0 = 0
	i = a0
	j = c
	k = Y
	l = a0
	n = Z
	o = aa
	goto a
F:
	bp = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	r = bp
	goto G
i:
	E = 0
	i = E
	j = a1
	k = E
	l = E
	n = E
	o = a2
	goto a
k:
	D = 0
	i = D
	j = D
	k = r
	l = D
	n = D
	o = K
	goto a
I:
	bx = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bx
	goto J
K:
	bB = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	s = bB
	goto L
m:
	Y = aY
	Z = 0
	aa = aZ
	goto q
o:
	X = 0
	i = X
	j = c
	k = X
	l = s
	n = X
	o = L
	goto a
N:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[42])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto O
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	B = bP
P:
	C = 305
	if B != 0 {
		goto Q
	}
	aE = 0
R:
	i = 0
	j = c
	k = d
	l = N
	n = aE
	o = C
	goto a
O:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	B = bQ
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	bR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aF == 0 {
		goto T
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+12782)
	a = m.M
	if bU == 0 {
		goto U
	}
	aG = 0
	i = f
	j = c
	k = d
	l = aG
	n = aG
	o = C
	goto a
Q:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto S
	}
	aE = B
	goto R
e:
	i = f
	j = c
	k = d
	l = 0
	n = W
	o = C
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	p = m.Env.PyUnicode_Join(m, b0, t)
	a = m.M
	if p != 0 {
		goto V
	}
	Y = d
	Z = t
	aa = C
	goto q
T:
	Q = 0
	aI = m.Env.PyObject_Call(m, O, f, Q)
	a = m.M
	if aI == Q {
		W = Q
		goto e
	}
	t = aI
	goto r
U:
	P = 0
	aH = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, O, f, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aH != 0 {
		t = aH
		goto r
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		W = P
		goto e
	}
	bW = m.G1
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+51519)
	a = m.M
	W = P
	goto e
V:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	R = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = 25
	T = 31
	U = 2
	V = 7
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = Fn3405(m, b+80, 6, b4+b5+b6+3, aO<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aO)>>(uint(U)%32))&V|(aN<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aN)>>(uint(U)%32))&V)|(aP<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aP)>>(uint(U)%32))&V))
	a = m.M
	if aQ == 0 {
		aR = 0
		i = p
		j = c
		k = d
		l = aR
		n = aR
		o = 303
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	F = e
	G = aQ
	goto A
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, t, P, B, Q, C, R, D, aT, aU, E, S, F int32
	var T, u, aV, aW, aX, G, aY, aZ, U, H, I, V, a0, W, X, J int32
	var i, j, a1, a2, a3, a4, Y, f, c, Z, a5, aa, a6, ab, a7, a8 int32
	var d, ac, a9, ba, bb, bc, ad, ae, af, bd, be, ag, ah, ai, aj, bf int32
	var bg, bh, bi, ak, al, bj, v, bk, bl, bm, am, n, bn, bo, o, K int32
	var an, ao, w, bp, bq, p, ap, aq, k, ar, as, at, au, q, br, bs int32
	var av, aw, ax, ay, az, L, e, g, x, aA, aB, aC, aD, aE, N, aF int32
	var l, aG, aH, h, aI, aJ, aK, aL, r, y, bt, bu, bv, z, aM, aN int32
	var A, aO, aP, aQ, s int32
	var bw int64
	_, _ = aX, bv
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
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
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50668
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn3457(m, aQ+50613, 420, aQ+4472)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 50668
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+124861, b+32)
	a = m.M
	goto c
B:
	r = i + 2
	goto b
C:
	r = i + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[45])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == Z {
		goto D
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
E:
	ac = 0
	if d != 0 {
		goto F
	}
	e = ac
	g = 422
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aE = m.G1
	Fn3457(m, aE+50613, g, aE+4472)
	a = m.M
	N = 0
	if d == N {
		h = N
		goto j
	}
	l = N
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		h = l
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		h = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f == 0 {
		s = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		s = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = h
	goto e
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 80 + l2<<2
	V = U
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		r = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		r = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto J
	}
	r = i + 1
	goto b
y:
	G = 0
	aY = m.G1
	aZ = Fn3584(m, l3, P, b+64, G, b+80, l2, t, aY+50668, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aT = m.G1
	aU = Fn3584(m, l3, P, b+64, D, b+80, l2, t, aT+50668, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto E
q:
	aF = m.G1
	Fn3457(m, aF+50613, 427, aF+4472)
	a = m.M
	l = 0
	goto k
F:
	a9 = m.G18
	if d == a9 {
		goto r
	}
	ba = m.G17
	if d == ba {
		goto r
	}
	bb = m.G5
	if d != bb {
		goto O
	}
r:
	bc = m.G18
	ae = base.B2i32(d == bc)
P:
	if ae != 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = 0
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), ag)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if ah != 0 {
		l = ah
		goto k
	}
	e = ag
	g = 424
	goto a
l:
	e = 0
	g = L
	goto a
O:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto P
	}
	L = 423
	goto l
Q:
	bf = m.G18
	if f == bf {
		goto t
	}
	bg = m.G17
	if f == bg {
		goto t
	}
	bh = m.G5
	if f != bh {
		goto S
	}
t:
	bi = m.G18
	al = base.B2i32(f == bi)
T:
	if al != 0 {
		goto U
	}
	bj = m.G1
	v = m.Env.PyObject_Repr(m, c)
	a = m.M
	if v != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
S:
	ak = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ak {
		al = ak
		goto T
	}
	L = 425
	goto l
U:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
W:
	au = 429
	q = Fn3648(m, f, d)
	a = m.M
	if q != 0 {
		goto X
	}
	e = c
	g = au
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[47])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = m.G27
	if bl != bm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
Z:
	n = 427
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[48])))
	o = Fn3668(m, b+92, bo)
	a = m.M
	if o == 0 {
		e = ac
		g = n
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bp = m.G9
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	p = Fn3468(m, bq, b+68, -2147483647, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p == 0 {
		e = w
		g = n
		goto a
	}
	k = 0
	Fn3505(m, p, k, k, k)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		e = k
		g = n
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		e = k
		g = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = k
	g = n
	goto a
Y:
	am = Fn3608(m, v, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		goto q
	}
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if av != 0 {
		l = av
		goto k
	}
	L = au
	goto l
}
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a7, b, a8, L, N, ab, O, a9, ba, j, A, bb, bc, bd, B int32
	var ac, c, ad, k, be, P, l, bf, ae, Q, C, bg, bh, bi, af, ag int32
	var ah, R, ai, bj, u, f, g, bk, aj, bl, ak, bm, bn, s, S, bo int32
	var bp, bq, al, am, D, an, ao, ap, aq, ar, as, T, E, br, d, bs int32
	var bt, at, au, t, bu, bv, v, w, av, aw, U, V, ax, ay, F, G int32
	var n, x, o, az, aA, aB, aC, bw, aD, bx, aE, by, bz, aF, aG, aH int32
	var aI, bA, aJ, bB, aK, bC, bD, W, X, aL, aM, Y, aN, aO, Z, aP int32
	var aQ, aR, aS, p, q, r, H, aT, aU, h, i, y, I, aV, aW, J int32
	var aX, aY, aZ, a0, a1, a2, a3, e, K, a4, a5, a6, z int32
	var bE int64
	_, _ = bd, bi
	aa = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	a8 = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == aa {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 46940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 125320
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, C+124861, b)
	a = m.M
a:
	a6 = m.G1
	Fn3457(m, a6+46927, 836, a6+4472)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
p:
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[50])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ak == 0 {
		goto z
	}
	bm = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	s = bm
A:
	if s != 0 {
		goto B
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	bo = m.G4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = Fn3456(m, k, bp)
	a = m.M
	if bq != 0 {
		goto C
	}
	Fn3459(m, k, f, u, g)
	a = m.M
	al = 0
	h = al
	i = al
	y = 843
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	if h == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	a3 = m.G1
	Fn3457(m, a3+46927, y, a3+4472)
	a = m.M
	e = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		z = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		z = e
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	if a5 != 0 {
		z = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = e
	goto c
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
F:
	bj = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	u = l
	f = R
	g = bj
	goto p
G:
	if j == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(k)+92))
	P = be
H:
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if l == 0 {
		goto I
	}
	bf = m.G5
	if l != bf {
		goto D
	}
I:
	ae = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ae != 0 {
		P = ae
		goto H
	}
	Q = 0
	u = Q
	f = Q
	g = Q
	goto p
n:
	if l2 != 1 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	c = B
	goto i
o:
	O = 0
	a9 = m.G1
	ba = Fn3584(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, a9+46940, O)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba < O {
		goto G
	}
	if l2 != 0 {
		c = j
		goto i
	}
	if j != 0 {
		c = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 46940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, A+124861, b+32)
	a = m.M
	goto a
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
z:
	bn = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	s = bn
	goto A
C:
	T = m.G1
	Fn3457(m, T+46927, 843, T+4472)
	a = m.M
	Fn3458(m, k, b+76, b+72, b+68)
	a = m.M
	E = 845
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[51])))
	d = Fn3465(m, br)
	a = m.M
	if d != 0 {
		goto L
	}
	p = S
	q = 0
	r = E
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, k, f, u, g)
	a = m.M
	if H == 0 {
		h = p
		i = q
		y = r
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		h = p
		i = q
		y = r
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aU
	if aU != 0 {
		h = p
		i = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	h = p
	i = q
	y = r
	goto d
B:
	am = *(*int32)(unsafe.Add(a, uint32(k)+92))
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	if D == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = s
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		e = s
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		e = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = s
	goto b
L:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G27
	if bs != bt {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		t = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
	t = c
q:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G12
	if bu == bv {
		goto N
	}
	F = -2147483647
	G = b + 60
	n = d
	x = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	o = Fn3468(m, n, G, F, 0)
	a = m.M
	Fn3438(m, x)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if o != 0 {
		goto O
	}
	aR = 0
	aS = E
P:
	p = 0
	q = aR
	r = aS
	goto j
M:
	au = m.Env.PyObject_Str(m, c)
	a = m.M
	if au == 0 {
		p = S
		q = d
		r = E
		goto j
	}
	t = au
	goto q
N:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
R:
	U = 2
	V = b + 56
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		F = U
		G = V
		n = v
		x = w
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		F = U
		G = V
		n = v
		x = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = U
	G = V
	n = v
	x = w
	goto m
O:
	bw = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[50])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aE == 0 {
		goto S
	}
	by = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, o)
	a = m.M
	aF = by
T:
	aG = 0
	if aF < aG {
		p = o
		q = aG
		r = E
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	bA = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[50])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aK == 0 {
		goto U
	}
	bC = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	W = bC
V:
	if W != 0 {
		goto W
	}
	aR = 0
	aS = 846
	goto P
S:
	bz = m.Env.PyObject_SetAttr(m, c, aD, o)
	a = m.M
	aF = bz
	goto T
U:
	bD = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	W = bD
	goto V
W:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	Fn3459(m, k, f, u, g)
	a = m.M
	e = W
	goto b
}
func Fn4065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, t, P, B, Q, C, R, D, aT, aU, E, S, F int32
	var T, u, aV, aW, aX, G, aY, aZ, U, H, I, V, a0, W, X, J int32
	var i, j, a1, a2, a3, a4, Y, f, c, Z, a5, aa, a6, ab, a7, a8 int32
	var d, ac, a9, ba, bb, bc, ad, ae, af, bd, be, ag, ah, ai, aj, bf int32
	var bg, bh, bi, ak, al, bj, v, bk, bl, bm, am, l, bn, bo, n, K int32
	var an, ao, w, bp, bq, o, ap, aq, p, ar, as, at, au, q, br, bs int32
	var av, aw, ax, ay, az, L, e, g, x, aA, aB, aC, aD, aE, N, aF int32
	var k, aG, aH, h, aI, aJ, aK, aL, r, y, bt, bu, bv, z, aM, aN int32
	var A, aO, aP, aQ, s int32
	var bw int64
	_, _ = aX, bv
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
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
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50668
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn3936(m, aQ+50640, 161, aQ+2454)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 50668
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+124861, b+32)
	a = m.M
	goto c
B:
	r = i + 2
	goto b
C:
	r = i + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[54])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == Z {
		goto D
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
E:
	ac = 0
	if d != 0 {
		goto F
	}
	e = ac
	g = 163
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aE = m.G1
	Fn3936(m, aE+50640, g, aE+2454)
	a = m.M
	N = 0
	if d == N {
		h = N
		goto j
	}
	k = N
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		h = k
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		h = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = k
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f == 0 {
		s = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		s = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = h
	goto e
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 80 + l2<<2
	V = U
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		r = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		r = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto J
	}
	r = i + 1
	goto b
y:
	G = 0
	aY = m.G1
	aZ = Fn4020(m, l3, P, b+64, G, b+80, l2, t, aY+50668, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aT = m.G1
	aU = Fn4020(m, l3, P, b+64, D, b+80, l2, t, aT+50668, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto E
q:
	aF = m.G1
	Fn3936(m, aF+50640, 168, aF+2454)
	a = m.M
	k = 0
	goto k
F:
	a9 = m.G18
	if d == a9 {
		goto r
	}
	ba = m.G17
	if d == ba {
		goto r
	}
	bb = m.G5
	if d != bb {
		goto O
	}
r:
	bc = m.G18
	ae = base.B2i32(d == bc)
P:
	if ae != 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = 0
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), ag)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if ah != 0 {
		k = ah
		goto k
	}
	e = ag
	g = 165
	goto a
l:
	e = 0
	g = L
	goto a
O:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto P
	}
	L = 164
	goto l
Q:
	bf = m.G18
	if f == bf {
		goto t
	}
	bg = m.G17
	if f == bg {
		goto t
	}
	bh = m.G5
	if f != bh {
		goto S
	}
t:
	bi = m.G18
	al = base.B2i32(f == bi)
T:
	if al != 0 {
		goto U
	}
	bj = m.G1
	v = m.Env.PyObject_Repr(m, c)
	a = m.M
	if v != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
S:
	ak = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ak {
		al = ak
		goto T
	}
	L = 166
	goto l
U:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
W:
	au = 170
	q = Fn4047(m, f, d)
	a = m.M
	if q != 0 {
		goto X
	}
	e = c
	g = au
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[56])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = m.G27
	if bl != bm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
Z:
	l = 168
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[57])))
	n = Fn4066(m, b+92, bo)
	a = m.M
	if n == 0 {
		e = ac
		g = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bp = m.G9
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = Fn3935(m, bq, b+68, -2147483647, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if o == 0 {
		e = w
		g = l
		goto a
	}
	p = 0
	Fn3969(m, o, p, p)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		e = p
		g = l
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		e = p
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = p
	g = l
	goto a
Y:
	am = Fn4064(m, v, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		goto q
	}
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if av != 0 {
		k = av
		goto k
	}
	L = au
	goto l
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bf, b, bg, O, P, Z, bh, bi, k, C, bj, bk, bl, D, aa int32
	var c, bm, ab, bn, ac, bo, E, bp, bq, br, ad, ae, bs, e, af, ag int32
	var bt, bu, ah, bv, ai, bw, bx, by, bz, d, aj, ak, u, al, am, bA int32
	var an, bB, ao, bC, bD, f, Q, bE, bF, ap, bG, aq, bH, bI, bJ, bK int32
	var g, ar, as, at, au, R, av, aw, bL, ax, bM, ay, bN, bO, h, v int32
	var az, i, aA, bP, bQ, aB, aC, l, n, aD, aE, aF, aG, aH, bR, aI int32
	var bS, bT, S, aJ, bU, bV, bW, bX, T, aK, j, aL, aM, aN, aO, bY int32
	var bZ, aP, F, aQ, b0, aR, b1, b2, b3, U, G, aS, aT, aU, aV, aW int32
	var aX, aY, H, aZ, V, W, X, a0, a1, a2, a3, a4, w, x, r, s int32
	var y, z, t, A, a5, I, J, K, L, a6, a7, o, p, q, a8, a9 int32
	var ba, bb, N, bc, bd, be, B int32
	var b4 int64
	_, _ = bl, br
	Y = 0
	bf = m.G0
	b = bf - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bg = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == Y {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 53096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 125320
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124861, b)
	a = m.M
a:
	be = m.G1
	Fn4121(m, be+53078, 1649, be+3506)
	a = m.M
	B = 0
b:
	m.G0 = b + 64
	return B
l:
	af = 0
	if e != 0 {
		goto B
	}
	ag = 0
	aj = ag
	ak = ag
C:
	u = 0
	w = u
	x = aj
	r = u
	s = u
	y = u
	z = 1650
	t = ak
	A = u
c:
	Fn4106(m, x)
	a = m.M
	Fn4106(m, w)
	a = m.M
	Fn4106(m, y)
	a = m.M
	Fn4106(m, A)
	a = m.M
	a5 = m.G1
	Fn4121(m, a5+53078, z, a5+3506)
	a = m.M
	if s == 0 {
		o = r
		p = af
		q = t
		goto e
	}
	I = r
	J = s
	K = af
	L = t
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		o = I
		p = K
		q = L
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		o = I
		p = K
		q = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	o = I
	p = K
	q = L
e:
	if o == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if q == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		B = p
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		B = p
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		B = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = p
	goto b
E:
	bs = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	e = bs
	goto l
F:
	if k == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
h:
	bm = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[59])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ac == 0 {
		goto E
	}
	bo = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	e = bo
	goto l
j:
	if l2 != 1 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	c = D
	goto h
k:
	bh = m.G1
	bi = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, O, bh+53096)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi < 0 {
		goto F
	}
	if l2 != 0 {
		c = k
		goto h
	}
	if k != 0 {
		c = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 53096
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125320
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, C+124861, b+32)
	a = m.M
	goto a
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto k
I:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bA = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ao == 0 {
		goto J
	}
	bC = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	f = bC
K:
	if f != 0 {
		goto L
	}
	Q = 0
	as = Q
	at = Q
	au = Q
M:
	R = 0
	w = as
	x = at
	r = R
	s = d
	y = R
	z = 1651
	t = au
	A = R
	goto c
B:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G14
	if bt != bu {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ah <= bv>>1 {
		goto O
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+ai<<2)))
	d = bx
n:
	if d != 0 {
		goto I
	}
	aj = e
	ak = 0
	goto C
N:
	bz = Fn4335(m, e)
	a = m.M
	d = bz
	goto n
O:
	by = Fn4334(m, e)
	a = m.M
	d = by
	goto n
J:
	bD = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	f = bD
	goto K
P:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bL = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[60])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ay == 0 {
		goto Q
	}
	bN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	h = bN
R:
	v = 1652
	if h != 0 {
		goto S
	}
	az = 0
	V = az
	W = v
	X = az
p:
	a0 = 0
	a1 = V
	a2 = W
	a3 = X
T:
	a4 = 0
	w = a0
	x = a1
	r = g
	s = d
	y = a4
	z = a2
	t = a3
	A = a4
	goto c
L:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G14
	if bE != bF {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ap <= bG>>1 {
		goto V
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aq<<2)))
	g = bI
q:
	if g != 0 {
		goto P
	}
	ar = 0
	as = f
	at = ar
	au = ar
	goto M
U:
	bK = Fn4335(m, f)
	a = m.M
	g = bK
	goto q
V:
	bJ = Fn4334(m, f)
	a = m.M
	g = bJ
	goto q
Q:
	bO = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	h = bO
	goto R
S:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		V = h
		W = v
		X = 0
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = m.G13
	if bP != bQ {
		goto X
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		l = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
	l = d
r:
	n = m.Env.PyNumber_Add(m, i, l)
	a = m.M
	if n != 0 {
		goto Y
	}
	aD = 0
	w = i
	x = h
	r = g
	s = d
	y = l
	z = v
	t = aD
	A = aD
	goto c
X:
	aC = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if aC != 0 {
		l = aC
		goto r
	}
	a0 = i
	a1 = h
	a2 = v
	a3 = 0
	goto T
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aI == 0 {
		goto Z
	}
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+12782)
	a = m.M
	if bT == 0 {
		goto aa
	}
	H = 0
i:
	aZ = 0
	w = aZ
	x = h
	r = g
	s = d
	y = aZ
	z = v
	t = H
	A = n
	goto c
u:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G14
	if bY != bZ {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP <= F {
		goto x
	}
	if F <= aP>>1 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b0+F<<2))) = j
d:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		aX = aU
		goto ad
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	aX = aW
ad:
	I = g
	J = d
	K = aX
	L = j
	goto D
Z:
	T = 0
	aK = m.Env.PyObject_Call(m, h, n, T)
	a = m.M
	if aK == T {
		H = T
		goto i
	}
	j = aK
	goto u
aa:
	S = 0
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, h, n, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aJ != 0 {
		j = aJ
		goto u
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU != 0 {
		H = S
		goto i
	}
	bV = m.G1
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+51519)
	a = m.M
	H = S
	goto i
y:
	V = aY
	W = 1653
	X = j
	goto p
ab:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = 0
	G = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483646), U)
	a = m.M
	if G == U {
		aY = U
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
x:
	aR = 0
	b1 = m.Env.PyList_Append(m, c, j)
	a = m.M
	if aR <= b1 {
		goto d
	}
	aY = aR
	goto y
}
func Fn5169(m *base.Module) int32 {
	a := m.M
	var c, e, f, q, r, s, b, g, h, i, j, k, l, n, o, p int32
	var d int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto c
	}
	q = m.G25
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn5044(m, f, r)
	a = m.M
	if s != 0 {
		goto e
	}
	return 0
a:
	return d
d:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = o + 1
	d = p
	goto a
c:
	l = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		d = l
		goto a
	}
	o = n
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	if b == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	j = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 1073741824 {
		o = k
		goto d
	}
	d = j
	goto a
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, O, aY, u, P, D, Q, E, R, aZ, a0, F, S, G, T int32
	var v, a1, a2, a3, a4, a5, U, H, I, V, a6, W, X, J, i, j int32
	var a7, a8, a9, ba, Y, bb, Z, aa, d, bc, ab, bd, be, ac, K, f int32
	var bf, bg, bh, ad, ae, af, w, L, bi, bj, bk, ag, ah, bl, bm, c int32
	var ai, aj, k, ak, bn, al, bo, am, bp, bq, g, an, br, x, bs, bt int32
	var bu, ao, l, ap, aq, bv, bw, p, ar, as, bx, by, y, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, n, o, aE, N, aF, aG, aH, aI int32
	var aJ, aK, aL, e, aM, aN, q, r, aO, aP, h, z, aQ, aR, s, A int32
	var bz, bA, bB, B, aS, aT, C, aU, aV, aW, t int32
	var bC int64
	_, _ = a3, bB
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bC = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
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
	P = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+124861, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aW = m.G1
	Fn5199(m, aW+92888, 23, aW+3164)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, A+124861, b+32)
	a = m.M
	goto c
B:
	s = i + 2
	goto b
C:
	s = i + 3
	goto b
f:
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[64])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ab == 0 {
		goto D
	}
	bd = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, Z, aa)
	a = m.M
	ac = bd
E:
	K = 0
	if K <= ac {
		goto F
	}
	e = 24
a:
	aM = m.G1
	Fn5199(m, aM+92888, e, aM+3164)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		h = K
		goto h
	}
	q = K
	r = aN
m:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		h = q
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		h = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = q
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		t = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		t = h
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = h
	goto e
n:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 56 + l2<<2
	V = U
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a6 == 0 {
		s = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		s = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto J
	}
	s = i + 1
	goto b
y:
	a4 = m.G1
	a5 = Fn5240(m, l3, P, b+64, b+56, l2, u, a4+94045)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aZ = m.G1
	a0 = Fn5240(m, l3, P, b+64, b+56, l2, u, aZ+94045)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	be = m.Env.PyObject_SetAttr(m, d, Z, aa)
	a = m.M
	ac = be
	goto E
F:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		bf = m.G1
		bg = m.G6
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		m.Env.PyErr_SetString(m, bh, bf+51400)
		a = m.M
		e = 25
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = b + 68
	af = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[65])))
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66])))
	if L != bi {
		goto P
	}
	ag = 24
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(w+ag)))
	if ah == 0 {
		goto o
	}
	bl = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, ae, -2147483646, 0)
	a = m.M
	c = bl
R:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	k = 25
	if c == 0 {
		e = k
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
S:
	bn = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[64])))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if am == 0 {
		goto T
	}
	bp = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bp
U:
	an = 0
	if g != 0 {
		goto V
	}
	n = 0
	o = an
q:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto i
	}
	N = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aG = N
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		e = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		e = k
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = k
	goto a
o:
	bm = m.Env.PyObject_VectorcallDict(m, w, ae, int32(-2147483646), int32(0))
	a = m.M
	c = bm
	goto R
P:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bj&8 == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ag = bk
	goto Q
T:
	bq = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bq
	goto U
V:
	br = m.G1
	x = m.Env.PyObject_Repr(m, g)
	a = m.M
	if x == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[67])))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bu = m.G27
	if bt == bu {
		l = x
		goto X
	}
	ao = Fn5241(m, x, bs)
	a = m.M
	if ao == 0 {
		goto r
	}
	l = ao
X:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[68])))
	p = m.Env.PyUnicode_Concat(m, bw, l)
	a = m.M
	if p == 0 {
		n = l
		o = an
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if y == 0 {
		e = k
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		q = aB
		r = d
		goto m
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	q = aD
	r = d
	goto m
r:
	n = 0
	o = g
	goto q
}
func Fn6729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, H, P, bg, bh, bi, p, af, Q, bj, bk, c, v, ag, ah, ai int32
	var bl, R, bm, w, aj, ak, bn, bo, bp, al, k, am, bq, S, br, x int32
	var an, ao, bs, bt, bu, ap, q, aq, bv, T, bw, y, ar, as, bx, by int32
	var bz, at, I, b, au, bA, U, av, bB, V, bC, W, aw, bD, X, bE int32
	var Y, ax, bF, J, ay, bG, Z, az, bH, aa, bI, z, aA, aB, bJ, bK int32
	var bL, aC, e, bM, aD, bN, aE, bO, bP, j, aF, aG, aH, bQ, bR, f int32
	var bS, bT, bU, bV, bW, ab, aI, aJ, aK, aL, aM, bX, ac, bY, A, aN int32
	var aO, bZ, b0, b1, aP, g, b2, aQ, b3, aR, b4, b5, d, aS, aT, aU int32
	var K, aV, b6, b7, L, N, aW, aX, aY, aZ, a0, h, i, a1, a2, a3 int32
	var r, B, C, l, a4, a5, a6, a7, ad, s, t, u, a8, a9, O, D int32
	var ba, ae, E, F, bb, bc, n, o, bd, be, G int32
	bf = m.G0
	H = bf - 16
	m.G0 = H
	P = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[71])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	p = Fn6534(m, bh, H+12, 1, bi, 2)
	a = m.M
	if p != 0 {
		goto D
	}
	af = m.G1
	Fn6546(m, af+24882, 818, af+2985)
	a = m.M
	G = 0
b:
	m.G0 = H + 16
	return G
D:
	Q = 0
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[70])))
	c = Fn6535(m, p, bk)
	a = m.M
	if c != 0 {
		goto E
	}
	a2 = p
	a3 = 818
F:
	r = a2
	B = Q
	C = a3
	l = 0
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if l == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ad = 0
	if B == ad {
		O = C
		D = ad
		goto f
	}
	s = B
	t = C
	u = ad
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		O = t
		D = u
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		O = t
		D = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = t
	D = u
f:
	ba = m.G1
	Fn6546(m, ba+24882, O, ba+2985)
	a = m.M
	ae = 0
	if c == ae {
		n = ae
		o = D
		goto h
	}
	E = ae
	F = D
k:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		n = E
		o = F
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		n = E
		o = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	o = F
h:
	if o == 0 {
		G = n
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		G = n
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		G = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	G = n
	goto b
E:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ai = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[73])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[74])))
	bm = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bl, R, bm)
	a = m.M
	if w == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		k = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
	k = w
m:
	am = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[75])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if x == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		q = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an + 1
	q = x
n:
	aq = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73])))
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[76])))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bv, T, bw)
	a = m.M
	if y == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		I = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	I = y
o:
	b = m.Env.PyList_New(m, int32(7))
	a = m.M
	if b != 0 {
		goto J
	}
	r = k
	B = I
	C = 820
	l = q
	goto d
a:
	a1 = m.G1
	Fn6546(m, a1+24882, h, a1+2985)
	a = m.M
	E = 0
	F = i
	goto k
p:
	h = 821
	i = 0
	goto a
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto K
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ak, bo)
	a = m.M
	if bp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	al = Fn6549(m, R)
	a = m.M
	if al == 0 {
		goto p
	}
	k = al
	goto m
q:
	a2 = k
	a3 = 825
	goto F
H:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto L
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ao, bt)
	a = m.M
	if bu == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ap = Fn6549(m, S)
	a = m.M
	if ap == 0 {
		goto q
	}
	q = ap
	goto n
I:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto r
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, as, by)
	a = m.M
	if bz != 0 {
		goto M
	}
	r = k
	B = Q
	C = 827
	l = q
	goto d
r:
	at = Fn6549(m, T)
	a = m.M
	if at != 0 {
		I = at
		goto o
	}
	r = k
	B = Q
	C = 827
	l = q
	goto d
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
J:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	bA = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[77])))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		V = au
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = bB
N:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	bC = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[78])))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		X = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = bD
O:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	bE = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[79])))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		J = X
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = bF
P:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Y
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		Z = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = c
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[73])))
	aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[80])))
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bH, aa, bI)
	a = m.M
	if z == 0 {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		e = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
	e = z
s:
	bM = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[81])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aE == 0 {
		goto S
	}
	bO = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	j = bO
T:
	if j != 0 {
		goto U
	}
	L = e
	N = 830
V:
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		h = N
		i = b
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aX
	if aX != 0 {
		h = N
		i = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = N
	i = b
	goto a
R:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto t
	}
	bJ = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aB, bK)
	a = m.M
	if bL != 0 {
		goto W
	}
	h = 830
	i = b
	goto a
t:
	aC = Fn6549(m, aa)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	h = 830
	i = b
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
S:
	bP = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	j = bP
	goto T
c:
	a0 = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if a0 != 0 {
		E = a0
		F = b
		goto k
	}
	h = 833
	i = b
	goto a
u:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
U:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aH = 830
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[82])))
	f = m.Env.PyObject_RichCompare(m, j, bR, int32(5))
	a = m.M
	if f == 0 {
		s = j
		t = aH
		u = b
		goto g
	}
	bS = m.G18
	if f == bS {
		goto w
	}
	bT = m.G17
	if f == bT {
		goto w
	}
	bU = m.G5
	if f != bU {
		goto X
	}
w:
	bV = m.G18
	ab = base.B2i32(f == bV)
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if ab < 0 {
		s = j
		t = aH
		u = b
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if ab == 0 {
		goto c
	}
	aM = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[73])))
	ac = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[83])))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ac, bY)
	a = m.M
	if A == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		g = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	g = A
z:
	b2 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[76])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aR == 0 {
		goto aa
	}
	b4 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	d = b4
ab:
	if d != 0 {
		goto ac
	}
	s = g
	t = 831
	u = b
	goto g
X:
	bW = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	ab = bW
	goto Y
Z:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto A
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aO, b0)
	a = m.M
	if b1 != 0 {
		goto ad
	}
	h = 831
	i = b
	goto a
A:
	aP = Fn6549(m, ac)
	a = m.M
	if aP != 0 {
		g = aP
		goto z
	}
	h = 831
	i = b
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aa:
	b5 = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	d = b5
	goto ab
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU <= K {
		goto C
	}
	if K <= aU>>1 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+K<<2))) = d
	goto u
C:
	b7 = m.Env.PyList_Append(m, b, d)
	a = m.M
	if b7 != -1 {
		goto u
	}
	L = d
	N = 831
	goto V
}
func Fn7810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bc, b, bd, S, T, ae, be, bf, l, B, bg, bh, bi, C, af int32
	var u, ag, d, ah, D, bj, bk, bl, ai, aj, bm, ak, bn, al, bo, bp int32
	var f, am, bq, br, an, ao, ap, aq, ar, E, bs, as, bt, F, U, G int32
	var H, at, I, e, v, h, g, bu, bv, au, bw, V, av, W, aw, X int32
	var ax, Y, ay, az, bx, by, bz, aA, aB, aC, aD, t, c, aE, aF, aG int32
	var bA, Z, bB, w, aH, aI, bC, bD, bE, aJ, n, aK, aL, aM, aN, aO int32
	var bF, bG, j, aP, aQ, aR, J, aS, bH, bI, i, aT, bJ, aU, K, aV int32
	var bK, bL, aW, aX, aY, aZ, a0, aa, ab, L, x, N, O, a1, a2, o int32
	var p, q, a3, a4, y, z, a5, bM, ac, P, Q, a6, r, s, a7, a8 int32
	var k, R, a9, ba, bb, A int32
	var bN int64
	_, _ = bi, bl
	ad = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bd = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == ad {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 24172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125320
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+124861, b)
	a = m.M
a:
	bb = m.G1
	Fn7750(m, bb+24096, 72, bb+2309)
	a = m.M
	A = 0
d:
	m.G0 = b + 64
	return A
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		A = k
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		A = k
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = k
	goto d
E:
	bm = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85])))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if al == 0 {
		goto F
	}
	bo = m.T0[al].(func(*base.Module, int32, int32) int32)(m, u, ak)
	a = m.M
	f = bo
G:
	if f != 0 {
		goto H
	}
	y = 79
	z = 0
e:
	a5 = m.G1
	Fn7750(m, a5+24096, y, a5+2309)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = bM
	P = z
	Q = 0
I:
	if 1073741823 < ac {
		r = P
		s = Q
		goto h
	}
	a6 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		r = P
		s = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = P
	s = Q
h:
	if r == 0 {
		k = s
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		k = s
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto b
J:
	if l == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	ag = 0
	d = m.Env.PyList_New(m, ag)
	a = m.M
	if d != 0 {
		goto E
	}
	ah = m.G1
	Fn7750(m, ah+24096, 78, ah+2309)
	a = m.M
	k = ag
	goto b
l:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	u = C
	goto i
m:
	be = m.G1
	bf = Fn7790(m, l3, l1+l2<<2, b+56, b+52, l2, S, be+24172)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < 0 {
		goto J
	}
	if l2 != 0 {
		u = l
		goto i
	}
	if l != 0 {
		u = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 24172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125320
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, B+124861, b+32)
	a = m.M
	goto a
C:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto m
F:
	bp = m.Env.PyObject_GetAttr(m, u, ak)
	a = m.M
	f = bp
	goto G
H:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = m.G14
	if am == bq {
		goto M
	}
	br = m.G13
	if am != br {
		goto N
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an <= 1073741823 {
		goto O
	}
	I = 0
	e = f
	v = 0
j:
	h = I
	g = 0
c:
	if v != 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G14
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu != bv {
		goto Q
	}
	if au <= h {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bw+h<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if av < 1073741824 {
		X = V
		ax = av
		goto n
	}
	Y = V
o:
	t = h + 1
	c = Y
R:
	if g == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aG = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[87])))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Z, bB)
	a = m.M
	if w == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		n = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
	n = w
p:
	aK = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if aK != -1 {
		goto T
	}
	aa = 80
	ab = n
q:
	L = aa
	x = ab
	N = c
	O = e
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if O == 0 {
		y = L
		z = N
		goto e
	}
	o = L
	p = N
	q = O
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		y = o
		z = p
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		y = o
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = o
	z = p
	goto e
t:
	o = 80
	p = c
	q = e
	goto g
u:
	if 1073741823 < U {
		I = F
		e = G
		v = H
		goto j
	}
	at = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		I = F
		e = G
		v = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = F
	e = G
	v = H
	goto j
N:
	aq = 0
	ar = 79
	E = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if E != 0 {
		goto U
	}
	L = ar
	x = f
	N = aq
	O = 0
	goto r
O:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	ap = 0
	F = ap
	U = ao
	G = f
	H = ap
	goto u
U:
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	if as == 0 {
		L = ar
		x = f
		N = aq
		O = E
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	F = -1
	U = bt
	G = E
	H = as
	goto u
f:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC <= 1073741823 {
		goto V
	}
	r = g
	s = d
	goto h
P:
	ay = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ay != 0 {
		t = h
		c = ay
		goto R
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto f
	}
	bx = m.G25
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn7797(m, az, by)
	a = m.M
	if bz != 0 {
		goto W
	}
	o = 79
	p = g
	q = e
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
	Y = X
	goto o
Q:
	if au <= h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		Y = W
		goto o
	}
	X = W
	ax = aw
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
V:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	ac = aD
	P = g
	Q = d
	goto I
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto X
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aI, bD)
	a = m.M
	if bE == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aJ = Fn7756(m, Z)
	a = m.M
	if aJ == 0 {
		goto t
	}
	n = aJ
	goto p
T:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if aK == 0 {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
Z:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if j != 0 {
		goto aa
	}
	o = 81
	p = c
	q = e
	goto g
y:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	h = t
	g = c
	goto c
z:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		h = t
		g = c
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		h = t
		g = c
		goto c
	}
	a0 = j
	goto y
Y:
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto ab
	}
	o = 83
	p = c
	q = e
	goto g
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR <= J {
		goto A
	}
	if J <= aR>>1 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bH+J<<2))) = j
	goto z
A:
	bI = m.Env.PyList_Append(m, d, j)
	a = m.M
	if bI != -1 {
		goto z
	}
	aa = 81
	ab = j
	goto q
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU <= K {
		goto B
	}
	if K <= aU>>1 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+K<<2))) = i
af:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		h = t
		g = c
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		h = t
		g = c
		goto c
	}
	a0 = i
	goto y
B:
	bL = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bL != -1 {
		goto af
	}
	aa = 83
	ab = i
	goto q
}
func Fn8393(m *base.Module, l0 int32) {
	a := m.M
	var a7, a8, a9, ba, bb, bc, bd, b, N, O, c, P, Q, d, R, S int32
	var e, T, U, f, V, W, g, X, Y, h, Z, aa, i, ab, ac, j int32
	var ad, ae, k, af, ag, l, ah, ai, n, aj, ak, o, al, am, p, an int32
	var ao, q, ap, aq, r, ar, as, s, at, au, t, av, aw, u, ax, ay int32
	var v, az, aA, w, aB, aC, x, aD, aE, y, aF, aG, z, aH, aI, A int32
	var aJ, aK, B, aL, aM, C, aN, aO, D, aP, aQ, E, aR, aS, F, aT int32
	var aU, G, aV, aW, H, aX, aY, I, aZ, a0, J, a1, a2, K, a3, a4 int32
	var L, a5, a6, be, bf int32
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+196))
	if a8 == 0 {
		goto a
	}
	a9 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a9 != 0 {
		goto a
	}
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if bc != ba+4498 {
		goto a
	}
	bd = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bd != 0 {
		goto L
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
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
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+160))
	m.T0[bf].(func(*base.Module, int32))(m, l0)
	a = m.M
L:
	return
}
func Fn8685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, Q, a1, w, R, F, S, G, T, a2, a3, H, U, I, V int32
	var x, a4, a5, a6, a7, a8, W, J, K, X, a9, Y, Z, L, o, p int32
	var ba, bb, bc, bd, aa, q, c, ab, be, ac, bf, ad, bg, bh, d, N int32
	var bi, ae, bj, af, bk, bl, e, ag, bm, ah, bn, ai, bo, bp, f, aj int32
	var ak, bq, br, y, j, al, am, an, ao, bs, ap, O, bt, aq, k, r int32
	var ar, s, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, l, g, h, i, aH, aI, aJ, aK, aL, aM, aN, aO, t, aP, P int32
	var aQ, z, A, aR, aS, n, B, aT, aU, u, C, bu, bv, bw, D, aV int32
	var aW, E, aX, aY, aZ, v int32
	var bx int64
	_, _ = a6, bw
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 36308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+124861, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aZ = m.G1
	Fn8573(m, aZ+36261, 149, aZ+1635)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 36308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+124861, b+32)
	a = m.M
	goto b
A:
	u = o + 2
	goto a
B:
	u = o + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[91])))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ad == 0 {
		goto D
	}
	bg = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, q, ac)
	a = m.M
	d = bg
E:
	N = 0
	if d != 0 {
		goto F
	}
	l = c
	g = 0
	h = N
	i = 152
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		t = i
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		t = i
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		t = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = i
g:
	aP = m.G1
	Fn8573(m, aP+36261, t, aP+1635)
	a = m.M
	P = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == P {
		n = P
		goto k
	}
	z = aQ
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = A
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		v = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		v = n
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		v = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto d
p:
	W = (2 - l2) & 3
	if W == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	X = W
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		u = J
		goto a
	}
	Y = J + 1
	Z = X + -1
	if Z != 0 {
		J = Y
		K = K + 4
		X = Z
		goto I
	}
	L = Y
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = L
	p = b + 56 + L<<2
J:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba == 0 {
		u = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bb != 0 {
		goto K
	}
	u = o + 1
	goto a
x:
	a7 = m.G1
	a8 = Fn8678(m, l3, R, b+64, b+56, l2, w, a7+36308)
	a = m.M
	if a8 < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a2 = m.G1
	a3 = Fn8678(m, l3, R, b+64, b+56, l2, w, a2+36308)
	a = m.M
	if a3 < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto n
K:
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bc == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bd == 0 {
		goto B
	}
	aa = o + 4
	if aa != 2 {
		o = aa
		p = p + 16
		goto J
	}
	goto e
D:
	bh = m.Env.PyObject_GetAttr(m, q, ac)
	a = m.M
	d = bh
	goto E
F:
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[92])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if af == 0 {
		goto P
	}
	bk = m.T0[af].(func(*base.Module, int32, int32) int32)(m, q, ae)
	a = m.M
	e = bk
Q:
	ag = 153
	if e != 0 {
		goto R
	}
	l = c
	g = 0
	h = N
	i = ag
	goto f
P:
	bl = m.Env.PyObject_GetAttr(m, q, ae)
	a = m.M
	e = bl
	goto Q
R:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[93])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto S
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	f = bo
T:
	if f != 0 {
		goto U
	}
	l = c
	g = 0
	h = e
	i = ag
	goto f
S:
	bp = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	f = bp
	goto T
U:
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
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G12
	if bq != br {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
X:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94])))
	if ap == 0 {
		goto Y
	}
	k = ap
	r = y
	ar = b + 64
	s = j
	as = 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
aa:
	au = m.Env.PyObject_Vectorcall(m, r, ar, as, k)
	a = m.M
	if s == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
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
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if au != 0 {
		z = c
		A = au
		goto G
	}
	t = 151
	goto g
ab:
	l = c
	g = f
	h = 0
	i = 151
	goto f
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	l = y
	g = f
	h = N
	i = 151
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bt = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[94])))
	if aq == O {
		goto ab
	}
	k = aq
	r = c
	ar = b + 68
	s = O
	as = -2147483648
	goto Z
}
func Fn8689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, Q, a1, w, R, F, S, G, T, a2, a3, H, U, I, V int32
	var x, a4, a5, a6, a7, a8, W, J, K, X, a9, Y, Z, L, o, p int32
	var ba, bb, bc, bd, aa, q, c, ab, be, ac, bf, ad, bg, bh, d, N int32
	var bi, ae, bj, af, bk, bl, e, ag, bm, ah, bn, ai, bo, bp, f, aj int32
	var ak, bq, br, y, j, al, am, an, ao, bs, ap, O, bt, aq, k, r int32
	var ar, s, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, l, g, h, i, aH, aI, aJ, aK, aL, aM, aN, aO, t, aP, P int32
	var aQ, z, A, aR, aS, n, B, aT, aU, u, C, bu, bv, bw, D, aV int32
	var aW, E, aX, aY, aZ, v int32
	var bx int64
	_, _ = a6, bw
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 36308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+124861, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aZ = m.G1
	Fn8573(m, aZ+36199, 249, aZ+1635)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 36308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+124861, b+32)
	a = m.M
	goto b
A:
	u = o + 2
	goto a
B:
	u = o + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[91])))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ad == 0 {
		goto D
	}
	bg = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, q, ac)
	a = m.M
	d = bg
E:
	N = 0
	if d != 0 {
		goto F
	}
	l = c
	g = 0
	h = N
	i = 252
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		t = i
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		t = i
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		t = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = i
g:
	aP = m.G1
	Fn8573(m, aP+36199, t, aP+1635)
	a = m.M
	P = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == P {
		n = P
		goto k
	}
	z = aQ
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = A
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		v = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		v = n
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		v = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto d
p:
	W = (2 - l2) & 3
	if W == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	X = W
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		u = J
		goto a
	}
	Y = J + 1
	Z = X + -1
	if Z != 0 {
		J = Y
		K = K + 4
		X = Z
		goto I
	}
	L = Y
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = L
	p = b + 56 + L<<2
J:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba == 0 {
		u = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bb != 0 {
		goto K
	}
	u = o + 1
	goto a
x:
	a7 = m.G1
	a8 = Fn8678(m, l3, R, b+64, b+56, l2, w, a7+36308)
	a = m.M
	if a8 < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a2 = m.G1
	a3 = Fn8678(m, l3, R, b+64, b+56, l2, w, a2+36308)
	a = m.M
	if a3 < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto n
K:
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bc == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bd == 0 {
		goto B
	}
	aa = o + 4
	if aa != 2 {
		o = aa
		p = p + 16
		goto J
	}
	goto e
D:
	bh = m.Env.PyObject_GetAttr(m, q, ac)
	a = m.M
	d = bh
	goto E
F:
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[92])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if af == 0 {
		goto P
	}
	bk = m.T0[af].(func(*base.Module, int32, int32) int32)(m, q, ae)
	a = m.M
	e = bk
Q:
	ag = 253
	if e != 0 {
		goto R
	}
	l = c
	g = 0
	h = N
	i = ag
	goto f
P:
	bl = m.Env.PyObject_GetAttr(m, q, ae)
	a = m.M
	e = bl
	goto Q
R:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[93])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto S
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	f = bo
T:
	if f != 0 {
		goto U
	}
	l = c
	g = 0
	h = e
	i = ag
	goto f
S:
	bp = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	f = bp
	goto T
U:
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
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G12
	if bq != br {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
X:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94])))
	if ap == 0 {
		goto Y
	}
	k = ap
	r = y
	ar = b + 64
	s = j
	as = 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
aa:
	au = m.Env.PyObject_Vectorcall(m, r, ar, as, k)
	a = m.M
	if s == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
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
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if au != 0 {
		z = c
		A = au
		goto G
	}
	t = 251
	goto g
ab:
	l = c
	g = f
	h = 0
	i = 251
	goto f
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	l = y
	g = f
	h = N
	i = 251
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bt = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[94])))
	if aq == O {
		goto ab
	}
	k = aq
	r = c
	ar = b + 68
	s = O
	as = -2147483648
	goto Z
}
func Fn8691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, Q, a1, w, R, F, S, G, T, a2, a3, H, U, I, V int32
	var x, a4, a5, a6, a7, a8, W, J, K, X, a9, Y, Z, L, o, p int32
	var ba, bb, bc, bd, aa, q, c, ab, be, ac, bf, ad, bg, bh, d, N int32
	var bi, ae, bj, af, bk, bl, e, ag, bm, ah, bn, ai, bo, bp, f, aj int32
	var ak, bq, br, y, j, al, am, an, ao, bs, ap, O, bt, aq, k, r int32
	var ar, s, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, l, g, h, i, aH, aI, aJ, aK, aL, aM, aN, aO, t, aP, P int32
	var aQ, z, A, aR, aS, n, B, aT, aU, u, C, bu, bv, bw, D, aV int32
	var aW, E, aX, aY, aZ, v int32
	var bx int64
	_, _ = a6, bw
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 36308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+124861, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aZ = m.G1
	Fn8573(m, aZ+36138, 324, aZ+1635)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 36308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+124861, b+32)
	a = m.M
	goto b
A:
	u = o + 2
	goto a
B:
	u = o + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[91])))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ad == 0 {
		goto D
	}
	bg = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, q, ac)
	a = m.M
	d = bg
E:
	N = 0
	if d != 0 {
		goto F
	}
	l = c
	g = 0
	h = N
	i = 327
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		t = i
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		t = i
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		t = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = i
g:
	aP = m.G1
	Fn8573(m, aP+36138, t, aP+1635)
	a = m.M
	P = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == P {
		n = P
		goto k
	}
	z = aQ
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = A
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		v = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		v = n
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		v = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto d
p:
	W = (2 - l2) & 3
	if W == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	X = W
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		u = J
		goto a
	}
	Y = J + 1
	Z = X + -1
	if Z != 0 {
		J = Y
		K = K + 4
		X = Z
		goto I
	}
	L = Y
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = L
	p = b + 56 + L<<2
J:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba == 0 {
		u = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bb != 0 {
		goto K
	}
	u = o + 1
	goto a
x:
	a7 = m.G1
	a8 = Fn8678(m, l3, R, b+64, b+56, l2, w, a7+36308)
	a = m.M
	if a8 < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a2 = m.G1
	a3 = Fn8678(m, l3, R, b+64, b+56, l2, w, a2+36308)
	a = m.M
	if a3 < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto n
K:
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bc == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bd == 0 {
		goto B
	}
	aa = o + 4
	if aa != 2 {
		o = aa
		p = p + 16
		goto J
	}
	goto e
D:
	bh = m.Env.PyObject_GetAttr(m, q, ac)
	a = m.M
	d = bh
	goto E
F:
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[92])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if af == 0 {
		goto P
	}
	bk = m.T0[af].(func(*base.Module, int32, int32) int32)(m, q, ae)
	a = m.M
	e = bk
Q:
	ag = 328
	if e != 0 {
		goto R
	}
	l = c
	g = 0
	h = N
	i = ag
	goto f
P:
	bl = m.Env.PyObject_GetAttr(m, q, ae)
	a = m.M
	e = bl
	goto Q
R:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[93])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto S
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	f = bo
T:
	if f != 0 {
		goto U
	}
	l = c
	g = 0
	h = e
	i = ag
	goto f
S:
	bp = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	f = bp
	goto T
U:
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
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G12
	if bq != br {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
X:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94])))
	if ap == 0 {
		goto Y
	}
	k = ap
	r = y
	ar = b + 64
	s = j
	as = 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
aa:
	au = m.Env.PyObject_Vectorcall(m, r, ar, as, k)
	a = m.M
	if s == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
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
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if au != 0 {
		z = c
		A = au
		goto G
	}
	t = 326
	goto g
ab:
	l = c
	g = f
	h = 0
	i = 326
	goto f
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	l = y
	g = f
	h = N
	i = 326
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bt = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[94])))
	if aq == O {
		goto ab
	}
	k = aq
	r = c
	ar = b + 68
	s = O
	as = -2147483648
	goto Z
}
func Fn9031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, K, aO, s, L, B, N, C, O, aP, aQ, D, P, E, Q int32
	var t, aR, aS, aT, aU, aV, R, F, G, S, aW, T, U, H, h, i int32
	var aX, aY, aZ, a0, V, a1, W, c, f, a2, X, a3, a4, d, Y, a5 int32
	var Z, a6, aa, a7, a8, ab, a9, ba, bb, bc, ac, e, ad, ae, bd, be int32
	var bf, bg, af, ag, u, ah, bh, bi, ai, bj, bk, bl, j, p, v, I int32
	var aj, ak, al, am, bm, bn, an, ao, ap, aq, ar, as, bo, bp, at, bq int32
	var br, bs, k, bt, bu, au, av, aw, ax, ay, J, az, aA, l, aB, n int32
	var o, aC, aD, g, w, aE, aF, x, aG, aH, q, y, bv, bw, bx, z int32
	var aI, aJ, A, aK, aL, aM, r int32
	var by int64
	_, _ = aT, bx
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	by = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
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
	L = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 76189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aM = m.G1
	Fn8765(m, aM+76149, 1570, aM+3787)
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
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 76189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, y+124861, b+32)
	a = m.M
	goto c
A:
	q = h + 2
	goto b
B:
	q = h + 3
	goto b
f:
	a1 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[97])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if X == 0 {
		goto C
	}
	a3 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	d = a3
D:
	if d != 0 {
		goto E
	}
	Y = m.G1
	Fn8765(m, Y+76149, 1581, Y+3787)
	a = m.M
	g = 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = g
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		r = g
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto e
m:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto F
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
G:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if aW == 0 {
		q = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto G
	}
	H = T
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 72 + H<<2
H:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		q = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto I
	}
	q = h + 1
	goto b
x:
	aU = m.G1
	aV = Fn8903(m, l3, L, b+56, b+72, l2, s, aU+76189)
	a = m.M
	if aV < 0 {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aP = m.G1
	aQ = Fn8903(m, l3, L, b+56, b+72, l2, s, aP+76189)
	a = m.M
	if aQ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto B
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto H
	}
	goto f
C:
	a4 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	d = a4
	goto D
E:
	a5 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[98])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	if aa == 0 {
		goto N
	}
	a7 = m.G1
	a8 = m.Env.Py_EnterRecursiveCall(m, a7+12782)
	a = m.M
	if a8 != 0 {
		goto n
	}
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, d, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ab != 0 {
		e = ab
		goto o
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 != 0 {
		goto n
	}
	ba = m.G1
	bb = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+51519)
	a = m.M
n:
	p = d
	v = 0
	I = 1581
p:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	al = m.G1
	Fn8765(m, al+76149, I, al+3787)
	a = m.M
	am = 0
	if v != 0 {
		n = am
		o = v
		goto h
	}
	g = am
	goto g
h:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		g = n
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		g = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto g
a:
	aB = m.G1
	Fn8765(m, aB+76149, l, aB+3787)
	a = m.M
	n = 0
	o = e
	goto h
O:
	if 1073741823 < u {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
P:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G16
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[99])))
	if as == bo {
		goto Q
	}
	bq = m.G35
	if as != bq {
		goto R
	}
Q:
	br = Fn8924(m, f, at)
	a = m.M
	k = br
S:
	if k == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	au = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if au != 0 {
		n = au
		o = e
		goto h
	}
	l = 1587
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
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
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if an != 0 {
		n = an
		o = e
		goto h
	}
	l = 1585
	goto a
o:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bd = m.G18
	if e == bd {
		goto w
	}
	be = m.G17
	if e == be {
		goto w
	}
	bf = m.G5
	if e != bf {
		goto V
	}
w:
	bg = m.G18
	ag = base.B2i32(e == bg)
W:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag == 0 {
		goto O
	}
	if 1073741823 < u {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
X:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G16
	bi = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[101])))
	if ah == bh {
		goto Y
	}
	bj = m.G35
	if ah != bj {
		goto Z
	}
Y:
	bk = Fn8924(m, f, ai)
	a = m.M
	j = bk
aa:
	if j != 0 {
		goto U
	}
	p = c
	v = e
	I = 1585
	goto p
N:
	ac = m.Env.PyObject_Call(m, d, Z, int32(0))
	a = m.M
	if ac != 0 {
		e = ac
		goto o
	}
	p = d
	v = 0
	I = 1581
	goto p
V:
	af = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= af {
		ag = af
		goto W
	}
	l = 1584
	goto a
Z:
	bl = m.Env.PyObject_GetItem(m, f, ai)
	a = m.M
	j = bl
	goto aa
R:
	bs = m.Env.PyObject_GetItem(m, f, at)
	a = m.M
	k = bs
	goto S
T:
	J = 1587
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		l = J
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		l = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = J
	goto a
}
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bc, b, bd, K, L, ab, be, bf, n, A, bg, bh, bi, B, ac int32
	var i, c, ad, bj, bk, ae, C, bl, bm, bn, af, ag, ah, ai, D, bo int32
	var aj, N, d, E, e, g, bp, bq, ak, br, O, al, P, am, an, Q int32
	var R, ao, ap, bs, bt, bu, aq, ar, as, at, bv, q, bw, S, bx, au int32
	var by, T, bz, bA, bB, bC, bD, bE, bF, U, bG, t, av, aw, bH, bI int32
	var ax, bJ, ay, V, bK, u, az, aA, bL, bM, aB, bN, aC, f, aD, W int32
	var aE, aF, F, aG, aH, j, G, aI, aJ, aK, bO, X, bP, v, aL, aM int32
	var bQ, bR, bS, aN, h, bT, bU, Y, Z, aO, aP, aQ, aR, aS, w, r int32
	var aT, s, aU, aV, aW, aX, bV, aY, aZ, x, y, a0, a1, k, l, a2 int32
	var a3, H, I, a4, a5, o, a6, a7, a8, p, J, a9, ba, bb, z int32
	var bW int64
	_, _ = bi, bn
	aa = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bd = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == aa {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 27294
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 125320
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+124861, b)
	a = m.M
b:
	bb = m.G1
	Fn8765(m, bb+27273, 2976, bb+3787)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		z = p
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		z = p
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = p
	goto e
d:
	a8 = m.G1
	Fn8765(m, a8+27273, 2977, a8+3787)
	a = m.M
	p = 0
	goto f
g:
	if o == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		o = H
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		o = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	o = H
	goto g
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if l == 0 {
		o = k
		goto g
	}
	H = k
	I = l
	goto r
i:
	e = 0
	g = N
j:
	if E != 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != bq {
		goto E
	}
	if ak <= g {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(br+g<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if al < 1073741824 {
		an = al
		Q = O
		goto t
	}
	R = O
u:
	j = R
	G = g + 1
F:
	if e == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aK = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[103])))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[104])))
	bP = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bO, X, bP)
	a = m.M
	if v == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		h = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	h = v
v:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bU = m.G12
	if bT == bU {
		goto H
	}
	aS = -2147483647
	w = h
	r = 0
	aT = b + 60
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = Fn8758(m, w, aT, aS)
	a = m.M
	if r == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if s == 0 {
		goto m
	}
	bV = m.Env.PyDict_SetItem(m, c, s, j)
	a = m.M
	if bV == 0 {
		goto J
	}
	x = s
	y = j
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		k = x
		l = d
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		k = x
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = x
	l = d
	goto a
K:
	ai = 0
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D != 0 {
		goto L
	}
	k = ai
	l = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	ah = 0
	N = ah
	d = i
	E = ah
	goto i
N:
	if n == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G14
	if ad == bj {
		goto O
	}
	bk = m.G13
	if ad != bk {
		goto K
	}
O:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= 1073741823 {
		goto M
	}
	N = 0
	d = i
	E = 0
	goto i
p:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	i = B
	goto n
q:
	be = m.G1
	bf = Fn8903(m, l3, l1+l2<<2, b+56, b+52, l2, K, be+27294)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < 0 {
		goto N
	}
	if l2 != 0 {
		i = n
		goto n
	}
	if n != 0 {
		i = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 27294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 125320
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+124861, b+32)
	a = m.M
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto q
L:
	bo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if aj == 0 {
		k = ai
		l = D
		goto a
	}
	N = -1
	d = D
	E = aj
	goto i
R:
	x = 0
	y = j
	goto x
S:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	F = m.Env.PySequence_List(m, f)
	a = m.M
	if F != 0 {
		goto T
	}
	H = 0
	I = f
	goto r
U:
	W = 0
	if e == W {
		k = W
		l = d
		goto a
	}
	x = W
	y = e
	goto x
h:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[105])))
	if q == 0 {
		goto V
	}
	bw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[106])))
	if S == 4 {
		goto W
	}
	switch S + -128 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	switch S + -1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
Y:
	U = m.G1
	bG = m.G0
	t = bG - 16
	m.G0 = t
	av = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	if av != 0 {
		ax = av
		goto ac
	}
	aw = 0
	bH = Fn9027(m, U+1033288)
	a = m.M
	if bH < aw {
		ay = aw
		goto ad
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	ax = bI
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	bJ = Fn8758(m, ax, t+12, -2147483647)
	a = m.M
	ay = bJ
ad:
	m.G0 = t + 16
	f = ay
c:
	if f != 0 {
		goto S
	}
	aD = 0
	k = aD
	l = aD
	goto a
D:
	ao = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ao != 0 {
		j = ao
		G = g
		goto F
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto h
	}
	bs = m.G25
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn8789(m, ap, bt)
	a = m.M
	if bu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
	R = Q
	goto u
E:
	if ak <= g {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		R = P
		goto u
	}
	an = am
	Q = P
	goto t
V:
	V = m.G1
	bK = m.G0
	u = bK - 16
	m.G0 = u
	az = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	if az != 0 {
		aB = az
		goto ae
	}
	aA = 0
	bL = Fn9027(m, V+1033288)
	a = m.M
	if bL < aA {
		aC = aA
		goto af
	}
	bM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	aB = bM
ae:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	bN = Fn8758(m, aB, u+12, -2147483647)
	a = m.M
	aC = bN
af:
	m.G0 = u + 16
	f = aC
	goto c
aa:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[108])))
	bF = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	f = bF
	goto c
ab:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[108])))
	bC = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, 0)
	a = m.M
	f = bC
	goto c
Z:
	T = 0
	bz = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, T, T, T)
	a = m.M
	f = bz
	goto c
X:
	au = 0
	by = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, au, au)
	a = m.M
	f = by
	goto c
W:
	bx = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	f = bx
	goto c
T:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		p = F
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		p = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = F
	goto f
m:
	goto R
G:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ag
	}
	bQ = m.G22
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aM, bR)
	a = m.M
	if bS == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aN = Fn8768(m, X)
	a = m.M
	if aN == 0 {
		goto m
	}
	h = aN
	goto v
H:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aS = 2
	w = Y
	r = Z
	aT = b + 56
	goto I
J:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		e = j
		g = G
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		e = j
		g = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = j
	g = G
	goto j
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a2, b, a3, F, G, T, a4, a5, j, t, a6, a7, a8, u, U int32
	var v, a9, h, ba, H, k, bb, V, I, w, bc, bd, be, W, X, Y int32
	var J, Z, bf, x, c, d, aa, bg, K, bh, o, ab, ac, bi, bj, bk int32
	var ad, e, bl, ae, bm, af, bn, bo, g, y, ag, bp, bq, L, N, ah int32
	var ai, aj, ak, al, p, n, am, br, bs, q, an, ao, ap, aq, ar, z int32
	var as, at, au, av, aw, ax, ay, r, bt, l, i, bu, az, bv, bw, bx int32
	var by, bz, O, aA, aB, P, bA, aC, Q, aD, bB, bC, R, bD, A, aE int32
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D int32
	var aS, aT, aU, aV, aW, aX, aY, f, E, aZ, a0, a1, s int32
	var bE int64
	_, _ = a8, be
	S = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	a3 = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == S {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 56216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125320
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124861, b)
	a = m.M
b:
	a1 = m.G1
	Fn8765(m, a1+56195, 3239, a1+3787)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		s = f
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		s = f
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		s = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = f
	goto e
f:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = x
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = m.G1
	Fn8765(m, aY+56195, 3244, aY+3787)
	a = m.M
	f = 0
	goto a
d:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		f = aO
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	f = aQ
	goto a
t:
	aa = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[110])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if o == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		e = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	e = o
u:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[111])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto D
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bn
E:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto F
	}
	if 1073741823 < y {
		goto v
	}
	ag = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = m.G12
	if bp == bq {
		goto G
	}
	al = -2147483646
	p = g
	n = 0
	am = b + 68
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	q = Fn8758(m, p, am, al)
	a = m.M
	if n == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+92))
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	if z == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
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
	if d == 0 {
		f = q
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		f = q
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto a
I:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
J:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
K:
	bf = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	x = k
	c = J
	d = bf
	goto t
L:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
n:
	a9 = m.G5
	if v == a9 {
		goto d
	}
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)+92))
	H = ba
M:
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == 0 {
		goto N
	}
	bb = m.G5
	if k != bb {
		goto I
	}
N:
	V = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if V != 0 {
		H = V
		goto M
	}
	I = 0
	x = I
	c = I
	d = I
	goto t
r:
	if l2 != 1 {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto n
s:
	a4 = m.G1
	a5 = Fn8903(m, l3, l1+l2<<2, b+64, b+60, l2, F, a4+56216)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 < 0 {
		goto L
	}
	if l2 != 0 {
		v = j
		goto n
	}
	if j != 0 {
		v = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 56216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+124861, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto s
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bt = m.G4
	if r == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	if l != i {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	B = r
R:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	if C == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bi = m.G22
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ac, bj)
	a = m.M
	if bk == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn8768(m, K)
	a = m.M
	if ad == 0 {
		goto c
	}
	e = ad
	goto u
D:
	bo = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bo
	goto E
F:
	if 1073741823 < y {
		goto c
	}
	ay = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
G:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto x
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	al = 3
	p = L
	n = N
	am = b + 64
	goto H
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if az&67108864 == 0 {
		goto V
	}
	bv = Fn8942(m, l, i)
	a = m.M
	R = bv
y:
	if R == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+88))
	A = bD
z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aE
	if A == aE {
		goto o
	}
	B = A
	goto R
V:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if -1 < bx {
		goto g
	}
	if -1 < az {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if by&1073741824 == 0 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bz&64 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if O == 0 {
		goto W
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aA < 1 {
		goto f
	}
	aB = aA
	P = O + 16
X:
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if bA == i {
		A = r
		goto z
	}
	aC = aB + -1
	if aC == 0 {
		goto f
	}
	aB = aC
	P = P + 4
	goto X
g:
	bC = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	R = bC
	goto y
W:
	Q = l
Y:
	if Q == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	if aD != i {
		Q = aD
		goto Y
	}
	A = r
	goto z
Z:
	bB = m.G24
	R = base.B2i32(i == bB)
	goto y
}
func Fn9228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, N, aU, r, O, A, P, B, Q, aV, aW, C, R, D, S int32
	var s, aX, aY, aZ, a0, a1, T, E, F, U, a2, V, W, G, g, h int32
	var a3, a4, a5, a6, X, Y, a7, i, a8, H, a9, n, Z, aa, ba, bb int32
	var bc, ab, c, bd, ac, be, ad, bf, bg, j, bh, bi, I, J, ae, af int32
	var ag, ah, ai, k, o, aj, d, ak, al, am, an, ao, ap, aq, bj, bk int32
	var e, ar, K, as, at, au, bl, av, bm, aw, bn, bo, f, t, ax, bp int32
	var ay, bq, az, br, bs, aA, u, aB, aC, aD, aE, aF, aG, aH, aI, L int32
	var aJ, l, v, aK, aL, w, aM, aN, p, x, bt, bu, bv, y, aO, aP int32
	var z, aQ, aR, aS, q int32
	var bw int64
	_, _ = aZ, bv
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+124861, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aS = m.G1
	Fn9155(m, aS+92542, 162, aS+2093)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, x+124861, b+32)
	a = m.M
	goto c
y:
	p = g + 2
	goto b
z:
	p = g + 3
	goto b
f:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[115])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a8, H, a9)
	a = m.M
	if n == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	c = n
n:
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[117])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ad == 0 {
		goto B
	}
	bf = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	j = bf
C:
	if j == 0 {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G12
	if bh == bi {
		goto E
	}
	ai = b + 60
	k = 0
	o = c
	aj = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn9148(m, o, ai, aj)
	a = m.M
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
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto i
	}
	K = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		at = K
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto i
	}
	at = as
H:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	bl = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[119])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aw == 0 {
		goto I
	}
	bn = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	f = bn
J:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto K
	}
	if 1073741823 < t {
		goto q
	}
	ax = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[119])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if az == 0 {
		goto L
	}
	br = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, i, ay, f)
	a = m.M
	aA = br
M:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA < 0 {
		goto N
	}
	if 1073741823 < u {
		goto r
	}
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		l = aC
		goto s
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	l = aE
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = l
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		q = l
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = l
	goto e
t:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto O
	}
	E = l2
	F = b + 72 + l2<<2
	U = T
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		p = E
		goto b
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto P
	}
	G = V
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = G
	h = b + 72 + G<<2
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 == 0 {
		p = g
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a4 != 0 {
		goto R
	}
	p = g + 1
	goto b
v:
	a0 = m.G1
	a1 = Fn9212(m, l3, O, b+56, b+72, l2, r, a0+94045)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aV = m.G1
	aW = Fn9212(m, l3, O, b+56, b+72, l2, r, aV+94045)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto m
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a5 == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a6 == 0 {
		goto z
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto Q
	}
	goto f
a:
	aJ = m.G1
	Fn9155(m, aJ+92542, 163, aJ+2093)
	a = m.M
	l = 0
	goto s
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto W
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aa, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ab = Fn9158(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto n
B:
	bg = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	j = bg
	goto C
k:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
D:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	L = c
	goto k
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
X:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = b + 56
	k = J
	o = I
	aj = 2
	goto F
I:
	bo = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	f = bo
	goto J
N:
	if 1073741823 < u {
		goto a
	}
	aG = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		L = f
		goto k
	}
	goto a
K:
	if 1073741823 < t {
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF == 0 {
		L = e
		goto k
	}
	goto a
L:
	bs = m.Env.PyObject_SetAttr(m, i, ay, f)
	a = m.M
	aA = bs
	goto M
}
func Fn9278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, N, aU, r, O, A, P, B, Q, aV, aW, C, R, D, S int32
	var s, aX, aY, aZ, a0, a1, T, E, F, U, a2, V, W, G, g, h int32
	var a3, a4, a5, a6, X, Y, a7, i, a8, H, a9, n, Z, aa, ba, bb int32
	var bc, ab, c, bd, ac, be, ad, bf, bg, j, bh, bi, I, J, ae, af int32
	var ag, ah, ai, k, o, aj, d, ak, al, am, an, ao, ap, aq, bj, bk int32
	var e, ar, K, as, at, au, bl, av, bm, aw, bn, bo, f, t, ax, bp int32
	var ay, bq, az, br, bs, aA, u, aB, aC, aD, aE, aF, aG, aH, aI, L int32
	var aJ, l, v, aK, aL, w, aM, aN, p, x, bt, bu, bv, y, aO, aP int32
	var z, aQ, aR, aS, q int32
	var bw int64
	_, _ = aZ, bv
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+124861, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aS = m.G1
	Fn9155(m, aS+92497, 392, aS+2093)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, x+124861, b+32)
	a = m.M
	goto c
y:
	p = g + 2
	goto b
z:
	p = g + 3
	goto b
f:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[115])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a8, H, a9)
	a = m.M
	if n == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	c = n
n:
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[117])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ad == 0 {
		goto B
	}
	bf = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	j = bf
C:
	if j == 0 {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G12
	if bh == bi {
		goto E
	}
	ai = b + 60
	k = 0
	o = c
	aj = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn9148(m, o, ai, aj)
	a = m.M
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
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto i
	}
	K = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		at = K
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto i
	}
	at = as
H:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	bl = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[119])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aw == 0 {
		goto I
	}
	bn = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	f = bn
J:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto K
	}
	if 1073741823 < t {
		goto q
	}
	ax = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[119])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if az == 0 {
		goto L
	}
	br = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, i, ay, f)
	a = m.M
	aA = br
M:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA < 0 {
		goto N
	}
	if 1073741823 < u {
		goto r
	}
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		l = aC
		goto s
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	l = aE
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = l
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		q = l
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = l
	goto e
t:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto O
	}
	E = l2
	F = b + 72 + l2<<2
	U = T
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		p = E
		goto b
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto P
	}
	G = V
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = G
	h = b + 72 + G<<2
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 == 0 {
		p = g
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a4 != 0 {
		goto R
	}
	p = g + 1
	goto b
v:
	a0 = m.G1
	a1 = Fn9212(m, l3, O, b+56, b+72, l2, r, a0+94045)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aV = m.G1
	aW = Fn9212(m, l3, O, b+56, b+72, l2, r, aV+94045)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto m
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a5 == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a6 == 0 {
		goto z
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto Q
	}
	goto f
a:
	aJ = m.G1
	Fn9155(m, aJ+92497, 393, aJ+2093)
	a = m.M
	l = 0
	goto s
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto W
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aa, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ab = Fn9158(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto n
B:
	bg = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	j = bg
	goto C
k:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
D:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	L = c
	goto k
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
X:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = b + 56
	k = J
	o = I
	aj = 2
	goto F
I:
	bo = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	f = bo
	goto J
N:
	if 1073741823 < u {
		goto a
	}
	aG = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		L = f
		goto k
	}
	goto a
K:
	if 1073741823 < t {
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF == 0 {
		L = e
		goto k
	}
	goto a
L:
	bs = m.Env.PyObject_SetAttr(m, i, ay, f)
	a = m.M
	aA = bs
	goto M
}
func Fn9824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, O, aV, t, P, A, Q, B, R, aW, aX, C, S, D, T int32
	var u, aY, aZ, a0, a1, a2, U, E, F, V, a3, W, X, G, i, j int32
	var a4, a5, a6, a7, Y, a8, Z, e, H, a9, aa, ba, bb, c, ab, bc int32
	var l, bd, be, I, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, J, ac int32
	var ad, n, ae, af, ag, bo, K, bp, o, ah, ai, bq, br, bs, aj, ak int32
	var al, am, an, d, ao, ap, bt, bu, p, aq, ar, bv, bw, L, N, as int32
	var at, au, av, aw, k, q, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, g, aK, h, v, aL, aM, w, aN, aO, r, x, bx, by int32
	var bz, y, aP, aQ, z, aR, aS, aT, s int32
	var bA int64
	_, _ = a0, bz
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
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
	P = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 70051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+124861, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aT = m.G1
	Fn9657(m, aT+70036, 1753, aT+2429)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 70051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27635
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+124861, b+32)
	a = m.M
	goto c
D:
	r = i + 2
	goto b
E:
	r = i + 3
	goto b
f:
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[122])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aa == 0 {
		goto F
	}
	ba = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, H, Z)
	a = m.M
	c = ba
G:
	ab = 1756
	if c == 0 {
		g = ab
		goto a
	}
	bc = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[123])))
	bd = m.G5
	if l != bd {
		goto H
	}
	be = m.G5
	if c != be {
		goto g
	}
	n = 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if n == 0 {
		goto I
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[124])))
	K = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[125])))
	bp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bo, K, bp)
	a = m.M
	if o == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	d = o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
K:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	p = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if p == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G12
	if bv == bw {
		goto M
	}
	aw = b + 60
	k = 0
	q = d
	ax = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ay = Fn9643(m, q, aw, ax)
	a = m.M
	if k == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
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
	if ay != 0 {
		h = ay
		goto k
	}
	g = 1759
a:
	aK = m.G1
	Fn9657(m, aK+70036, g, aK+2429)
	a = m.M
	h = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		s = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		s = h
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = h
	goto e
t:
	U = (2 - l2) & 3
	if U == 0 {
		G = l2
		goto O
	}
	E = l2
	F = b + 72 + l2<<2
	V = U
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == 0 {
		r = E
		goto b
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		E = W
		F = F + 4
		V = X
		goto P
	}
	G = W
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 == 0 {
		r = i
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 0 {
		goto R
	}
	r = i + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn9762(m, l3, P, b+56, b+72, l2, t, a1+70051)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aW = m.G1
	aX = Fn9762(m, l3, P, b+56, b+72, l2, t, aW+70051)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a7 == 0 {
		goto E
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto Q
	}
	goto f
F:
	bb = m.Env.PyObject_GetAttr(m, H, Z)
	a = m.M
	c = bb
	goto G
u:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	g = aJ
	goto a
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = ab
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 1756
	if am == 0 {
		aI = c
		aJ = an
		goto u
	}
	g = an
	goto a
g:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	bj = m.G18
	if f == bj {
		goto w
	}
	bk = m.G17
	if f == bk {
		goto w
	}
	bl = m.G5
	if f != bl {
		goto W
	}
w:
	bm = m.G18
	J = base.B2i32(f == bm)
X:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if J < 0 {
		goto v
	}
	n = J
	goto h
H:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G10
	if I == bf {
		goto g
	}
	bg = m.G26
	if I != bg {
		goto Y
	}
	if c != l {
		goto g
	}
	n = 1
	goto h
Y:
	bh = m.G27
	if I != bh {
		goto g
	}
	if c == l {
		n = 1
		goto h
	}
	bi = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bi != 0)
	goto h
W:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bn
	goto X
I:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
	h = e
	goto k
J:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs != 0 {
		goto Z
	}
	g = 1759
	goto a
y:
	aj = Fn9660(m, K)
	a = m.M
	if aj != 0 {
		d = aj
		goto p
	}
	g = 1759
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
L:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF <= 1073741823 {
		goto aa
	}
	g = 1759
	goto a
M:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aw = b + 56
	k = N
	q = L
	ax = 2
	goto N
aa:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 1759
	if aG != 0 {
		g = aH
		goto a
	}
	aI = d
	aJ = aH
	goto u
}
func Fn9840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bf, b, bg, U, V, ak, bh, bi, k, D, bj, bk, bl, E, al int32
	var i, am, F, bm, bn, an, bo, W, c, bp, ao, bq, ap, br, G, bs int32
	var bt, bu, aq, ar, bv, d, X, bw, as, at, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, H, bI, Y, I, au, f, av, bJ, bK, aw, ax int32
	var ay, az, bL, v, Z, aA, aB, q, bM, J, bN, aa, bO, aC, aD, bP int32
	var bQ, g, bR, aE, bS, aF, bT, bU, e, aG, ab, ac, bV, aH, aI, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, K, b7, L, ad, aJ, h int32
	var aK, aL, b8, b9, ca, ae, af, ag, ah, aM, N, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, w, r, x, y, z, A, a1 int32
	var a2, O, P, Q, R, S, a3, a4, l, n, o, p, a5, a6, a7, a8 int32
	var s, B, a9, ai, t, u, ba, bb, j, T, bc, bd, be, C int32
	var cb int64
	_, _ = bl, bu
	aj = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bg = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == aj {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 71848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 125320
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, G+124861, b)
	a = m.M
a:
	be = m.G1
	Fn9657(m, be+71815, 1997, be+2429)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		C = j
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		C = j
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		C = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = j
	goto d
e:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		j = t
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		j = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
	goto b
c:
	a9 = m.G1
	Fn9657(m, a9+71815, B, a9+2429)
	a = m.M
	ai = 0
	if s == ai {
		j = ai
		goto b
	}
	t = ai
	u = s
	goto e
f:
	if p == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if n == 0 {
		s = l
		B = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		s = l
		B = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		s = l
		B = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = l
	B = o
	goto c
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	if a4 != 0 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = O
	n = P
	o = R
	p = S
	goto f
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if y == 0 {
		l = w
		n = x
		o = z
		p = A
		goto f
	}
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto o
q:
	a0 = 0
	w = aW
	r = aX
	x = aY
	y = a0
	z = aZ
	A = a0
	goto g
r:
	aV = 0
	O = c
	P = aV
	Q = f
	R = 2005
	S = aV
	goto o
s:
	j = 0
	goto b
t:
	aU = m.G1
	Fn9657(m, aU+71815, 2004, aU+2429)
	a = m.M
	goto s
F:
	if W == 0 {
		goto G
	}
	aW = an
	aX = W
	aY = 0
	aZ = 2004
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto H
	}
	s = c
	B = 2005
	goto c
I:
	bv = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	d = bv
	goto u
J:
	if k == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	am = m.Env.PyObject_Size(m, i)
	a = m.M
	if am == -1 {
		goto t
	}
	F = m.Env.PyLong_FromSsize_t(m, am+-10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	if F == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bn = m.G26
	if bm == bn {
		c = F
		goto K
	}
	an = 0
	bo = Fn9841(m, b+76)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo < an {
		goto F
	}
	c = W
K:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[128])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ap == 0 {
		goto I
	}
	br = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	d = br
	goto u
m:
	if l2 != 1 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	i = E
	goto j
n:
	bh = m.G1
	bi = Fn9762(m, l3, l1+l2<<2, b+64, b+60, l2, U, bh+71848)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto J
	}
	if l2 != 0 {
		i = k
		goto j
	}
	if k != 0 {
		i = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 71848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 125320
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+124861, b+32)
	a = m.M
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G27
	if X != bw {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto O
	}
	f = d
k:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&1 == av {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(uint32(aw) >> 3)
	switch ax {
	case 0:
		J = ax
		goto v
	case 1:
		goto Q
	default:
	}
	bL = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	q = bL
h:
	if q != -1 {
		J = q
		goto v
	}
R:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM != 0 {
		goto r
	}
	J = -1
v:
	bN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[129])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	if aC == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD == 0 {
		goto w
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aa, J)
	a = m.M
	g = bP
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		goto r
	}
	bR = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[130])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aF == 0 {
		goto T
	}
	bT = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	e = bT
U:
	aG = 0
	ab = 2005
	if e != 0 {
		goto V
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = aG
	goto g
x:
	if 1073741823 < Y {
		f = I
		goto k
	}
	au = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = I
	goto k
N:
	bx = m.G26
	if X != bx {
		goto W
	}
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bA
y:
	if H != 0 {
		goto X
	}
	aW = c
	aX = d
	aY = 0
	aZ = 2005
	goto q
O:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	Y = at
	I = d
	goto x
W:
	bB = m.G10
	if X == bB {
		bC = m.G10
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bE
		goto y
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[131])))
	bH = m.Env.PyObject_Format(m, d, bG)
	a = m.M
	H = bH
	goto y
X:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bI
	I = H
	goto x
P:
	v = m.Env.PyNumber_Index(m, c)
	a = m.M
	if v == 0 {
		goto R
	}
	Z = Fn9767(m, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		q = Z
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		q = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = Z
	goto h
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw&2 != 0 {
		goto Y
	}
	az = ay
Z:
	q = az
	goto h
Y:
	az = 0 - ay
	goto Z
w:
	bQ = Fn9842(m, aa, J)
	a = m.M
	g = bQ
	goto S
T:
	bU = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	e = bU
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G27
	if ac != bV {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH <= 1073741823 {
		goto ab
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = Fn9783(m, b+64, 3, b8+b9+ca, aL<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aL)>>(uint(ag)%32))&ah|(aK<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aK)>>(uint(ag)%32))&ah)|(aM<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aM)>>(uint(ag)%32))&ah))
	a = m.M
	if N == 0 {
		w = c
		r = g
		x = h
		y = f
		z = ab
		A = aG
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		t = N
		u = c
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		t = N
		u = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = N
	u = c
	goto e
B:
	if 1073741823 < ad {
		h = L
		goto l
	}
	aJ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		h = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = L
	goto l
aa:
	bW = m.G26
	if ac != bW {
		goto ac
	}
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = bZ
C:
	if K != 0 {
		goto ad
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = e
	goto g
ab:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	L = e
	ad = aI
	goto B
ac:
	b0 = m.G10
	if ac == b0 {
		b1 = m.G10
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = b3
		goto C
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[131])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	K = b6
	goto C
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K
	ad = b7
	goto B
G:
	aT = m.G1
	Fn9657(m, aT+71815, 2004, aT+2429)
	a = m.M
	goto s
}
func Fn11180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a4, b, C, D, E, U, F, V, G, W, H, X, I, Y, J int32
	var a5, a6, Z, a7, aa, a8, ab, g, ac, a9, l, ad, h, ba, K, bb int32
	var L, bc, n, ae, af, o, ag, N, O, P, ah, Q, ai, R, aj, bd int32
	var ak, be, al, S, bf, p, am, i, bg, an, ao, bh, bi, bj, d, e int32
	var bk, ap, aq, ar, c, bl, as, bm, bn, at, au, bo, av, bp, aw, bq int32
	var br, ax, bs, ay, bt, az, bu, bv, aA, bw, aB, bx, aC, by, bz, aD int32
	var aE, aF, aG, q, aH, f, r, aI, aJ, s, aK, aL, t, aM, aN, u int32
	var aO, aP, v, aQ, aR, T, w, bA, bB, bC, x, aS, aT, y, aU, aV int32
	var z, aW, aX, A, aY, aZ, B, a0, a1, a2, j int32
	var a3, bD, bE, bF int64
	_, _, _ = bg, bj, bC
	k = 0
	a4 = m.G0
	b = a4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	C = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == k {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bg = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	an = i + 6745
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 3 {
		goto B
	}
	ao = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, i+124861, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a2 = m.G1
	Fn11051(m, a2+93339, 154, a2+2158)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, w+124861, b+32)
	a = m.M
	goto d
a:
	bk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[136])))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if as == 0 {
		goto D
	}
	bm = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, ar)
	a = m.M
	at = bm
E:
	au = 0
	if au <= at {
		goto F
	}
	q = 161
j:
	aH = m.G1
	Fn11051(m, aH+93339, q, aH+2158)
	a = m.M
	f = au
u:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		j = f
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		j = f
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = f
	goto c
o:
	switch l2 + -3 {
	case 0:
		N = k
		O = 0
		goto v
	case 1:
		af = k
		goto w
	case 2:
		goto G
	default:
		goto y
	}
p:
	J = 0
	a5 = m.G1
	a6 = Fn11157(m, l3, l1+l2<<2, b+64, J, b+96, l2, D, a5+94045, J)
	a = m.M
	if a6 < J {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		g = Z
		goto H
	}
	a7 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aa {
		goto I
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa + 1
I:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	g = ab
H:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		h = ac
		goto J
	}
	a9 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[135])))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	h = l
J:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ba != 0 {
		goto L
	}
	T = l2
	goto i
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto s
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto t
L:
	K = l2 + 1
	if K == 3 {
		d = h
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bb == 0 {
		T = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		d = h
		e = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bc == 0 {
		T = L
		goto i
	}
	d = h
	e = g
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if O != 0 {
		S = O
		goto U
	}
	bd = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ak {
		goto V
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	S = al
U:
	if N != 0 {
		d = N
		e = S
		goto a
	}
	bf = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[135])))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	d = p
	e = S
	goto a
w:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	N = af
	O = o
	goto v
G:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	af = n
	goto w
z:
	an = i + 7219
	goto A
B:
	ao = 3
	goto C
D:
	bn = m.Env.PyObject_SetAttr(m, c, ap, ar)
	a = m.M
	at = bn
	goto E
F:
	bo = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[137])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if aw == 0 {
		goto Z
	}
	bq = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, aq)
	a = m.M
	ax = bq
aa:
	if 0 <= ax {
		goto ab
	}
	q = 162
	goto j
Z:
	br = m.Env.PyObject_SetAttr(m, c, av, aq)
	a = m.M
	ax = br
	goto aa
ab:
	bs = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[138])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if az == 0 {
		goto ac
	}
	bu = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, e)
	a = m.M
	aA = bu
ad:
	if 0 <= aA {
		goto ae
	}
	q = 163
	goto j
ac:
	bv = m.Env.PyObject_SetAttr(m, c, ay, e)
	a = m.M
	aA = bv
	goto ad
ae:
	bw = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[139])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aC == 0 {
		goto af
	}
	by = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, d)
	a = m.M
	aD = by
ag:
	if 0 <= aD {
		goto ah
	}
	q = 164
	goto j
af:
	bz = m.Env.PyObject_SetAttr(m, c, aB, d)
	a = m.M
	aD = bz
	goto ag
ah:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		f = aE
		goto u
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	f = aG
	goto u
}
func Fn11370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bd, b, be, J, K, af, bf, bg, i, x, bh, bi, bj, y, ag int32
	var j, L, k, bk, N, l, bl, ah, O, z, bm, bn, bo, ai, aj, ak int32
	var P, al, bp, q, e, f, am, bq, Q, br, r, an, ao, bs, bt, bu int32
	var ap, c, aq, ar, as, at, bv, bw, bx, by, n, au, av, aw, A, ax int32
	var ay, az, aA, aB, aC, aD, R, bz, bA, bB, aE, S, bC, g, bD, bE int32
	var s, t, aF, aG, T, U, aH, aI, o, B, C, u, h, aJ, aK, V int32
	var aL, bF, bG, p, bH, aM, aN, aO, W, aP, aQ, X, aR, aS, Y, aT int32
	var aU, aV, Z, aa, ab, D, aW, aX, v, ac, aY, E, aZ, a0, F, a1 int32
	var a2, a3, a4, a5, ad, G, H, a6, a7, a8, a9, d, I, ba, bb, bc int32
	var w int32
	var bI int64
	_, _ = bj, bo
	ae = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	be = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == ae {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 62203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 125320
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+124861, b)
	a = m.M
a:
	bc = m.G1
	Fn11235(m, bc+62176, 139, bc+1772)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
n:
	am = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[141])))
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[142])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if r == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		c = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	c = r
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto p
	}
	bv = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	n = bv
q:
	if n == 0 {
		aD = c
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = q
	if A == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	if e == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if f == 0 {
		d = n
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		d = n
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC == 0 {
		a8 = n
		a9 = f
		goto t
	}
	d = n
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		w = d
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		w = d
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		w = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = d
	goto c
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
G:
	bp = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	q = l
	e = P
	f = bp
	goto n
H:
	if i == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(k)+92))
	N = bk
I:
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == 0 {
		goto J
	}
	bl = m.G5
	if l != bl {
		goto E
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto I
	}
	O = 0
	q = O
	e = O
	f = O
	goto n
l:
	if l2 != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	j = y
	goto f
m:
	bf = m.G1
	bg = Fn11337(m, l3, l1+l2<<2, b+56, b+52, l2, J, bf+62203)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg < 0 {
		goto H
	}
	if l2 != 0 {
		j = i
		goto f
	}
	if i != 0 {
		j = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 62203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 125320
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, x+124861, b+32)
	a = m.M
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto m
t:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	d = a8
	goto b
r:
	Fn11215(m, aD)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	bz = m.G36
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn11346(m, k, bA)
	a = m.M
	if bB != 0 {
		goto M
	}
	Fn11348(m, k, e, q, f)
	a = m.M
	aE = 0
	v = aE
	ac = aE
	aY = 142
N:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	a5 = m.G1
	Fn11235(m, a5+62176, aY, a5+1772)
	a = m.M
	ad = 0
	if ac == ad {
		d = ad
		goto b
	}
	G = ad
	H = ac
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		d = G
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		d = G
		goto b
	}
	a8 = G
	a9 = H
	goto t
D:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto P
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ao, bt)
	a = m.M
	if bu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ap = Fn11238(m, Q)
	a = m.M
	if ap != 0 {
		c = ap
		goto o
	}
Q:
	aD = 0
	goto r
p:
	if ar == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bw != 0 {
		bx = Fn11239(m, c, j)
		a = m.M
		n = bx
		goto q
	}
R:
	by = Fn11240(m, c, j)
	a = m.M
	n = by
	goto q
M:
	S = m.G1
	Fn11235(m, S+62176, 142, S+1772)
	a = m.M
	Fn11347(m, k, b+72, b+76, b+68)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143])))
	g = Fn11227(m, bC)
	a = m.M
	if g == 0 {
		aV = R
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G12
	if bD == bE {
		goto S
	}
	o = g
	B = b + 60
	C = -2147483647
	u = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	h = Fn11241(m, o, B, C, 0)
	a = m.M
	Fn11215(m, u)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	V = 0
	if h == V {
		aV = V
		goto u
	}
	aL = 145
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[142])))
	p = Fn11227(m, bG)
	a = m.M
	if p == 0 {
		Z = V
		aa = h
		ab = aL
		goto w
	}
	bH = m.Env.PyObject_SetItem(m, p, j, h)
	a = m.M
	if 0 <= bH {
		goto T
	}
	Z = p
	aa = h
	ab = aL
w:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11348(m, k, e, q, f)
	a = m.M
	if D == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	v = Z
	ac = aa
	aY = ab
	goto N
u:
	Z = aV
	aa = 0
	ab = 144
	goto w
S:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
U:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aG + 1
V:
	T = 2
	U = b + 56
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		o = s
		B = U
		C = T
		u = t
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		o = s
		B = U
		C = T
		u = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = s
	B = U
	C = T
	u = t
	goto j
T:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
W:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn11348(m, k, e, q, f)
	a = m.M
	G = h
	H = h
	goto O
}
func Fn11771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, T, aZ, t, U, C, V, D, W, E, a0, a1, F, X, G int32
	var Y, u, a2, a3, a4, H, a5, a6, Z, I, J, aa, a7, ab, ac, K int32
	var h, i, a8, a9, ba, bb, ad, ae, v, bc, bd, L, be, k, af, ag int32
	var bf, bg, bh, ah, e, bi, bj, N, O, ai, aj, ak, al, l, am, j int32
	var an, ao, c, ap, aq, ar, as, bk, bl, bm, bn, at, au, f, av, aw int32
	var bo, P, bp, n, ax, ay, bq, br, bs, Q, bt, az, R, o, aA, aB int32
	var aC, aD, aE, bu, S, bv, p, aF, aG, bw, bx, by, aH, g, aI, aJ int32
	var aK, bz, bA, q, aL, w, aM, aN, aO, d, x, aP, aQ, y, aR, aS int32
	var r, z, bB, bC, bD, A, aT, aU, B, aV, aW, aX, s int32
	var bE int64
	_, _ = a4, bD
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 51906
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+124861, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aX = m.G1
	Fn11546(m, aX+51887, 1252, aX+2541)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 51906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+124861, b+32)
	a = m.M
	goto d
C:
	r = h + 2
	goto c
D:
	r = h + 3
	goto c
g:
	ae = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[146])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[147])))
	be = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bd, L, be)
	a = m.M
	if k == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		e = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	e = k
n:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = m.G12
	if bi == bj {
		goto F
	}
	l = e
	am = b + 60
	j = 0
	an = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ao = 0
	c = Fn11533(m, l, am, an, ao)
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
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if c == 0 {
		goto a
	}
	bk = m.G18
	if c == bk {
		goto p
	}
	bl = m.G17
	if c == bl {
		goto p
	}
	bm = m.G5
	if c != bm {
		goto H
	}
p:
	bn = m.G18
	au = base.B2i32(c == bn)
I:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if au == 0 {
		goto J
	}
	if 1073741823 < f {
		goto q
	}
	av = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aw = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[146])))
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[148])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if n == 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if ax < 1073741824 {
		goto L
	}
	if v == n {
		goto j
	}
r:
	aE = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[146])))
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[149])))
	bv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bu, S, bv)
	a = m.M
	if p == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		g = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
	g = p
s:
	aI = m.Env.PyObject_IsInstance(m, v, g)
	a = m.M
	if aI == -1 {
		w = g
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bz = m.G18
	bA = m.G17
	if aI != 0 {
		goto N
	}
	q = bz
O:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
	d = q
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = d
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		s = d
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		s = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = d
	goto f
v:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto P
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a7 == 0 {
		r = I
		goto c
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto Q
	}
	K = ab
P:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = K
	i = b + 72 + K<<2
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 == 0 {
		r = h
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a9 != 0 {
		goto S
	}
	r = h + 1
	goto c
z:
	H = 0
	a5 = m.G1
	a6 = Fn11665(m, l3, U, b+56, H, b+72, l2, t, a5+51906, H)
	a = m.M
	if a6 < H {
		goto d
	}
	goto v
l:
	if l2 != 2 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = 0
	a0 = m.G1
	a1 = Fn11665(m, l3, U, b+56, E, b+72, l2, t, a0+51906, E)
	a = m.M
	if a1 < E {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
S:
	ba = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ba == 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bb == 0 {
		goto D
	}
	ad = h + 4
	if ad != 2 {
		h = ad
		i = i + 16
		goto R
	}
	goto g
a:
	aO = m.G1
	Fn11546(m, aO+51887, 1253, aO+2541)
	a = m.M
	d = 0
	goto b
E:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto X
	}
	bf = m.G22
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ah = Fn11549(m, L)
	a = m.M
	if ah == 0 {
		goto a
	}
	e = ah
	goto n
F:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	l = N
	am = b + 56
	j = O
	an = 2
	goto G
t:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
H:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if at < 0 {
		w = c
		goto t
	}
	au = at
	goto I
j:
	aB = m.G17
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		d = aB
		goto b
	}
	aD = m.G17
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	d = aD
	goto b
x:
	if 1073741823 < R {
		goto y
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if v != o {
		goto r
	}
	goto j
L:
	az = ax + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	R = az
	o = n
	goto x
J:
	if 1073741823 < f {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
K:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto aa
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ay, br)
	a = m.M
	if bs == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	Q = Fn11549(m, P)
	a = m.M
	if Q == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bt
	o = Q
	goto x
y:
	if v != o {
		goto r
	}
	goto j
M:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ab
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aG, bx)
	a = m.M
	if by == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aH = Fn11549(m, S)
	a = m.M
	if aH == 0 {
		goto a
	}
	g = aH
	goto s
N:
	q = bA
	goto O
}
