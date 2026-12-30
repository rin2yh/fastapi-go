//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p74"
	"unsafe"
)

func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aQ, b, L, z, A, N, B, O, C, P, D, aR, aS, Q, aT int32
	var R, aU, S, p, aV, E, aW, q, T, F, G, U, H, V, aX, W int32
	var aY, X, h, aZ, Y, Z, a0, a1, a2, i, c, aa, a3, ab, a4, I int32
	var a5, j, ac, ad, a6, a7, a8, ae, d, a9, ba, J, K, af, ag, ah int32
	var ai, aj, k, f, ak, g, al, am, an, ao, bb, e, ap, bc, bd, aq int32
	var ar, as, at, au, av, aw, l, ax, ay, az, aA, aB, n, r, aC, aD int32
	var s, aE, aF, t, aG, aH, aI, u, be, bf, bg, v, aJ, aK, w, aL int32
	var aM, x, aN, aO, aP, o int32
	var bh, bi int64
	_, _, _ = aZ, a2, bg
	y = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == y {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 25085
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	aZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	Y = h + 7248
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto D
	}
	Z = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, h+94797, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aP = m.G1
	Fn262(m, aP+25065, 56, aP+2556)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 25085
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+94797, b+32)
	a = m.M
	goto e
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if j == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		d = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	d = j
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G21
	if a9 == ba {
		goto H
	}
	aj = b + 68
	k = d
	f = 0
	ak = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = Fn269(m, k, aj, ak)
	a = m.M
	if f == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bb = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if e == 0 {
		l = g
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
J:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5])))
	aq = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483646), e)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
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
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aq != 0 {
		n = aq
		goto K
	}
d:
	aB = m.G1
	Fn262(m, aB+25065, 64, aB+2556)
	a = m.M
	n = 0
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		o = n
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		o = n
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
l:
	switch l2 + -2 {
	case 0:
		F = y
		goto w
	case 1:
		goto L
	default:
		goto A
	}
m:
	D = 0
	aR = m.G1
	aS = Fn309(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aR+25085, D)
	a = m.M
	if aS < D {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		p = Q
		goto M
	}
	aT = m.G11
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < R {
		goto N
	}
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(aU))) = R + 1
N:
	S = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	p = S
M:
	if 1 < uint32(l2) {
		i = p
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aV == 0 {
		aI = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		i = p
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if aW == 0 {
		aI = E
		goto p
	}
	i = p
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		i = F
		goto a
	}
	aX = m.G11
	W = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < W {
		goto T
	}
	aY = m.G11
	*(*int32)(unsafe.Add(a, uint32(aY))) = W + 1
T:
	X = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	i = X
	goto a
L:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	F = q
	goto w
B:
	Y = h + 7675
	goto C
D:
	Z = 2
	goto E
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if l == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
i:
	l = 0
	goto s
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto V
	}
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ad, a7)
	a = m.M
	if a8 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ae = Fn268(m, I)
	a = m.M
	if ae == 0 {
		goto i
	}
	d = ae
	goto q
H:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
X:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto y
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aj = b + 64
	k = J
	f = K
	ak = 2
	goto I
}
func Fn1122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ap, b4, U, aq, b5, b6, i, d, ar, f, V, b7, b8, b9 int32
	var ca, as, cb, cc, at, au, av, aw, D, W, X, cd, ax, Y, g, E int32
	var y, k, ce, cf, ay, cg, Z, az, aa, aA, ab, aB, ac, aC, aD, ch int32
	var ci, cj, ad, aE, aF, aG, aH, z, aI, e, aJ, aK, ck, cl, cm, cn int32
	var ae, co, cp, cq, aL, af, ag, cr, aM, aN, h, cs, aO, ct, aP, cu int32
	var cv, l, F, aQ, cw, aR, cx, aS, cy, cz, aT, cA, cB, cC, cD, aU int32
	var aV, c, aW, aX, aY, cE, G, cF, aZ, cG, a0, cH, a1, a2, cI, a3 int32
	var cJ, cK, a4, a5, a6, a7, a8, cL, a9, cM, ba, cN, bb, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, ah, cY, bc, cZ, bd, be, bf, c0, bg int32
	var bh, bi, c1, bj, c2, bk, bl, bm, c3, bn, c4, bo, bp, c5, bq, br int32
	var bs, c6, bt, c7, bu, c8, bv, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, H, ai, j, dj, aj, I, ak, bw, n, bx, dk, dl, dm, by, bz int32
	var dn, al, do, am, bA, bB, J, bC, K, dp, dq, dr, o, p, q, r int32
	var s, L, N, O, P, Q, bD, bE, t, u, v, w, x, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, A, bP, B, R, bQ, bR, S, bS, bT int32
	var bU, bV, ds, dt, du, dv, dw, bW, bX, T, bY, bZ, b0, C int32
	var dx int64
	var dy, dz, b1, an, dA, b2, ao, dB float64
	_, _, _, _, _ = ca, cW, dh, dr, dw
	b3 = m.G0
	b = b3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ap = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	dx = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dx
	if l3 == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
	aq = 0
	b5 = m.G1
	b6 = Fn1066(m, l3, l1+l2<<2, b+104, b+120, aq, U, b5+66481)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 < aq {
		goto R
	}
	if i != 0 {
		goto S
	}
	bU = b + 104
T:
	bV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bU)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV + 66481
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bV+84514, b+48)
	a = m.M
R:
	if i == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	b0 = m.G1
	Fn969(m, b0+66462, 549, b0+4316)
	a = m.M
	C = 0
h:
	m.G0 = b + 128
	return C
D:
	R = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if R == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if S == 0 {
		C = B
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		C = B
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		C = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	C = B
	goto h
f:
	bP = m.G1
	Fn969(m, bP+66462, A, bP+4316)
	a = m.M
	B = ar
	goto D
e:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto E
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if v == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		A = w
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		A = w
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		A = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	A = w
	goto f
F:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		t = N
		u = O
		v = g
		w = P
		x = Q
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		t = N
		u = O
		v = g
		w = P
		x = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = N
	u = O
	v = g
	w = P
	x = Q
	goto e
c:
	if o == 0 {
		t = p
		u = q
		v = g
		w = r
		x = s
		goto e
	}
	L = o
	N = p
	O = q
	P = r
	Q = s
	goto F
i:
	o = e
	p = l
	q = 0
	r = F
	s = h
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 66481
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 24961
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, K+94797, b+16)
	a = m.M
	goto d
U:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = m.G30
	if as == cb {
		goto V
	}
	cc = m.G31
	if as != cc {
		goto W
	}
V:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at <= 1073741823 {
		goto X
	}
	Y = 0
	g = i
	E = 0
G:
	y = Y
	k = 0
Y:
	if E != 0 {
		goto Z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G30
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ce != cf {
		goto aa
	}
	if ay <= y {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(cg+y<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if az < 1073741824 {
		ab = Z
		aB = az
		goto H
	}
	ac = Z
I:
	aI = y + 1
	e = ac
ab:
	if k == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ck = m.G5
	if e != ck {
		goto ac
	}
	cl = m.G1
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+55662)
	a = m.M
	ae = 0
	co = m.G5
	L = co
	N = ae
	O = ae
	P = 553
	Q = ae
	goto F
B:
	if l2 != 0 {
		goto C
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 66481
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, V+84514, b)
	a = m.M
	goto d
S:
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d == 0 {
		bU = b + 104 | 4
		goto T
	}
	ar = 0
	f = m.Env.PyList_New(m, ar)
	a = m.M
	if f != 0 {
		goto U
	}
	A = 552
	goto f
W:
	av = 553
	aw = 0
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D != 0 {
		goto ad
	}
	W = 0
	t = W
	u = W
	v = W
	w = av
	x = aw
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
	au = 0
	Y = au
	g = i
	E = au
	goto G
ad:
	X = 0
	cd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	if ax == X {
		t = X
		u = X
		v = D
		w = av
		x = aw
		goto e
	}
	Y = -1
	g = D
	E = ax
	goto G
ae:
	bC = 0
	o = e
	p = bC
	q = bC
	r = 552
	s = h
	goto c
j:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto J
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if k == 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	if z == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	B = f
	goto D
Z:
	aC = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aC != 0 {
		aI = y
		e = aC
		goto ab
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto j
	}
	ch = m.G25
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn993(m, aD, ci)
	a = m.M
	if cj != 0 {
		goto af
	}
	ad = 0
	o = k
	p = ad
	q = ad
	r = 553
	s = ad
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
	ac = ab
	goto I
aa:
	if ay <= y {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+16+y<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		ac = aa
		goto I
	}
	ab = aa
	aB = aA
	goto H
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ac:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = m.G9
	if cp != cq {
		goto ag
	}
	aL = m.Env.PyDict_Copy(m, e)
	a = m.M
	if aL != 0 {
		h = aL
		goto K
	}
	af = 0
	o = e
	p = af
	q = af
	r = 553
	s = af
	goto c
K:
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[9])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aP == 0 {
		goto ah
	}
	cu = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, e, aO)
	a = m.M
	l = cu
ai:
	F = 553
	if l != 0 {
		goto aj
	}
	aQ = 0
	o = e
	p = aQ
	q = aQ
	r = F
	s = h
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	cr = m.G9
	aM = Fn965(m, cr, b+108, -2147483647, ag)
	a = m.M
	if aM != 0 {
		h = aM
		goto K
	}
	aN = 0
	o = e
	p = ag
	q = aN
	r = 553
	s = aN
	goto c
ah:
	cv = m.Env.PyObject_GetAttr(m, e, aO)
	a = m.M
	l = cv
	goto ai
aj:
	cw = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[10])))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if aS == 0 {
		goto ak
	}
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+12646)
	a = m.M
	if cz != 0 {
		goto i
	}
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l, aR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aT != 0 {
		c = aT
		goto L
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto i
	}
	cB = m.G1
	cC = m.G14
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+45831)
	a = m.M
	goto i
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto M
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G33
	if aY != cE {
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G33
	if G != cF {
		goto am
	}
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.Env.PyFloat_FromDouble(m, base.F64_add(dy, dz))
	a = m.M
	if aZ != 0 {
		j = aZ
		goto a
	}
b:
	o = e
	p = 0
	q = c
	r = F
	s = h
	goto c
ak:
	aU = 0
	aV = m.Env.PyObject_Call(m, l, aR, aU)
	a = m.M
	if aV == aU {
		goto i
	}
	c = aV
	goto L
g:
	bx = 0
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[11])))
	dm = m.Env.PyDict_SetItem(m, h, dl, n)
	a = m.M
	if dm < bx {
		o = e
		p = n
		q = bx
		r = F
		s = h
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dn <= al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al + 1
	do = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(do+al<<2))) = h
	J = 0
u:
	if J == 0 {
		y = aI
		k = e
		goto Y
	}
	goto ae
O:
	if 1073741823 < ak {
		n = I
		goto g
	}
	bw = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		n = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = I
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	I = c
	ak = aj
	goto O
a:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	I = j
	ak = dj
	goto O
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	j = d
	goto a
w:
	if H != 0 {
		j = H
		goto a
	}
	goto b
al:
	cX = m.G34
	if aY != cX {
		goto ao
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G34
	if ah != cY {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bc) {
		goto aq
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = cZ * (1 - bc&3)
	if bd != 0 {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto as
	}
	n = c
	goto g
am:
	cG = m.G34
	if G != cG {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto au
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = cH * (1 - a0&3)
	if a1 != 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 < 1073741824 {
		ai = a2
		goto v
	}
	j = d
	goto a
at:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if cJ&1 == 0 {
		goto x
	}
	cK = m.G33
	a4 = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == 0 {
		goto x
	}
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if a6 != 0 {
		j = a6
		goto a
	}
	goto b
y:
	dA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a3 = m.Env.PyFloat_FromDouble(m, base.F64_add(an, dA))
	a = m.M
	if a3 != 0 {
		j = a3
		goto a
	}
	goto b
av:
	an = base.F64_convert_i32_s(a1)
	goto y
au:
	b1 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b1, float64(-1)) != 0 {
		an = b1
		goto y
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		an = float64(-1)
		goto y
	}
	goto b
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if a7 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto k
	}
	cL = m.G38
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cL != a9 {
		H = a9
		goto w
	}
	cM = m.G38
	ba = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ba {
		goto k
	}
	cN = m.G38
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = bb
	if bb != 0 {
		goto k
	}
	cO = m.G38
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 43
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 104
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+95158, b+64)
	a = m.M
	goto b
ao:
	di = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	H = di
	goto w
z:
	br = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if br == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 0 {
		goto l
	}
	c6 = m.G38
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if c6 != bt {
		H = bt
		goto w
	}
	c7 = m.G38
	bu = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bu {
		goto l
	}
	c8 = m.G38
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = bv
	if bv != 0 {
		goto l
	}
	c9 = m.G38
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 43
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = db
	de = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 104
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, de+95158, b+80)
	a = m.M
	goto b
ap:
	c3 = m.G33
	if ah != c3 {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bn) {
		goto aw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = c4 * (1 - bn&3)
	if bo != 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp <= 1073741823 {
		goto ay
	}
	n = c
	goto g
Q:
	c2 = m.G34
	bk = *(*int32)(unsafe.Add(a, uint32(c2)+48))
	if bk == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		goto z
	}
	bm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if bm != 0 {
		j = bm
		goto a
	}
	goto b
aq:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c1&1 == 0 {
		goto Q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj < 1073741824 {
		ai = bj
		goto v
	}
	j = d
	goto a
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bf) {
		goto Q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = c0 * (1 - bf&3)
	if bg != 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bh {
		j = d
		goto a
	}
	ai = bh
	goto v
as:
	aj = be + 1
	goto P
az:
	bi = m.Env.PyLong_FromSsize_t(m, bg+bd)
	a = m.M
	if bi != 0 {
		j = bi
		goto a
	}
	goto b
A:
	dB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bq = m.Env.PyFloat_FromDouble(m, base.F64_add(ao, dB))
	a = m.M
	if bq != 0 {
		j = bq
		goto a
	}
	goto b
ax:
	ao = base.F64_convert_i32_s(bo)
	goto A
aw:
	b2 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(b2, float64(-1)) != 0 {
		ao = b2
		goto A
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		ao = float64(-1)
		goto A
	}
	goto b
ay:
	aj = bp + 1
	goto P
an:
	am = m.Env.PyList_Append(m, f, h)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		J = am
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		J = am
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	J = am
	goto u
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, ae, b5, Y, af, b6, b7, ag, b8, ah, b9, ai, B, c, aj int32
	var ca, cb, cc, cd, ce, Z, cf, cg, ch, ci, O, ak, al, am, P, an int32
	var cj, ao, ap, C, ck, cl, aq, ar, as, at, au, Q, cm, cn, co, e int32
	var av, cp, aw, cq, ax, aa, ay, az, cr, cs, s, t, aA, ct, cu, u int32
	var k, aB, aC, cv, aD, D, aE, aF, ab, aG, cw, aH, cx, aI, cy, cz int32
	var f, cA, cB, cC, cD, aJ, aK, aL, aM, aN, aO, aP, cE, aQ, cF, aR int32
	var cG, cH, v, aS, aT, cI, aU, aV, aW, aX, cJ, ac, cK, E, aY, aZ int32
	var cL, cM, cN, a0, g, cO, cP, R, o, a1, a2, a3, a4, cQ, a5, ad int32
	var cR, a6, p, F, G, a7, a8, a9, h, ba, bb, bc, bd, be, bf, cS int32
	var cT, cU, cV, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, cW, bq, cX int32
	var br, cY, cZ, q, w, bs, bt, S, bu, bv, d, l, bw, bx, c0, c1 int32
	var by, bz, bA, H, I, bB, bC, bD, bE, bF, J, K, L, bG, bH, bI int32
	var bJ, bK, x, y, bL, i, j, bM, bN, z, A, bO, bP, bQ, bR, bS int32
	var bT, T, U, bU, r, n, bV, bW, V, bX, bY, W, bZ, b0, X, b1 int32
	var b2, b3, N int32
	var c2 int64
	_, _, _, _ = ce, ci, ck, co
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	if l3 == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	af = 0
	b6 = m.G1
	b7 = Fn1731(m, l3, l1+l2<<2, b+56, b+72, af, Y, b6+21979)
	a = m.M
	if b7 < af {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		B = ag
		goto P
	}
	b8 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ah {
		goto Q
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ah + 1
Q:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	B = ai
P:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c != 0 {
		goto R
	}
	aj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 21979
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aj+84514, b+48)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	b3 = m.G1
	Fn1645(m, b3+21951, 104, b3+2171)
	a = m.M
	N = 0
f:
	m.G0 = b + 80
	return N
e:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		N = n
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		N = n
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		N = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	N = n
	goto f
g:
	bU = m.G1
	Fn1645(m, bU+21951, U, bU+2171)
	a = m.M
	r = T
	n = 0
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		aw = B
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = cp
S:
	cq = m.G5
	if aw != cq {
		goto h
	}
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax != 0 {
		goto T
	}
	T = e
	U = 108
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 21979
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 24961
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, Q+94797, b+16)
	a = m.M
	goto c
R:
	am = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[15])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[16])))
	if an < 1 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cj != 12 {
		goto s
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[16]))) = ap
	C = *(*int32)(unsafe.Add(a, uint32(ao+825076+ap<<2)+880))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	ck = m.Env.PyObject_Init(m, C, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	e = C
	goto r
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
o:
	if l2 != 0 {
		goto p
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 21979
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Z+84514, b)
	a = m.M
	goto c
s:
	cl = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aq = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if aq != 0 {
		e = aq
		goto r
	}
	ar = 104
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		T = as
		U = ar
		goto g
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	T = au
	U = ar
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[17])))
	s = Fn1643(m, cs, b+60, -2147483647)
	a = m.M
	if s != 0 {
		goto U
	}
	T = e
	U = 109
	goto g
T:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
U:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = 0
	k = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483646), u)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if k != 0 {
		goto W
	}
	i = 110
	j = u
a:
	bM = m.G1
	Fn1645(m, bM+21951, i, bM+2171)
	a = m.M
	bN = j
X:
	z = 0
	A = bN
u:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if k == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if A == 0 {
		r = e
		n = z
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		r = e
		n = z
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		r = e
		n = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = e
	n = z
	goto e
W:
	cv = m.G5
	if k == cv {
		goto w
	}
	aD = 0
	D = Fn1738(m, k, aD, aD)
	a = m.M
	if D != 0 {
		goto Y
	}
	i = 111
	j = 0
	goto a
w:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[19])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aI == 0 {
		goto Z
	}
	cy = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	f = cy
aa:
	if f != 0 {
		goto ab
	}
	i = 113
	j = u
	goto a
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if D != c {
		goto w
	}
	ab = 0
	aG = Fn1738(m, k, 1, ab)
	a = m.M
	if aG != 0 {
		z = aG
		A = ab
		goto u
	}
	i = 112
	j = ab
	goto a
Z:
	cz = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	f = cz
	goto aa
ab:
	cA = m.G12
	if f == cA {
		goto y
	}
	cB = m.G11
	if f == cB {
		goto y
	}
	cC = m.G5
	if f != cC {
		goto ac
	}
y:
	cD = m.G12
	aK = base.B2i32(f == cD)
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aK == 0 {
		goto ae
	}
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		d = aN
		goto b
	}
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	d = aP
b:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto af
	}
	i = 124
	j = d
	goto a
d:
	bL = m.G1
	Fn1645(m, bL+21951, x, bL+2171)
	a = m.M
	bN = y
	goto X
A:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	x = bI
	y = bK
	goto d
l:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		x = J
		y = L
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		x = J
		y = L
		goto d
	}
	bI = J
	bJ = K
	bK = L
	goto A
B:
	J = bE
	K = bF
	L = 0
	goto l
ac:
	aJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto ad
	}
	bE = 113
	bF = f
	goto B
m:
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if bB <= 1073741823 {
		goto ag
	}
	x = H
	y = 0
	goto d
ae:
	cE = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[20])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aR == 0 {
		goto ah
	}
	cG = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	v = cG
ai:
	if v != 0 {
		goto aj
	}
	i = 115
	j = u
	goto a
ah:
	cH = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	v = cH
	goto ai
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	cI = m.G5
	if v == cI {
		goto ak
	}
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		d = aU
		goto b
	}
	aW = m.G12
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	d = aW
	goto b
ak:
	aX = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[21])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ac, cK)
	a = m.M
	if E == 0 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		g = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aY + 1
	g = E
D:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = m.G21
	if cO != cP {
		goto am
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + 1
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a2 + 1
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cQ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[23])))
	if a5 == 0 {
		goto ap
	}
	p = a5
	F = R
	G = o
	a7 = b + 56
	a8 = 1
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a9 + 1
ar:
	h = m.Env.PyObject_Vectorcall(m, F, a7, a8, p)
	a = m.M
	if G == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if h != 0 {
		goto as
	}
	x = 117
	y = 0
	goto d
al:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto H
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aZ, cM)
	a = m.M
	if cN != 0 {
		goto at
	}
	i = 117
	j = u
	goto a
H:
	a0 = Fn1648(m, ac)
	a = m.M
	if a0 != 0 {
		g = a0
		goto D
	}
	i = 117
	j = u
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
I:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if bk == 0 {
		goto au
	}
	bn = m.G12
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		d = bn
		goto b
	}
	bp = m.G12
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	d = bp
	goto b
av:
	H = 117
	I = g
	goto m
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	H = 117
	I = R
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	cR = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[23])))
	if a6 == ad {
		goto av
	}
	p = a6
	F = g
	G = ad
	a7 = b + 60
	a8 = -2147483648
	goto aq
as:
	cS = m.G12
	if h == cS {
		goto L
	}
	cT = m.G11
	if h == cT {
		goto L
	}
	cU = m.G5
	if h != cU {
		goto aw
	}
L:
	cV = m.G12
	bk = base.B2i32(h == cV)
	goto I
aw:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bg <= bh {
		bk = bh
		goto I
	}
	J = 117
	K = h
	L = bg
	goto l
au:
	cW = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[24])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if br == 0 {
		goto ax
	}
	cY = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	q = cY
ay:
	if q != 0 {
		goto az
	}
	i = 122
	j = 0
	goto a
ax:
	cZ = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	q = cZ
	goto ay
az:
	w = Fn1748(m, e, q)
	a = m.M
	if w == 0 {
		bE = 121
		bF = q
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	S = Fn1749(m, w)
	a = m.M
	if S == 0 {
		H = 121
		I = w
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		d = S
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		d = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = S
	goto b
af:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c1 = m.Env.PyObject_SetItem(m, c0, s, l)
	a = m.M
	if !(0 <= c1) {
		J = 124
		K = l
		L = d
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
aC:
	z = d
	A = d
	goto u
ag:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	bD = 0
	if bC != 0 {
		x = H
		y = bD
		goto d
	}
	bI = H
	bJ = I
	bK = bD
	goto A
}
func Fn2723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bO, b, Z, aa, bP, bQ, bR, ap, bS, y, aq, g, ar, bT, z int32
	var as, h, at, bU, au, bV, av, q, e, i, aw, ax, bW, bX, bY, bZ int32
	var b0, s, ay, az, ab, b1, b2, b3, b4, ac, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, A, B, ch, ci, cj, aA, j, aB, ck, cl int32
	var aC, cm, aD, aE, aF, aG, cn, co, cp, cq, aH, aI, cr, cs, aJ, ad int32
	var aK, aL, ae, ct, aM, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var C, d, af, cF, aN, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var D, f, ag, cR, aO, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var E, k, F, c3, c4, c5, c6, aP, G, c7, c8, c9, aQ, ah, ai, aj int32
	var aR, n, aS, aT, aU, aV, aW, aX, aY, H, aZ, ak, a0, a1, a2, da int32
	var al, db, t, a3, a4, dc, dd, de, a5, a6, a7, l, df, dg, am, an int32
	var a8, a9, ba, bb, bc, r, u, bd, dh, be, bf, bg, bh, bi, v, I int32
	var J, K, bj, bk, L, N, O, bl, bm, o, p, bn, bo, bp, bq, c int32
	var br, w, P, bs, bt, Q, bu, bv, R, bw, bx, S, by, bz, T, bA int32
	var bB, U, bC, bD, V, bE, bF, W, bG, bH, X, bI, bJ, Y, bK, bL int32
	var bM, x int32
	var bN, di, dj, dk int64
	_, _, _ = b0, b4, cj
	ao = 0
	bO = m.G0
	b = bO - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	Z = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	if l3 == ao {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	bP = m.G1
	bQ = Fn2708(m, l3, l1+l2<<2, b+96, b+64, 0, aa, bP+45618)
	a = m.M
	if -1 < bQ {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = bR
O:
	if s == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	bM = m.G1
	Fn2668(m, bM+45597, 197, bM+2466)
	a = m.M
	x = 0
c:
	m.G0 = b + 144
	return x
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		x = w
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		x = w
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = w
	goto c
a:
	br = m.G1
	Fn2668(m, br+45597, c, br+2466)
	a = m.M
	w = 0
	goto s
n:
	aB = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	aC = 0
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = Fn2715(m, b+128, 3, cm+208, aD<<25>>31+int32(uint32(aD)>>2)&7)
	a = m.M
	if aE != 0 {
		goto P
	}
	v = j
	I = 0
	J = 264
	K = aC
t:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if I == 0 {
		o = J
		p = K
		goto o
	}
	L = I
	N = J
	O = K
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		o = N
		p = O
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		o = N
		p = O
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = N
	p = O
o:
	if p == 0 {
		c = o
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		c = o
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		c = o
		goto a
	}
	bp = o
	bq = p
R:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	c = bp
	goto a
S:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		j = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aA + 1
	j = i
	goto n
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 45618
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 24961
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, B+94797, b+16)
	a = m.M
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G20
	if ac == b5 {
		goto S
	}
	b6 = m.G34
	if ac != b6 {
		goto U
	}
	b7 = m.G34
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	A = b9
v:
	if A != 0 {
		j = A
		goto n
	}
	c = 268
	goto a
q:
	if l2 != 0 {
		goto r
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 45618
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, ab+84514, b)
	a = m.M
	goto b
N:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		g = ap
		goto V
	}
	bS = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[31])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	g = y
V:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		h = ar
		goto X
	}
	bT = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[32])))
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	h = z
X:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		q = at
		goto Z
	}
	bU = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < au {
		goto aa
	}
	bV = m.G12
	*(*int32)(unsafe.Add(a, uint32(bV))) = au + 1
aa:
	av = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	q = av
Z:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e != 0 {
		goto ab
	}
	aw = b + 96
ac:
	ax = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 45618
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, ax+84514, b+48)
	a = m.M
	s = e
	goto O
ab:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i != 0 {
		goto T
	}
	aw = b + 96 | 4
	goto ac
U:
	ca = m.G33
	if ac == ca {
		cb = m.G33
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		A = cd
		goto v
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[33])))
	cg = m.Env.PyObject_Format(m, i, cf)
	a = m.M
	A = cg
	goto v
P:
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
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	cn = m.G12
	if q == cn {
		goto x
	}
	co = m.G11
	if q == co {
		goto x
	}
	cp = m.G5
	if q != cp {
		goto ad
	}
x:
	cq = m.G12
	aI = base.B2i32(q == cq)
ae:
	if aI == 0 {
		goto d
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[34])))
	aJ = Fn2717(m, b+140, cs)
	a = m.M
	if aJ != 0 {
		goto af
	}
	c = 274
	goto a
ad:
	aH = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto ae
	}
	c = 273
	goto a
d:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ct = m.G20
	if ae != ct {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		d = h
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	d = h
y:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G20
	if af != cF {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		f = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
	f = e
z:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cR = m.G20
	if ag != cR {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		k = g
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
	k = g
A:
	F = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	G = 7
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = 25
	ai = 31
	aj = 2
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = Fn2715(m, b+96, G, c7+c8+c9+422, aQ<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aQ)>>(uint(aj)%32))&G|(aP<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aP)>>(uint(aj)%32))&G)|(aR<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aR)>>(uint(aj)%32))&G))
	a = m.M
	if n != 0 {
		goto aj
	}
	v = f
	I = d
	J = 277
	K = k
	goto t
af:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
ag:
	cu = m.G34
	if ae != cu {
		goto ak
	}
	cv = m.G34
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	C = cx
B:
	if C != 0 {
		d = C
		goto y
	}
	c = 278
	goto a
ak:
	cy = m.G33
	if ae == cy {
		cz = m.G33
		cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
		cB = m.T0[cA].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		C = cB
		goto B
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[33])))
	cE = m.Env.PyObject_Format(m, h, cD)
	a = m.M
	C = cE
	goto B
ah:
	cG = m.G34
	if af != cG {
		goto al
	}
	cH = m.G34
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+44))
	cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = cJ
C:
	if D != 0 {
		f = D
		goto z
	}
	L = d
	N = 293
	O = 0
	goto Q
al:
	cK = m.G33
	if af == cK {
		cL = m.G33
		cM = *(*int32)(unsafe.Add(a, uint32(cL)+44))
		cN = m.T0[cM].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		D = cN
		goto C
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[33])))
	cQ = m.Env.PyObject_Format(m, e, cP)
	a = m.M
	D = cQ
	goto C
ai:
	cS = m.G34
	if ag != cS {
		goto am
	}
	cT = m.G34
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+44))
	cV = m.T0[cU].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = cV
D:
	if E != 0 {
		k = E
		goto A
	}
	v = f
	I = d
	J = 294
	K = aC
	goto t
am:
	cW = m.G33
	if ag == cW {
		cX = m.G33
		cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
		cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		E = cZ
		goto D
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[33])))
	c2 = m.Env.PyObject_Format(m, g, c1)
	a = m.M
	E = c2
	goto D
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	aY = Fn2717(m, b+140, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY == 0 {
		goto an
	}
	if 1073741823 < H {
		goto H
	}
	aZ = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	a2 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[39])))
	al = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, da, al, db)
	a = m.M
	if t == 0 {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		l = t
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	l = t
J:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = m.G21
	if df == dg {
		goto ap
	}
	bc = -2147483647
	r = 0
	u = l
	bd = b + 92
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	be = Fn2688(m, u, bd, bc)
	a = m.M
	if r == 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if be != 0 {
		w = be
		goto s
	}
	c = 298
	goto a
an:
	if H <= 1073741823 {
		goto ar
	}
	c = 277
	goto a
ao:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto L
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a4, dd)
	a = m.M
	if de != 0 {
		goto as
	}
	c = 298
	goto a
L:
	a5 = Fn2709(m, al)
	a = m.M
	if a5 != 0 {
		l = a5
		goto J
	}
	c = 298
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ar:
	a6 = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = 277
	if a6 != 0 {
		c = a7
		goto a
	}
	bp = a7
	bq = n
	goto R
ap:
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
au:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	bc = 2
	r = an
	u = am
	bd = b + 88
	goto aq
}
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, e, cm, at, cn, co, cp, cq, au, aa, cr, av, cs, ct int32
	var g, aw, ax, ay, cu, cv, az, aA, ab, aB, aC, aD, aE, cw, ac, cx int32
	var x, aF, aG, cy, cz, cA, aH, j, cB, cC, ad, ae, aI, aJ, aK, aL int32
	var y, aM, u, aN, cD, d, aO, aP, aQ, aR, aS, cE, cF, aT, aU, K int32
	var aV, cG, aW, af, aX, aY, z, cH, cI, cJ, cK, aZ, a0, a1, cL, cM int32
	var cN, L, a2, ag, a3, a4, a5, ah, A, B, a6, a7, f, a8, a9, cO int32
	var ai, n, C, cP, cQ, ba, bb, bc, bd, be, D, E, F, cR, cS, cT int32
	var cU, bf, bg, G, cV, cW, cX, cY, bh, bi, H, cZ, c0, c1, c2, bj int32
	var bk, N, bl, bm, c3, c4, v, c5, bn, aj, c6, bo, c7, c8, h, c9 int32
	var da, db, dc, bp, dd, de, bq, br, bs, df, bt, ak, dg, bu, dh, di int32
	var i, dj, dk, dl, dm, bv, dn, do, o, dp, dq, al, am, bw, bx, by int32
	var bz, w, bA, bB, O, dr, ds, dt, p, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, P, bO, an, du, dv, I, Q, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, R, bX, ap, dw, dx, J, S, aq, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dy, b8, b9, dz, dA, dB, T, U, V int32
	var ar, W, X, Y, Z, ca, cb, q, r, s, cc, cd, ce, cf, k, l int32
	var cg, ch, c, as, dC, ci, t, cj int32
	_, _, _ = cK, cN, dB
	ck = m.G0
	b = ck - 64
	m.G0 = b
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cl != 0 {
		cj = 0
		goto J
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = m.G5
	if l2 == cm {
		goto K
	}
	at = 305
	if l2 == 0 {
		c = at
		goto a
	}
	cn = m.G1
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+56311)
	a = m.M
	c = at
a:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		t = as
		goto c
	}
	ci = m.G1
	Fn3590(m)
	a = m.M
	Fn3473(m, ci+82336, c, ci+2666)
	a = m.M
	t = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3485(m, l0)
	a = m.M
	cj = t
J:
	m.G0 = b + 64
	return cj
K:
	cq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[41])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if av == 0 {
		goto L
	}
	cs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aa, au)
	a = m.M
	g = cs
M:
	aw = 308
	if g == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
N:
	ay = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	az = m.Env.PyObject_VectorcallMethod(m, cv, b+52, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto f
	}
	ab = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		aC = ab
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB
O:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if az == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	aE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[44])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[45])))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ac, cx)
	a = m.M
	if x == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		j = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	j = x
k:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G21
	if cB == cC {
		goto Q
	}
	y = j
	aM = b + 56
	u = 0
	aN = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	d = Fn3477(m, y, aM, aN)
	a = m.M
	if u == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if d != 0 {
		goto S
	}
	c = 309
	goto a
L:
	ct = m.Env.PyObject_GetAttr(m, aa, au)
	a = m.M
	g = ct
	goto M
P:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto m
	}
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aG, cz)
	a = m.M
	if cA != 0 {
		goto T
	}
	c = 309
	goto a
m:
	aH = Fn3476(m, ac)
	a = m.M
	if aH != 0 {
		j = aH
		goto k
	}
	c = 309
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	y = ad
	aM = b + 52
	u = ae
	aN = 2
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G31
	if aS == cE {
		goto W
	}
	cF = m.G30
	if aS != cF {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 2 {
		z = aT
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		aW = aU
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cG
Y:
	af = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= 1073741823 {
		a4 = K
		a5 = aX
		ah = af
		goto p
	}
	A = K
	B = af
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		D = A
		E = B
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 == 0 {
		bc = A
		bd = d
		be = B
		goto r
	}
	D = A
	E = B
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = m.G12
	if F == cR {
		goto s
	}
	cS = m.G11
	if F == cS {
		goto s
	}
	cT = m.G5
	if F != cT {
		goto Z
	}
s:
	cU = m.G12
	bg = base.B2i32(F == cU)
aa:
	if bg == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = m.G12
	if G == cV {
		goto t
	}
	cW = m.G11
	if G == cW {
		goto t
	}
	cX = m.G5
	if G != cX {
		goto ab
	}
t:
	cY = m.G12
	bi = base.B2i32(G == cY)
ac:
	if bi == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.G12
	if H == cZ {
		goto u
	}
	c0 = m.G11
	if H == c0 {
		goto u
	}
	c1 = m.G5
	if H != c1 {
		goto ad
	}
u:
	c2 = m.G12
	bk = base.B2i32(H == c2)
ae:
	if bk == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[46])))
	v = m.Env.PyObject_VectorcallMethod(m, c4, b+52, int32(-2147483647), bm)
	a = m.M
	Fn3455(m, N)
	a = m.M
	if v != 0 {
		goto ag
	}
	c = 315
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		c = l
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
e:
	if r == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		c = q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		c = q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = q
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = X
		r = Y
		s = Z
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		q = X
		r = Y
		s = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = X
	r = Y
	s = Z
	goto e
j:
	ar = 0
	if T == ar {
		q = U
		r = V
		s = ar
		goto e
	}
	W = T
	X = U
	Y = V
	Z = ar
	goto v
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	b6 = 309
	b7 = 0
	dy = Fn3589(m)
	a = m.M
	if dy != 0 {
		T = n
		U = b6
		V = b7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b8 = m.G1
	if n != 0 {
		goto ah
	}
	b9 = 24961
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dz = m.G24
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b8+48057, b+32)
	a = m.M
	T = n
	U = b6
	V = b7
	goto j
r:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	D = bc
	E = be
	goto d
X:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aj
	}
	k = d
	l = 309
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	A = a4
	B = ah
	goto q
ak:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
al:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a3 {
		A = L
		B = ag
		goto q
	}
	a4 = L
	a5 = a3
	ah = ag
	goto p
o:
	if z < 3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G24
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+94881, b)
	a = m.M
	k = d
	l = 309
	goto b
W:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 2 {
		goto ak
	}
	z = aY
	goto o
am:
	aZ = 309
	if z < 0 {
		k = d
		l = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	a0 = m.G1
	if z == 1 {
		goto an
	}
	a1 = 24961
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + a1
	cL = m.G24
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a0+48057, b+16)
	a = m.M
	k = d
	l = aZ
	goto b
an:
	a1 = 95378
	goto ao
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	n = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		b3 = 0
		goto w
	}
	C = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		b3 = 1
		goto w
	}
	cP = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn3588(m, cP, 2)
	a = m.M
	if !(0 <= cQ) {
		W = n
		X = 309
		Y = C
		Z = f
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		D = n
		E = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		D = n
		E = C
		goto d
	}
	bc = n
	bd = f
	be = C
	goto r
Z:
	bf = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aa
	}
	c = 310
	goto a
z:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bU == 0 {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
aq:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[47])))
	J = m.Env.PyObject_VectorcallMethod(m, dx, b+52, int32(-2147483647), ap)
	a = m.M
	Fn3455(m, R)
	a = m.M
	S = 312
	if J == ap {
		c = S
		goto a
	}
	aq = 0
	Fn3505(m, J, aq, aq, aq)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		c = S
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
ag:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48])))
	bq = Fn3598(m, v, de)
	a = m.M
	if 0 <= bq {
		goto ar
	}
	k = v
	l = 315
	goto b
h:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[49])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto as
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aj, bn)
	a = m.M
	h = c7
at:
	if h != 0 {
		goto au
	}
	c = 311
	goto a
ab:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bi = bh
		goto ac
	}
	c = 310
	goto a
ad:
	bj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ae
	}
	c = 310
	goto a
as:
	c8 = m.Env.PyObject_GetAttr(m, aj, bn)
	a = m.M
	h = c8
	goto at
au:
	c9 = m.G12
	if h == c9 {
		goto B
	}
	da = m.G11
	if h == da {
		goto B
	}
	db = m.G5
	if h != db {
		goto av
	}
B:
	dc = m.G12
	bU = base.B2i32(h == dc)
	goto z
av:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bp {
		bU = bp
		goto z
	}
	k = h
	l = 311
	goto b
ar:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if bq == 0 {
		goto aw
	}
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[49])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bu == 0 {
		goto ax
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ak, bt)
	a = m.M
	i = dh
ay:
	if i != 0 {
		goto az
	}
	c = 316
	goto a
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bL == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[47])))
	I = m.Env.PyObject_VectorcallMethod(m, dv, b+52, int32(-2147483647), an)
	a = m.M
	Fn3455(m, P)
	a = m.M
	Q = 317
	if I == an {
		c = Q
		goto a
	}
	ao = 0
	Fn3505(m, I, ao, ao, ao)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		c = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = Q
	goto a
aw:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	o = Fn3467(m, do)
	a = m.M
	if o != 0 {
		goto aC
	}
	c = 320
	goto a
ax:
	di = m.Env.PyObject_GetAttr(m, ak, bt)
	a = m.M
	i = di
	goto ay
az:
	dj = m.G12
	if i == dj {
		goto F
	}
	dk = m.G11
	if i == dk {
		goto F
	}
	dl = m.G5
	if i != dl {
		goto aD
	}
F:
	dm = m.G12
	bL = base.B2i32(i == dm)
	goto D
aD:
	bv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bv {
		bL = bv
		goto D
	}
	k = i
	l = 316
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = m.G21
	if dp == dq {
		goto aE
	}
	w = o
	bA = b + 56
	bB = -2147483648
	O = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	dr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	dt = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[51])))
	if p == 0 {
		bJ = w
		bK = O
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
aH:
	bD = m.Env.PyObject_Vectorcall(m, w, bA, bB, p)
	a = m.M
	Fn3455(m, O)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if bD != 0 {
		t = bD
		goto c
	}
	bI = 0
	bJ = bI
	bK = bI
aG:
	T = bJ
	U = 320
	V = bK
	goto j
aE:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	w = al
	bA = b + 52
	bB = 1
	O = am
	goto aF
aA:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		t = bR
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	t = bT
	goto c
ap:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		t = b0
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	t = b2
	goto c
ah:
	b9 = 95378
	goto ai
}
func Fn3604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, e, cm, at, cn, co, cp, cq, au, aa, cr, av, cs, ct int32
	var g, aw, ax, ay, cu, cv, az, aA, ab, aB, aC, aD, aE, cw, ac, cx int32
	var x, aF, aG, cy, cz, cA, aH, j, cB, cC, ad, ae, aI, aJ, aK, aL int32
	var y, aM, u, aN, cD, d, aO, aP, aQ, aR, aS, cE, cF, aT, aU, K int32
	var aV, cG, aW, af, aX, aY, z, cH, cI, cJ, cK, aZ, a0, a1, cL, cM int32
	var cN, L, a2, ag, a3, a4, a5, ah, A, B, a6, a7, f, a8, a9, cO int32
	var ai, n, C, cP, cQ, ba, bb, bc, bd, be, D, E, F, cR, cS, cT int32
	var cU, bf, bg, G, cV, cW, cX, cY, bh, bi, H, cZ, c0, c1, c2, bj int32
	var bk, N, bl, bm, c3, c4, v, c5, bn, aj, c6, bo, c7, c8, h, c9 int32
	var da, db, dc, bp, dd, de, bq, br, bs, df, bt, ak, dg, bu, dh, di int32
	var i, dj, dk, dl, dm, bv, dn, do, o, dp, dq, al, am, bw, bx, by int32
	var bz, w, bA, bB, O, dr, ds, dt, p, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, P, bO, an, du, dv, I, Q, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, R, bX, ap, dw, dx, J, S, aq, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dy, b8, b9, dz, dA, dB, T, U, V int32
	var ar, W, X, Y, Z, ca, cb, q, r, s, cc, cd, ce, cf, k, l int32
	var cg, ch, c, as, dC, ci, t, cj int32
	_, _, _ = cK, cN, dB
	ck = m.G0
	b = ck - 64
	m.G0 = b
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cl != 0 {
		cj = 0
		goto J
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = m.G5
	if l2 == cm {
		goto K
	}
	at = 408
	if l2 == 0 {
		c = at
		goto a
	}
	cn = m.G1
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+56311)
	a = m.M
	c = at
a:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		t = as
		goto c
	}
	ci = m.G1
	Fn3590(m)
	a = m.M
	Fn3473(m, ci+82336, c, ci+2666)
	a = m.M
	t = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3485(m, l0)
	a = m.M
	cj = t
J:
	m.G0 = b + 64
	return cj
K:
	cq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[41])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if av == 0 {
		goto L
	}
	cs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aa, au)
	a = m.M
	g = cs
M:
	aw = 411
	if g == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
N:
	ay = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	az = m.Env.PyObject_VectorcallMethod(m, cv, b+52, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto f
	}
	ab = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		aC = ab
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB
O:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if az == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	aE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[44])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[45])))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ac, cx)
	a = m.M
	if x == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		j = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	j = x
k:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G21
	if cB == cC {
		goto Q
	}
	y = j
	aM = b + 56
	u = 0
	aN = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	d = Fn3477(m, y, aM, aN)
	a = m.M
	if u == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if d != 0 {
		goto S
	}
	c = 412
	goto a
L:
	ct = m.Env.PyObject_GetAttr(m, aa, au)
	a = m.M
	g = ct
	goto M
P:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto m
	}
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aG, cz)
	a = m.M
	if cA != 0 {
		goto T
	}
	c = 412
	goto a
m:
	aH = Fn3476(m, ac)
	a = m.M
	if aH != 0 {
		j = aH
		goto k
	}
	c = 412
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	y = ad
	aM = b + 52
	u = ae
	aN = 2
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G31
	if aS == cE {
		goto W
	}
	cF = m.G30
	if aS != cF {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 2 {
		z = aT
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		aW = aU
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cG
Y:
	af = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= 1073741823 {
		a4 = K
		a5 = aX
		ah = af
		goto p
	}
	A = K
	B = af
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		D = A
		E = B
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 == 0 {
		bc = A
		bd = d
		be = B
		goto r
	}
	D = A
	E = B
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = m.G12
	if F == cR {
		goto s
	}
	cS = m.G11
	if F == cS {
		goto s
	}
	cT = m.G5
	if F != cT {
		goto Z
	}
s:
	cU = m.G12
	bg = base.B2i32(F == cU)
aa:
	if bg == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = m.G12
	if G == cV {
		goto t
	}
	cW = m.G11
	if G == cW {
		goto t
	}
	cX = m.G5
	if G != cX {
		goto ab
	}
t:
	cY = m.G12
	bi = base.B2i32(G == cY)
ac:
	if bi == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.G12
	if H == cZ {
		goto u
	}
	c0 = m.G11
	if H == c0 {
		goto u
	}
	c1 = m.G5
	if H != c1 {
		goto ad
	}
u:
	c2 = m.G12
	bk = base.B2i32(H == c2)
ae:
	if bk == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[46])))
	v = m.Env.PyObject_VectorcallMethod(m, c4, b+52, int32(-2147483647), bm)
	a = m.M
	Fn3455(m, N)
	a = m.M
	if v != 0 {
		goto ag
	}
	c = 418
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		c = l
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
e:
	if r == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		c = q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		c = q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = q
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = X
		r = Y
		s = Z
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		q = X
		r = Y
		s = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = X
	r = Y
	s = Z
	goto e
j:
	ar = 0
	if T == ar {
		q = U
		r = V
		s = ar
		goto e
	}
	W = T
	X = U
	Y = V
	Z = ar
	goto v
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	b6 = 412
	b7 = 0
	dy = Fn3589(m)
	a = m.M
	if dy != 0 {
		T = n
		U = b6
		V = b7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b8 = m.G1
	if n != 0 {
		goto ah
	}
	b9 = 24961
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dz = m.G24
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b8+48057, b+32)
	a = m.M
	T = n
	U = b6
	V = b7
	goto j
r:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	D = bc
	E = be
	goto d
X:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aj
	}
	k = d
	l = 412
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	A = a4
	B = ah
	goto q
ak:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
al:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a3 {
		A = L
		B = ag
		goto q
	}
	a4 = L
	a5 = a3
	ah = ag
	goto p
o:
	if z < 3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G24
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+94881, b)
	a = m.M
	k = d
	l = 412
	goto b
W:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 2 {
		goto ak
	}
	z = aY
	goto o
am:
	aZ = 412
	if z < 0 {
		k = d
		l = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	a0 = m.G1
	if z == 1 {
		goto an
	}
	a1 = 24961
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + a1
	cL = m.G24
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a0+48057, b+16)
	a = m.M
	k = d
	l = aZ
	goto b
an:
	a1 = 95378
	goto ao
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	n = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		b3 = 0
		goto w
	}
	C = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		b3 = 1
		goto w
	}
	cP = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn3588(m, cP, 2)
	a = m.M
	if !(0 <= cQ) {
		W = n
		X = 412
		Y = C
		Z = f
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		D = n
		E = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		D = n
		E = C
		goto d
	}
	bc = n
	bd = f
	be = C
	goto r
Z:
	bf = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aa
	}
	c = 413
	goto a
z:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bU == 0 {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
aq:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[47])))
	J = m.Env.PyObject_VectorcallMethod(m, dx, b+52, int32(-2147483647), ap)
	a = m.M
	Fn3455(m, R)
	a = m.M
	S = 415
	if J == ap {
		c = S
		goto a
	}
	aq = 0
	Fn3505(m, J, aq, aq, aq)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		c = S
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
ag:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[52])))
	bq = Fn3598(m, v, de)
	a = m.M
	if 0 <= bq {
		goto ar
	}
	k = v
	l = 418
	goto b
h:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[49])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto as
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aj, bn)
	a = m.M
	h = c7
at:
	if h != 0 {
		goto au
	}
	c = 414
	goto a
ab:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bi = bh
		goto ac
	}
	c = 413
	goto a
ad:
	bj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ae
	}
	c = 413
	goto a
as:
	c8 = m.Env.PyObject_GetAttr(m, aj, bn)
	a = m.M
	h = c8
	goto at
au:
	c9 = m.G12
	if h == c9 {
		goto B
	}
	da = m.G11
	if h == da {
		goto B
	}
	db = m.G5
	if h != db {
		goto av
	}
B:
	dc = m.G12
	bU = base.B2i32(h == dc)
	goto z
av:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bp {
		bU = bp
		goto z
	}
	k = h
	l = 414
	goto b
ar:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if bq == 0 {
		goto aw
	}
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[49])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bu == 0 {
		goto ax
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ak, bt)
	a = m.M
	i = dh
ay:
	if i != 0 {
		goto az
	}
	c = 419
	goto a
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bL == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[47])))
	I = m.Env.PyObject_VectorcallMethod(m, dv, b+52, int32(-2147483647), an)
	a = m.M
	Fn3455(m, P)
	a = m.M
	Q = 420
	if I == an {
		c = Q
		goto a
	}
	ao = 0
	Fn3505(m, I, ao, ao, ao)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		c = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = Q
	goto a
aw:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	o = Fn3467(m, do)
	a = m.M
	if o != 0 {
		goto aC
	}
	c = 423
	goto a
ax:
	di = m.Env.PyObject_GetAttr(m, ak, bt)
	a = m.M
	i = di
	goto ay
az:
	dj = m.G12
	if i == dj {
		goto F
	}
	dk = m.G11
	if i == dk {
		goto F
	}
	dl = m.G5
	if i != dl {
		goto aD
	}
F:
	dm = m.G12
	bL = base.B2i32(i == dm)
	goto D
aD:
	bv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bv {
		bL = bv
		goto D
	}
	k = i
	l = 419
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = m.G21
	if dp == dq {
		goto aE
	}
	w = o
	bA = b + 56
	bB = -2147483648
	O = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	dr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	dt = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[51])))
	if p == 0 {
		bJ = w
		bK = O
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
aH:
	bD = m.Env.PyObject_Vectorcall(m, w, bA, bB, p)
	a = m.M
	Fn3455(m, O)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if bD != 0 {
		t = bD
		goto c
	}
	bI = 0
	bJ = bI
	bK = bI
aG:
	T = bJ
	U = 423
	V = bK
	goto j
aE:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	w = al
	bA = b + 52
	bB = 1
	O = am
	goto aF
aA:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		t = bR
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	t = bT
	goto c
ap:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		t = b0
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	t = b2
	goto c
ah:
	b9 = 95378
	goto ai
}
func Fn5343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, ce, b, aH, aI, ag, ah, aJ, ai, aK, aj, aL, ak, cf, cg, aM int32
	var G, aN, H, ch, al, ci, I, aO, am, an, aP, ao, aQ, J, aR, s int32
	var cj, aS, aT, ck, cl, cm, d, f, cn, K, c, aU, co, ap, cp, t int32
	var aV, aW, aX, cq, cr, cs, aY, L, ct, u, aq, aZ, N, cu, ar, j int32
	var cv, a0, as, a1, at, a2, cw, o, p, q, a3, a4, v, a5, a6, a7 int32
	var a8, a9, ba, bb, cx, cy, cz, cA, cB, bc, cC, cD, cE, au, bd, cF int32
	var O, cG, cH, w, be, cI, bf, bg, x, bh, h, bi, cJ, cK, bj, bk int32
	var bl, P, av, bm, cL, bn, aw, ax, Q, k, g, l, e, cM, cN, bo int32
	var cO, ay, bp, az, bq, br, aA, R, aB, bs, cP, cQ, cR, bt, bu, bv int32
	var S, bw, bx, by, bz, cS, cT, r, y, bA, bB, aC, aD, bC, bD, n int32
	var i, T, U, aE, bE, bF, bG, bH, bI, bJ, cU, z, A, B, V, bK int32
	var bL, aF, aG, bM, bN, bO, W, bP, bQ, X, bR, bS, bT, C, D, E int32
	var bU, bV, bW, bX, bY, bZ, Y, b0, b1, Z, b2, b3, aa, b4, b5, b6 int32
	var ab, cV, cW, cX, ac, b7, b8, ad, b9, ca, ae, cb, cc, cd, F int32
	var cY, cZ int64
	_, _, _, _ = cj, cm, cB, cX
	af = 0
	ce = m.G0
	b = ce - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aH = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == af {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto h
	}
	if ag == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60514
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	cj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	aS = s + 7248
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 2 {
		goto T
	}
	aT = 3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, s+94797, b)
	a = m.M
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ca
	if ca != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	cd = m.G1
	Fn5134(m, cd+60504, 237, cd+2003)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 60514
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 24961
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ab+94797, b+48)
	a = m.M
	goto h
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	c = m.Env.PyObject_GetIter(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto V
	}
	aF = K
	aG = 251
D:
	bM = 0
	bN = aF
	bO = aG
W:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	bT = m.G1
	Fn5134(m, bT+60504, bO, bT+2003)
	a = m.M
	C = bM
	D = bN
	E = 0
X:
	if c == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if D == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		F = E
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		F = E
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		F = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	F = E
	goto d
y:
	switch l2 + -2 {
	case 0:
		am = af
		goto E
	case 1:
		goto Y
	default:
		goto Q
	}
z:
	ak = 0
	cf = m.G1
	cg = Fn5294(m, l3, l1+l2<<2, b+80, ak, b+104, l2, ag, cf+60514, ak)
	a = m.M
	if cg < ak {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM != 0 {
		H = aM
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = G
Z:
	if 1 < uint32(l2) {
		d = H
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if ch == 0 {
		b6 = l2
		goto C
	}
	al = l2 + 1
	if al == 2 {
		d = H
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+104+al<<2)))
	if ci == 0 {
		b6 = al
		goto C
	}
	d = H
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	goto z
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto A
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	goto B
E:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	if am != 0 {
		d = am
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	d = J
	goto a
Y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	am = I
	goto E
R:
	aS = s + 7675
	goto S
T:
	aT = 2
	goto U
V:
	aU = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[55])))
	ap = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[56])))
	cp = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, co, ap, cp)
	a = m.M
	if t == 0 {
		goto ai
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if aV < 1073741824 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d == t {
		goto r
	}
F:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
	h = d
b:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G30
	if bi == cJ {
		goto ak
	}
	cK = m.G31
	if bi != cK {
		goto al
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		aw = c
		ax = bj
		Q = bj
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
	bl = 0
	aw = c
	ax = bl
	Q = bl
G:
	k = 0
	g = aw
	l = ax
	e = h
am:
	if Q != 0 {
		goto an
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cN = m.G30
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cM != cN {
		goto ao
	}
	if bo <= l {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cO+l<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bp < 1073741824 {
		br = bp
		aA = ay
		goto H
	}
	R = ay
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	S = R
	bw = l + 1
ap:
	if k == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
aq:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cT = m.G21
	if cS == cT {
		goto ar
	}
	n = f
	i = 0
	T = -2147483646
	U = b + 84
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aE = Fn5122(m, n, U, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	if i == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if aE != 0 {
		goto as
	}
	z = S
	A = e
	B = 263
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	bM = z
	bN = A
	bO = B
	goto W
r:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ar = cu
at:
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	if j == 0 {
		goto au
	}
	cv = m.G5
	if j != cv {
		goto av
	}
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a0 != 0 {
		ar = a0
		goto at
	}
	as = 0
	o = as
	p = as
	q = as
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	if a4 == 0 {
		goto ax
	}
	v = m.T0[a4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if v != 0 {
		goto ay
	}
	Fn5344(m)
	a = m.M
az:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	cC = m.G25
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = Fn5124(m, N, cD)
	a = m.M
	if cE != 0 {
		goto aA
	}
	x = 255
g:
	Fn5125(m, N, p, o, q)
	a = m.M
	z = bc
	A = 0
	B = x
	goto f
K:
	if 1073741823 < aq {
		goto L
	}
	aZ = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != u {
		goto F
	}
	goto r
ai:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto M
	}
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aX, cr)
	a = m.M
	if cs != 0 {
		goto aB
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	aF = aY
	aG = 253
	goto D
aj:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	u = t
	aq = aW
	goto K
M:
	L = Fn5132(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	if L != 0 {
		goto aC
	}
	aF = K
	aG = 253
	goto D
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	u = L
	aq = ct
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != u {
		goto F
	}
	goto r
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
aD:
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
aE:
	cw = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	o = j
	p = at
	q = cw
	goto aw
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = m.G1
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+32630, b+32)
	a = m.M
	goto az
ay:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	if p == a5 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if q == 0 {
		h = v
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		h = v
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		h = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = v
	goto b
aA:
	au = m.G1
	Fn5134(m, au+60504, 255, au+2003)
	a = m.M
	Fn5345(m, N, b+124, b+120, b+116)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	cF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	O = 257
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	w = Fn5122(m, cH, b+84, -2147483647)
	a = m.M
	if w == bd {
		x = O
		goto g
	}
	be = 0
	cI = m.G5
	Fn5167(m, w, be, be, cI)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		x = O
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		x = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = O
	goto g
al:
	P = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	av = 0
	bm = 262
	if P == av {
		z = av
		A = h
		B = bm
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	if bn == 0 {
		z = av
		A = h
		B = bm
		goto f
	}
	aw = P
	ax = -1
	Q = bn
	goto G
e:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
aF:
	C = k
	D = e
	E = e
	goto X
an:
	aB = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB != 0 {
		S = aB
		bw = l
		goto ap
	}
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto e
	}
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = Fn5158(m, bs, cQ)
	a = m.M
	if cR != 0 {
		goto aG
	}
	z = k
	A = e
	B = 262
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
	R = aA
	goto I
ao:
	if bo <= l {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+l<<2+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bq {
		R = az
		goto I
	}
	br = bq
	aA = az
	goto H
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ar:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bA + 1
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bB + 1
aI:
	aC = 3
	aD = b + 80
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		n = y
		i = r
		T = aC
		U = aD
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		n = y
		i = r
		T = aC
		U = aD
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = y
	i = r
	T = aC
	U = aD
	goto t
as:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = S
	g = cU
	l = bw
	e = aE
	goto am
}
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bZ, b, ao, F, ap, S, aq, T, ar, U, as, b0, b1, V, at int32
	var W, au, X, av, G, b2, b3, b4, b5, b6, aw, ax, Y, Z, b7, aa int32
	var ab, p, q, b8, b9, ca, cb, ay, az, H, f, ac, ad, aA, cc, aB int32
	var aC, r, cd, ce, aD, aE, aF, aG, aH, c, aI, aJ, cf, cg, ch, ae int32
	var aK, aL, aM, aN, ci, af, cj, w, aO, aP, ck, cl, cm, aQ, i, cn int32
	var aR, co, aS, cp, cq, g, aT, aU, x, cr, cs, ag, ah, aV, aW, aX int32
	var aY, y, aZ, s, a0, t, a1, a2, a3, a4, a5, a6, a7, a8, ct, cu int32
	var cv, a9, ai, cw, ba, cx, cy, j, cz, cA, bb, cB, bc, cC, cD, cE int32
	var cF, k, bd, u, be, bf, bg, bh, cG, bi, bj, bk, aj, bl, bm, bn int32
	var bo, bp, bq, br, cH, bs, ak, cI, bt, cJ, cK, n, cL, bu, bv, bw int32
	var al, bx, by, v, bz, cM, cN, bA, bB, bC, z, cO, cP, cQ, cR, h int32
	var cS, am, bD, A, B, C, bE, bF, I, J, bG, bH, d, e, bI, l int32
	var o, bJ, bK, K, bL, bM, L, bN, bO, N, bP, bQ, D, O, cT, cU int32
	var cV, P, bR, bS, Q, bT, bU, R, bV, bW, bX, E int32
	var cW, cX, bY int64
	_, _, _ = b4, cd, cV
	an = 0
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == an {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto q
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 32311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 24961
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+94797, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	bX = m.G1
	Fn5477(m, bX+32293, 414, bX+3391)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 32311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 24961
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+94797, b+32)
	a = m.M
	goto c
R:
	D = q + 2
	goto b
S:
	D = q + 3
	goto b
T:
	D = l2 + Z
	goto b
f:
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[60])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[61])))
	if aA < 1 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cc != 20 {
		goto t
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61]))) = aC
	r = *(*int32)(unsafe.Add(a, uint32(aB+858884+aC<<2)+1736))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(r))) = bY
	cd = m.Env.PyObject_Init(m, r, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	c = r
U:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
W:
	cf = m.G5
	cg = m.G11
	ch = m.G12
	ae = base.B2i32(f == ch)
	aK = ae | (base.B2i32(f == cg) | base.B2i32(f == cf))
k:
	if aK != 0 {
		aM = ae
		goto u
	}
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto u
	}
	d = 421
	e = c
a:
	bI = m.G1
	Fn5477(m, bI+32293, d, bI+3391)
	a = m.M
	l = 0
	o = e
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		E = l
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		E = l
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		E = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = l
	goto e
w:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ab = l2
		goto X
	}
	Y = b + 80 + l2<<2
	Z = 0
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b7 == 0 {
		goto T
	}
	aa = Z + 1
	if ax^aa != 3 {
		Y = Y + 4
		Z = aa
		goto Y
	}
	ab = l2 + aa
X:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 80 + ab<<2
	q = ab
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b8 == 0 {
		D = q
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b9 != 0 {
		goto aa
	}
	D = q + 1
	goto b
O:
	b5 = m.G1
	b6 = Fn5627(m, l3, ap, b+64, b+80, l2, F, b5+32311)
	a = m.M
	if b6 < 0 {
		goto c
	}
	goto w
q:
	if l2 != 3 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto f
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	b0 = m.G1
	b1 = Fn5627(m, l3, ap, b+64, b+80, l2, F, b0+32311)
	a = m.M
	if b1 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ca == 0 {
		goto R
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cb == 0 {
		goto S
	}
	ay = q + 4
	if ay != 3 {
		p = p + 16
		q = ay
		goto Z
	}
	goto f
t:
	ce = *(*int32)(unsafe.Add(a, uint32(H)+152))
	aD = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if aD != 0 {
		c = aD
		goto U
	}
	aE = 414
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		d = aE
		e = aF
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	d = aE
	e = aH
	goto a
x:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		d = I
		e = c
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		d = I
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	e = c
	goto a
n:
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		d = C
		e = c
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		d = C
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = C
	e = c
	goto a
o:
	if aK != 0 {
		br = ae
		goto y
	}
	bq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bq {
		br = bq
		goto y
	}
	d = 423
	e = c
	goto a
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bp = 422
	if k == 0 {
		d = bp
		e = c
		goto a
	}
	B = k
	C = bp
	goto n
u:
	if aM == 0 {
		goto o
	}
	aN = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62])))
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[63])))
	cj = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ci, af, cj)
	a = m.M
	if w == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		i = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	i = w
A:
	cn = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[64])))
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aS == 0 {
		goto aj
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, i, aR)
	a = m.M
	g = cp
ak:
	if g != 0 {
		goto al
	}
	I = 421
	J = i
	goto x
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto B
	}
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aP, cl)
	a = m.M
	if cm != 0 {
		goto am
	}
	d = 421
	e = c
	goto a
B:
	aQ = Fn5484(m, af)
	a = m.M
	if aQ != 0 {
		i = aQ
		goto A
	}
	d = 421
	e = c
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aj:
	cq = m.Env.PyObject_GetAttr(m, i, aR)
	a = m.M
	g = cq
	goto ak
al:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	x = Fn5667(m, f, -1, 1)
	a = m.M
	if x == 0 {
		B = g
		C = 421
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G21
	if cr == cs {
		goto an
	}
	y = g
	aZ = -2147483647
	s = 0
	a0 = b + 68
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	t = Fn5470(m, y, a0, aZ)
	a = m.M
	if s == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if t != 0 {
		goto ap
	}
	d = 421
	e = c
	goto a
an:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV + 1
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	y = ag
	aZ = 2
	s = ah
	a0 = b + 64
	goto ao
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ct = m.G5
	if t != ct {
		goto o
	}
as:
	cv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[65])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if ba == 0 {
		goto at
	}
	cx = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ai, a9)
	a = m.M
	j = cx
au:
	if j != 0 {
		goto av
	}
	d = 422
	e = c
	goto a
G:
	cu = m.G5
	if t != cu {
		goto o
	}
	goto as
at:
	cy = m.Env.PyObject_GetAttr(m, ai, a9)
	a = m.M
	j = cy
	goto au
av:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G30
	if cz != cA {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bb <= cB>>1 {
		goto ax
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+bc<<2)))
	k = cD
H:
	if k == 0 {
		goto I
	}
	bd = 0
	u = Fn5673(m, j, k, bd)
	a = m.M
	if u == bd {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = Fn5673(m, cG, u, 1)
	a = m.M
	if bi != 0 {
		goto ay
	}
	I = 422
	J = u
	goto x
aw:
	cF = Fn5689(m, f)
	a = m.M
	k = cF
	goto H
ax:
	cE = Fn5688(m, f)
	a = m.M
	k = cE
	goto H
I:
	goto ah
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto k
y:
	if br == 0 {
		goto h
	}
	cH = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[65])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bt == 0 {
		goto az
	}
	cJ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, ak, bs)
	a = m.M
	n = cJ
aA:
	if n != 0 {
		goto aB
	}
	d = 424
	e = c
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bA = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	if bA != 0 {
		goto aD
	}
	d = 426
	e = c
	goto a
az:
	cK = m.Env.PyObject_GetAttr(m, ak, bs)
	a = m.M
	n = cK
	goto aA
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = Fn5673(m, cL, n, 1)
	a = m.M
	if bu == 0 {
		B = n
		C = 424
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto h
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	h = Fn5468(m, z+722012, 0, cO, c, cP, cQ, cR)
	a = m.M
	if h == 0 {
		d = 428
		e = c
		goto a
	}
	cS = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = am
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
aE:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= A {
		l = h
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	if A == 1073741823 {
		l = h
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		l = h
		o = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = h
	o = c
	goto g
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, b, aJ, ck, J, aK, af, aL, ag, aM, ah, cl, cm, ai, aN, aj int32
	var aO, K, cn, co, cp, ak, cq, cr, aP, al, am, aQ, cs, aR, aS, an int32
	var v, w, ct, cu, cv, cw, aT, g, L, r, aU, cx, cy, s, aV, aW int32
	var cz, cA, e, ao, aX, aY, aZ, a0, ap, c, cB, a1, cC, cD, cE, a2 int32
	var cF, cG, a3, cH, a4, a5, a6, a7, t, a8, cI, cJ, aq, ar, a9, ba int32
	var cK, N, O, B, as, at, f, bb, bc, bd, o, P, cL, d, be, bf int32
	var bg, bh, au, av, cM, Q, C, bi, D, bj, bk, cN, p, bl, bm, bn int32
	var bo, cO, cP, u, bp, aw, bq, br, bs, bt, bu, bv, bw, ax, bx, by int32
	var bz, cQ, cR, q, bA, bB, cS, cT, n, bC, ay, bD, bE, bF, cU, cV int32
	var cW, cX, bG, bH, bI, bJ, bK, cY, az, aA, aB, R, S, cZ, c0, c1 int32
	var c2, c3, bL, bM, bN, bO, bP, bQ, T, bR, c4, c5, bS, U, V, E int32
	var W, X, Y, bT, bU, h, i, j, k, l, bV, bW, x, y, z, F int32
	var bX, bY, aC, bZ, b0, c6, aD, aE, b1, b2, b3, b4, A, aF, aG, b5 int32
	var b6, aH, aI, b7, Z, G, b8, b9, aa, ca, cb, ab, cc, cd, H, ac int32
	var c7, c8, c9, ad, ce, cf, ae, cg, ch, ci, I int32
	var da int64
	_, _, _, _ = cp, cE, c3, c9
	cj = m.G0
	b = cj - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	da = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto s
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 16804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24961
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, K+94797, b+32)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto j
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	ci = m.G1
	Fn6298(m, ci+16780, 201, ci+1266)
	a = m.M
	I = 0
e:
	m.G0 = b + 128
	return I
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 16804
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac + 24961
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ac+94797, b+64)
	a = m.M
	goto c
T:
	H = v + 2
	goto b
U:
	H = v + 3
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	if L == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 2
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	s = m.Env.PyObject_VectorcallMethod(m, cy, b+96, int32(-2147483647), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if s != 0 {
		goto V
	}
	aH = g
	aI = 211
v:
	b7 = m.G1
	Fn6298(m, b7+16780, aI, b7+1266)
	a = m.M
	Z = aH
	G = 0
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		I = G
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		I = G
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		I = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = G
	goto e
x:
	aP = (2 - l2) & 3
	if aP == 0 {
		an = l2
		goto X
	}
	al = l2
	am = b + 112 + l2<<2
	aQ = aP
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	if cs == 0 {
		H = al
		goto b
	}
	aR = al + 1
	aS = aQ + -1
	if aS != 0 {
		al = aR
		am = am + 4
		aQ = aS
		goto Y
	}
	an = aR
X:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = an
	w = b + 112 + an<<2
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if ct == 0 {
		H = v
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cu != 0 {
		goto aa
	}
	H = v + 1
	goto b
Q:
	ak = 0
	cq = m.G1
	cr = Fn6398(m, l3, aK, b+96, ak, b+112, l2, J, cq+16804, ak)
	a = m.M
	if cr < ak {
		goto c
	}
	goto x
r:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	goto f
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = 0
	cl = m.G1
	cm = Fn6398(m, l3, aK, b+96, ah, b+112, l2, J, cl+16804, ah)
	a = m.M
	if cm < ah {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
R:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	goto s
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cv == 0 {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cw == 0 {
		goto U
	}
	aT = v + 4
	if aT != 2 {
		v = aT
		w = w + 16
		goto Z
	}
	goto f
V:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[74])))
	e = m.Env.PyNumber_Add(m, s, cA)
	a = m.M
	if e != 0 {
		goto af
	}
	ao = 0
	U = ao
	V = ao
	E = s
	W = ao
	X = g
	Y = 211
y:
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto z
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if W == 0 {
		x = U
		y = V
		z = X
		F = Y
		goto g
	}
	h = U
	i = V
	j = W
	k = X
	l = Y
a:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		x = h
		y = i
		z = k
		F = l
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		x = h
		y = i
		z = k
		F = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = h
	y = i
	z = k
	F = l
g:
	bX = m.G1
	Fn6298(m, bX+16780, F, bX+1266)
	a = m.M
	if y == 0 {
		goto ag
	}
	aC = y
	bZ = x
	b0 = z
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = c6
	aE = aC
	b1 = 0
	b2 = bZ
	b3 = b0
ai:
	if 1073741823 < aD {
		goto A
	}
	b4 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	A = b2
	aF = b1
	aG = b3
B:
	if A == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	Z = aG
	G = aF
	goto W
m:
	bY = m.G1
	Fn6298(m, bY+16780, 215, bY+1266)
	a = m.M
	aC = c
	bZ = 0
	b0 = e
	goto ah
af:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	ap = m.Env.PyObject_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	if ap == -1 {
		aH = e
		aI = 212
		goto v
	}
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		aH = e
		aI = 213
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cB = m.G5
	if r == cB {
		a1 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = a1 + 13670
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, a1+95018, b)
		a = m.M
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = m.G9
	cG = m.G1
	if a2 == cF {
		goto aj
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[75])))
	cH = m.G32
	if a2 != cH {
		goto ak
	}
aj:
	a4 = m.Env.PyDict_Size(m, r)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		B = r
		as = a4
		at = 1
		goto E
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + a6
	B = r
	as = a4
	at = a6
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		goto m
	}
	f = B
	bb = as
	bc = at
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	o = bd
	P = 1
n:
	cL = Fn6281(m, f, bb, b+120, b+124, 0, bc)
	a = m.M
	switch cL + 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if o == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = 216
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if av == bg {
		R = au
		S = bh
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if cM == 0 {
		R = au
		S = bh
		goto h
	}
	Q = 216
	C = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if C == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bi = m.G5
	D = m.Env.PySlice_New(m, bi, C, bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	if D == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	p = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if p == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
ao:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	u = m.Env.PyObject_VectorcallMethod(m, cP, b+96, int32(-2147483647), bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto p
	}
	aw = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		br = aw
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto p
	}
	br = bq
ap:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if u == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bt = Fn6411(m, u, e)
	a = m.M
	if 0 <= bt {
		goto aq
	}
	U = d
	V = c
	E = u
	W = f
	X = e
	Y = 216
	goto y
H:
	f = t
	bb = 0
	bc = a7
	goto al
ak:
	if a3 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	a7 = 0
	t = m.Env.PyObject_VectorcallMethod(m, a3, b+96, int32(-2147483647), a7)
	a = m.M
	if t != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto m
i:
	B = N
	as = O
	at = 0
	goto E
ar:
	cK = m.Env.PyObject_GetIter(m, r)
	a = m.M
	N = cK
	O = 0
	goto i
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cI = m.G31
	if a8 == cI {
		goto H
	}
	cJ = m.G30
	if a8 == cJ {
		goto H
	}
	aq = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ar = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		N = aq
		O = ar
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		N = aq
		O = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	N = aq
	O = ar
	goto i
at:
	bS = 221
	if f != 0 {
		h = d
		i = c
		j = f
		k = e
		l = bS
		goto a
	}
	x = d
	y = c
	z = e
	F = bS
	goto g
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bQ <= T {
		goto J
	}
	if T <= bQ>>1 {
		goto J
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c4+T<<2))) = d
	o = d
	P = 0
	goto n
K:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = 1
	if (P|base.B2i32(bL == bO))&bP != 0 {
		o = d
		P = bP
		goto n
	}
	goto I
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = m.G1
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, c0+58379, b+16)
	a = m.M
	h = d
	i = c
	j = f
	k = e
	l = S
	goto a
M:
	if aA == 0 {
		h = az
		i = c
		j = f
		k = e
		l = aB
		goto a
	}
	U = az
	V = c
	E = aA
	W = f
	X = e
	Y = aB
	goto y
am:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	az = o
	aA = cY
	aB = 215
	goto M
an:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ <= 1073741823 {
		goto av
	}
	A = o
	aF = c
	aG = e
	goto B
aq:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bt != 0 {
		goto I
	}
	bw = 218
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if bx == 0 {
		R = ax
		S = bw
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		R = ax
		S = bw
		goto h
	}
	bz = 218
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[76])))
	q = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	if q == 0 {
		h = d
		i = c
		j = f
		k = e
		l = bz
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bA + 1
aw:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	n = m.Env.PyObject_VectorcallMethod(m, cT, b+96, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto q
	}
	ay = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		bE = ay
		goto ax
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD
ax:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if n == 0 {
		h = d
		i = c
		j = f
		k = e
		l = bz
		goto a
	}
	cU = m.G12
	if n == cU {
		goto P
	}
	cV = m.G11
	if n == cV {
		goto P
	}
	cW = m.G5
	if n != cW {
		goto ay
	}
P:
	cX = m.G12
	bL = base.B2i32(n == cX)
	goto K
ay:
	bG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bG {
		bL = bG
		goto K
	}
	az = d
	aA = n
	aB = 218
	goto M
av:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	aD = bK
	aE = c
	b1 = c
	b2 = o
	b3 = e
	goto ai
J:
	c5 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if c5 != -1 {
		o = d
		P = 0
		goto n
	}
	goto at
ag:
	A = x
	aF = 0
	aG = z
	goto B
}
func Fn7263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b5, b, h, an, b6, ab, ac, ao, b7, b8, ap, b9, aq, ca, ar int32
	var ad, cb, O, cc, cd, ce, P, as, at, ae, au, cf, av, cg, aw, w int32
	var ax, Q, x, ay, ch, az, aA, A, ci, R, cj, ck, cl, cm, aB, aC int32
	var aD, aE, aF, c, aG, cn, y, co, cp, cq, cr, aH, aI, cs, af, ct int32
	var cu, S, cv, cw, B, ag, aJ, aK, C, cx, cy, cz, cA, aL, aM, ah int32
	var aN, cB, aO, cC, ai, cD, D, aP, aQ, cE, cF, cG, aR, j, cH, aS int32
	var cI, aT, cJ, cK, g, aU, aV, i, cL, aW, cM, aX, aj, ak, cN, cO int32
	var aY, cP, cQ, cR, cS, aZ, k, a0, a1, a2, a3, E, z, al, a4, a5 int32
	var a6, cT, am, cU, F, a7, a8, cV, cW, cX, a9, l, cY, ba, cZ, bb int32
	var c0, c1, f, bc, bd, be, bf, bg, c2, c3, n, bh, bi, bj, T, bk int32
	var c4, bl, bm, q, c5, c6, bn, bo, bp, bq, o, br, bs, c7, G, c8 int32
	var c9, da, db, dc, H, bt, bu, bv, bw, dd, de, bx, by, bz, bA, bB int32
	var bC, bD, I, bE, bF, bG, bH, bI, bJ, bK, r, p, s, t, bL, bM int32
	var J, K, L, bN, bO, u, v, bP, bQ, d, e, bR, U, V, bS, bT int32
	var W, bU, bV, X, bW, bX, bY, bZ, Y, b0, b1, b2, b3, b4, N int32
	var df, Z int64
	_, _, _, _ = ce, ci, cl, c5
	aa = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == aa {
		N = aa
		goto d
	}
	an = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	df = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	if l3 == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto f
	}
	if ab == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 34321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 95378
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, R+94797, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b4 = m.G1
	Fn7008(m, b4+34289, 469, b4+4278)
	a = m.M
	N = aa
d:
	m.G0 = b + 80
	return N
p:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bY {
		N = V
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		N = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	N = V
	goto d
a:
	bR = m.G1
	Fn7008(m, bR+34289, e, bR+4278)
	a = m.M
	U = d
	V = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		y = w
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = cn
S:
	co = m.G12
	if y == co {
		goto s
	}
	cp = m.G11
	if y == cp {
		goto s
	}
	cq = m.G5
	if y != cq {
		goto T
	}
s:
	cr = m.G12
	aI = base.B2i32(y == cr)
U:
	if aI == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cs == 0 {
		goto t
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	S = 483
	cv = m.G24
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	B = Fn7000(m, cw, b+60, -2147483647, af)
	a = m.M
	if B == af {
		d = c
		e = S
		goto a
	}
	ag = 0
	Fn7042(m, B, ag, ag, ag)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		d = c
		e = S
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		d = c
		e = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = c
	e = S
	goto a
u:
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+152))
	aB = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, Q, 0)
	a = m.M
	if aB != 0 {
		c = aB
		goto r
	}
	aC = 469
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		d = aD
		e = aC
		goto a
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	d = aF
	e = aC
	goto a
j:
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[80])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[81])))
	if ay < 1 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ch != 12 {
		goto u
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[81]))) = aA
	A = *(*int32)(unsafe.Add(a, uint32(az+889188+aA<<2)+3724))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	ci = m.Env.PyObject_Init(m, A, Q)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	c = A
	goto r
m:
	if l2 != 1 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	cf = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < av {
		goto W
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = av + 1
W:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	w = aw
	goto j
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
n:
	b7 = m.G1
	b8 = Fn7196(m, l3, l1+l2<<2, b+56, h, b+72, l2, ab, b7+34321, 1)
	a = m.M
	if b8 < 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		ad = ap
		goto X
	}
	b9 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aq {
		goto Y
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	ad = ar
X:
	if l2 != 0 {
		w = ad
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cb != 0 {
		w = ad
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 34321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 95378
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, O+94797, b+32)
	a = m.M
	goto f
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto n
T:
	aH = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto U
	}
	d = c
	e = 482
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = m.G12
	if C == cx {
		goto v
	}
	cy = m.G11
	if C == cy {
		goto v
	}
	cz = m.G5
	if C != cz {
		goto aa
	}
v:
	cA = m.G12
	aM = base.B2i32(C == cA)
ab:
	if aM == 0 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		z = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = cB
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	a6 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[82])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[86])))
	cU = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cT, am, cU)
	a = m.M
	if F == 0 {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		l = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
	l = F
x:
	cY = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[87])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bb == 0 {
		goto ae
	}
	c0 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l, ba)
	a = m.M
	f = c0
af:
	if f != 0 {
		goto ag
	}
	bI = l
	bJ = 485
ah:
	bK = 0
	r = bK
	p = bI
	s = bJ
	t = bK
c:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if r == 0 {
		u = s
		v = t
		goto k
	}
	J = r
	K = s
	L = t
z:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		u = K
		v = L
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		u = K
		v = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = K
	v = L
k:
	if v == 0 {
		d = c
		e = u
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		d = c
		e = u
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		d = c
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = c
	e = u
	goto a
aa:
	aL = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto ab
	}
	d = c
	e = 484
	goto a
ac:
	aO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[82])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[83])))
	cD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ai, cD)
	a = m.M
	if D == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		j = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aP + 1
	j = D
A:
	cH = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[84])))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aT == 0 {
		goto aj
	}
	cJ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	g = cJ
ak:
	if g != 0 {
		goto al
	}
	bI = j
	bJ = 484
	goto ah
ai:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aQ, cF)
	a = m.M
	if cG != 0 {
		goto am
	}
	d = c
	e = 484
	goto a
B:
	aR = Fn7015(m, ai)
	a = m.M
	if aR != 0 {
		j = aR
		goto A
	}
	d = c
	e = 484
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aj:
	cK = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	g = cK
	goto ak
al:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	i = m.Env.PyDict_Copy(m, h)
	a = m.M
	if i == 0 {
		J = g
		K = 484
		L = 0
		goto z
	}
	cL = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[85])))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if aX == 0 {
		goto an
	}
	aj = 484
	ak = 0
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+12646)
	a = m.M
	if cO != 0 {
		r = g
		p = i
		s = aj
		t = ak
		goto c
	}
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aY != 0 {
		k = aY
		goto D
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		r = g
		p = i
		s = aj
		t = ak
		goto c
	}
	cQ = m.G1
	cR = m.G14
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+45831)
	a = m.M
	r = g
	p = i
	s = aj
	t = ak
	goto c
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		z = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	if E == 1073741823 {
		z = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		z = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = k
	goto b
an:
	aZ = m.Env.PyObject_Call(m, g, aW, i)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto D
	}
	r = g
	p = i
	s = 484
	t = 0
	goto c
ad:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto G
	}
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a8, cW)
	a = m.M
	if cX != 0 {
		goto ao
	}
	d = c
	e = 485
	goto a
G:
	a9 = Fn7015(m, am)
	a = m.M
	if a9 != 0 {
		l = a9
		goto x
	}
	d = c
	e = 485
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ae:
	c1 = m.Env.PyObject_GetAttr(m, l, ba)
	a = m.M
	f = c1
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bf + 1
aq:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	n = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if n == 0 {
		J = f
		K = 486
		L = f
		goto z
	}
	bj = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[90])))
	if bk < 1 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if c4 != 32 {
		goto J
	}
	bl = m.G1
	bm = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[90]))) = bm
	q = *(*int32)(unsafe.Add(a, uint32(bl+889188+bm<<2)+3760))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(q))) = Z
	c5 = m.Env.PyObject_Init(m, q, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	o = q
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bs + 1
at:
	c7 = m.G2
	G = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[93])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	H = Fn7207(m, c8, c7+3799, c9, o, da, db, dc)
	a = m.M
	if H == 0 {
		I = o
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bx = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if bx != 0 {
		U = c
		V = bx
		goto p
	}
	d = c
	e = 485
	goto a
l:
	bE = 486
	bF = m.G1
	Fn7008(m, bF+30199, bE, bF+4278)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	r = f
	p = n
	s = bE
	t = f
	goto c
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+152))
	bn = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if bn != 0 {
		o = bn
		goto ar
	}
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		I = bo
		goto l
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	I = bq
	goto l
}
func Fn7331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b1, b, ao, E, ap, U, aq, V, ar, W, as, X, b2, b3, Y int32
	var at, Z, au, aa, av, F, b4, b5, b6, ab, b7, b8, aw, ax, ac, ad int32
	var b9, ae, af, n, o, ca, cb, cc, cd, ay, az, G, ce, cf, aA, cg int32
	var aB, aC, s, ch, ci, aD, aE, aF, aG, aH, d, aI, cj, ag, ck, t int32
	var aJ, aK, cl, cm, cn, aL, h, co, cp, ah, ai, aM, aN, aO, aP, p int32
	var u, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cq, aj, cr, v, aZ, a0 int32
	var cs, ct, cu, a1, i, cv, a2, cw, a3, cx, cy, c, a4, a5, a6, a7 int32
	var cz, ak, cA, w, a8, a9, cB, cC, cD, ba, q, bb, bc, H, al, cE int32
	var cF, cG, bd, be, cH, cI, g, bf, bg, bh, I, bi, cJ, bj, bk, k int32
	var cK, cL, bl, bm, bn, bo, j, bp, bq, cM, x, cN, cO, cP, cQ, cR int32
	var y, br, bs, bt, bu, cS, cT, bv, bw, bx, by, bz, bA, bB, z, J int32
	var bC, bD, bE, r, A, bF, bG, l, bH, am, bI, bJ, bK, e, f, bL int32
	var K, B, bM, bN, L, bO, bP, N, bQ, bR, O, bS, bT, C, P, cU int32
	var cV, cW, Q, bU, bV, R, bW, bX, S, bY, bZ, b0, D int32
	var cX, cY, T int64
	_, _, _, _ = b6, ch, cK, cW
	an = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == an {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto o
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 19574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24961
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+94797, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	b0 = m.G1
	Fn7008(m, b0+19536, 999, b0+4278)
	a = m.M
	D = 0
e:
	m.G0 = b + 96
	return D
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 19574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 24961
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, P+94797, b+32)
	a = m.M
	goto c
P:
	C = o + 2
	goto b
Q:
	C = o + 3
	goto b
R:
	C = l2 + ad
	goto b
f:
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[100])))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[101])))
	if aA < 1 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cg != 12 {
		goto r
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101]))) = aC
	s = *(*int32)(unsafe.Add(a, uint32(aB+889188+aC<<2)+4012))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	ch = m.Env.PyObject_Init(m, s, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	d = s
S:
	aI = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[82])))
	ag = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[102])))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ag, ck)
	a = m.M
	if t == 0 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		h = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
	h = t
s:
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G21
	if co == cp {
		goto U
	}
	p = 0
	u = h
	aQ = b + 68
	aR = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aS = 0
	aT = Fn7000(m, u, aQ, aR, aS)
	a = m.M
	if p == aS {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if aT != 0 {
		goto W
	}
	e = d
	f = 1002
a:
	bL = m.G1
	Fn7008(m, bL+19536, f, bL+4278)
	a = m.M
	K = e
	B = 0
X:
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		D = B
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		D = B
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		D = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = B
	goto e
v:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		af = l2
		goto Y
	}
	ac = b + 80 + l2<<2
	ad = 0
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b9 == 0 {
		goto R
	}
	ae = ad + 1
	if ax^ae != 3 {
		ac = ac + 4
		ad = ae
		goto Z
	}
	af = l2 + ae
Y:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + af<<2
	o = af
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if ca == 0 {
		C = o
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cb != 0 {
		goto ab
	}
	C = o + 1
	goto b
M:
	ab = 0
	b7 = m.G1
	b8 = Fn7196(m, l3, ap, b+64, ab, b+80, l2, E, b7+19574, ab)
	a = m.M
	if b8 < ab {
		goto c
	}
	goto v
o:
	if l2 != 3 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto f
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = 0
	b2 = m.G1
	b3 = Fn7196(m, l3, ap, b+64, X, b+80, l2, E, b2+19574, X)
	a = m.M
	if b3 < X {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto p
N:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto q
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cc == 0 {
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cd == 0 {
		goto Q
	}
	ay = o + 4
	if ay != 3 {
		n = n + 16
		o = ay
		goto aa
	}
	goto f
r:
	ci = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aD = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aD != 0 {
		d = aD
		goto S
	}
	aE = 999
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		e = aF
		f = aE
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	e = aH
	f = aE
	goto a
T:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto w
	}
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aK, cm)
	a = m.M
	if cn != 0 {
		goto ai
	}
	e = d
	f = 1002
	goto a
w:
	aL = Fn7015(m, ag)
	a = m.M
	if aL != 0 {
		h = aL
		goto s
	}
	e = d
	f = 1002
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	p = ai
	u = ah
	aQ = b + 64
	aR = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	aY = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[82])))
	aj = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[86])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aj, cr)
	a = m.M
	if v == 0 {
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		i = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
	i = v
y:
	cv = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[87])))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if a3 == 0 {
		goto am
	}
	cx = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, i, a2)
	a = m.M
	c = cx
an:
	if c != 0 {
		goto ao
	}
	r = i
	A = 1003
l:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if c == 0 {
		e = d
		f = A
		goto a
	}
	l = A
m:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		e = d
		f = l
		goto a
	}
	am = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		bJ = am
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		e = d
		f = l
		goto a
	}
	bJ = bI
ap:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		e = d
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = d
	f = l
	goto a
al:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto A
	}
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, a0, ct)
	a = m.M
	if cu != 0 {
		goto aq
	}
	e = d
	f = 1003
	goto a
A:
	a1 = Fn7015(m, aj)
	a = m.M
	if a1 != 0 {
		i = a1
		goto y
	}
	e = d
	f = 1003
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
am:
	cy = m.Env.PyObject_GetAttr(m, i, a2)
	a = m.M
	c = cy
	goto an
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
ar:
	a7 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[82])))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[103])))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ak, cA)
	a = m.M
	if w == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		q = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a8 + 1
	q = w
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bb = b + 68
	bc = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[104])))
	al = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[105])))
	if al != cE {
		goto at
	}
	bd = 24
au:
	be = *(*int32)(unsafe.Add(a, uint32(H+bd)))
	if be == 0 {
		goto D
	}
	cH = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, bb, -2147483646, 0)
	a = m.M
	g = cH
av:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if g != 0 {
		goto aw
	}
	l = 1004
	goto m
as:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto F
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a9, cC)
	a = m.M
	if cD != 0 {
		goto ax
	}
	l = 1004
	goto m
F:
	ba = Fn7015(m, ak)
	a = m.M
	if ba != 0 {
		q = ba
		goto C
	}
	l = 1004
	goto m
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
D:
	cI = m.Env.PyObject_VectorcallDict(m, H, bb, int32(-2147483646), int32(0))
	a = m.M
	g = cI
	goto av
at:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al)+85)))
	if cF&8 == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)+28))
	bd = cG
	goto au
aw:
	bh = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[106])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[107])))
	if bi < 1 {
		goto G
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cJ != 32 {
		goto G
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[107]))) = bk
	k = *(*int32)(unsafe.Add(a, uint32(bj+889188+bk<<2)+4048))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(k))) = T
	cK = m.Env.PyObject_Init(m, k, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	j = k
ay:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
az:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aA:
	cM = m.G2
	x = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	y = Fn7207(m, cN, cM+3804, cO, j, cP, cQ, cR)
	a = m.M
	if y == 0 {
		z = j
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bv = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483646), int32(0))
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if bv != 0 {
		K = d
		B = bv
		goto X
	}
	e = d
	f = 1003
	goto a
n:
	J = 1004
	bC = m.G1
	Fn7008(m, bC+29575, J, bC+4278)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		r = g
		A = J
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		r = g
		A = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = g
	A = J
	goto l
G:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+152))
	bl = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if bl != 0 {
		j = bl
		goto ay
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		z = bm
		goto n
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	z = bo
	goto n
}
func Fn7343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, aw, S, cw, cx, cy, q, ad, cz, cA, cB, cC, ae, r, af int32
	var ag, ax, cD, cE, cF, ay, az, aA, aB, aC, B, aD, cG, ah, cH, F int32
	var aE, aF, cI, cJ, cK, aG, j, cL, aH, cM, aI, cN, cO, c, aJ, aK int32
	var aL, aM, cP, ai, cQ, G, aN, aO, cR, cS, cT, aP, d, aQ, cU, aj int32
	var cV, H, aR, aS, cW, cX, cY, aT, k, cZ, c0, ak, al, aU, aV, aW int32
	var aX, aY, I, C, aZ, am, J, a0, a1, a2, a3, c1, c2, an, ao, a4 int32
	var a5, a6, a7, a8, D, K, a9, ba, f, bb, bc, bd, be, bf, bg, T int32
	var bh, U, bi, c3, bj, bk, s, c4, c5, bl, bm, bn, bo, t, bp, c6 int32
	var L, c7, c8, c9, da, db, N, bq, br, bs, bt, dc, dd, g, bu, bv int32
	var bw, bx, by, bz, bA, O, bB, bC, bD, bE, de, ap, df, P, bF, bG int32
	var dg, dh, di, bH, l, dj, dk, aq, ar, bI, bJ, bK, bL, bM, bN, E int32
	var Q, bO, p, bP, bQ, bR, bS, dl, bT, dm, bU, dn, do, e, bV, bW int32
	var h, dp, bX, dq, bY, dr, ds, bZ, dt, du, dv, dw, b0, V, b1, b2 int32
	var b3, b4, b5, u, b6, b7, b8, b9, n, o, ca, cb, cc, W, as, at int32
	var cd, ce, X, Y, cf, cg, ch, ci, cj, ck, cl, v, w, x, Z, aa int32
	var ab, cm, cn, R, ac, co, au, y, z, cp, cq, A, cr, cs, ct, cu int32
	var i int32
	var av int64
	_, _ = cy, c4
	cv = m.G0
	b = cv - 32
	m.G0 = b
	if l2 < 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 14244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 24961
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, S+94797, b)
	a = m.M
	i = aw
a:
	m.G0 = b + 32
	return i
R:
	if l3 == 0 {
		goto o
	}
	q = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < q {
		i = q
		goto a
	}
	if ad == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+87)))
	if cA&4 != 0 {
		ae = ad
		goto S
	}
	cB = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if cB == 0 {
		i = q
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ae = cC
S:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		i = q
		goto a
	}
	if ae < 1 {
		B = r
		goto g
	}
	af = l1 + l2<<2
	ag = l3 + 16
	ax = ae
T:
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	cF = m.Env.PyDict_SetItem(m, r, cD, cE)
	a = m.M
	if cF <= -1 {
		goto U
	}
	ay = 4
	az = ax + -1
	if az == 0 {
		B = r
		goto g
	}
	af = af + ay
	ag = ag + ay
	ax = az
	goto T
p:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	i = ct
	goto a
g:
	aD = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[82])))
	ah = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[86])))
	cH = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ah, cH)
	a = m.M
	if F == 0 {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		j = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
	j = F
q:
	cL = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[87])))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aI == 0 {
		goto W
	}
	cN = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	c = cN
X:
	if c != 0 {
		goto Y
	}
	W = j
	as = 1122
	at = 0
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if c != 0 {
		X = as
		Y = at
		goto s
	}
	v = 0
	w = as
	x = at
c:
	if x == 0 {
		R = v
		ac = w
		goto h
	}
	Z = v
	aa = w
	ab = x
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		R = Z
		ac = aa
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn != 0 {
		R = Z
		ac = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = Z
	ac = aa
h:
	co = m.G1
	Fn7008(m, co+14225, ac, co+4278)
	a = m.M
	au = 0
	if R == au {
		A = au
		goto e
	}
	y = R
	z = au
f:
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		A = z
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		A = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	A = z
e:
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		i = A
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		i = A
		goto a
	}
	ct = A
	cu = B
	goto p
o:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC != 0 {
		B = aC
		goto g
	}
	i = 0
	goto a
U:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		i = q
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB == 0 {
		ct = q
		cu = r
		goto p
	}
	i = q
	goto a
t:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	v = ci
	w = ck
	x = cl
	goto c
s:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf <= 1073741823 {
		goto ab
	}
	v = 0
	w = X
	x = Y
	goto c
b:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto u
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	cc = 1123
	if n == 0 {
		X = cc
		Y = o
		goto s
	}
	W = n
	as = cc
	at = o
	goto Z
v:
	b9 = 0
	n = b9
	o = b9
	goto b
ac:
	bE = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[82])))
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[110])))
	df = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, de, ap, df)
	a = m.M
	if P == 0 {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		l = P
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bF + 1
	l = P
w:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dk = m.G21
	if dj == dk {
		goto ae
	}
	bM = -2147483647
	bN = b + 28
	E = 0
	Q = l
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	bO = 0
	p = Fn7000(m, Q, bN, bM, bO)
	a = m.M
	if E == bO {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if p == 0 {
		goto j
	}
	dl = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bU == 0 {
		goto ag
	}
	dn = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, p, bT)
	a = m.M
	e = dn
ah:
	if e == 0 {
		u = p
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	h = m.Env.PyDict_Copy(m, B)
	a = m.M
	if h != 0 {
		goto ai
	}
	Z = g
	aa = 1125
	ab = e
	goto aa
k:
	bB = m.G1
	Fn7008(m, bB+29328, 1123, bB+4278)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		n = f
		o = T
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		n = f
		o = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	n = f
	o = T
	goto b
l:
	bA = m.G1
	Fn7008(m, bA+14225, 1122, bA+4278)
	a = m.M
	A = 0
	goto e
V:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aj
	}
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aF, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aG = Fn7015(m, ah)
	a = m.M
	if aG == 0 {
		goto l
	}
	j = aG
	goto q
W:
	cO = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	c = cO
	goto X
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ak:
	aM = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[82])))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[112])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ai, cQ)
	a = m.M
	if G == 0 {
		goto al
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		d = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN + 1
	d = G
A:
	aQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82])))
	aj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[113])))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aj, cV)
	a = m.M
	if H == 0 {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		k = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
	k = H
B:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c0 = m.G21
	if cZ == c0 {
		goto an
	}
	aY = b + 28
	I = k
	C = 0
	aZ = -2147483648
ao:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	J = Fn7000(m, I, aY, aZ, am)
	a = m.M
	if C == am {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	if J != 0 {
		goto ap
	}
	n = 0
	o = d
	goto b
al:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto aq
	}
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aO, cS)
	a = m.M
	if cT == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aP = Fn7015(m, ai)
	a = m.M
	if aP == 0 {
		goto v
	}
	d = aP
	goto A
am:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto D
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, aS, cX)
	a = m.M
	if cY != 0 {
		goto ar
	}
	n = 0
	o = d
	goto b
D:
	aT = Fn7015(m, aj)
	a = m.M
	if aT != 0 {
		k = aT
		goto B
	}
	n = 0
	o = d
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
an:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
as:
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
at:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	aY = b + 24
	I = ak
	C = al
	aZ = 1
	goto ao
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = m.G21
	if c1 == c2 {
		goto au
	}
	a8 = b + 28
	D = 0
	K = d
	a9 = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	ba = 0
	f = Fn7000(m, K, a8, a9, ba)
	a = m.M
	if D == ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	T = 0
	if f != 0 {
		goto aw
	}
	n = 0
	o = T
	goto b
au:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a8 = b + 24
	D = ao
	K = an
	a9 = 2
	goto av
aw:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[115])))
	if bi < 1 {
		goto I
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c3 != 28 {
		goto I
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[115]))) = bk
	s = *(*int32)(unsafe.Add(a, uint32(bj+889188+bk<<2)+4084))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(s))) = av
	c4 = m.Env.PyObject_Init(m, s, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	t = s
az:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bp + 1
aA:
	c6 = m.G2
	L = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[116])))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[93])))
	da = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117])))
	db = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	N = Fn7207(m, c7, c6+3805, c8, t, c9, da, db)
	a = m.M
	if N == 0 {
		O = t
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = m.Env.PyObject_VectorcallMethod(m, dd, b+24, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if g != 0 {
		goto ac
	}
	goto l
I:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bl = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bl != 0 {
		t = bl
		goto az
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		O = bm
		goto k
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	O = bo
	goto k
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b6 <= 1073741823 {
		goto aB
	}
	v = g
	w = 1125
	x = e
	goto c
j:
	b5 = m.G1
	Fn7008(m, b5+14225, 1125, b5+4278)
	a = m.M
	y = g
	z = 0
	goto f
ad:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aC
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bG, dh)
	a = m.M
	if di == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bH = Fn7015(m, ap)
	a = m.M
	if bH == 0 {
		goto j
	}
	l = bH
	goto w
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ + 1
aE:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bM = 2
	bN = b + 24
	E = ar
	Q = aq
	goto af
ag:
	do = m.Env.PyObject_GetAttr(m, p, bT)
	a = m.M
	e = do
	goto ah
ai:
	dp = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[85])))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+64))
	if bY == 0 {
		goto aF
	}
	dr = m.G1
	ds = m.Env.Py_EnterRecursiveCall(m, dr+12646)
	a = m.M
	if ds != 0 {
		u = h
		goto d
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, e, bX, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		V = bZ
		goto P
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt != 0 {
		u = h
		goto d
	}
	du = m.G1
	dv = m.G14
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetString(m, dw, du+45831)
	a = m.M
	u = h
	goto d
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		y = g
		z = V
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		y = g
		z = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = g
	z = V
	goto f
aF:
	b0 = m.Env.PyObject_Call(m, e, bX, h)
	a = m.M
	if b0 == 0 {
		u = h
		goto d
	}
	V = b0
	goto P
aB:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	b8 = 1125
	if b7 == 0 {
		ci = g
		cj = u
		ck = b8
		cl = e
		goto t
	}
	v = g
	w = b8
	x = e
	goto c
ab:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	ch = 0
	if cg != 0 {
		v = ch
		w = X
		x = Y
		goto c
	}
	ci = ch
	cj = c
	ck = X
	cl = Y
	goto t
}
func Fn8397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aD, cl, N, aE, ab, aF, ac, aG, cm, cn, ad, aH, ae, aI int32
	var O, co, cp, cq, cr, cs, aJ, af, ag, aK, ct, aL, aM, ah, w, x int32
	var cu, cv, cw, cx, aN, cy, aO, d, c, cz, aP, cA, cB, h, ai, aQ int32
	var aR, cC, aS, cD, aT, cE, cF, o, P, aU, aV, aW, aX, aY, aZ, a0 int32
	var cG, aj, C, Q, cH, cI, cJ, a1, g, cK, R, cL, cM, cN, a2, i int32
	var a3, cO, cP, a4, D, cQ, cR, a5, a6, a7, a8, a9, E, ba, bb, bc int32
	var bd, be, cS, cT, F, bf, bg, y, bh, bi, cU, bj, cV, bk, cW, cX int32
	var j, ak, al, cY, bl, cZ, bm, c0, c1, p, bn, bo, bp, bq, br, bs int32
	var c2, am, bt, c3, c4, c5, bu, c6, bv, c7, c8, k, an, ao, c9, bw int32
	var da, bx, db, dc, q, by, bz, bA, bB, bC, bD, dd, ap, bE, de, df int32
	var dg, bF, dh, bG, di, dj, l, aq, ar, dk, bH, dl, bI, dm, dn, r int32
	var bJ, bK, bL, bM, bN, bO, do, as, bP, dp, dq, dr, bQ, ds, bR, dt int32
	var du, n, at, au, dv, bS, dw, bT, dx, dy, s, bU, bV, bW, bX, bY int32
	var bZ, dz, av, b0, dA, dB, dC, aw, b1, dD, dE, b2, b3, b4, b5, b6 int32
	var G, H, I, J, b7, t, u, z, A, B, b8, S, T, U, V, W int32
	var ax, ay, az, aA, aB, aC, b9, ca, e, f, cb, cc, v, X, cd, ce int32
	var K, Y, dF, dG, dH, Z, cf, cg, aa, ch, ci, cj, L int32
	var dI int64
	_, _ = cq, dH
	ck = m.G0
	b = ck - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	dI = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	if l3 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto m
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto n
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 19327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24961
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, O+94797, b)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cj = m.G1
	Fn8063(m, cj+19304, 863, cj+1558)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 19327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 24961
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, Y+94797, b+32)
	a = m.M
	goto e
J:
	K = w + 2
	goto c
K:
	K = w + 3
	goto c
h:
	cy = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[120])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aP == 0 {
		goto L
	}
	cA = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	h = cA
M:
	ai = 896
	aQ = 0
	if h != 0 {
		goto N
	}
	aR = 0
	z = aR
	A = ai
	B = aR
d:
	b8 = 0
	S = b8
	T = b8
	U = z
	V = A
	W = B
k:
	ax = S
	ay = 0
	az = T
	aA = U
	aB = V
	aC = W
o:
	Fn8022(m, ay)
	a = m.M
	Fn8022(m, az)
	a = m.M
	Fn8022(m, ax)
	a = m.M
	Fn8022(m, aC)
	a = m.M
	Fn8022(m, aA)
	a = m.M
	b9 = m.G1
	Fn8063(m, b9+19304, aB, b9+1558)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ca == 0 {
		v = aQ
		goto l
	}
	e = ca
	f = aQ
a:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		v = f
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		v = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = f
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		L = v
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		L = v
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		L = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = v
	goto g
p:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		ah = l2
		goto O
	}
	af = l2
	ag = b + 64 + l2<<2
	aK = aJ
P:
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ct == 0 {
		K = af
		goto c
	}
	aL = af + 1
	aM = aK + -1
	if aM != 0 {
		af = aL
		ag = ag + 4
		aK = aM
		goto P
	}
	ah = aL
O:
	if uint32(l2+1) < 3 {
		goto h
	}
	w = ah
	x = b + 64 + ah<<2
Q:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if cu == 0 {
		K = w
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cv != 0 {
		goto R
	}
	K = w + 1
	goto c
G:
	cr = m.G1
	cs = Fn8248(m, l3, aE, b+80, b+64, l2, N, cr+19327)
	a = m.M
	if cs < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto h
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	cm = m.G1
	cn = Fn8248(m, l3, aE, b+80, b+64, l2, N, cm+19327)
	a = m.M
	if cn < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	goto n
R:
	cw = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cw == 0 {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cx == 0 {
		goto K
	}
	aN = w + 4
	if aN != 2 {
		w = aN
		x = x + 16
		goto Q
	}
	goto h
L:
	cB = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	h = cB
	goto M
N:
	cC = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[120])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aT == 0 {
		goto W
	}
	cE = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	o = cE
X:
	if o != 0 {
		goto Y
	}
	P = 0
	ax = P
	ay = h
	az = P
	aA = P
	aB = ai
	aC = P
	goto o
W:
	cF = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	o = cF
	goto X
Y:
	aU = 0
	aV = Fn8269(m, h, o)
	a = m.M
	if !(aU <= aV) {
		aW = 0
		ax = aW
		ay = h
		az = o
		aA = aU
		aB = ai
		aC = aW
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if aV == 0 {
		goto Z
	}
	cG = m.G1
	aj = 898
	C = 0
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q == C {
		t = C
		u = aj
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[121])))
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cJ = m.G20
	if cI == cJ {
		g = Q
		goto aa
	}
	a1 = Fn8249(m, Q, cH)
	a = m.M
	if a1 == 0 {
		t = C
		u = aj
		goto b
	}
	g = a1
aa:
	cK = m.G1
	R = m.Env.PyObject_Str(m, d)
	a = m.M
	if R == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[121])))
	cM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cN = m.G20
	if cM == cN {
		i = R
		goto ab
	}
	a2 = Fn8249(m, R, cL)
	a = m.M
	if a2 == 0 {
		goto s
	}
	i = a2
ab:
	a3 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	D = 897
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = 25
	a7 = 31
	a8 = 2
	a9 = 7
	E = Fn8292(m, b+80, 4, cQ+cR+30, a5<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a5)>>(uint(a8)%32))&a9|(a4<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a4)>>(uint(a8)%32))&a9))
	a = m.M
	if E != 0 {
		goto ac
	}
	S = g
	T = 0
	U = C
	V = D
	W = i
	goto k
b:
	z = t
	A = u
	B = 0
	goto d
s:
	b7 = 0
	S = g
	T = b7
	U = C
	V = aj
	W = b7
	goto k
Z:
	cU = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[124])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bk == 0 {
		goto ad
	}
	cW = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	j = cW
ae:
	ak = 900
	al = 0
	if j == al {
		t = al
		u = ak
		goto b
	}
	cY = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[124])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bm == 0 {
		goto af
	}
	c0 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	p = c0
ag:
	if p == 0 {
		b4 = j
		b5 = al
		b6 = ak
		goto t
	}
	bn = 0
	bo = Fn8280(m, j, p)
	a = m.M
	if bn <= bo {
		goto ah
	}
	G = j
	H = p
	I = ak
	J = bn
i:
	S = 0
	T = G
	U = H
	V = I
	W = J
	goto k
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	F = Fn8056(m, cT, b+76, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if F == 0 {
		t = be
		u = D
		goto b
	}
	y = 0
	Fn8097(m, F, y, y, y)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		t = y
		u = D
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		t = y
		u = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = y
	A = D
	B = 0
	goto d
ad:
	cX = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	j = cX
	goto ae
af:
	c1 = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	p = c1
	goto ag
t:
	G = b4
	H = b5
	I = b6
	J = 0
	goto i
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if bo == 0 {
		goto ai
	}
	c2 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[125])))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		e = c
		f = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[125])))
	e = c
	f = c4
	goto a
ai:
	c5 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[124])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bv == 0 {
		goto aj
	}
	c7 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	k = c7
ak:
	an = 902
	ao = 0
	if k == ao {
		b2 = an
		b3 = ao
		goto z
	}
	c9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[124])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bx == 0 {
		goto al
	}
	db = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	q = db
am:
	if q == 0 {
		z = k
		A = an
		B = ao
		goto d
	}
	by = 0
	bz = Fn8293(m, k, q)
	a = m.M
	if bz < by {
		G = q
		H = k
		I = an
		J = by
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if bz == 0 {
		goto an
	}
	dd = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[126])))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bE {
		e = c
		f = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE + 1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[126])))
	e = c
	f = df
	goto a
aj:
	c8 = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	k = c8
	goto ak
z:
	z = 0
	A = b2
	B = b3
	goto d
al:
	dc = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	q = dc
	goto am
an:
	dg = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[127])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bG == 0 {
		goto ao
	}
	di = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	l = di
ap:
	aq = 905
	ar = 0
	if l == ar {
		t = ar
		u = aq
		goto b
	}
	dk = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[127])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bI == 0 {
		goto aq
	}
	dm = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, bH)
	a = m.M
	r = dm
ar:
	if r == 0 {
		b4 = l
		b5 = ar
		b6 = aq
		goto t
	}
	bJ = 0
	bK = Fn8280(m, l, r)
	a = m.M
	if bJ <= bK {
		goto as
	}
	G = l
	H = r
	I = aq
	J = bJ
	goto i
ao:
	dj = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	l = dj
	goto ap
aq:
	dn = m.Env.PyObject_GetAttr(m, d, bH)
	a = m.M
	r = dn
	goto ar
as:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if bK == 0 {
		goto at
	}
	do = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[125])))
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bP {
		e = c
		f = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bP + 1
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[125])))
	e = c
	f = dq
	goto a
at:
	dr = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[127])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bR == 0 {
		goto au
	}
	dt = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	n = dt
av:
	at = 907
	au = 0
	if n == au {
		b2 = at
		b3 = au
		goto z
	}
	dv = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[127])))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bT == 0 {
		goto aw
	}
	dx = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	s = dx
ax:
	if s == 0 {
		z = n
		A = at
		B = au
		goto d
	}
	bU = 0
	bV = Fn8293(m, n, s)
	a = m.M
	if bV < bU {
		G = s
		H = n
		I = at
		J = bU
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if bV == 0 {
		goto ay
	}
	dz = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[126])))
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b0 {
		e = c
		f = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 + 1
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[126])))
	e = c
	f = dB
	goto a
au:
	du = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	n = du
	goto av
aw:
	dy = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	s = dy
	goto ax
ay:
	dC = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[128])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b1 {
		e = c
		f = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1 + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[128])))
	e = c
	f = dE
	goto a
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bT, b, bU, Z, aa, at, bV, bW, j, O, bX, bY, bZ, P, au int32
	var k, ab, b0, av, b1, aw, b2, Q, b3, b4, b5, ax, ay, b6, e, ac int32
	var b7, c, b8, b9, ca, az, aA, aB, R, ad, cb, cc, cd, aC, aD, ce int32
	var cf, f, aE, aF, aG, aH, cg, aI, ae, ch, ci, aJ, S, aK, aL, aM int32
	var aN, l, cj, ck, cl, aO, aP, aQ, T, af, cm, cn, co, aR, aS, cp int32
	var cq, ag, aT, aU, cr, s, aV, cs, t, ah, ct, cu, n, aW, aX, ai int32
	var aY, aZ, a0, a1, a2, aj, cv, v, a3, w, a4, a5, cw, a6, a7, a8 int32
	var cx, cy, cz, cA, cB, a9, ba, bb, bc, bd, d, be, cC, bf, cD, bg int32
	var cE, cF, g, bh, ak, cG, bi, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, U, cS, cT, u, h, al, bj, bk, bl, bm, cU, am, bn, bo int32
	var bp, bq, cV, cW, cX, cY, i, br, bs, bt, cZ, c0, x, bu, bv, c1 int32
	var c2, bw, c3, c4, bx, an, by, bz, y, ao, ap, aq, bA, bB, z, A int32
	var bC, B, C, D, E, V, bD, bE, F, G, H, W, X, bF, bG, bH int32
	var ar, I, J, K, L, bI, bJ, o, p, q, r, bK, bL, bM, bN, bO int32
	var bP, Y, bQ, bR, bS, N int32
	var c5 int64
	_, _, _ = bZ, b5, cB
	as = 0
	bT = m.G0
	b = bT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	bU = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	if l3 == as {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 35396
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 95378
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, Q+94797, b+16)
	a = m.M
a:
	bS = m.G1
	Fn8063(m, bS+35304, 1969, bS+1558)
	a = m.M
	N = 0
b:
	m.G0 = b + 96
	return N
r:
	ac = 0
	if e != 0 {
		goto Q
	}
	z = ac
	A = 1970
c:
	bC = 0
	B = z
	C = A
	D = bC
	E = bC
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bD {
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
e:
	F = E
	G = D
	H = B
	W = C
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	bH = m.G1
	Fn8063(m, bH+35304, W, bH+1558)
	a = m.M
	ar = 0
	if e == ar {
		o = ar
		p = F
		q = G
		r = H
		goto h
	}
	I = ar
	J = F
	K = G
	L = H
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		o = I
		p = J
		q = K
		r = L
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		o = I
		p = J
		q = K
		r = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = I
	p = J
	q = K
	r = L
h:
	if r == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		N = o
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		N = o
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		N = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = o
	goto b
R:
	b6 = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	e = b6
	goto r
S:
	if j == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[130])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == ab {
		goto R
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	e = b2
	goto r
p:
	if l2 != 1 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	k = P
	goto l
q:
	bV = m.G1
	bW = Fn8248(m, l3, l1+l2<<2, b+72, b+68, l2, Z, bV+35396)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW < 0 {
		goto S
	}
	if l2 != 0 {
		k = j
		goto l
	}
	if j != 0 {
		k = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 35396
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 95378
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, O+94797, b+48)
	a = m.M
	goto a
O:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto q
Q:
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != b7 {
		goto V
	}
	if c != 0 {
		goto W
	}
	b8 = m.G1
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+45664)
	a = m.M
	z = ac
	A = 1972
	goto c
V:
	if c != 0 {
		goto X
	}
	cj = m.G1
	ck = m.G6
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+45664)
	a = m.M
	z = ac
	A = 1974
	goto c
W:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = b + 76
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	ad = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[132])))
	if ad != cb {
		goto Z
	}
	aC = 24
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(R+aC)))
	if aD == 0 {
		goto t
	}
	ce = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, aA, -2147483646, 0)
	a = m.M
	f = ce
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aG = 1972
	if f != 0 {
		goto ac
	}
	z = 0
	A = aG
	goto c
t:
	cf = m.Env.PyObject_VectorcallDict(m, R, aA, int32(-2147483646), int32(0))
	a = m.M
	f = cf
	goto ab
Z:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cc&8 == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aC = cd
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		aI = f
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = cg
ad:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[133])))
	aJ = m.Env.PyObject_VectorcallMethod(m, ci, b+72, int32(-2147483647), ae)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == ae {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	if aJ != 0 {
		I = aJ
		J = l
		K = l
		L = l
		goto s
	}
	B = l
	C = aG
	D = l
	E = l
	goto d
X:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = b + 76
	aQ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
	af = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[132])))
	if af != cm {
		goto af
	}
	aR = 24
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(T+aR)))
	if aS == 0 {
		goto w
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, aP, -2147483646, 0)
	a = m.M
	ag = cp
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		s = ag
		goto ai
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	s = cr
ai:
	if s != 0 {
		goto ak
	}
	z = 0
	A = 1974
	goto c
w:
	cq = m.Env.PyObject_VectorcallDict(m, T, aP, int32(-2147483646), int32(0))
	a = m.M
	ag = cq
	goto ah
af:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cn&8 == 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aR = co
	goto ag
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		t = s
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = cs
al:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[134])))
	n = m.Env.PyObject_VectorcallMethod(m, cu, b+72, int32(-2147483647), ah)
	a = m.M
	if t == ah {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	if n == 0 {
		a1 = 0
		F = a0
		G = a1
		H = a1
		W = 1974
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if aj == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cv == 0 {
		goto y
	}
	v = m.Env.PyLong_FromSsize_t(m, int32(30))
	a = m.M
	if v == 0 {
		goto o
	}
	a3 = m.G5
	w = m.Env.PySlice_New(m, a3, v, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if w == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a6 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, n, w)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a6 != 0 {
		goto am
	}
	ba = 0
	bb = 1974
an:
	y = n
	ao = ba
	ap = 0
	aq = bb
B:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	B = ap
	C = aq
	D = ao
	E = 0
	goto d
am:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	cC = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[135])))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bg == be {
		goto ao
	}
	cE = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, e, bf)
	a = m.M
	g = cE
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aq
	}
	bh = 0
	F = bh
	G = bh
	H = d
	W = 1976
	goto f
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	ba = a9
	bb = 1974
	goto an
y:
	cx = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	cy = m.G1
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+58379, b)
	a = m.M
	goto o
ao:
	cF = m.Env.PyObject_GetAttr(m, e, bf)
	a = m.M
	g = cF
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = m.G20
	if ak != cG {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
at:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[136])))
	u = m.Env.PyObject_Format(m, g, cT)
	a = m.M
	if u == 0 {
		goto E
	}
	h = Fn8250(m, b+92, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if h != 0 {
		goto au
	}
	y = u
	ao = g
	ap = d
	aq = 1977
	goto B
ar:
	cH = m.G34
	if ak != cH {
		goto av
	}
	cI = m.G34
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+44))
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	U = cK
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		goto at
	}
	F = 0
	G = g
	H = d
	W = 1977
	goto f
av:
	cL = m.G33
	if ak == cL {
		cM = m.G33
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		U = cO
		goto F
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[121])))
	cR = m.Env.PyObject_Format(m, d, cQ)
	a = m.M
	U = cR
	goto F
E:
	B = d
	C = 1977
	D = g
	E = 0
	goto d
au:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cU = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[137])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if bp == 0 {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		goto I
	}
	cV = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, am)
	a = m.M
	i = cV
J:
	if i == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bt = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[138])))
	c0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[139])))
	x = m.Env.PyUnicode_Replace(m, i, cZ, c0, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	if x != 0 {
		goto aw
	}
	y = i
	ao = g
	ap = d
	aq = 1977
	goto B
I:
	if bo == 0 {
		goto ax
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if cW != 0 {
		cX = Fn8423(m, h, am)
		a = m.M
		i = cX
		goto J
	}
ax:
	cY = Fn8424(m, h, am)
	a = m.M
	i = cY
	goto J
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[140])))
	bw = m.Env.PyUnicode_Join(m, c2, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bw == 0 {
		goto M
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[141])))
	bx = Fn8250(m, b+88, c4)
	a = m.M
	if bx == 0 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	I = bx
	J = x
	K = g
	L = d
	goto s
M:
	B = d
	C = 1978
	D = g
	E = x
	goto d
}
func Fn9793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b7, b, b8, Y, Z, an, b9, ca, l, D, cb, cc, cd, E, ao int32
	var aa, ap, aq, v, ce, ab, n, cf, ar, ac, F, cg, ch, ci, as, at int32
	var au, ad, av, cj, o, c, d, aw, ax, ck, ae, cl, w, ay, az, cm int32
	var cn, co, aA, h, cp, aB, cq, aC, cr, cs, e, aD, aE, ct, cu, G int32
	var H, aF, aG, aH, aI, x, s, aJ, aK, y, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, z, I, aY, aZ, f, a0, J, a1, a2 int32
	var a3, a4, a5, K, a6, a7, p, a8, cv, L, q, k, cw, a9, cx, cy int32
	var cz, cA, cB, af, ba, bb, ag, cC, bc, ah, bd, cD, cE, ai, N, cF int32
	var aj, cG, A, be, bf, cH, cI, cJ, bg, i, cK, bh, cL, bi, cM, cN int32
	var j, bj, bk, bl, cO, cP, ak, al, bm, bn, bo, bp, B, t, bq, br int32
	var cQ, cR, O, bs, bt, bu, bv, bw, bx, P, by, bz, Q, bA, bB, R int32
	var bC, bD, bE, S, bF, bG, bH, bI, bJ, bK, bL, bM, bN, g, r, bO int32
	var T, bP, bQ, bR, bS, bT, bU, U, bV, bW, V, bX, bY, W, bZ, b0 int32
	var b1, b2, b3, u, X, b4, b5, b6, C int32
	var cS int64
	_, _ = cd, ci
	am = 0
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	b8 = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	if l3 == am {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 49719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 95378
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, F+94797, b)
	a = m.M
c:
	b6 = m.G1
	Fn9738(m, b6+49569, 119, b6+3532)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
E:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[143])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[144])))
	cl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ae, cl)
	a = m.M
	if w == aw {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		h = w
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	h = w
F:
	cp = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[145])))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aC == 0 {
		goto W
	}
	cr = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	e = cr
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if e == 0 {
		f = h
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto G
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = m.G21
	if ct == cu {
		goto Y
	}
	x = e
	s = 0
	aJ = aq
	aK = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	y = Fn9735(m, x, aJ, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if s == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto H
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	if y == aP {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if c == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if d == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX == 0 {
		goto j
	}
d:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		u = bL
		goto J
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	u = bN
J:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		C = u
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		C = u
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 != 0 {
		C = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	C = u
	goto e
ab:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
ad:
	cj = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	c = ad
	d = cj
	goto E
ae:
	if l == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
k:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = b + 60
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ab = ce
af:
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
		goto ag
	}
	cf = m.G5
	if n != cf {
		goto ab
	}
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ar != 0 {
		ab = ar
		goto af
	}
	ac = 0
	o = ac
	c = ac
	d = ac
	goto E
C:
	if l2 != 1 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aa = E
	goto k
D:
	b9 = m.G1
	ca = Fn9784(m, l3, l1+l2<<2, b+56, b+52, l2, Y, b9+49719)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ca < 0 {
		goto ae
	}
	if l2 != 0 {
		aa = l
		goto k
	}
	if l != 0 {
		aa = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 49719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 95378
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, D+94797, b+32)
	a = m.M
	goto c
T:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto D
b:
	bO = *(*int32)(unsafe.Add(a, uint32(v)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = o
	if T == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	b3 = m.G1
	Fn9738(m, b3+49569, r, b3+3532)
	a = m.M
	u = 0
	goto J
K:
	g = p
	r = 129
	goto b
j:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
a:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == a0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if f == a3 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	cv = m.G15
	L = 127
	if a8 == p {
		g = p
		r = L
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	if q == k {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if a9&67108864 == 0 {
		goto aj
	}
	cx = Fn9779(m, q, k)
	a = m.M
	ai = cx
L:
	if ai == 0 {
		g = p
		r = L
		goto b
	}
v:
	N = m.G1
	Fn9738(m, N+49569, 127, N+3532)
	a = m.M
	Fn9780(m, v, b+76, b+68, b+72)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
	aj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	cG = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cF, aj, cG)
	a = m.M
	if A == 0 {
		goto ak
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		i = A
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be + 1
	i = A
M:
	cK = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[147])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bi == 0 {
		goto al
	}
	cM = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	j = cM
am:
	bj = 129
	if j != 0 {
		goto an
	}
	g = i
	r = bj
	goto b
V:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto N
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, az, cn)
	a = m.M
	if co != 0 {
		goto ao
	}
	f = 0
	goto a
N:
	aA = Fn9740(m, ae)
	a = m.M
	if aA != 0 {
		h = aA
		goto F
	}
	f = 0
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
W:
	cs = m.Env.PyObject_GetAttr(m, h, aB)
	a = m.M
	e = cs
	goto X
Y:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto O
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	x = H
	s = G
	aJ = b + 56
	aK = 2
	goto Z
aa:
	z = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == z {
		f = z
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aY {
		f = z
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	if aZ != 0 {
		f = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	f = z
	goto a
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	if -1 < cz {
		goto f
	}
	if -1 < a9 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cA&1073741824 == 0 {
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cB&64 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if af == 0 {
		goto ar
	}
	ba = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ba < 1 {
		g = p
		r = L
		goto b
	}
	bb = ba
	ag = af + 16
as:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cC == k {
		goto v
	}
	bc = bb + -1
	if bc == 0 {
		g = p
		r = L
		goto b
	}
	bb = bc
	ag = ag + 4
	goto as
f:
	cE = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ai = cE
	goto L
ar:
	ah = q
at:
	if ah == 0 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if bd != k {
		ah = bd
		goto at
	}
	goto v
au:
	cD = m.G18
	ai = base.B2i32(k == cD)
	goto L
ak:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bf, cI)
	a = m.M
	if cJ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn9740(m, aj)
	a = m.M
	if bg == 0 {
		goto K
	}
	i = bg
	goto M
al:
	cN = m.Env.PyObject_GetAttr(m, i, bh)
	a = m.M
	j = cN
	goto am
an:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G21
	if cO == cP {
		goto aw
	}
	B = j
	t = 0
	bq = -2147483647
	br = aq
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	O = Fn9735(m, B, br, bq)
	a = m.M
	if t == 0 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto Q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if O != 0 {
		goto ay
	}
	g = 0
	r = bj
	goto b
aw:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
az:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto R
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	B = ak
	t = al
	bq = 2
	br = b + 56
	goto ax
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		goto z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bD
	if bD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(v)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = o
	if S == 0 {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if c == 0 {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if d == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto d
	}
	goto j
	goto j
}
func Fn9959(m *base.Module) int32 {
	a := m.M
	var am, b, F, c, G, C, an, ao, ap, aq, H, d, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, I, o, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, J, h, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, K, u, aY, aZ, a0, a1, a2, a3, a4, L, e, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, N, p, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, O, i, bo, bp, bq, br, bs, bt, bu, bv, bw, P, v, bx, by int32
	var bz, bA, bB, bC, bD, Q, f, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, R, q, bO, bP, bQ, bR, bS, bT, bU, bV, bW, S, r, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, T, y, b6, b7, b8, b9, ca, U, j int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, V, w, ck, cl, cm, cn, co int32
	var cp, cq, W, g, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, X, s int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, Y, k, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, Z, l, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, aa, n, c4, c5, c6, c7, c8, c9, da, db, dc, dd, ab, z, de int32
	var df, dg, dh, di, ac, x, ad, dj, dk, dl, dm, dn, ae, A, do, dp int32
	var dq, dr, ds, af, t, dt, du, dv, dw, dx, dy, dz, dA, dB, ag, ah int32
	var ai, D, aj, E, ak, al, B int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU int64
	am = m.G0
	b = am - 144
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		B = F
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[152])))
	H = Fn9973(m, b+92, b+96, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[153]))) = H
	if H == G {
		goto a
	}
	d = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	I = Fn9973(m, b+88, b+96, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))) = I
	if I == 0 {
		goto a
	}
	o = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	J = Fn9973(m, b+84, b+96, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	dC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	dE = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dE, int64(32))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	K = Fn9973(m, b+80, b+96, aW, aV, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179]))) = K
	if K == 0 {
		goto a
	}
	u = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[150])))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[177])))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	L = Fn9973(m, b+76, b+96, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	dF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dG
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ba
	dH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dH, int64(32))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	N = Fn9973(m, b+72, b+96, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	O = Fn9973(m, b+68, b+96, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	dI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dJ
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	dK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dK, int64(32))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	P = Fn9973(m, b+64, b+96, bv, bu, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192]))) = P
	if P == 0 {
		goto a
	}
	v = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	Q = Fn9973(m, b+60, b+96, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	dL = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dM
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bJ
	dN = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dN, int64(32))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	R = Fn9973(m, b+56, b+96, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = R
	if R == 0 {
		goto a
	}
	q = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	S = Fn9973(m, b+52, b+96, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[202])))
	T = Fn9973(m, b+48, b+96, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203]))) = T
	if T == 0 {
		goto a
	}
	y = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	U = Fn9973(m, b+44, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	dO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cf
	dQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(dQ, int64(32))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	V = Fn9973(m, b+40, b+96, ci, ch, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	W = Fn9973(m, b+36, b+96, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211]))) = W
	if W == 0 {
		goto a
	}
	g = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	dR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dS
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	dT = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(dT, int64(32))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	X = Fn9973(m, b+32, b+96, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214]))) = X
	if X == 0 {
		goto a
	}
	s = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
	Y = Fn9973(m, b+28, b+96, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[217]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	Z = Fn9973(m, b+24, b+96, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221]))) = Z
	if Z == 0 {
		goto a
	}
	l = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[223])))
	aa = Fn9973(m, b+20, b+96, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[224]))) = aa
	if aa == 0 {
		goto a
	}
	n = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[219])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226])))
	ab = Fn9973(m, b+16, b+96, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	ac = Fn9973(m, b+12, b+96, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[232]))) = ac
	if ac == 0 {
		goto a
	}
	x = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	dj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dU = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(dU, int64(32))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150])))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[236])))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[237])))
	ae = Fn9973(m, b+8, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[238]))) = ae
	if ae == 0 {
		goto a
	}
	A = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	af = Fn9973(m, b+4, b+96, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	dA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219])))
	dB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[244])))
	ag = Fn9973(m, b, b+96, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		B = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = 0
	if ai == D {
		al = D
		goto c
	}
	B = D
b:
	m.G0 = b + 144
	return B
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		B = F
		goto b
	}
	E = -1
	ak = aj + E
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		B = E
		goto b
	}
	al = E
	goto c
}
func Fn10329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, b, an, cg, I, ao, T, ap, U, aq, ch, ci, V, ar, W, as int32
	var J, cj, ck, cl, cm, cn, at, X, Y, au, co, av, aw, Z, p, q int32
	var cp, cq, cr, cs, ax, ct, ay, c, aa, cu, az, cv, cw, f, aA, cx int32
	var aB, cy, aC, cz, cA, i, C, cB, aD, cC, aE, cD, cE, e, cF, aF int32
	var cG, aG, cH, cI, g, aH, cJ, ab, cK, D, aI, aJ, cL, cM, cN, aK int32
	var h, cO, aL, cP, aM, cQ, cR, k, cS, aN, cT, aO, cU, cV, l, aP int32
	var cW, cX, ac, ad, aQ, aR, aS, aT, r, aU, n, aV, cY, o, aW, d int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, K, a7, a8, a9, ba, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, L, bb, bc, ae, c7, N, bd, be, bf int32
	var j, c8, c9, af, ag, bg, bh, bi, bj, E, s, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, ah, bz, bA, bB, bC, bD int32
	var bE, bF, ai, aj, ak, al, am, bG, bH, bI, bJ, bK, bL, bM, t, u int32
	var v, w, x, y, z, A, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, B, b5, F, O, b6, b7, P, b8 int32
	var b9, G, Q, da, db, dc, R, ca, cb, S, cc, cd, ce, H int32
	var dd int64
	_, _ = cl, dc
	cf = m.G0
	b = cf - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	an = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	dd = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto t
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto u
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 24961
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, J+94797, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	ce = m.G1
	Fn10200(m, ce+9038, 508, ce+1213)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	if cb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 9265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24961
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Q+94797, b+32)
	a = m.M
	goto d
P:
	G = p + 2
	goto a
Q:
	G = p + 3
	goto a
g:
	ct = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[248])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if az == 0 {
		goto R
	}
	cv = m.T0[az].(func(*base.Module, int32, int32) int32)(m, aa, ay)
	a = m.M
	f = cv
S:
	aA = 509
	if f == 0 {
		B = aA
		goto b
	}
	cx = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[249])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aC == 0 {
		goto T
	}
	cz = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	i = cz
U:
	C = 0
	if i != 0 {
		goto V
	}
	bz = 510
W:
	bA = bz
	bB = 0
X:
	bC = C
	bD = bA
	bE = bB
	bF = 0
Y:
	ai = bC
	aj = bD
	ak = bE
	al = bF
	am = 0
v:
	bG = 0
	bH = ai
	bI = aj
	bJ = ak
	bK = al
	bL = am
Z:
	bM = 0
	t = bG
	u = bH
	v = bM
	w = bM
	x = bI
	y = bJ
	z = bK
	A = bL
w:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if i == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if y == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if w == 0 {
		B = x
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		B = x
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		B = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = x
b:
	b5 = m.G1
	Fn10200(m, b5+9038, B, b5+1213)
	a = m.M
	F = 0
aa:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		H = F
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		H = F
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		H = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = F
	goto f
y:
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto ab
	}
	X = l2
	Y = b + 56 + l2<<2
	au = at
ac:
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if co == 0 {
		G = X
		goto a
	}
	av = X + 1
	aw = au + -1
	if aw != 0 {
		X = av
		Y = Y + 4
		au = aw
		goto ac
	}
	Z = av
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = Z
	q = b + 56 + Z<<2
ad:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if cp == 0 {
		G = p
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cq != 0 {
		goto ae
	}
	G = p + 1
	goto a
M:
	cm = m.G1
	cn = Fn10285(m, l3, ao, b+64, b+56, l2, I, cm+9265)
	a = m.M
	if cn < 0 {
		goto d
	}
	goto y
t:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto g
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	ch = m.G1
	ci = Fn10285(m, l3, ao, b+64, b+56, l2, I, ch+9265)
	a = m.M
	if ci < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto u
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cr == 0 {
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cs == 0 {
		goto Q
	}
	ax = p + 4
	if ax != 2 {
		p = ax
		q = q + 16
		goto ad
	}
	goto g
R:
	cw = m.Env.PyObject_GetAttr(m, aa, ay)
	a = m.M
	f = cw
	goto S
T:
	cA = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	i = cA
	goto U
V:
	cB = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[250])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aE == 0 {
		goto aj
	}
	cD = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	e = cD
ak:
	if e != 0 {
		goto al
	}
	bz = 511
	goto W
aj:
	cE = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	e = cE
	goto ak
al:
	cF = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[251])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aG == 0 {
		goto am
	}
	cH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	g = cH
an:
	if g != 0 {
		goto ao
	}
	bA = 512
	bB = e
	goto X
am:
	cI = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	g = cI
	goto an
ao:
	aH = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[252])))
	ab = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[253])))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ab, cK)
	a = m.M
	if D == 0 {
		goto ap
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aI + 1
	h = D
z:
	cO = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[254])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aM == 0 {
		goto aq
	}
	cQ = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	k = cQ
ar:
	if k != 0 {
		goto as
	}
	bG = h
	bH = C
	bI = 514
	bJ = e
	bK = g
	bL = 0
	goto Z
q:
	bC = ah
	bD = 513
	bE = e
	bF = g
	goto Y
ap:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto at
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aJ, cM)
	a = m.M
	if cN == 0 {
		ah = C
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aK = Fn10203(m, ab)
	a = m.M
	if aK == 0 {
		ah = C
		goto q
	}
	h = aK
	goto z
aq:
	cR = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	k = cR
	goto ar
as:
	cS = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[255])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aO == 0 {
		goto au
	}
	cU = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	l = cU
av:
	if l != 0 {
		goto aw
	}
	aP = 0
	t = h
	u = C
	v = k
	w = aP
	x = 515
	y = e
	z = g
	A = aP
	goto w
au:
	cV = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	l = cV
	goto av
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G21
	if cW == cX {
		goto ax
	}
	r = h
	aU = b + 68
	n = 0
	aV = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cY = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[256])))
	if o == 0 {
		a7 = r
		a8 = k
		a9 = l
		ba = n
		goto az
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aW + 1
aA:
	d = m.Env.PyObject_Vectorcall(m, r, aU, aV, o)
	a = m.M
	if n == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if d != 0 {
		goto aB
	}
	K = 0
	a7 = K
	a8 = K
	a9 = K
	ba = K
az:
	t = a7
	u = 0
	v = a8
	w = a9
	x = 513
	y = e
	z = g
	A = ba
	goto w
ax:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aC:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	r = ac
	aU = b + 64
	n = ad
	aV = 1
	goto ay
aB:
	cZ = m.G5
	if d == cZ {
		c0 = m.G1
		c1 = m.G10
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
		m.Env.PyErr_SetString(m, c2, c0+55662)
		a = m.M
		c3 = m.G5
		ai = c3
		aj = 513
		ak = e
		al = g
		am = 0
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = m.G9
	if c4 != c5 {
		goto aE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6 != 1 {
		goto aF
	}
	j = d
c:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G21
	if c8 == c9 {
		goto aG
	}
	E = f
	s = 0
	bk = b + 64 | 4
	bl = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bm = m.Env.PyObject_VectorcallDict(m, E, bk, bl, j)
	a = m.M
	if s == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bm != 0 {
		F = bm
		goto aa
	}
	B = aA
	goto b
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = bf
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	c7 = m.G9
	N = Fn10190(m, c7, b+68, -2147483647, ae)
	a = m.M
	if N != 0 {
		goto aI
	}
	ai = d
	aj = 509
	ak = e
	al = g
	am = ae
	goto v
aF:
	L = m.Env.PyDict_Copy(m, d)
	a = m.M
	if L == 0 {
		ah = d
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		j = L
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc == 0 {
		bf = L
		goto K
	}
	j = L
	goto c
aI:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		j = N
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		j = N
		goto c
	}
	bf = N
	goto K
aG:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	E = af
	s = ag
	bk = b + 64
	bl = 4
	goto aH
}
func Fn11192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bT, b, bU, ae, af, at, bV, bW, z, Q, bX, bY, bZ, R, au int32
	var d, b0, av, ag, b1, aw, b2, S, b3, b4, b5, ax, ay, b6, g, v int32
	var ah, b7, az, aA, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, T int32
	var D, cj, ai, U, aB, c, aC, ck, aj, cl, K, aD, aE, cm, cn, co int32
	var aF, w, cp, aG, cq, aH, cr, cs, A, L, aI, i, ak, aJ, aK, aL int32
	var aM, al, ct, aN, aO, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var V, cF, am, W, aP, e, aQ, cG, an, cH, N, aR, aS, cI, cJ, cK int32
	var aT, x, cL, aU, cM, aV, cN, cO, B, aW, j, aX, aY, aZ, a0, a1 int32
	var ao, cP, a2, a3, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, X int32
	var c1, Y, ap, a4, f, c2, a5, c3, a6, c4, c5, C, E, c6, c7, k int32
	var a7, a8, a9, c8, ba, c9, bb, da, db, y, bc, bd, dc, Z, dd, de int32
	var df, be, t, bf, bg, dg, bh, dh, bi, di, dj, h, aq, dk, bj, bk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, aa, dw, ab, ar, bl int32
	var u, F, dx, dy, dz, dA, dB, dC, bm, dD, dE, dF, dG, dH, dI, bn int32
	var G, H, I, J, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ac, bK, bL, bM, bN, bO int32
	var l, n, o, p, q, r, s, bP, O, ad, bQ, bR, bS, P int32
	var dJ int64
	_, _ = bZ, b5
	as = 0
	bT = m.G0
	b = bT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bU = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	if l3 == as {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 95378
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, S+94797, b)
	a = m.M
b:
	bS = m.G1
	Fn11033(m, bS+77138, 519, bS+2830)
	a = m.M
	P = 0
c:
	m.G0 = b + 112
	return P
k:
	v = 0
	if g == v {
		l = v
		n = v
		o = v
		p = v
		q = v
		r = v
		s = v
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G20
	if ah != b7 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az <= 1073741823 {
		goto R
	}
	c = g
d:
	aC = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[260])))
	aj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[261])))
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ck, aj, cl)
	a = m.M
	if K == 0 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aD {
		w = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aD + 1
	w = K
l:
	cp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[262])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aH == 0 {
		goto T
	}
	cr = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	A = cr
U:
	if A != 0 {
		goto V
	}
	L = 0
	l = w
	n = L
	o = L
	p = L
	q = L
	r = L
	s = c
a:
	Fn11010(m, l)
	a = m.M
	Fn11010(m, s)
	a = m.M
	Fn11010(m, p)
	a = m.M
	Fn11010(m, n)
	a = m.M
	Fn11010(m, o)
	a = m.M
	Fn11010(m, q)
	a = m.M
	Fn11010(m, r)
	a = m.M
	bP = m.G1
	Fn11033(m, bP+77138, 520, bP+2830)
	a = m.M
	O = v
W:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		P = O
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bQ {
		P = O
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bR
	if bR != 0 {
		P = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	P = O
	goto c
X:
	b6 = m.Env.PyObject_GetAttr(m, ag, av)
	a = m.M
	g = b6
	goto k
Y:
	if z == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
e:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[258])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == 0 {
		goto X
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, ag, av)
	a = m.M
	g = b2
	goto k
i:
	if l2 != 1 {
		goto P
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	d = R
	goto e
j:
	bV = m.G1
	bW = Fn11118(m, l3, l1+l2<<2, b+64, b+60, l2, ae, bV+77959)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bW < 0 {
		goto Y
	}
	if l2 != 0 {
		d = z
		goto e
	}
	if z != 0 {
		d = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 95378
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, Q+94797, b+32)
	a = m.M
	goto b
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto j
m:
	if 1073741823 < ai {
		c = U
		goto d
	}
	aB = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		c = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = U
	goto d
Q:
	b8 = m.G34
	if ah != b8 {
		goto ab
	}
	b9 = m.G34
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	T = cb
n:
	if T != 0 {
		goto ac
	}
	D = 0
	l = g
	n = D
	o = D
	p = D
	q = D
	r = D
	s = D
	goto a
R:
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	ai = aA
	U = g
	goto m
ab:
	cc = m.G33
	if ah == cc {
		cd = m.G33
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		T = cf
		goto n
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[259])))
	ci = m.Env.PyObject_Format(m, g, ch)
	a = m.M
	T = ci
	goto n
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = cj
	U = T
	goto m
o:
	l = 0
	n = bK
	o = bL
	p = bM
	q = bN
	r = bO
	s = c
	goto a
p:
	ac = 0
	bK = bJ
	bL = ac
	bM = ac
	bN = ac
	bO = ac
	goto o
q:
	bJ = 0
	goto p
S:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ad
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aE, cn)
	a = m.M
	if co == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aF = Fn11036(m, aj)
	a = m.M
	if aF == 0 {
		goto q
	}
	w = aF
	goto l
T:
	cs = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	A = cs
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	i = Fn11022(m, w, b+68, -2147483647)
	a = m.M
	if i == 0 {
		ak = 0
		l = w
		n = ak
		o = aI
		p = A
		q = ak
		r = ak
		s = c
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ct = m.G20
	if al != ct {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if aN <= 1073741823 {
		goto af
	}
	e = i
f:
	aQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[260])))
	an = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[263])))
	cH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cG, an, cH)
	a = m.M
	if N == 0 {
		goto ag
	}
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		x = N
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
	x = N
t:
	cL = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[264])))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aV == 0 {
		goto ah
	}
	cN = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	B = cN
ai:
	if B == 0 {
		bF = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	j = Fn11022(m, x, b+68, -2147483647)
	a = m.M
	if j != 0 {
		goto aj
	}
	aX = 0
	l = B
	n = x
	o = aX
	p = e
	q = aW
	r = aX
	s = c
	goto a
v:
	if 1073741823 < am {
		e = W
		goto f
	}
	aP = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		e = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = W
	goto f
ae:
	cu = m.G34
	if al != cu {
		goto ak
	}
	cv = m.G34
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	V = cx
w:
	if V == 0 {
		bJ = i
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	am = cF
	W = V
	goto v
af:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	am = aO
	W = i
	goto v
ak:
	cy = m.G33
	if al == cy {
		cz = m.G33
		cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
		cB = m.T0[cA].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		V = cB
		goto w
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[259])))
	cE = m.Env.PyObject_Format(m, i, cD)
	a = m.M
	V = cE
	goto w
x:
	bI = 0
	bK = bG
	bL = bH
	bM = e
	bN = bI
	bO = bI
	goto o
u:
	bG = bF
	bH = 0
	goto x
y:
	bF = 0
	goto u
ag:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto al
	}
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aS, cJ)
	a = m.M
	if cK == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aT = Fn11036(m, an)
	a = m.M
	if aT == 0 {
		goto y
	}
	x = aT
	goto t
ah:
	cO = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	B = cO
	goto ai
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G20
	if ao != cP {
		goto am
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 <= 1073741823 {
		goto an
	}
	f = j
g:
	c2 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[265])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if a6 == 0 {
		goto ao
	}
	c4 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	C = c4
ap:
	E = 0
	if C != 0 {
		goto aq
	}
	bc = 0
ar:
	bd = 0
	l = f
	n = bc
	o = bd
	p = e
	q = bd
	r = E
	s = c
	goto a
B:
	if 1073741823 < ap {
		f = Y
		goto g
	}
	a4 = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		f = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = Y
	goto g
am:
	cQ = m.G34
	if ao != cQ {
		goto as
	}
	cR = m.G34
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	X = cT
C:
	if X != 0 {
		goto at
	}
	bG = 0
	bH = j
	goto x
an:
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	Y = j
	ap = a3
	goto B
as:
	cU = m.G33
	if ao == cU {
		cV = m.G33
		cW = *(*int32)(unsafe.Add(a, uint32(cV)+44))
		cX = m.T0[cW].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		X = cX
		goto C
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[259])))
	c0 = m.Env.PyObject_Format(m, j, cZ)
	a = m.M
	X = c0
	goto C
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = X
	ap = c1
	goto B
ao:
	c5 = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	C = c5
	goto ap
au:
	dc = m.G1
	Z = m.Env.PyObject_Repr(m, y)
	a = m.M
	if Z != 0 {
		goto av
	}
	l = f
	n = k
	o = y
	p = e
	q = 0
	r = E
	s = c
	goto a
aq:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[266])))
	k = m.Env.PyObject_Format(m, C, c7)
	a = m.M
	if k == 0 {
		a7 = 0
		l = f
		n = a7
		o = C
		p = e
		q = a7
		r = E
		s = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	c8 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[267])))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bb == 0 {
		goto aw
	}
	da = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	y = da
ax:
	if y != 0 {
		goto au
	}
	bc = k
	goto ar
aw:
	db = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	y = db
	goto ax
av:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[259])))
	de = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	df = m.G20
	if de == df {
		t = Z
		goto E
	}
	be = Fn11193(m, Z, dd)
	a = m.M
	if be != 0 {
		t = be
		goto E
	}
	l = f
	n = k
	o = y
	p = e
	q = 0
	r = E
	s = c
	goto a
E:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[268])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bi == 0 {
		goto ay
	}
	di = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	h = di
az:
	if h != 0 {
		goto aA
	}
	l = f
	n = k
	o = 0
	p = e
	q = t
	r = E
	s = c
	goto a
ay:
	dj = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	h = dj
	goto az
aA:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G20
	if aq != dk {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj <= 1073741823 {
		goto aC
	}
	u = h
h:
	F = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = 25
	H = 31
	I = 2
	J = 7
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = Fn11023(m, b+64, 12, dD+dE+dF+dG+dH+dI+67, bn<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bn)>>(uint(I)%32))&J|(bm<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bm)>>(uint(I)%32))&J)|(bo<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bo)>>(uint(I)%32))&J)|(bp<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bp)>>(uint(I)%32))&J)|(bq<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bq)>>(uint(I)%32))&J)|(br<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(br)>>(uint(I)%32))&J))
	a = m.M
	if bs != 0 {
		goto aD
	}
	l = f
	n = k
	o = 0
	p = e
	q = t
	r = u
	s = c
	goto a
G:
	if 1073741823 < ar {
		u = ab
		goto h
	}
	bl = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		u = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = ab
	goto h
aB:
	dl = m.G34
	if aq != dl {
		goto aE
	}
	dm = m.G34
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+44))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aa = do
H:
	if aa == 0 {
		l = f
		n = k
		o = h
		p = e
		q = t
		r = E
		s = c
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = aa
	ar = dw
	goto G
aC:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	ab = h
	ar = bk
	goto G
aE:
	dp = m.G33
	if aq == dp {
		dq = m.G33
		dr = *(*int32)(unsafe.Add(a, uint32(dq)+44))
		ds = m.T0[dr].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aa = ds
		goto H
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[259])))
	dv = m.Env.PyObject_Format(m, h, du)
	a = m.M
	aa = dv
	goto H
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	O = bs
	goto W
}
func Fn11271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b1, b, ai, aj, P, Q, ak, R, al, S, am, b2, b3, an, y int32
	var ao, T, ap, b4, aq, b5, ar, U, b6, z, b7, b8, b9, A, as, at int32
	var B, au, av, C, aw, V, W, X, ax, D, ay, Y, ca, az, cb, aA int32
	var l, d, cc, aB, i, cd, aC, ce, n, cf, aD, aE, aF, cg, ch, ci int32
	var E, aG, aH, F, aI, aJ, aK, cj, aL, aM, ck, aN, cl, aO, cm, cn int32
	var co, cp, aP, cq, cr, cs, ct, aQ, aR, cu, cv, cw, aS, cx, Z, cy int32
	var r, aT, aU, cz, cA, cB, aV, cC, aa, cD, s, aW, aX, cE, cF, cG int32
	var aY, e, cH, aZ, cI, a0, cJ, cK, o, G, a1, a2, a3, a4, cL, ab int32
	var cM, t, a5, a6, cN, cO, cP, a7, cQ, a8, cR, a9, cS, cT, ba, bb int32
	var bc, bd, be, bf, f, cU, bg, cV, bh, cW, cX, j, H, bi, cY, cZ int32
	var ac, ad, bj, bk, bl, bm, bn, bo, p, u, c0, c1, I, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, g, c2, bA, c3, bB, c4, c5, k int32
	var J, bC, c6, c7, ae, af, bD, bE, bF, bG, bH, bI, q, v, c8, c9 int32
	var K, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ag, ah, c, bU int32
	var h, L, bV, bW, N, bX, bY, O, bZ, b0, w int32
	var da, db int64
	_, _, _ = b9, cf, ci
	x = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ai = m.G1
	da = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = da
	db = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == x {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 74495
	cf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aD = n + 7248
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto Q
	}
	aE = 3
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto S
	}
	aF = n + 24961
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, n+94797, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aK = m.G1
	Fn11226(m, aK+70408, 32, aK+1398)
	a = m.M
	w = 0
d:
	m.G0 = b + 96
	return w
s:
	aM = 0
	if aM <= aL {
		goto U
	}
	c = 37
a:
	bU = m.G1
	Fn11226(m, bU+70408, c, bU+1398)
	a = m.M
	h = aM
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		w = h
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		w = h
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		w = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	w = h
	goto d
V:
	cj = m.Env.PyObject_SetAttr(m, i, aB, l)
	a = m.M
	aL = cj
	goto s
e:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[277])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aC == 0 {
		goto V
	}
	ce = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, i, aB, l)
	a = m.M
	aL = ce
	goto s
o:
	switch l2 + -1 {
	case 0:
		V = 0
		W = x
		goto t
	case 1:
		av = x
		goto u
	case 2:
		goto W
	default:
		goto N
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
p:
	b2 = m.G1
	b3 = Fn11272(m, l3, l1+l2<<2, b+64, b+80, l2, P, b2+74495)
	a = m.M
	if b3 < 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		T = an
		goto X
	}
	y = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	T = y
X:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap != 0 {
		U = ap
		goto Z
	}
	b4 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aq {
		goto aa
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aq + 1
aa:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	U = ar
Z:
	if l2 != 0 {
		l = T
		d = U
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b6 != 0 {
		l = T
		d = U
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 95378
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, z+94797, b+32)
	a = m.M
	goto f
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto q
M:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto r
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if V != 0 {
		Y = V
		goto af
	}
	D = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	Y = D
af:
	if W != 0 {
		l = Y
		d = W
		goto e
	}
	ca = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < az {
		goto ah
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = az + 1
ah:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	l = Y
	d = aA
	goto e
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	V = C
	W = av
	goto t
W:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	av = B
	goto u
O:
	aD = n + 7675
	goto P
Q:
	aE = 1
	goto R
S:
	aF = n + 95378
	goto T
U:
	ck = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[278])))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aO == 0 {
		goto ak
	}
	cm = m.G5
	cn = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, i, aN, cm)
	a = m.M
	aP = cn
al:
	if 0 <= aP {
		goto am
	}
	c = 38
	goto a
ak:
	co = m.G5
	cp = m.Env.PyObject_SetAttr(m, i, aN, co)
	a = m.M
	aP = cp
	goto al
am:
	cq = m.G12
	if d == cq {
		goto v
	}
	cr = m.G11
	if d == cr {
		goto v
	}
	cs = m.G5
	if d != cs {
		goto an
	}
v:
	ct = m.G12
	aR = base.B2i32(d == ct)
ao:
	if aR == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+87)))
	cw = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[279])))
	if cv&16 != 0 {
		goto ap
	}
	cx = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[282])))
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aS, Z, cy)
	a = m.M
	if r == 0 {
		goto aq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		g = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
	g = r
x:
	c2 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[283])))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bB == 0 {
		goto ar
	}
	c4 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, g, bA)
	a = m.M
	k = c4
as:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto at
	}
	if 1073741823 < J {
		goto y
	}
	bC = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c7 = m.G21
	if c6 == c7 {
		goto au
	}
	bH = -2147483647
	bI = b + 68
	q = 0
	v = k
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	K = Fn11219(m, v, bI, bH)
	a = m.M
	if q == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if K != 0 {
		goto aw
	}
	c = 42
	goto a
an:
	aQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ao
	}
	c = 40
	goto a
l:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	c = ah
	goto a
m:
	cU = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[283])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bh == 0 {
		goto ax
	}
	cW = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, f, bg)
	a = m.M
	j = cW
ay:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto az
	}
	if 1073741823 < H {
		goto A
	}
	bi = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cZ = m.G21
	if cY == cZ {
		goto aA
	}
	bn = -2147483647
	bo = b + 68
	p = 0
	u = j
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	I = Fn11219(m, u, bo, bn)
	a = m.M
	if p == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if I != 0 {
		goto aC
	}
	c = 45
	goto a
aD:
	if G <= 1073741823 {
		goto aE
	}
	c = 44
	goto a
w:
	cQ = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[278])))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if a9 == 0 {
		goto aF
	}
	cS = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, i, a8, d)
	a = m.M
	ba = cS
aG:
	if 0 <= ba {
		goto aH
	}
	c = 48
	goto a
ap:
	cC = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[280])))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aS, aa, cD)
	a = m.M
	if s == 0 {
		goto aI
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		e = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
	e = s
C:
	cH = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[281])))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a0 == 0 {
		goto aJ
	}
	cJ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, e, aZ)
	a = m.M
	o = cJ
aK:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto aD
	}
	if 1073741823 < G {
		goto D
	}
	a1 = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if l == o {
		goto w
	}
	a4 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[279])))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[282])))
	cM = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ab, cM)
	a = m.M
	if t == 0 {
		goto aL
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		f = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a5 + 1
	f = t
	goto m
aq:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto F
	}
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aU, cA)
	a = m.M
	if cB != 0 {
		goto aM
	}
	c = 42
	goto a
F:
	aV = Fn11228(m, Z)
	a = m.M
	if aV != 0 {
		g = aV
		goto x
	}
	c = 42
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aI:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto G
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aX, cF)
	a = m.M
	if cG != 0 {
		goto aN
	}
	c = 44
	goto a
G:
	aY = Fn11228(m, aa)
	a = m.M
	if aY != 0 {
		e = aY
		goto C
	}
	c = 44
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aJ:
	cK = m.Env.PyObject_GetAttr(m, e, aZ)
	a = m.M
	o = cK
	goto aK
aL:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto H
	}
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a6, cO)
	a = m.M
	if cP != 0 {
		goto aO
	}
	c = 45
	goto a
H:
	a7 = Fn11228(m, ab)
	a = m.M
	if a7 != 0 {
		f = a7
		goto m
	}
	c = 45
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aF:
	cT = m.Env.PyObject_SetAttr(m, i, a8, d)
	a = m.M
	ba = cT
	goto aG
aH:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		h = bb
		goto b
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	h = bd
	goto b
aE:
	be = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	bf = 44
	if be == 0 {
		ag = e
		ah = bf
		goto l
	}
	c = bf
	goto a
ax:
	cX = m.Env.PyObject_GetAttr(m, f, bg)
	a = m.M
	j = cX
	goto ay
az:
	if H <= 1073741823 {
		goto aP
	}
	c = 45
	goto a
aA:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj + 1
aQ:
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bk + 1
aR:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bn = 2
	bo = b + 64
	p = ad
	u = ac
	goto aB
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		h = bv
		goto b
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	h = bx
	goto b
aP:
	by = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	bz = 45
	if by == 0 {
		ag = f
		ah = bz
		goto l
	}
	c = bz
	goto a
ar:
	c5 = m.Env.PyObject_GetAttr(m, g, bA)
	a = m.M
	k = c5
	goto as
at:
	if J <= 1073741823 {
		goto aS
	}
	c = 42
	goto a
au:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
aT:
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE + 1
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bH = 2
	bI = b + 64
	q = af
	v = ae
	goto av
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		h = bP
		goto b
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	h = bR
	goto b
aS:
	bS = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	bT = 42
	if bS != 0 {
		c = bT
		goto a
	}
	ag = g
	ah = bT
	goto l
}
