//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p98"
	"unsafe"
)

func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aW, b, aX, C, D, N, E, aY, aZ, g, u, a0, a1, a2, v int32
	var O, d, a3, a4, F, P, a5, a6, w, a7, a8, a9, Q, R, S, T int32
	var ba, bb, q, U, V, bc, W, X, x, G, bd, be, bf, Y, Z, bg int32
	var bh, e, aa, ab, ac, ad, bi, h, ae, bj, bk, c, af, ag, ah, ai int32
	var bl, aj, ak, bm, bn, bo, bp, bq, al, am, an, ao, ap, H, br, I int32
	var aq, bs, bt, bu, bv, ar, as, i, J, at, au, av, bw, K, bx, r int32
	var aw, ax, by, bz, bA, ay, j, az, aA, y, aB, aC, aD, aE, bB, bC int32
	var l, aF, aG, bD, aH, aI, aJ, bE, bF, n, z, aK, aL, s, aM, k int32
	var aN, o, A, aO, aP, aQ, p, aR, aS, f, B, aT, aU, aV, t int32
	var bG int64
	var bH float64
	_, _ = a2, a9
	L = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aX = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == L {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 56589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107423
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+106803, b)
	a = m.M
b:
	aV = m.G1
	Fn277(m, aV+56585, 879, aV+2009)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = f
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		t = f
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		t = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = f
	goto e
F:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	G = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if G != bd {
		goto H
	}
	Y = 24
I:
	Z = *(*int32)(unsafe.Add(a, uint32(x+Y)))
	if Z == 0 {
		goto o
	}
	bg = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, W, -2147483646, 0)
	a = m.M
	e = bg
J:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	if h == ac {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
L:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6])))
	c = m.Env.PyObject_Vectorcall(m, bk, b+68, int32(-2147483647), h)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if c == 0 {
		goto f
	}
	bl = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if c == aj {
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G27
	if ak != bm {
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn&-6 != 10 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = base.B2i32(bo == 1)
t:
	if H == 0 {
		goto O
	}
M:
	br = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[7])))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		p = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	p = bt
h:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		f = p
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	goto c
P:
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
i:
	a3 = m.G5
	if d != a3 {
		goto F
	}
	a4 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		f = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
	f = a6
	goto c
k:
	if l2 != 1 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = v
	goto i
l:
	E = 0
	aY = m.G1
	aZ = Fn411(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aY+56589, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < E {
		goto P
	}
	if l2 != 0 {
		d = g
		goto i
	}
	if g != 0 {
		d = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 56589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107423
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+106803, b+32)
	a = m.M
	goto b
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
u:
	p = 0
	goto h
g:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aQ = m.G1
	Fn277(m, aQ+56585, A, aQ+2009)
	a = m.M
	goto u
a:
	aN = m.G1
	Fn277(m, aN+56585, k, aN+2009)
	a = m.M
	goto u
j:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J != -1 {
		goto S
	}
	o = i
	A = 886
	goto g
s:
	as = m.Env.PyObject_Str(m, c)
	a = m.M
	if as != 0 {
		i = as
		goto j
	}
	k = 886
	goto a
O:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G33
	if bu != bv {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		i = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	i = c
	goto j
w:
	f = 0
	goto c
n:
	ap = m.G1
	Fn277(m, ap+56585, 882, ap+2009)
	a = m.M
	goto w
o:
	bh = m.Env.PyObject_VectorcallDict(m, x, W, int32(-2147483646), int32(0))
	a = m.M
	e = bh
	goto J
H:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if be&8 == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)+28))
	Y = bf
	goto I
f:
	ao = m.G1
	Fn277(m, ao+56585, 882, ao+2009)
	a = m.M
	goto w
K:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
N:
	bp = m.G25
	if ak == bp {
		bH = *(*float64)(unsafe.Add(a, uint32(c)+8))
		H = base.F64_eq(bH, float64(-1))
		goto t
	}
	bq = m.Env.PyObject_RichCompare(m, c, aj, int32(2))
	a = m.M
	al = Fn284(m, bq)
	a = m.M
	if 0 <= al {
		H = al
		goto t
	}
	k = 883
	goto a
S:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	av = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bw, K, bx)
	a = m.M
	if r == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		j = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	j = r
y:
	az = m.Env.PyObject_Size(m, j)
	a = m.M
	if az != -1 {
		goto U
	}
	o = j
	A = 887
	goto g
T:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto z
	}
	by = m.G20
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ax, bz)
	a = m.M
	if bA != 0 {
		goto V
	}
	k = 887
	goto a
z:
	ay = Fn278(m, K)
	a = m.M
	if ay != 0 {
		j = ay
		goto y
	}
	k = 887
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
U:
	aA = 3
	if aA < J {
		goto W
	}
	y = aA
X:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if az <= y {
		s = y
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
Y:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if l != 0 {
		goto Z
	}
	k = 887
	goto a
W:
	y = J
	goto X
d:
	aM = m.Env.PyLong_FromSsize_t(m, s)
	a = m.M
	if aM != 0 {
		p = aM
		goto h
	}
	k = 889
	goto a
Z:
	bD = m.G5
	aH = m.Env.PySequence_Contains(m, l, bD)
	a = m.M
	if !(0 <= aH) {
		o = l
		A = 887
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if aH != 1 {
		s = y
		goto d
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[9])))
	n = Fn259(m, bF)
	a = m.M
	if n == 0 {
		k = 888
		goto a
	}
	z = m.Env.PyObject_Size(m, n)
	a = m.M
	if z == -1 {
		o = n
		A = 888
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		s = z
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		s = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = z
	goto d
}
func Fn2412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bX, b, am, G, an, U, ao, V, ap, W, aq, X, bY, bZ, Y int32
	var ar, Z, as, aa, at, H, b0, b1, b2, ab, b3, b4, au, av, ac, ad int32
	var b5, ae, af, p, q, b6, b7, b8, b9, aw, ca, r, ax, e, cb, cc int32
	var c, ay, az, aA, cd, ce, cf, B, cg, ch, aB, aC, j, ci, cj, ck int32
	var aD, aE, aF, cl, cm, aG, cn, co, cp, d, aH, aI, cq, aJ, cr, aK int32
	var cs, ct, s, cu, cv, I, aL, aM, aN, aO, aP, aQ, aR, aS, cw, aT int32
	var cx, aU, cy, cz, t, aV, aW, aX, cA, aY, aZ, a0, cB, a1, cC, a2 int32
	var cD, cE, ag, k, cF, cG, cH, a3, a4, cI, a5, cJ, a6, cK, cL, l int32
	var cM, cN, cO, a7, a8, cP, a9, cQ, ba, cR, cS, u, bb, bc, cT, cU int32
	var g, bd, be, cV, cW, bf, cX, cY, cZ, n, bg, bh, c0, c1, bi, c2 int32
	var c3, c4, v, c5, c6, h, bj, bk, bl, bm, bn, bo, bp, c7, c8, bq int32
	var c9, da, db, dc, dd, de, df, br, bs, dg, dh, di, dj, bt, ah, J int32
	var K, L, bu, ai, bv, aj, ak, bw, w, x, bx, by, C, bz, bA, bB int32
	var bC, y, D, o, bD, bE, bF, bG, f, bH, z, A, bI, bJ, i, N int32
	var bK, bL, O, bM, bN, P, bO, bP, E, Q, dk, dl, dm, R, bQ, bR int32
	var S, bS, bT, T, bU, bV, bW, F int32
	var dn, do int64
	_, _, _ = b2, dc, dm
	al = 0
	bX = m.G0
	b = bX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	am = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	if l3 == al {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto s
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 29060
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+106803, b+16)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	bW = m.G1
	Fn2266(m, bW+64850, 406, bW+777)
	a = m.M
	F = 0
f:
	m.G0 = b + 112
	return F
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 29060
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Q+106803, b+48)
	a = m.M
	goto d
S:
	E = q + 2
	goto b
T:
	E = q + 3
	goto b
U:
	E = l2 + ad
	goto b
g:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ax + 1
V:
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	c = m.Env.PyObject_VectorcallMethod(m, cc, b+80, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if c != 0 {
		goto W
	}
	aA = m.G1
	Fn2266(m, aA+64850, 408, aA+777)
	a = m.M
	i = 0
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		F = i
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		F = i
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		F = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = i
	goto f
w:
	au = 3
	av = l2 & au
	if av == au {
		af = l2
		goto X
	}
	ac = b + 96 + l2<<2
	ad = 0
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b5 == 0 {
		goto U
	}
	ae = ad + 1
	if av^ae != 3 {
		ac = ac + 4
		ad = ae
		goto Y
	}
	af = l2 + ae
X:
	if uint32(l2) < 3 {
		goto g
	}
	p = b + 96 + af<<2
	q = af
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b6 == 0 {
		E = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b7 != 0 {
		goto aa
	}
	E = q + 1
	goto b
P:
	ab = 0
	b3 = m.G1
	b4 = Fn2356(m, l3, an, b+80, ab, b+96, l2, G, b3+65124, ab)
	a = m.M
	if b4 < ab {
		goto d
	}
	goto w
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto g
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = 0
	bY = m.G1
	bZ = Fn2356(m, l3, an, b+80, X, b+96, l2, G, bY+65124, X)
	a = m.M
	if bZ < X {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto w
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	goto t
Q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	goto u
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b8 == 0 {
		goto S
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if b9 == 0 {
		goto T
	}
	aw = q + 4
	if aw != 3 {
		p = p + 16
		q = aw
		goto Z
	}
	goto g
W:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[13])))
	cf = m.Env.PyObject_SetItem(m, e, ce, c)
	a = m.M
	if 0 <= cf {
		goto ah
	}
	y = 0
	D = 408
	o = c
i:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bF = m.G1
	Fn2266(m, bF+64850, D, bF+777)
	a = m.M
	bG = 0
	if y != 0 {
		z = y
		A = bG
		goto j
	}
	i = bG
	goto h
j:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		i = A
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		i = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	goto h
y:
	z = c
	A = 0
	goto j
a:
	bH = m.G1
	Fn2266(m, bH+64850, f, bH+777)
	a = m.M
	goto y
ah:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G33
	if cg != ch {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		j = c
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
	j = c
z:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[14])))
	ck = m.Env.PyObject_SetItem(m, e, cj, j)
	a = m.M
	if 0 <= ck {
		goto aj
	}
	y = c
	D = 409
	o = j
	goto i
ai:
	aC = m.Env.PyObject_Str(m, c)
	a = m.M
	if aC != 0 {
		j = aC
		goto z
	}
	f = 409
	goto a
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G9
	cm = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[15])))
	if aF == cl {
		goto ak
	}
	cn = m.G10
	if aF != cn {
		goto al
	}
ak:
	co = Fn2392(m, e, aG)
	a = m.M
	d = co
am:
	aH = 410
	if d == 0 {
		f = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
an:
	cq = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[16])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aK == 0 {
		goto ao
	}
	cs = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	s = cs
ap:
	if s == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	I = m.Env.PyObject_VectorcallMethod(m, cv, b+80, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if I == 0 {
		f = aH
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cw = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[18])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aU == 0 {
		goto ar
	}
	cy = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	t = cy
as:
	aV = 411
	if t == 0 {
		f = aV
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cA = m.G5
	if t != cA {
		goto at
	}
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		k = aY
		goto G
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	k = a0
G:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[19])))
	cH = m.Env.PyObject_SetItem(m, e, cG, k)
	a = m.M
	if 0 <= cH {
		goto au
	}
	y = c
	D = 411
	o = k
	goto i
al:
	cp = m.Env.PyObject_GetItem(m, e, aG)
	a = m.M
	d = cp
	goto am
ao:
	ct = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	s = ct
	goto ap
H:
	y = c
	D = 414
	o = h
	goto i
k:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		z = c
		A = bA
		goto j
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	z = c
	A = bC
	goto j
c:
	bz = m.G1
	Fn2266(m, bz+64850, C, bz+777)
	a = m.M
	goto y
q:
	if w == 0 {
		C = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		C = x
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		C = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	C = x
	goto c
I:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw
	if bw != 0 {
		w = aj
		x = ak
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	w = aj
	x = ak
	goto q
r:
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		w = K
		x = L
		goto q
	}
	ai = J
	bv = bu
	aj = K
	ak = L
	goto I
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		C = 410
		goto c
	}
	ah = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		goto av
	}
	ai = d
	bv = ah
	aj = 0
	ak = 410
	goto I
ar:
	cz = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	t = cz
	goto as
at:
	cB = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[19])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if a2 == 0 {
		goto aw
	}
	cD = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	ag = cD
ax:
	if ag == 0 {
		f = aV
		goto a
	}
	k = ag
	goto G
aw:
	cE = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	ag = cE
	goto ax
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	cI = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[18])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a6 == 0 {
		goto ay
	}
	cK = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	l = cK
az:
	if l != 0 {
		goto aA
	}
	f = 412
	goto a
ay:
	cL = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	l = cL
	goto az
aA:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[18])))
	cO = m.Env.PyObject_SetItem(m, e, cN, l)
	a = m.M
	if !(0 <= cO) {
		y = c
		D = 412
		o = l
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	cP = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[18])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if ba == 0 {
		goto aB
	}
	cR = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	u = cR
aC:
	if u != 0 {
		goto aD
	}
	f = 413
	goto a
aB:
	cS = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	u = cS
	goto aC
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	cT = m.G5
	if u == cT {
		goto aE
	}
	cU = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[20])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G9
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[19])))
	if be == cV {
		goto aG
	}
	cX = m.G10
	if be != cX {
		goto aH
	}
aG:
	cY = Fn2392(m, e, bf)
	a = m.M
	n = cY
aI:
	bg = 414
	if n != 0 {
		goto aJ
	}
	J = g
	K = 0
	L = bg
	goto r
aE:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[21])))
	di = m.G5
	dj = m.Env.PyObject_SetItem(m, e, dh, di)
	a = m.M
	if 0 <= dj {
		goto k
	}
	f = 416
	goto a
aH:
	cZ = m.Env.PyObject_GetItem(m, e, bf)
	a = m.M
	n = cZ
	goto aI
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c0 = m.G9
	c1 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[18])))
	if bh == c0 {
		goto aK
	}
	c2 = m.G10
	if bh != c2 {
		goto aL
	}
aK:
	c3 = Fn2392(m, e, bi)
	a = m.M
	v = c3
aM:
	if v == 0 {
		J = g
		K = n
		L = bg
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	h = m.Env.PyObject_VectorcallMethod(m, c6, b+80, int32(-2147483645), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if h != 0 {
		goto aN
	}
	f = 414
	goto a
aL:
	c4 = m.Env.PyObject_GetItem(m, e, bi)
	a = m.M
	v = c4
	goto aM
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c7 = m.G33
	if bp == c7 {
		goto aO
	}
	c8 = m.G5
	if h != c8 {
		bq = m.G1
		c9 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
		da = m.G16
		db = *(*int32)(unsafe.Add(a, uint32(da)))
		dc = m.Env.PyErr_Format(m, db, bq+28825, b)
		a = m.M
		goto H
	}
aO:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[21])))
	df = m.Env.PyObject_SetItem(m, e, de, h)
	a = m.M
	if df < 0 {
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto k
av:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = d
	K = 0
	L = 410
	goto r
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c2, b, a3, c3, W, a4, aI, a5, aJ, a6, aK, c4, c5, aL, a7, aM int32
	var a8, X, c6, c7, c8, aN, c9, da, a9, aO, aP, ba, db, bb, bc, aQ int32
	var E, F, dc, dd, de, df, bd, k, Y, G, be, dg, dh, Z, bf, bg int32
	var bh, bi, l, di, bj, dj, bk, dk, dl, h, bl, aR, bm, dm, dn, bn int32
	var bo, bp, bq, br, aa, bs, do, bt, dp, aS, ab, ac, ad, bu, ae, c int32
	var I, bv, f, g, o, dq, dr, bw, ds, aT, bx, aU, by, bz, aV, aW int32
	var bA, bB, dt, du, dv, aX, bC, bD, dw, bE, dx, bF, dy, dz, bG, bH int32
	var bI, bJ, d, J, bK, dA, dB, bL, bM, af, bN, dC, bO, aY, bP, bQ int32
	var K, dD, dE, dF, dG, bR, bS, bT, dH, dI, dJ, ag, bU, aZ, bV, bW int32
	var a0, bX, L, N, bY, bZ, j, b0, b1, dK, a1, u, O, dL, dM, b2 int32
	var b3, b4, b5, b6, e, i, b7, b8, b9, ca, cb, cc, dN, dO, H, cd int32
	var ce, cf, cg, ch, n, ci, cj, ck, ah, cl, dP, dQ, cm, cn, co, cp int32
	var cq, cr, cs, ct, dR, cu, cv, dS, dT, dU, p, q, r, s, t, a2 int32
	var cw, cx, ai, aj, ak, al, am, cy, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, cz, cA, v, w, x, y, z, A, cB, cC int32
	var cD, cE, cF, cG, P, Q, R, cH, aB, B, C, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, S, aC, D, cR, cS, aD, cT, cU, aE, cV, cW, T int32
	var aF, dV, dW, dX, aG, cX, cY, aH, cZ, c0, c1, U, V int32
	var dY int64
	_, _, _, _, _ = c8, dG, dJ, dU, dX
	c2 = m.G0
	b = c2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	a3 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	dY = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	if l3 == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto c
	}
	if W == 0 {
		goto w
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto x
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 92720
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 29060
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, X+106803, b+48)
	a = m.M
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
k:
	c1 = m.G1
	Fn2591(m, c1+92698, 451, c1+2886)
	a = m.M
	U = 0
	V = b
e:
	m.G0 = V + 128
	return U
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cY
	if cY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF + 92720
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF + 29060
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aF+106803, b+80)
	a = m.M
	goto c
W:
	T = E + 2
	goto b
X:
	T = E + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	if Y == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 2
y:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	Z = m.Env.PyObject_VectorcallMethod(m, dh, b+104, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if Z != 0 {
		goto Y
	}
	cO = 456
	cP = k
Z:
	cQ = m.G1
	Fn2591(m, cQ+92698, cO, cQ+2886)
	a = m.M
	S = 0
	aC = cP
	D = b
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(D)+120))
	if aD == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(D)+124))
	if aE == 0 {
		U = S
		V = D
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		U = S
		V = D
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cW
	if cW != 0 {
		U = S
		V = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	U = S
	V = D
	goto e
B:
	a9 = (2 - l2) & 3
	if a9 == 0 {
		aQ = l2
		goto ab
	}
	aO = l2
	aP = b + 120 + l2<<2
	ba = a9
ac:
	db = *(*int32)(unsafe.Add(a, uint32(aP)))
	if db == 0 {
		T = aO
		goto b
	}
	bb = aO + 1
	bc = ba + -1
	if bc != 0 {
		aO = bb
		aP = aP + 4
		ba = bc
		goto ac
	}
	aQ = bb
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	E = aQ
	F = b + 120 + aQ<<2
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if dc == 0 {
		T = E
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dd != 0 {
		goto ae
	}
	T = E + 1
	goto b
T:
	aN = 0
	c9 = m.G1
	da = Fn2694(m, l3, a4, b+104, aN, b+120, l2, W, c9+92720, aN)
	a = m.M
	if da < aN {
		goto c
	}
	goto B
w:
	if l2 != 2 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < a7 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = a7 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < a8 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = a8 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	goto f
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = 0
	c4 = m.G1
	c5 = Fn2694(m, l3, a4, b+104, aK, b+120, l2, W, c4+92720, aK)
	a = m.M
	if c5 < aK {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
U:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	goto x
ae:
	de = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if de == 0 {
		goto W
	}
	df = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if df == 0 {
		goto X
	}
	bd = E + 4
	if bd != 2 {
		E = bd
		F = F + 16
		goto ad
	}
	goto f
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		cO = 457
		cP = Z
		goto Z
	}
	di = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[26])))
	dj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bk == 0 {
		goto aj
	}
	dk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, G, bj)
	a = m.M
	h = dk
ak:
	if h != 0 {
		goto al
	}
	bl = m.G1
	Fn2591(m, bl+92698, 458, bl+2886)
	a = m.M
	aR = 0
	aB = aR
	B = aR
	C = aR
m:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if B == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	S = aB
	aC = Z
	D = b
	goto aa
aj:
	dl = m.Env.PyObject_GetAttr(m, G, bj)
	a = m.M
	h = dl
	goto ak
al:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dm = m.G11
	if bm == dm {
		goto am
	}
	dn = m.G13
	if bm != dn {
		goto an
	}
am:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if bn <= 1073741823 {
		goto ao
	}
	ae = 0
	c = h
	I = 0
p:
	bv = 0
	f = bv
	g = bv
	o = ae
g:
	if I != 0 {
		goto ap
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dq != dr {
		goto aq
	}
	if bw <= o {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ds+o<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bx < 1073741824 {
		bz = bx
		aV = aT
		goto E
	}
	aW = aT
F:
	d = aW
	J = o + 1
ar:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G13
	if bK == dA {
		goto as
	}
	dB = m.G11
	if bK != dB {
		goto at
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 2 {
		K = bL
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		bO = bM
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bN + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = dC
au:
	aY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if bP <= 1073741823 {
		bW = af
		a0 = aY
		bX = bP
		goto H
	}
	L = af
	N = aY
I:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		e = L
		i = N
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		b4 = L
		b5 = d
		b6 = N
		goto J
	}
	e = L
	i = N
i:
	if f == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cb + 1
av:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	H = m.Env.PyObject_VectorcallMethod(m, dO, b+104, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if H != 0 {
		goto aw
	}
	cq = 459
ax:
	ai = e
	aj = i
	ak = cq
	al = c
	am = 0
s:
	cy = 0
	an = cy
	ao = ai
	ap = cy
	aq = aj
	ar = ak
	as = al
	at = am
L:
	if as == 0 {
		v = an
		w = ao
		x = ap
		y = aq
		z = ar
		A = at
		goto t
	}
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = at
ay:
	cz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cz {
		v = au
		w = av
		x = aw
		y = ax
		z = ay
		A = aA
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cA
	if cA != 0 {
		v = au
		w = av
		x = aw
		y = ax
		z = ay
		A = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	v = au
	w = av
	x = aw
	y = ax
	z = ay
	A = aA
t:
	if v == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if A == 0 {
		P = w
		Q = y
		R = z
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		P = w
		Q = y
		R = z
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		P = w
		Q = y
		R = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	P = w
	Q = y
	R = z
j:
	cH = m.G1
	Fn2591(m, cH+92698, R, cH+2886)
	a = m.M
	aB = 0
	B = P
	C = Q
	goto m
a:
	a2 = 0
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		ai = p
		aj = r
		ak = s
		al = t
		am = a2
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		ai = p
		aj = r
		ak = s
		al = t
		am = a2
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ai = p
	aj = r
	ak = s
	al = t
	am = a2
	goto s
M:
	if 1073741823 < aS {
		ae = ab
		c = ac
		I = ad
		goto p
	}
	bu = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		ae = ab
		c = ac
		I = ad
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ae = ab
	c = ac
	I = ad
	goto p
an:
	bq = 458
	br = 0
	aa = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aa != 0 {
		goto az
	}
	bs = 0
	p = br
	q = h
	r = bs
	s = bq
	t = bs
	goto a
ao:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	bp = 0
	aS = bo
	ab = bp
	ac = h
	ad = bp
	goto M
az:
	do = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(do)+112))
	if bt == 0 {
		p = br
		q = h
		r = 0
		s = bq
		t = aa
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = dp
	ab = -1
	ac = aa
	ad = bt
	goto M
N:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto O
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	dR = Fn2729(m)
	a = m.M
	if dR != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr
	cu = m.G1
	if u != 0 {
		goto aB
	}
	cv = 29060
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu + cv
	dS = m.G34
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, cu+55889, b+32)
	a = m.M
aA:
	an = u
	ao = f
	ap = 0
	aq = g
	ar = 458
	as = c
	at = 0
	goto L
aD:
	p = e
	q = co
	r = i
	s = cp
	t = c
	goto a
h:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	dw = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[26])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if bF == 0 {
		goto aE
	}
	dy = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, G, bE, l)
	a = m.M
	bG = dy
aF:
	if 0 <= bG {
		goto aG
	}
	P = f
	Q = g
	R = 461
	goto j
ap:
	bA = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bA != 0 {
		d = bA
		J = o
		goto ar
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto h
	}
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = Fn2615(m, bB, du)
	a = m.M
	if dv != 0 {
		goto aH
	}
	aX = 0
	au = aX
	av = f
	aw = aX
	ax = g
	ay = 458
	az = c
	aA = aX
	goto ay
E:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
	aW = aV
	goto F
aq:
	if bw <= o {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < by {
		aW = aU
		goto F
	}
	bz = by
	aV = aU
	goto E
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aE:
	dz = m.Env.PyObject_SetAttr(m, G, bE, l)
	a = m.M
	bG = dz
	goto aF
aG:
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		aB = bH
		B = f
		C = g
		goto m
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	aB = bJ
	B = f
	C = g
	goto m
J:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = b4
	i = b6
	goto i
at:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aI
	}
	p = f
	q = d
	r = g
	s = 458
	t = c
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(a0))) = bX + 1
	L = bW
	N = a0
	goto I
aJ:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU + 1
aK:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= bV {
		L = ag
		N = aZ
		goto I
	}
	bW = ag
	a0 = aZ
	bX = bV
	goto H
G:
	if K < 3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dD = m.G1
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+106887, b)
	a = m.M
	p = f
	q = d
	r = g
	s = 458
	t = c
	goto a
as:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 2 {
		goto aJ
	}
	K = bQ
	goto G
aL:
	bR = 458
	if K < 0 {
		p = f
		q = d
		r = g
		s = bR
		t = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	bS = m.G1
	if K == 1 {
		goto aM
	}
	bT = 29060
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bS+55889, b+16)
	a = m.M
	p = f
	q = d
	r = g
	s = bR
	t = c
	goto a
aM:
	bT = 107423
	goto aN
aI:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	u = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		cr = 0
		goto N
	}
	O = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if O == 0 {
		cr = 1
		goto N
	}
	dL = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dM = Fn2728(m, dL, 2)
	a = m.M
	if !(0 <= dM) {
		an = u
		ao = f
		ap = O
		aq = g
		ar = 458
		as = c
		at = j
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		e = u
		i = O
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		e = u
		i = O
		goto i
	}
	b4 = u
	b5 = j
	b6 = O
	goto J
aw:
	cf = Fn2746(m, H, Z)
	a = m.M
	if 0 <= cf {
		goto aO
	}
	co = H
	cp = 459
aP:
	goto aD
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if cf == 0 {
		f = e
		g = i
		o = J
		goto g
	}
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		cq = 460
		goto ax
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = i
	ck = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ck <= ah {
		goto S
	}
	if ah <= ck>>1 {
		goto S
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cl + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah + 1
	dP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(dP+ah<<2))) = n
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		f = e
		g = i
		o = J
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		f = e
		g = i
		o = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = e
	g = i
	o = J
	goto g
S:
	dQ = m.Env.PyList_Append(m, l, n)
	a = m.M
	if dQ != -1 {
		goto aT
	}
	co = n
	cp = 460
	goto aP
aB:
	cv = 107423
	goto aC
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, dh, b, a3, aC, aD, a4, aE, a5, aF, a6, aG, di, dj, a7, dk int32
	var a8, dl, a9, V, dm, aH, dn, W, ba, aI, aJ, bb, aK, bc, do, bd int32
	var dp, be, F, dq, bf, bg, dr, ds, dt, q, j, X, B, aL, du, dv int32
	var C, bh, bi, bj, bk, dw, bl, dx, bm, dy, dz, h, bn, dA, dB, bo int32
	var bp, bq, br, bs, Y, bt, dC, bu, dD, aM, Z, aa, ab, bv, ac, c int32
	var G, bw, f, r, g, dE, dF, bx, dG, aN, by, aO, bz, bA, aP, aQ int32
	var bB, bC, dH, dI, dJ, aR, bD, bE, bF, d, bG, bH, dK, dL, bI, bJ int32
	var ad, bK, dM, bL, aS, bM, bN, H, dN, dO, dP, dQ, bO, bP, bQ, dR int32
	var dS, dT, ae, bR, aT, bS, bT, aU, bU, I, J, bV, bW, i, bX, bY int32
	var dU, aV, p, K, dV, dW, bZ, b0, b1, b2, b3, e, n, b4, b5, b6 int32
	var b7, b8, b9, dX, dY, D, ca, cb, cc, cd, ce, cf, dZ, cg, d0, ch int32
	var d1, d2, k, ci, cj, d3, d4, ck, cl, cm, aW, cn, co, cp, cq, cr int32
	var aX, aY, cs, ct, cu, cv, cw, cx, d5, cy, cz, d6, d7, d8, o, s int32
	var t, u, v, cA, cB, cC, cD, cE, cF, cG, cH, L, N, O, P, Q int32
	var R, S, af, ag, ah, ai, aj, ak, al, cI, cJ, w, am, x, an, ao int32
	var y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, at, cX, cY, E, l, z, A, cZ, c0, c1 int32
	var c2, au, c3, c4, av, c5, c6, aw, c7, c8, c9, ax, d9, ea, eb, ay int32
	var da, db, az, dc, dd, aA, de, df, dg, T, U int32
	var ec, ed int64
	_, _, _, _, _, _ = dq, dt, dQ, dT, d8, eb
	aB = 0
	dh = m.G0
	b = dh - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	a3 = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	if l3 == aB {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 13387
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29060
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	bf = F + 7696
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 2 {
		goto ab
	}
	bg = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, F+106803, b)
	a = m.M
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if az == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dg = m.G1
	Fn2591(m, dg+13287, 506, dg+2886)
	a = m.M
	T = b
	U = 0
d:
	m.G0 = T + 144
	return U
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ay == 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = db
	if db != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 13387
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 29060
	d9 = m.G16
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ax+106803, b+80)
	a = m.M
	goto g
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	if X == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 2
B:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	C = m.Env.PyObject_VectorcallMethod(m, dv, b+112, int32(-2147483647), aL)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if C != 0 {
		goto ad
	}
	cQ = j
	cR = 512
ae:
	cS = aL
	cT = cQ
	cU = cR
	cV = 0
af:
	cW = m.G1
	Fn2591(m, cW+13287, cU, cW+2886)
	a = m.M
	aZ = cS
	a0 = cT
	a1 = 0
	a2 = cV
ag:
	if aZ == 0 {
		E = a0
		l = b
		z = a1
		A = a2
		goto j
	}
	ap = aZ
	aq = a0
	ar = b
	as = a1
	at = a2
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		E = aq
		l = ar
		z = as
		A = at
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		E = aq
		l = ar
		z = as
		A = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	E = aq
	l = ar
	z = as
	A = at
j:
	if A == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	au = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if au == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if av == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+136))
	if aw == 0 {
		T = l
		U = z
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		T = l
		U = z
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		T = l
		U = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	T = l
	U = z
	goto d
w:
	switch l2 + -2 {
	case 0:
		aI = aB
		goto E
	case 1:
		goto ai
	default:
		goto Y
	}
x:
	aG = 0
	di = m.G1
	dj = Fn2694(m, l3, l1+l2<<2, b+112, aG, b+128, l2, aC, di+13387, aG)
	a = m.M
	if dj < aG {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		V = a7
		goto aj
	}
	dk = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a8 {
		goto ak
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = a8 + 1
ak:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	V = a9
aj:
	if 1 < uint32(l2) {
		q = V
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if dm == 0 {
		c9 = l2
		goto A
	}
	aH = l2 + 1
	if aH == 2 {
		q = V
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+128+aH<<2)))
	if dn == 0 {
		c9 = aH
		goto A
	}
	q = V
	goto b
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a5 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	goto y
X:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	goto z
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bb + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	if aI != 0 {
		q = aI
		goto b
	}
	do = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bd {
		goto aq
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bd + 1
aq:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	q = be
	goto b
ai:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aI = W
	goto E
Z:
	bf = F + 8377
	goto aa
ab:
	bg = 2
	goto ac
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dw = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[26])))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bm == 0 {
		goto as
	}
	dy = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, B, bl)
	a = m.M
	h = dy
at:
	if h != 0 {
		goto au
	}
	cQ = C
	cR = 513
	goto ae
as:
	dz = m.Env.PyObject_GetAttr(m, B, bl)
	a = m.M
	h = dz
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G11
	if bn == dA {
		goto av
	}
	dB = m.G13
	if bn != dB {
		goto aw
	}
av:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo <= 1073741823 {
		goto ax
	}
	ac = 0
	c = h
	G = 0
n:
	bw = 0
	f = bw
	r = ac
	g = bw
ay:
	if G != 0 {
		goto az
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE != dF {
		goto aA
	}
	if bx <= r {
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dG+r<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if by < 1073741824 {
		bA = by
		aP = aN
		goto G
	}
	aQ = aN
H:
	d = aQ
	bG = r + 1
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G13
	if bH == dK {
		goto aC
	}
	dL = m.G11
	if bH != dL {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bI != 2 {
		H = bI
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bK {
		bL = bJ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK + 1
	dM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = dM
aE:
	aS = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bM <= 1073741823 {
		bT = ad
		aU = aS
		bU = bM
		goto J
	}
	I = ad
	J = aS
K:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		e = I
		n = J
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		b1 = I
		b2 = d
		b3 = J
		goto L
	}
	e = I
	n = J
f:
	if f == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aF:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	D = m.Env.PyObject_VectorcallMethod(m, dY, b+112, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	cc = 0
	if D != 0 {
		goto aG
	}
	aX = 514
	aY = cc
N:
	cs = 0
	L = cs
	N = aX
	O = c
	P = cs
	Q = e
	R = n
	S = aY
q:
	if O == 0 {
		w = L
		am = N
		x = P
		an = Q
		ao = R
		y = S
		goto r
	}
	af = L
	ag = N
	ah = O
	ai = P
	aj = Q
	ak = R
	al = S
aH:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		w = af
		am = ag
		x = ai
		an = aj
		ao = ak
		y = al
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		w = af
		am = ag
		x = ai
		an = aj
		ao = ak
		y = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	w = af
	am = ag
	x = ai
	an = aj
	ao = ak
	y = al
r:
	if w == 0 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cS = an
	cT = C
	cU = am
	cV = ao
	goto af
O:
	L = cC
	N = cD
	O = cE
	P = cF
	Q = cG
	R = cH
	S = 0
	goto q
a:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cC = 0
	cD = s
	cE = t
	cF = 0
	cG = u
	cH = v
	goto O
Q:
	if 1073741823 < aM {
		ac = Z
		c = aa
		G = ab
		goto n
	}
	bv = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		ac = Z
		c = aa
		G = ab
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = Z
	c = aa
	G = ab
	goto n
aw:
	br = 513
	bs = 0
	Y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if Y != 0 {
		goto aI
	}
	bt = 0
	o = h
	s = br
	t = bt
	u = bs
	v = bt
	goto a
ax:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	bq = 0
	aM = bp
	Z = bq
	aa = h
	ab = bq
	goto Q
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	if bu == 0 {
		o = h
		s = br
		t = Y
		u = bs
		v = 0
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = dD
	Z = -1
	aa = Y
	ab = bu
	goto Q
R:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto S
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cw = 0
	cx = 513
	d5 = Fn2729(m)
	a = m.M
	if d5 != 0 {
		cC = p
		cD = cx
		cE = c
		cF = cw
		cG = f
		cH = g
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	cy = m.G1
	if p != 0 {
		goto aJ
	}
	cz = 29060
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy + cz
	d6 = m.G34
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cy+55889, b+64)
	a = m.M
	L = p
	N = cx
	O = c
	P = cw
	Q = f
	R = g
	S = 0
	goto q
aL:
	dZ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[29])))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if ch == 0 {
		goto aM
	}
	d1 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, B, cg)
	a = m.M
	k = d1
aN:
	ci = 515
	if k == 0 {
		aX = ci
		aY = cc
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ck = 0
	cl = m.Env.PyObject_VectorcallMethod(m, d4, b+112, int32(-2147483645), ck)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto v
	}
	aW = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		co = aW
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto v
	}
	co = cn
aP:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if cl == 0 {
		aX = ci
		aY = ck
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	ap = e
	aq = C
	ar = b
	as = cl
	at = n
	goto ah
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bF + 1
aQ:
	aZ = f
	a0 = C
	a1 = q
	a2 = g
	goto ag
az:
	bB = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bB != 0 {
		d = bB
		bG = r
		goto aB
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto e
	}
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = Fn2615(m, bC, dI)
	a = m.M
	if dJ != 0 {
		goto aR
	}
	aR = 0
	af = aR
	ag = 513
	ah = c
	ai = aR
	aj = f
	ak = g
	al = aR
	goto aH
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bA + 1
	aQ = aP
	goto H
aA:
	if bx <= r {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16+r<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bz {
		aQ = aO
		goto H
	}
	bA = bz
	aP = aO
	goto G
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
L:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	e = b1
	n = b3
	goto f
aD:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto aS
	}
	o = d
	s = 513
	t = c
	u = f
	v = g
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU + 1
	I = bT
	J = aU
	goto K
aT:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
aU:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= bS {
		I = ae
		J = aT
		goto K
	}
	bT = ae
	aU = aT
	bU = bS
	goto J
I:
	if H < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dN = m.G1
	dO = m.G34
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+106887, b+32)
	a = m.M
	o = d
	s = 513
	t = c
	u = f
	v = g
	goto a
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 2 {
		goto aT
	}
	H = bN
	goto I
aV:
	bO = 513
	if H < 0 {
		o = d
		s = bO
		t = c
		u = f
		v = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	bP = m.G1
	if H == 1 {
		goto aW
	}
	bQ = 29060
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP + bQ
	dR = m.G34
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, bP+55889, b+48)
	a = m.M
	o = d
	s = bO
	t = c
	u = f
	v = g
	goto a
aW:
	bQ = 107423
	goto aX
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dU)+112))
	p = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if p == 0 {
		ct = 0
		goto R
	}
	K = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K == 0 {
		ct = 1
		goto R
	}
	dV = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dW = Fn2728(m, dV, 2)
	a = m.M
	if !(0 <= dW) {
		L = p
		N = 513
		O = c
		P = K
		Q = f
		R = g
		S = i
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		e = p
		n = K
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		e = p
		n = K
		goto f
	}
	b1 = p
	b2 = i
	b3 = K
	goto L
aG:
	cd = Fn2716(m, D, C)
	a = m.M
	if !(0 <= cd) {
		o = D
		s = 514
		t = c
		u = e
		v = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if cd == 0 {
		f = e
		r = bG
		g = n
		goto ay
	}
	goto aL
aM:
	d2 = m.Env.PyObject_GetAttr(m, B, cg)
	a = m.M
	k = d2
	goto aN
aJ:
	cz = 107423
	goto aK
}
func Fn6905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cJ, c, b, cK, cL, aO, cM, cN, cO, I, aP, aQ, cP, cQ, h, aR int32
	var aS, aT, cR, cS, aU, aV, aW, aX, aY, T, aZ, cT, a0, cU, aq, U int32
	var V, W, a1, a2, ar, cV, cW, q, Q, J, s, K, cX, cY, a3, cZ int32
	var as, a4, at, a5, au, a6, av, a7, a8, c0, c1, c2, L, a9, ba, bb int32
	var bc, bd, be, d, bf, bg, X, bh, bi, bj, c3, aw, c4, R, bk, bl int32
	var c5, c6, c7, bm, r, c8, bn, c9, bo, da, db, i, bp, bq, br, bs int32
	var bt, ax, dc, dd, bu, bv, ay, bw, bx, by, Y, bz, bA, N, bB, az int32
	var de, df, O, bC, bD, dg, bE, dh, di, dj, bF, bG, P, bH, bI, dk int32
	var dl, Z, bJ, bK, bL, aa, bM, bN, bO, bP, dm, dn, aA, w, do, bQ int32
	var aB, bR, aC, bS, dp, bT, dq, x, y, ab, aD, z, dr, ds, dt, du int32
	var dv, dw, ac, bU, bV, bW, bX, bY, bZ, b0, b1, b2, dx, b3, aE, dy int32
	var b4, dz, dA, A, aF, S, e, b5, b6, aG, dB, b7, b8, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, ad, b9, dN, aH, ae, ca, f, dO int32
	var cb, aI, dP, cc, dQ, dR, B, cd, g, ce, cf, aJ, dS, cg, ch, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, af, d4, aK, ag, ci, p int32
	var d5, d6, cj, d7, d8, ck, cl, cm, cn, co, ah, cp, cq, cr, cs, ct int32
	var aL, ai, aj, cu, cv, ak, al, am, an, C, D, E, F, G, aM, cw int32
	var cx, t, u, v, cy, j, k, l, n, o, cz, cA, cB, cC, cD, cE int32
	var cF, cG, H, d9, cH, cI, ao, aN int32
	var ea, eb, ec, ap, ed float64
	cJ = m.G0
	c = cJ - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cK {
	case 0:
		goto U
	case 1:
		goto V
	default:
		aN = 0
	}
w:
	m.G0 = c + 16
	return aN
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	aN = ao
	goto w
c:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d9 != 0 {
		goto W
	}
	ao = 0
	goto f
a:
	if l == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto k
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if n == 0 {
		H = k
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		H = k
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		H = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	H = k
	goto c
b:
	cy = 0
	j = cy
	k = t
	l = u
	n = cy
	o = v
	goto a
x:
	t = 2398
	u = d
	v = 0
	goto b
d:
	aM = 0
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		j = aM
		k = D
		l = E
		n = F
		o = G
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		j = aM
		k = D
		l = E
		n = F
		o = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	j = aM
	k = D
	l = E
	n = F
	o = G
	goto a
g:
	C = ak
	D = al
	E = am
	F = an
	G = 0
	goto d
y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	if X == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	bj = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[32])))
	c4 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c3, aw, c4)
	a = m.M
	if R == 0 {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		r = R
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
	r = R
z:
	c8 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[33])))
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bo == 0 {
		goto Y
	}
	da = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, r, bn)
	a = m.M
	i = da
Z:
	bp = 2398
	if i != 0 {
		goto aa
	}
	bq = 0
	j = r
	k = bp
	l = d
	n = bq
	o = bq
	goto a
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		ao = bb
		goto f
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	ao = bd
	goto f
ab:
	a7 = m.T0[J].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if a7 != 0 {
		be = a7
		d = q
		bf = Q
		bg = J
		goto y
	}
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		L = q
		goto h
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn6292(m, a8, c1)
	a = m.M
	if c2 != 0 {
		goto ac
	}
	t = 2397
	u = q
	v = 0
	goto b
B:
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cY = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cX != cY {
		goto ad
	}
	if a3 <= K {
		L = s
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cZ+K<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a4 < 1073741824 {
		au = as
		a6 = a4
		goto C
	}
	av = as
D:
	be = av
	d = s
	bf = K + 1
	bg = 0
	goto y
i:
	if J != 0 {
		goto ab
	}
	s = q
	K = Q
	goto B
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	if l2 == ar {
		goto ae
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = a2
	Q = cW
	J = cV
	goto i
U:
	cL = m.G5
	if l2 == cL {
		goto af
	}
	aO = 2396
	if l2 == 0 {
		H = aO
		goto c
	}
	cM = m.G1
	cN = m.G16
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+38801)
	a = m.M
	H = aO
	goto c
af:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP + 1
ag:
	aQ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	h = m.Env.PyObject_VectorcallMethod(m, cQ, c, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if h == 0 {
		H = 2397
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G11
	if aT == cR {
		goto ah
	}
	cS = m.G13
	if aT != cS {
		goto ai
	}
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU <= 1073741823 {
		goto aj
	}
	s = h
	K = 0
	goto B
F:
	if 1073741823 < aq {
		q = U
		Q = V
		J = W
		goto i
	}
	a1 = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		q = U
		Q = V
		J = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = U
	Q = V
	J = W
	goto i
ai:
	aX = 2397
	aY = 0
	T = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if T != 0 {
		goto ak
	}
	aZ = 0
	C = h
	D = aX
	E = aZ
	F = aY
	G = aZ
	goto d
aj:
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 0
	aq = aV
	U = h
	V = aW
	W = aW
	goto F
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	if a0 == 0 {
		ak = h
		al = aX
		am = T
		an = aY
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = cU
	U = T
	V = -1
	W = a0
	goto F
ae:
	t = 2407
	u = a2
	v = ar
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
	av = au
	goto D
ad:
	if a3 <= K {
		L = s
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s+K<<2+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		av = at
		goto D
	}
	au = at
	a6 = a5
	goto C
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	L = q
	goto h
X:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto al
	}
	c5 = m.G20
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bl, c6)
	a = m.M
	if c7 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	bm = Fn6258(m, aw)
	a = m.M
	if bm == 0 {
		goto x
	}
	r = bm
	goto z
Y:
	db = m.Env.PyObject_GetAttr(m, r, bn)
	a = m.M
	i = db
	goto Z
aa:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
am:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bu = m.Env.PyObject_VectorcallMethod(m, dd, c, int32(-2147483647), ax)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto n
	}
	ay = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		bx = ay
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw
an:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if bu == 0 {
		t = bp
		u = d
		v = ax
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	if Y == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
ao:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = m.Env.PyObject_VectorcallMethod(m, df, c, int32(-2147483647), az)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if O == 0 {
		t = 2399
		u = d
		v = az
		goto b
	}
	dg = m.G1
	bE = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[38])))
	dj = m.Env.PyObject_SetItem(m, dh, di, O)
	a = m.M
	if !(bE <= dj) {
		ak = O
		al = 2399
		am = d
		an = bE
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bH + 1
ap:
	bI = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Z = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, dl, c, int32(-2147483646), Z)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if bJ == 0 {
		t = 2400
		u = d
		v = Z
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	if aa == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto p
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4607182418800017408
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if dm&16 == 0 {
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aA = dn
aq:
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	if w == 0 {
		goto ar
	}
	do = m.G5
	if w != do {
		goto as
	}
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bQ != 0 {
		aA = bQ
		goto aq
	}
	aB = 0
	x = aB
	y = aB
	ab = bO
	aD = bP
	z = aB
at:
	dr = m.G25
	if aD != dr {
		goto au
	}
	ea = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	ap = ea
K:
	if base.F64_ne(ap, float64(-1)) != 0 {
		goto L
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto L
	}
	du = m.G34
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = Fn6734(m, l1, dv)
	a = m.M
	if dw == 0 {
		goto av
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bU
	if ac == bU {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	Fn6707(m, l1, y, x, z)
	a = m.M
e:
	dx = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[41])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if b4 == 0 {
		goto aw
	}
	dz = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, aE, b3)
	a = m.M
	A = dz
ax:
	if A != 0 {
		goto ay
	}
	t = 2408
	u = d
	v = Z
	goto b
av:
	Fn6707(m, l1, y, x, z)
	a = m.M
	t = 2404
	u = d
	v = Z
	goto b
as:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bR + 1
az:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS + 1
aA:
	dp = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	x = w
	y = aC
	ab = bT
	aD = dq
	z = dp
	goto at
au:
	ds = m.G27
	if aD == ds {
		eb = m.Env.PyLong_AsDouble(m, ab)
		a = m.M
		ap = eb
		goto K
	}
	ec = Fn6906(m, ab)
	a = m.M
	ap = ec
	goto K
L:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ap
	if y == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if z == 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
aw:
	dA = m.Env.PyObject_GetAttr(m, aE, b3)
	a = m.M
	A = dA
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aF = 0
	S = 2408
	e = Fn6235(m, A, c|4, -2147483648, aF)
	a = m.M
	if e == 0 {
		C = A
		D = S
		E = d
		F = 0
		G = aF
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dB = m.G33
	if aG != dB {
		goto aB
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b7 <= 1073741823 {
		goto aC
	}
	f = e
t:
	dO = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[42])))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if cc == 0 {
		goto aD
	}
	dQ = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, aI, cb)
	a = m.M
	B = dQ
aE:
	if B != 0 {
		goto aF
	}
	C = f
	D = S
	E = d
	F = 0
	G = aF
	goto d
N:
	if 1073741823 < aH {
		f = ae
		goto t
	}
	ca = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		f = ae
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = ae
	goto t
aB:
	dC = m.G27
	if aG != dC {
		goto aG
	}
	dD = m.G27
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ad = dF
O:
	if ad != 0 {
		goto aH
	}
	b9 = 0
	j = b9
	k = 2408
	l = d
	n = e
	o = b9
	goto a
aC:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	aH = b8
	ae = e
	goto N
aG:
	dG = m.G25
	if aG == dG {
		dH = m.G25
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ad = dJ
		goto O
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[43])))
	dM = m.Env.PyObject_Format(m, e, dL)
	a = m.M
	ad = dM
	goto O
aH:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = dN
	ae = ad
	goto N
aD:
	dR = m.Env.PyObject_GetAttr(m, aI, cb)
	a = m.M
	B = dR
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cd = 0
	g = Fn6235(m, B, c|4, -2147483648, cd)
	a = m.M
	if g == cd {
		ak = f
		al = S
		am = d
		an = B
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto P
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dS = m.G33
	if aJ != dS {
		goto aI
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if cg <= 1073741823 {
		goto aJ
	}
	p = g
u:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cl = 25
	cm = 31
	cn = 2
	co = 7
	ah = Fn6750(m, c, 3, d7+d8+1, ck<<(uint(cl)%32)>>(uint(cm)%32)+int32(uint32(ck)>>(uint(cn)%32))&co|(cj<<(uint(cl)%32)>>(uint(cm)%32)+int32(uint32(cj)>>(uint(cn)%32))&co))
	a = m.M
	if ah == 0 {
		ak = f
		al = S
		am = d
		an = p
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	ct = 0
	ed = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aL = m.Env.PyFloat_FromDouble(m, ed)
	a = m.M
	if aL != 0 {
		goto aK
	}
	j = ct
	k = 2409
	l = d
	n = 0
	o = ah
	goto a
S:
	if 1073741823 < aK {
		p = ag
		goto u
	}
	ci = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		p = ag
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = ag
	goto u
aI:
	dT = m.G27
	if aJ != dT {
		goto aL
	}
	dU = m.G27
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	af = dW
T:
	if af != 0 {
		goto aM
	}
	C = f
	D = S
	E = d
	F = 0
	G = g
	goto d
aJ:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	aK = ch
	ag = g
	goto S
aL:
	dX = m.G25
	if aJ == dX {
		dY = m.G25
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)+44))
		d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		af = d0
		goto T
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[43])))
	d3 = m.Env.PyObject_Format(m, g, d2)
	a = m.M
	af = d3
	goto T
aM:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = d4
	ag = af
	goto S
aK:
	ai = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ai == 0 {
		j = ct
		k = 2408
		l = d
		n = aL
		o = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aN = ai
	goto w
W:
	cH = 0
	Fn6696(m, cH)
	a = m.M
	cI = m.G1
	Fn6255(m, cI+25655, H, cI+2714)
	a = m.M
	ao = cH
	goto f
}
func Fn8108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ch, b, ci, ad, ae, aC, cj, ck, t, L, cl, cm, cn, N, aD int32
	var e, aE, co, aF, cp, aG, cq, O, cr, cs, ct, aH, aI, cu, g, aJ int32
	var af, ag, cv, aK, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, P int32
	var aL, aM, cH, aN, cI, aO, cJ, cK, f, ah, cL, aP, aQ, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, Q, cX, ai, R, aR, q, r, aj int32
	var aS, aT, aU, aV, aW, cY, ak, cZ, E, aX, aY, c0, c1, c2, al, S int32
	var c3, aZ, c4, a0, c5, c6, n, a1, am, a2, a3, a4, c7, c8, an, ao int32
	var a5, a6, a7, a8, C, F, a9, ba, bb, c9, da, c, bc, bd, be, bf int32
	var T, bg, bh, db, dc, dd, bi, de, bj, df, dg, j, bk, dh, di, dj int32
	var dk, bl, bm, bn, bo, bp, bq, dl, dm, ap, dn, br, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, U, d, dz, bs, dA, bt, dB, dC, h int32
	var u, aq, dD, dE, dF, bu, bv, bw, dG, V, ar, bx, k, dH, dI, W int32
	var by, bz, bA, o, bB, bC, dJ, bD, dK, bE, dL, dM, v, bF, bG, i int32
	var bH, bI, as, dN, bJ, bK, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, X, dZ, Y, at, bL, l, d0, d1, bM, d2, d3, bN, bO, bP, bQ int32
	var bR, D, bS, bT, bU, bV, bW, bX, bY, bZ, G, H, I, b0, b1, b2 int32
	var au, av, aw, ax, w, p, x, y, z, b3, b4, b5, J, A, Z, B int32
	var aa, b6, b7, b8, b9, ca, cb, cc, ay, d4, az, ab, aA, cd, s, ac int32
	var ce, cf, cg, K int32
	var d5 int64
	_, _ = cn, ct
	aB = 0
	ch = m.G0
	b = ch - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	ci = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == aB {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 76780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 107423
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+106803, b)
	a = m.M
b:
	cg = m.G1
	Fn8042(m, cg+76766, 95, cg+1882)
	a = m.M
	K = 0
c:
	m.G0 = b + 96
	return K
r:
	aJ = 96
	af = 0
	if g == af {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G33
	if ag != cv {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cH = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[48])))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aO == 0 {
		goto ae
	}
	cJ = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	f = cJ
af:
	if f == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = m.G33
	if ah != cL {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto ah
	}
	q = f
f:
	r = Fn8107(m, b+92, q)
	a = m.M
	if r != 0 {
		goto ai
	}
	J = 0
	A = q
	Z = aJ
	B = af
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	cc = m.G1
	Fn8042(m, cc+76766, Z, cc+1882)
	a = m.M
	if J != 0 {
		ay = J
		goto u
	}
	s = 0
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		K = s
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ce {
		K = s
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cf
	if cf != 0 {
		K = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = s
	goto c
aj:
	cu = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	g = cu
	goto r
ak:
	if t == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
k:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	co = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[46])))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aG == aE {
		goto aj
	}
	cq = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	g = cq
	goto r
p:
	if l2 != 1 {
		goto aa
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	e = N
	goto k
q:
	cj = m.G1
	ck = Fn8089(m, l3, l1+l2<<2, b+64, b+60, l2, ad, cj+76780)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ck < 0 {
		goto ak
	}
	if l2 != 0 {
		e = t
		goto k
	}
	if t != 0 {
		e = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 76780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 107423
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+106803, b+32)
	a = m.M
	goto b
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto q
v:
	if 1073741823 < az {
		s = ab
		goto d
	}
	cd = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cd
	if cd != 0 {
		s = ab
		goto d
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	s = ab
	goto d
u:
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = d4
	ab = 0
	aA = ay
	goto v
s:
	b5 = 0
	J = b5
	A = b5
	Z = aJ
	B = af
	goto g
a:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	J = x
	A = w
	Z = y
	B = z
	goto g
l:
	w = au
	p = av
	x = aw
	y = ax
	z = 0
	goto a
x:
	b2 = 0
	au = b2
	av = b1
	aw = b2
	ax = 96
	goto l
ab:
	cw = m.G27
	if ag != cw {
		goto an
	}
	cx = m.G27
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = cz
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if P == 0 {
		b1 = g
		goto x
	}
	goto ad
an:
	cA = m.G25
	if ag == cA {
		cB = m.G25
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = cD
		goto y
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[47])))
	cG = m.Env.PyObject_Format(m, g, cF)
	a = m.M
	P = cG
	goto y
ae:
	cK = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	f = cK
	goto af
z:
	if 1073741823 < ai {
		q = R
		goto f
	}
	aR = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		q = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = R
	goto f
ag:
	cM = m.G27
	if ah != cM {
		goto ao
	}
	cN = m.G27
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+44))
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	Q = cP
A:
	if Q == 0 {
		b1 = f
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = cX
	R = Q
	goto z
ah:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	ai = aQ
	R = f
	goto z
ao:
	cQ = m.G25
	if ah == cQ {
		cR = m.G25
		cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
		cT = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		Q = cT
		goto A
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[47])))
	cW = m.Env.PyObject_Format(m, f, cV)
	a = m.M
	Q = cW
	goto A
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aW = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	ak = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[50])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ak, cZ)
	a = m.M
	if E == 0 {
		goto ap
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	S = E
ar:
	c3 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[51])))
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if a0 == 0 {
		goto as
	}
	c5 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, S, aZ)
	a = m.M
	n = c5
at:
	a1 = 97
	if n != 0 {
		goto au
	}
	G = r
	H = 0
	I = a1
e:
	J = G
	A = H
	Z = I
	B = 0
	goto g
D:
	b0 = m.G1
	Fn8042(m, b0+76766, 97, b0+1882)
	a = m.M
	ay = r
	goto u
ap:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto E
	}
	c0 = m.G20
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aY, c1)
	a = m.M
	if c2 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto D
E:
	al = Fn8044(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al == 0 {
		goto D
	}
	S = al
	goto ar
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
as:
	c6 = m.Env.PyObject_GetAttr(m, S, aZ)
	a = m.M
	n = c6
	goto at
au:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c8 = m.G32
	if c7 == c8 {
		goto aw
	}
	C = a4
	F = n
	a9 = b + 64 | 4
	ba = -2147483645
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bb = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = da
	c = Fn8069(m, F, a9, ba)
	a = m.M
	if C == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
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
	T = 0
	if c == T {
		G = r
		H = T
		I = a1
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[54])))
	if dc == 0 {
		goto I
	}
	dd = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[55])))
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bj == 0 {
		goto ay
	}
	df = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, e, bi)
	a = m.M
	j = df
az:
	bk = 98
	if j != 0 {
		goto aA
	}
	G = c
	H = T
	I = bk
	goto e
aw:
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aC:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	C = ao
	F = an
	a9 = b + 64
	ba = 4
	goto ax
I:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G33
	if ap != dn {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		d = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	d = c
K:
	dz = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[55])))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bt == 0 {
		goto aE
	}
	dB = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, e, bs)
	a = m.M
	h = dB
aF:
	u = 99
	aq = 0
	if h != 0 {
		goto aG
	}
	w = 0
	p = d
	x = c
	y = u
	z = aq
	goto a
ay:
	dg = m.Env.PyObject_GetAttr(m, e, bi)
	a = m.M
	j = dg
	goto az
aA:
	dh = m.G26
	if j == dh {
		goto L
	}
	di = m.G14
	if j == di {
		goto L
	}
	dj = m.G5
	if j != dj {
		goto aH
	}
L:
	dk = m.G26
	bn = base.B2i32(j == dk)
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if bn != 0 {
		goto I
	}
	bq = 0
	dl = m.G12
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	Fn8102(m, dm, bq)
	a = m.M
	G = c
	H = bq
	I = bk
	goto e
aH:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bl <= bm {
		bn = bm
		goto aI
	}
	au = bl
	av = j
	aw = c
	ax = 98
	goto l
aD:
	do = m.G27
	if ap != do {
		goto aJ
	}
	dp = m.G27
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = dr
N:
	if U != 0 {
		d = U
		goto K
	}
	G = c
	H = T
	I = 99
	goto e
aJ:
	ds = m.G25
	if ap == ds {
		dt = m.G25
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		U = dv
		goto N
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[47])))
	dy = m.Env.PyObject_Format(m, c, dx)
	a = m.M
	U = dy
	goto N
aE:
	dC = m.Env.PyObject_GetAttr(m, e, bs)
	a = m.M
	h = dC
	goto aF
aG:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = m.G11
	if dD != dE {
		goto O
	}
	dF = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if dF == 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu <= 1073741823 {
		goto aK
	}
	k = h
n:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dH == 0 {
		goto aL
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, uint32(dI)))
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		o = W
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = by + 1
	o = W
P:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto Q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dJ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[56])))
	dK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bE == 0 {
		goto aM
	}
	dL = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, o, bD)
	a = m.M
	v = dL
aN:
	if v != 0 {
		goto aO
	}
	w = 0
	p = d
	x = c
	y = u
	z = o
	goto a
R:
	if 1073741823 < ar {
		k = V
		goto n
	}
	bx = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		k = V
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = V
	goto n
O:
	bw = m.Env.PySequence_List(m, h)
	a = m.M
	if bw != 0 {
		goto aP
	}
	w = 0
	p = d
	x = c
	y = u
	z = h
	goto a
aK:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	V = h
	ar = bv
	goto R
aP:
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	V = bw
	ar = dG
	goto R
aL:
	bz = 0
	bA = Fn8109(m, k, bz)
	a = m.M
	if bA == bz {
		au = k
		av = d
		aw = c
		ax = u
		goto l
	}
	o = bA
	goto P
aM:
	dM = m.Env.PyObject_GetAttr(m, o, bD)
	a = m.M
	v = dM
	goto aN
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto S
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	i = Fn8069(m, v, b+64|4, -2147483648)
	a = m.M
	if i == 0 {
		w = v
		p = d
		x = c
		y = u
		z = aq
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto T
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dN = m.G33
	if as != dN {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ <= 1073741823 {
		goto aR
	}
	l = i
o:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bO = 25
	bP = 31
	bQ = 2
	bR = 7
	D = Fn8101(m, b+64, d2+d3+1, bN<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(bN)>>(uint(bQ)%32))&bR|(bM<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(bM)>>(uint(bQ)%32))&bR))
	a = m.M
	if D == 0 {
		w = l
		p = d
		x = c
		y = u
		z = aq
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if bY <= 1073741823 {
		goto aS
	}
	s = D
	goto d
X:
	if 1073741823 < at {
		l = Y
		goto o
	}
	bL = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		l = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = Y
	goto o
aQ:
	dO = m.G27
	if as != dO {
		goto aT
	}
	dP = m.G27
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+44))
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	X = dR
Y:
	if X != 0 {
		goto aU
	}
	w = 0
	p = d
	x = c
	y = u
	z = i
	goto a
aR:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	Y = i
	at = bK
	goto X
aT:
	dS = m.G25
	if as == dS {
		dT = m.G25
		dU = *(*int32)(unsafe.Add(a, uint32(dT)+44))
		dV = m.T0[dU].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		X = dV
		goto Y
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[47])))
	dY = m.Env.PyObject_Format(m, i, dX)
	a = m.M
	X = dY
	goto Y
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = X
	at = dZ
	goto X
aS:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	az = bZ
	ab = D
	aA = D
	goto v
}
func Fn8122(m *base.Module, l0 int32) int32 {
	a := m.M
	var cm, e, cn, aG, co, cp, cq, aH, aI, K, L, aJ, aK, aL, aM, aN int32
	var aO, aa, cr, cs, ct, cu, ab, aP, ac, aQ, cv, aR, ad, cw, ae, cx int32
	var aS, af, aT, aU, ag, aV, aW, ah, N, ai, aj, aX, cy, aY, aZ, O int32
	var cz, P, cA, a0, g, h, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, ak int32
	var dg, dh, di, dj, al, dk, dl, a1, dm, dn, a2, do, dp, p, a3, dq int32
	var a4, z, dr, ds, dt, a5, a6, a7, a8, a9, du, ba, dv, q, bb, dw int32
	var bc, A, dx, dy, dz, bd, be, bf, bg, bh, dA, dB, r, bi, dC, bj int32
	var B, dD, dE, dF, bk, bl, bm, bn, C, bo, bp, dG, dH, dI, bq, br int32
	var s, am, an, k, t, l, bs, bt, Q, bu, bv, bw, c, b, dJ, dK int32
	var dL, dM, dN, F, G, dO, R, bx, dP, S, ao, H, ap, aq, ar, dQ int32
	var dR, dS, dT, dU, by, bz, as, bA, dV, T, bB, j, at, u, bC, i int32
	var bD, bE, au, bF, bG, bH, bI, bJ, bK, dW, dX, bL, bM, bN, D, d int32
	var E, U, bO, bP, bQ, bR, bS, bT, dY, v, V, bU, bV, dZ, n, bW int32
	var d0, W, av, I, aw, ax, ay, d1, bX, bY, J, az, d2, aA, bZ, b0 int32
	var b1, w, d3, d4, b2, aB, aC, d5, o, X, aD, Y, b3, b4, aE, x int32
	var b5, b6, b7, b8, b9, d6, d7, ca, d8, cb, cc, f, d9, ea, cd, y int32
	var eb, ce, cf, cg, ch, ci, ec, Z, ed, cj, ck, ee, ef, cl, aF int32
	var eg, eh, ei, ej, ek int64
	_, _, _ = cv, dX, eb
	cm = m.G0
	e = cm - 240
	m.G0 = e
	cn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[57])))
	if aG == 0 {
		goto D
	}
	if aG != l0 {
		goto E
	}
	aF = 0
o:
	m.G0 = e + 240
	return aF
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
F:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[57]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[58]))) = K
	L = 0
	if K == L {
		s = L
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
G:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[59]))) = aL
	if aL == 0 {
		s = L
		goto e
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[60]))) = aN
	if aN == 0 {
		s = L
		goto e
	}
	aO = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[57])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[59])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+88571, cs)
	a = m.M
	if ct < aO {
		s = aO
		goto e
	}
	cu = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ab&-65536 == 51314688 {
		goto H
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(e+aP))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ab)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 17955
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 58132
	aQ = e + 32
	cv = m.Env.PyOS_snprintf(m, aQ, int32(200), ac+79590, e)
	a = m.M
	aR = 1
	ad = 0
	cw = m.Env.PyErr_WarnEx(m, ad, aQ, aR)
	a = m.M
	if cw < ad {
		c = ad
		b = aR
		goto a
	}
H:
	ae = 0
	cx = m.G1
	aS = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[61]))) = aS
	if aS == ae {
		s = ae
		goto e
	}
	af = 0
	aT = m.G1
	aU = m.Env.PyBytes_FromStringAndSize(m, aT+107423, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[62]))) = aU
	if aU == af {
		s = af
		goto e
	}
	ag = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+107423, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[63]))) = aW
	if aW == ag {
		c = ag
		b = 1
		goto a
	}
	ah = 0
	N = ah
	ai = ah
	aj = ah
I:
	aX = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aX+449952+N))))
	aY = cy & 31
	aZ = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, aX+450016+ai, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	if O == aZ {
		P = O
		goto p
	}
	if uint32(aj) < 2 {
		P = O
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = cz
p:
	if P == 0 {
		goto J
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA+979860+N+24))) = P
	a0 = aj + 1
	if a0 != 13 {
		N = N + 4
		ai = ai + aY
		aj = a0
		goto I
	}
	g = 0
	h = 1
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[64])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = g
		b = h
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[65])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = g
		b = h
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[66])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = g
		b = h
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[67])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = g
		b = h
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[68])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = g
		b = h
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[69])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = g
		b = h
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[70])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = g
		b = h
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[71])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = g
		b = h
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[72])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = h
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[73])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = h
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[74])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = h
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[75])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = h
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[76])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = h
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[77])))
	if df == 0 {
		goto K
	}
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[71])))
	di = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[69])))
	dj = m.Env.PyObject_SetAttr(m, dg, dh, di)
	a = m.M
	if dj < 0 {
		goto f
	}
K:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto f
	}
	dk = m.G1
	dl = m.Env.PyDict_GetItemString(m, al, dk+17955)
	a = m.M
	if dl != 0 {
		goto L
	}
	a1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[57])))
	dn = m.Env.PyDict_SetItemString(m, al, a1+17955, dm)
	a = m.M
	if dn < 0 {
		goto f
	}
L:
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[76])))
	p = Fn8123(m, dp, e+32)
	a = m.M
	if p == 0 {
		goto f
	}
	a3 = 1
	dq = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[66])))
	z = Fn8124(m, p, a4)
	a = m.M
	if z == 0 {
		am = a3
		an = p
		goto i
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[58])))
	dt = m.Env.PyDict_SetItem(m, ds, a4, z)
	a = m.M
	if dt < 0 {
		k = a3
		t = p
		l = z
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	a9 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = du
	ba = 1
	dv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[76])))
	q = Fn8123(m, dv, e+32)
	a = m.M
	if q != 0 {
		goto M
	}
	c = ba
	b = 2
a:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[57])))
	if dK == 0 {
		goto N
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[58])))
	if c^1|base.B2i32(dM == 0) != 0 {
		goto c
	}
	dN = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[78])))
	if G == 0 {
		goto h
	}
	dO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[79])))
	if R < 1 {
		goto s
	}
	bx = R + -1
	dP = *(*int32)(unsafe.Add(a, uint32(G+bx<<3)+4))
	if dP < b {
		goto h
	}
	if R == 1 {
		goto s
	}
	S = 0
	ao = bx
O:
	H = int32(uint32(ao-S)>>1) + S
	ap = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+4))
	if b < ap {
		aq = S
		ar = H
		goto P
	}
	if b <= ap {
		as = H
		goto Q
	}
	aq = H + 1
	ar = ao
P:
	if aq < ar {
		S = aq
		ao = ar
		goto O
	}
	by = H
	bz = ap
R:
	as = by + base.B2i32(bz < b)
Q:
	if R <= as {
		goto h
	}
	bA = G + as<<3
	dV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dV != b {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		f = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
	f = T
b:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[58])))
	cd = 0
	y = m.Env.PyFrame_New(m, F, f, ea, cd)
	a = m.M
	if y == cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b
	eb = m.Env.PyTraceBack_Here(m, y)
	a = m.M
S:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if y == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto c
	}
	ci = y
T:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c:
	ec = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[57])))
	if Z == 0 {
		goto d
	}
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[57]))) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
d:
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[57])))
	if ef != 0 {
		goto U
	}
	cl = -1
V:
	aF = cl
	goto o
E:
	co = m.G1
	cp = m.G6
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.Env.PyErr_SetString(m, cq, co+101135)
	a = m.M
	aF = -1
	goto o
f:
	bw = 1
	c = bw
	b = bw
	goto a
g:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	Q = 1
	if l == 0 {
		c = Q
		b = k
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		c = Q
		b = k
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		c = Q
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = Q
	b = k
	goto a
i:
	k = am
	t = an
	l = 0
	goto g
e:
	c = s
	b = 1
	goto a
J:
	s = 0
	goto e
M:
	bb = 2
	dw = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[67])))
	A = Fn8124(m, q, bc)
	a = m.M
	if A == 0 {
		am = bb
		an = q
		goto i
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	dz = m.Env.PyDict_SetItem(m, dy, bc, A)
	a = m.M
	if dz < 0 {
		k = bb
		t = q
		l = A
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	bh = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[76])))
	r = Fn8123(m, dB, e+32)
	a = m.M
	if r == 0 {
		c = ba
		b = 3
		goto a
	}
	bi = 3
	dC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[68])))
	B = Fn8124(m, r, bj)
	a = m.M
	if B == 0 {
		am = bi
		an = r
		goto i
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[58])))
	dF = m.Env.PyDict_SetItem(m, dE, bj, B)
	a = m.M
	if dF < 0 {
		k = bi
		t = r
		l = B
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto f
	}
	bo = 0
	bp = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[58])))
	dH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[73])))
	dI = m.Env.PyDict_SetItem(m, dG, dH, C)
	a = m.M
	if !(bo <= dI) {
		k = 1
		t = C
		l = bo
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(F)+88))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = at
	if j == at {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bC + 1
X:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
z:
	bE = m.G1
	au = m.Env.PyCode_NewEmpty(m, bE+1249, bE+17950, b)
	a = m.M
	if au != 0 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK == 0 {
		ci = i
		goto T
	}
	goto c
s:
	dU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = 0
	bz = dU
	goto R
N:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto d
	}
	dR = m.G1
	dS = m.G3
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+17950)
	a = m.M
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = j
	if U == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	dY = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[78])))
	if v != 0 {
		goto Z
	}
	V = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if V == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[78]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[79]))) = 274877906945
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	f = d
	goto b
W:
	bL = 0
	bM = m.G1
	bN = m.Env.PyCode_NewEmpty(m, bM+1249, bM+17950, b)
	a = m.M
	if bN == bL {
		goto c
	}
	D = bL
	d = bN
	E = at
	goto j
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dW == i {
		D = i
		d = au
		E = u
		goto j
	}
	dX = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	D = i
	d = au
	E = u
	goto j
Z:
	dZ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[79])))
	if n < 1 {
		goto C
	}
	bW = n + -1
	d0 = *(*int32)(unsafe.Add(a, uint32(v+bW<<3)+4))
	if d0 < b {
		w = n
		goto n
	}
	if n == 1 {
		goto C
	}
	W = 0
	av = bW
aa:
	I = int32(uint32(av-W)>>1) + W
	aw = *(*int32)(unsafe.Add(a, uint32(v+I<<3)+4))
	if b < aw {
		ax = W
		ay = I
		goto ab
	}
	if b <= aw {
		J = I
		goto ac
	}
	ax = I + 1
	ay = av
ab:
	if ax < ay {
		W = ax
		av = ay
		goto aa
	}
	bX = I
	bY = aw
ad:
	J = bX + base.B2i32(bY < b)
ac:
	if n <= J {
		w = J
		goto n
	}
	az = v + J<<3
	d2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if d2 != b {
		w = J
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		f = d
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1
	if b1 != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	f = d
	goto b
n:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[80])))
	if n != d4 {
		o = n
		X = v
		goto af
	}
	b2 = n + 64
	aB = m.Env.PyMem_Realloc(m, v, b2<<3)
	a = m.M
	if aB == 0 {
		f = d
		goto b
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[80]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[78]))) = aB
	d5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[79])))
	o = d5
	X = aB
af:
	if o <= w {
		ca = o
		goto ag
	}
	aD = (o - w) & 3
	if aD == 0 {
		aE = o
		goto ah
	}
	Y = o<<3 + X + -8
	b3 = aD
ai:
	eg = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = eg
	b4 = b3 + -1
	if b4 != 0 {
		Y = Y + -8
		b3 = b4
		goto ai
	}
	aE = o - aD
ah:
	if 4294967292 < uint32(w-o) {
		goto aj
	}
	x = aE<<3 + X + -32
	b5 = aE
ak:
	b6 = x + 24
	eh = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(x+32))) = eh
	b7 = x + 16
	ei = *(*int64)(unsafe.Add(a, uint32(b7)))
	b8 = x + 8
	ej = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = ej
	*(*int64)(unsafe.Add(a, uint32(b6))) = ei
	ek = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = ek
	b9 = b5 + -4
	if w < b9 {
		x = x + -32
		b5 = b9
		goto ak
	}
aj:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[79])))
	ca = d7
ag:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[79]))) = ca + 1
	cb = X + w<<3
	*(*int32)(unsafe.Add(a, uint32(cb))) = d
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	f = d
	goto b
C:
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = 0
	bY = d1
	goto ad
U:
	cl = 0
	goto V
}
func Fn8397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, ci, c, d, cj, ck, aq, cl, cm, cn, ar, co, R, cp, w, as int32
	var at, cq, cr, cs, au, h, ct, av, cu, aw, cv, cw, i, ax, ay, cx int32
	var cy, S, T, az, aA, aB, aC, x, p, aD, aE, U, aF, aG, aH, aI int32
	var aJ, aK, cz, V, cA, y, aL, aM, cB, cC, cD, aN, j, cE, aO, cF int32
	var aP, cG, cH, k, aQ, aR, cI, cJ, W, X, aS, aT, aU, aV, q, z int32
	var aW, aX, Y, aY, aZ, a0, a1, a2, a3, cK, Z, cL, A, a4, a5, cM int32
	var cN, cO, a6, f, cP, a7, cQ, a8, cR, cS, l, K, a9, cT, cU, aa int32
	var ab, ba, bb, bc, bd, B, r, be, bf, ac, bg, bh, bi, bj, bk, cV int32
	var bl, cW, cX, C, cY, cZ, c0, c1, bm, D, c2, c3, c4, c5, bn, bo int32
	var c6, ad, c7, E, bp, bq, c8, c9, da, br, ae, bs, g, db, bt, dc int32
	var bu, dd, de, n, L, bv, df, dg, af, ag, bw, bx, by, bz, F, bA int32
	var s, bB, ah, e, bC, bD, bE, bF, bG, dh, G, di, dj, bH, bI, bJ int32
	var bK, bL, bM, bN, t, bO, bP, o, bQ, dk, dl, dm, dn, do, N, bR int32
	var bS, bT, bU, O, bV, ai, dp, dq, H, bW, bX, bY, bZ, aj, b0, b1 int32
	var I, dr, ds, dt, du, b2, P, ak, b3, dv, b4, al, b5, dw, b6, am int32
	var b7, Q, an, ao, b8, b9, ca, cb, u, J, v, cc, cd, ce, cf, b int32
	var dx, cg, dy, ch int32
	ap = 0
	ci = m.G0
	c = ci - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cj {
	case 0:
		goto O
	case 1:
		goto P
	default:
		ch = ap
	}
Q:
	m.G0 = c + 16
	return ch
j:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = dy
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8174(m, l0)
	a = m.M
	goto j
a:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dx == 0 {
		goto b
	}
	cg = m.G1
	Fn8377(m)
	a = m.M
	Fn8163(m, cg+51365, b, cg+1010)
	a = m.M
	goto b
c:
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if u == 0 {
		b = v
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		b = v
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		b = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = v
	goto a
l:
	u = 0
	J = ca
	v = cb
	goto c
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	if an == 0 {
		b = ao
		goto a
	}
	ca = an
	cb = ao
	goto l
R:
	am = 223
	if 1073741823 < L {
		b = am
		goto a
	}
	b7 = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		b = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = am
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b2
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto T
	}
	b = 232
	goto a
U:
	Fn8184(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
o:
	I = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	ds = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	dt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	du = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	b2 = Fn8157(m, I+845060, 8, dr, d, ds, dt, du)
	a = m.M
	if b2 != 0 {
		goto S
	}
	b = 227
	goto a
d:
	ct = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[83])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aw == 0 {
		goto V
	}
	cv = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	i = cv
W:
	if i != 0 {
		goto X
	}
	u = 0
	J = h
	v = 200
	goto c
P:
	if l2 != 0 {
		goto o
	}
	b = 225
	goto a
O:
	ck = m.G5
	if l2 == ck {
		goto Y
	}
	aq = 199
	if l2 == 0 {
		b = aq
		goto a
	}
	cl = m.G1
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+68460)
	a = m.M
	b = aq
	goto a
Y:
	ar = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, co, R, cp)
	a = m.M
	if w == 0 {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		h = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	h = w
	goto d
Z:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto p
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, at, cr)
	a = m.M
	if cs != 0 {
		goto aa
	}
	b = 200
	goto a
p:
	au = Fn8166(m, R)
	a = m.M
	if au != 0 {
		h = au
		goto d
	}
	b = 200
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
V:
	cw = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	i = cw
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cy = m.G32
	if cx == cy {
		goto ab
	}
	x = i
	p = 0
	aD = c + 8
	aE = -2147483648
ac:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	aF = Fn8156(m, x, aD, aE, U)
	a = m.M
	if p == U {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aF != 0 {
		goto ad
	}
	b = 200
	goto a
ab:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
af:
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
	x = S
	p = T
	aD = c + 4
	aE = 1
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aF
	aK = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[81])))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[82])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cz, V, cA)
	a = m.M
	if y == 0 {
		goto ag
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		j = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	j = y
t:
	cE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[84])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aP == 0 {
		goto ah
	}
	cG = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, j, aO)
	a = m.M
	k = cG
ai:
	if k != 0 {
		goto aj
	}
	Q = j
	an = 0
	ao = 201
	goto m
ag:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto u
	}
	cB = m.G20
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aM, cC)
	a = m.M
	if cD != 0 {
		goto ak
	}
	b = 201
	goto a
u:
	aN = Fn8166(m, V)
	a = m.M
	if aN != 0 {
		j = aN
		goto t
	}
	b = 201
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ah:
	cH = m.Env.PyObject_GetAttr(m, j, aO)
	a = m.M
	k = cH
	goto ai
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cJ = m.G32
	if cI == cJ {
		goto al
	}
	q = 0
	z = k
	aW = c + 8
	aX = -2147483648
am:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	aY = Fn8156(m, z, aW, aX, Y)
	a = m.M
	if q == Y {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if aY != 0 {
		goto an
	}
	b = 201
	goto a
al:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aS + 1
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + 1
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	q = X
	z = W
	aW = c + 4
	aX = 1
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY
	a3 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[81])))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[82])))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cK, Z, cL)
	a = m.M
	if A == 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		f = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
	f = A
y:
	cP = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[84])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a8 == 0 {
		goto ar
	}
	cR = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, a7)
	a = m.M
	l = cR
as:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto at
	}
	if 1073741823 < K {
		goto z
	}
	a9 = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cU = m.G32
	if cT == cU {
		goto au
	}
	B = l
	r = 0
	be = c + 8
	bf = -2147483648
av:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	bg = Fn8156(m, B, be, bf, ac)
	a = m.M
	if r == ac {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if bg != 0 {
		goto aw
	}
	b = 202
	goto a
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto B
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a5, cN)
	a = m.M
	if cO != 0 {
		goto ax
	}
	b = 202
	goto a
B:
	a6 = Fn8166(m, Z)
	a = m.M
	if a6 != 0 {
		f = a6
		goto y
	}
	b = 202
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ar:
	cS = m.Env.PyObject_GetAttr(m, f, a7)
	a = m.M
	l = cS
	goto as
h:
	db = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[90])))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bu == 0 {
		goto ay
	}
	dd = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	n = dd
az:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto R
	}
	if 1073741823 < L {
		goto C
	}
	bv = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dg = m.G32
	if df == dg {
		goto aA
	}
	F = n
	bA = c + 8
	s = 0
	bB = -2147483648
aB:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	e = Fn8156(m, F, bA, bB, ah)
	a = m.M
	if s == ah {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if e != 0 {
		goto aC
	}
	b = 223
	goto a
at:
	ae = 202
	if 1073741823 < K {
		b = ae
		goto a
	}
	bs = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		b = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ae
	goto a
au:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba + 1
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	B = aa
	r = ab
	be = c + 4
	bf = 1
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	cV = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bl {
		goto aF
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bl + 1
aF:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cX
	C = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[85])))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[87])))
	bm = Fn8157(m, C+845028, 8, cY, d, cZ, c0, c1)
	a = m.M
	if bm == 0 {
		b = 205
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bm
	D = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	bn = Fn8157(m, D+845044, 8, c2, d, c3, c4, c5)
	a = m.M
	if bn == 0 {
		b = 212
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bn
	bo = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[81])))
	ad = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[82])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c6, ad, c7)
	a = m.M
	if E == 0 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		g = E
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bp + 1
	g = E
	goto h
aG:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto F
	}
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bq, c9)
	a = m.M
	if da != 0 {
		goto aH
	}
	b = 223
	goto a
F:
	br = Fn8166(m, ad)
	a = m.M
	if br != 0 {
		g = br
		goto h
	}
	b = 223
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ay:
	de = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	n = de
	goto az
aA:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	F = af
	bA = c + 4
	s = ag
	bB = 1
	goto aB
aC:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = Fn8398(m, dh)
	a = m.M
	if G == 0 {
		Q = e
		an = e
		ao = 223
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, dj, c+4, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if bH == 0 {
		b = 223
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bH
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bO + 1
aL:
	bP = 224
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		ca = t
		cb = bP
		goto l
	}
	bQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[94])))
	dl = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
	dm = m.Env.PyDict_SetItem(m, o, dk, dl)
	a = m.M
	if dm < 0 {
		u = o
		J = t
		v = bP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	N = m.Env.PyObject_VectorcallMethod(m, do, c+4, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, t)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if N == 0 {
		b = 224
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bV + 1
aM:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[97])))
	H = m.Env.PyObject_VectorcallMethod(m, dq, c+4, int32(-2147483647), ai)
	a = m.M
	Fn8127(m, O)
	a = m.M
	bW = 225
	if H == ai {
		b = bW
		goto a
	}
	bX = Fn8376(m, l0, H, c+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if bX == 1 {
		goto U
	}
	if bX != 0 {
		b = bW
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
T:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b3 {
		b4 = ak
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b3 + 1
	dv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = dv
aN:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b4
	al = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b5 {
		b6 = al
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b5 + 1
	dw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b6 = dw
aO:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	goto b
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b9, b, aq, Z, aa, ar, ab, as, ac, at, ca, cb, au, cc, av int32
	var cd, aw, G, ce, ad, cf, H, ax, ae, af, ay, ag, az, cg, aA, ch int32
	var ci, cj, ck, w, cl, aB, aC, cm, cn, co, I, cp, cq, cr, c, h int32
	var aD, cs, aE, ct, aF, cu, cv, J, aG, cw, f, aH, cx, aI, aJ, cy int32
	var cz, cA, cB, aK, cC, x, aL, aM, cD, aN, cE, aO, cF, cG, k, cH int32
	var cI, aP, aQ, aR, cJ, aS, cK, aT, cL, cM, l, cN, K, aU, aV, aW int32
	var cO, ah, cP, y, aX, aY, cQ, cR, cS, aZ, j, cT, a0, cU, a1, cV int32
	var cW, n, L, a2, a3, a4, a5, a6, a7, cX, ai, cY, z, a8, a9, cZ int32
	var c0, c1, ba, c2, bb, c3, bc, c4, c5, g, c6, bd, be, c7, c8, c9 int32
	var da, bf, db, A, bg, bh, dc, bi, dd, bj, de, df, q, dg, B, bk int32
	var bl, dh, di, bm, N, dj, dk, dl, bn, r, dm, O, bo, bp, aj, bq int32
	var br, bs, i, dn, bt, do, bu, dp, dq, s, bv, ak, al, dr, bw, ds int32
	var bx, dt, du, t, dv, dw, am, an, by, bz, bA, bB, C, u, bC, bD int32
	var dx, bE, bF, bG, bH, bI, bJ, bK, bL, v, dy, P, bM, bN, o, p int32
	var bO, bP, D, Q, E, bQ, bR, bS, bT, ao, ap, d, bU, e, R, bV int32
	var bW, S, bX, bY, T, bZ, b0, b1, U, dz, dA, dB, V, b2, b3, W int32
	var b4, b5, X, b6, b7, b8, F int32
	var dC, dD int64
	var dE, dF float64
	_, _, _ = cl, co, dB
	Y = 0
	b9 = m.G0
	b = b9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aq = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	if l3 == Y {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto i
	}
	if Z == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 81681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29060
	cl = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aB = w + 7696
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 2 {
		goto U
	}
	aC = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, w+106803, b)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	b8 = m.G1
	Fn8606(m, b8+81662, 919, b8+1614)
	a = m.M
	F = 0
e:
	m.G0 = b + 96
	return F
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 81681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 29060
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, U+106803, b+32)
	a = m.M
	goto i
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		F = e
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		F = e
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		F = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = e
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	aH = 923
	if f == 0 {
		d = aH
		goto a
	}
	cx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[102])))
	if f != aI {
		goto W
	}
	x = 1
f:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if x == 0 {
		goto y
	}
	cD = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[106])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aO == 0 {
		goto X
	}
	cF = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cF
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k == 0 {
		d = aH
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[107])))
	aP = Fn8713(m, k, cI)
	a = m.M
	if 0 <= aP {
		goto Z
	}
	o = k
	p = 923
c:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		d = p
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP == 0 {
		ao = o
		ap = p
		goto n
	}
	d = p
a:
	bU = m.G1
	Fn8606(m, bU+81662, d, bU+1614)
	a = m.M
	e = 0
	goto b
aa:
	cw = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	f = cw
	goto w
ab:
	cv = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[100])))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		e = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aG + 1
	e = J
	goto b
z:
	cs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[101])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aF == 0 {
		goto aa
	}
	cu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	f = cu
	goto w
g:
	cp = m.G5
	if I != cp {
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = cr
	h = cq
	aD = b + 68
	goto z
r:
	switch l2 + -2 {
	case 0:
		ae = Y
		goto A
	case 1:
		goto ac
	default:
		goto R
	}
s:
	ca = m.G1
	cb = Fn8707(m, l3, l1+l2<<2, b+64, b+80, l2, Z, ca+81681)
	a = m.M
	if cb < 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au != 0 {
		G = au
		goto ad
	}
	cc = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < av {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	G = aw
ad:
	if 1 < uint32(l2) {
		I = G
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ce == 0 {
		b1 = l2
		goto v
	}
	ad = l2 + 1
	if ad == 2 {
		I = G
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+80+ad<<2)))
	if cf == 0 {
		b1 = ad
		goto v
	}
	I = G
	goto g
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto t
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto u
A:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	if ae != 0 {
		I = ae
		goto g
	}
	cg = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aA {
		goto ak
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
ak:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = cj
	h = ck
	aD = b + 68
	goto z
ac:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	ae = H
	goto A
S:
	aB = w + 8377
	goto T
U:
	aC = 2
	goto V
n:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto a
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if D == 0 {
		d = E
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		d = E
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		d = E
		goto a
	}
	ao = D
	ap = E
	goto n
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G27
	if aJ != cy {
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cz&-6 != 8 {
		x = 0
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = base.B2i32(cC == 1)
	goto f
am:
	cA = m.G25
	if aJ == cA {
		dE = *(*float64)(unsafe.Add(a, uint32(f)+8))
		x = base.F64_eq(dE, float64(1))
		goto f
	}
	cB = m.Env.PyObject_RichCompare(m, f, aI, int32(2))
	a = m.M
	aK = Fn8714(m, cB)
	a = m.M
	if 0 <= aK {
		x = aK
		goto f
	}
	o = f
	p = 923
	goto c
y:
	aW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[103])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[104])))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ah, cP)
	a = m.M
	if y == 0 {
		goto an
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		j = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	j = y
D:
	cT = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[105])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a1 == 0 {
		goto ao
	}
	cV = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	n = cV
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		goto aq
	}
	if 1073741823 < L {
		goto E
	}
	a2 = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	a3 = m.Env.PyObject_IsInstance(m, h, n)
	a = m.M
	if a3 != -1 {
		goto ar
	}
	o = n
	p = 927
	goto c
X:
	cG = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cG
	goto Y
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if aP == 0 {
		goto y
	}
	cJ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[106])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aT == 0 {
		goto as
	}
	cL = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	l = cL
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto au
	}
	d = 925
	goto a
as:
	cM = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	l = cM
	goto at
au:
	cN = m.G5
	K = m.Env.PyNumber_Power(m, h, l, cN)
	a = m.M
	if K == 0 {
		o = l
		p = 925
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		e = K
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		e = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = K
	goto b
an:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto G
	}
	cQ = m.G20
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aY, cR)
	a = m.M
	if cS != 0 {
		goto av
	}
	d = 927
	goto a
G:
	aZ = Fn8602(m, ah)
	a = m.M
	if aZ != 0 {
		j = aZ
		goto D
	}
	d = 927
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ao:
	cW = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	n = cW
	goto ap
aw:
	dr = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[108])))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bx == 0 {
		goto ax
	}
	dt = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, bw)
	a = m.M
	t = dt
ay:
	if t != 0 {
		goto az
	}
	D = s
	Q = i
	E = bv
	goto B
o:
	D = 0
	Q = ak
	E = al
	goto B
p:
	dn = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[109])))
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bu == 0 {
		goto aA
	}
	dp = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, h, bt)
	a = m.M
	s = dp
aB:
	bv = 928
	if s != 0 {
		goto aw
	}
	ak = i
	al = bv
	goto o
aq:
	if L <= 1073741823 {
		goto aC
	}
	d = 927
	goto a
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a3 == a6 {
		goto aD
	}
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[103])))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ai, cY)
	a = m.M
	if z == 0 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		i = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a8 + 1
	i = z
	goto p
aD:
	c2 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[101])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bc == 0 {
		goto aF
	}
	c4 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	g = c4
aG:
	if g != 0 {
		goto aH
	}
	d = 930
	goto a
aE:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto I
	}
	cZ = m.G20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a9, c0)
	a = m.M
	if c1 != 0 {
		goto aI
	}
	d = 928
	goto a
I:
	ba = Fn8602(m, ai)
	a = m.M
	if ba != 0 {
		i = ba
		goto p
	}
	d = 928
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aF:
	c5 = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	g = c5
	goto aG
aH:
	c6 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[102])))
	if g != bd {
		goto aJ
	}
	A = 1
h:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if A == 0 {
		goto aK
	}
	dc = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[106])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bj == 0 {
		goto aL
	}
	de = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	q = de
aM:
	if q != 0 {
		goto aN
	}
	d = 931
	goto a
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = m.G27
	if be != c7 {
		goto aO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c8&-6 != 8 {
		A = 0
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = base.B2i32(db == 1)
	goto h
aO:
	c9 = m.G25
	if be == c9 {
		dF = *(*float64)(unsafe.Add(a, uint32(g)+8))
		A = base.F64_eq(dF, float64(1))
		goto h
	}
	da = m.Env.PyObject_RichCompare(m, g, bd, int32(2))
	a = m.M
	bf = Fn8714(m, da)
	a = m.M
	if 0 <= bf {
		A = bf
		goto h
	}
	ak = g
	al = 930
	goto o
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = m.G25
	if dh != di {
		goto aP
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	r = c
K:
	dm = m.G5
	O = m.Env.PyNumber_Power(m, h, r, dm)
	a = m.M
	if O == 0 {
		aj = r
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		e = O
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		e = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = O
	goto b
aL:
	df = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	q = df
	goto aM
aN:
	dg = m.G5
	B = m.Env.PyNumber_Power(m, h, q, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	if B == 0 {
		ak = q
		al = 931
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		e = B
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		e = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = B
	goto b
L:
	bq = 933
	if aj == 0 {
		d = bq
		goto a
	}
	o = aj
	p = bq
	goto c
aP:
	N = Fn8793(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if N == 0 {
		d = 933
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dk = m.G25
	if dj == dk {
		r = N
		goto K
	}
	dl = Fn8794(m, b+92)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dl < 0 {
		aj = bn
		goto L
	}
	r = bn
	goto K
aC:
	br = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	bs = 927
	if br != 0 {
		d = bs
		goto a
	}
	ao = j
	ap = bs
	goto n
aA:
	dq = m.Env.PyObject_GetAttr(m, h, bt)
	a = m.M
	s = dq
	goto aB
ax:
	du = m.Env.PyObject_GetAttr(m, h, bw)
	a = m.M
	t = du
	goto ay
az:
	dv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dw = m.G32
	if dv == dw {
		goto aR
	}
	C = i
	u = 0
	bC = -2147483646
	bD = aD
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dx = Fn8592(m, C, bD, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	if u == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v != 0 {
		goto aT
	}
	d = 928
	goto a
aR:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
aU:
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bz + 1
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	C = am
	u = an
	bC = 3
	bD = b + 64
	goto aS
aT:
	dy = m.G5
	P = m.Env.PyNumber_Power(m, v, c, dy)
	a = m.M
	if P == 0 {
		o = v
		p = 928
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		e = P
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		e = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = P
	goto b
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, ar, cR, I, as, at, aW, au, aX, av, aY, aw, aZ, ax, cS int32
	var cT, a0, J, a1, K, a2, L, a3, N, cU, ay, cV, az, O, a4, a5 int32
	var P, a6, aA, aB, aC, a7, aD, a8, Q, a9, aE, R, ba, F, cW, bb int32
	var bc, cX, cY, cZ, o, p, y, g, bd, c0, c1, be, bf, S, bg, c2 int32
	var bh, aF, bi, h, aG, bj, i, c, f, c3, c4, bk, c5, aH, bl, aI int32
	var bm, bn, aJ, aK, bo, bp, c6, c7, c8, bq, br, bs, c9, da, bt, bu int32
	var T, db, bv, bw, d, aL, q, j, dc, dd, bx, de, aM, by, aN, bz int32
	var bA, aO, aP, bB, bC, df, dg, dh, bD, bE, di, bF, dj, bG, dk, dl int32
	var bH, bI, U, k, bJ, bK, dm, dn, do, bL, dp, dq, e, aQ, aR, bM int32
	var r, dr, bN, bO, G, bP, bQ, ds, dt, V, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, z, l, b1, b2, A, du, aS, t, dv, b3, aT, b4 int32
	var aU, b5, dw, u, v, w, dx, dy, dz, b6, dA, dB, s, dC, dD, dE int32
	var b7, b8, dF, b9, ca, cb, cc, cd, ce, W, cf, cg, ch, ci, cj, X int32
	var Y, Z, aa, ab, n, ac, ad, B, x, ae, ck, cl, cm, aV, cn, co int32
	var cp, cq, cr, af, ag, ah, cs, C, D, E, ct, cu, cv, cw, ai, cx int32
	var cy, aj, cz, cA, ak, cB, cC, al, cD, cE, cF, am, dG, dH, dI, an int32
	var cG, cH, ao, cI, cJ, ap, cK, cL, aq, cM, cN, cO, H int32
	var cP, dJ, dK int64
	_, _, _ = cW, cZ, dI
	cQ = m.G0
	b = cQ - 112
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	ar = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	dJ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 41409
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29060
	cW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	bb = F + 7696
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 2 {
		goto ad
	}
	bc = 4
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, F+106803, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	cO = m.G1
	Fn8882(m, cO+41399, 35, cO+1770)
	a = m.M
	H = 0
d:
	m.G0 = b + 112
	return H
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 41409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 29060
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, am+106803, b+32)
	a = m.M
	goto h
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c0 = m.G11
	if bd == c0 {
		goto af
	}
	c1 = m.G13
	if bd != c1 {
		goto ag
	}
af:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		bf = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = be + 1
	bf = 0
ah:
	bi = 0
	h = o
	aG = bf
ai:
	bj = 0
	i = bi
	c = bj
	f = bj
b:
	if aG != 0 {
		goto aj
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c3 != c4 {
		goto ak
	}
	if bk <= i {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c5+i<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl < 1073741824 {
		bn = bl
		aJ = aH
		goto H
	}
	aK = aH
I:
	z = i + 1
	l = aK
al:
	if f == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aS = du
am:
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	if t == 0 {
		goto an
	}
	dv = m.G5
	if t != dv {
		goto ao
	}
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b3 != 0 {
		aS = b3
		goto am
	}
	aT = 0
	u = aT
	v = aT
	w = aT
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&16 == 0 {
		goto J
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if b6 == 0 {
		goto J
	}
	dA = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, y, l)
	a = m.M
	s = dA
aq:
	if s != 0 {
		goto ar
	}
	dC = m.G4
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = Fn8872(m, A, dD)
	a = m.M
	if dE != 0 {
		goto as
	}
	ci = c
	cj = 52
at:
	Fn8873(m, A, v, u, w)
	a = m.M
	X = 0
	Y = ci
	Z = l
	aa = h
	ab = cj
m:
	n = X
	ac = Y
	ad = Z
	B = aa
	x = 0
	ae = ab
n:
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		goto K
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if n == 0 {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto f
	}
	aV = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		co = aV
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto f
	}
	co = cn
au:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if x == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	af = ad
	ag = ac
	ah = ae
p:
	cs = m.G1
	Fn8882(m, cs+41399, ah, cs+1770)
	a = m.M
	C = af
	D = ag
	E = 0
L:
	if C == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if D == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ai == 0 {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		H = E
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		H = E
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		H = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	H = E
	goto d
B:
	az = 0
	switch l2 + -2 {
	case 0:
		aA = az
		aB = az
		goto M
	case 1:
		a5 = az
		goto N
	case 2:
		goto av
	default:
		goto aa
	}
C:
	ax = 0
	cS = m.G1
	cT = Fn9043(m, l3, l1+l2<<2, b+64, ax, b+96, l2, as, cS+41409, ax)
	a = m.M
	if cT < ax {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 != 0 {
		K = a0
		goto aw
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a1 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = J
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 != 0 {
		N = a2
		goto ay
	}
	L = *(*int32)(unsafe.Add(a, uint32(I)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = L
ay:
	if 1 < uint32(l2) {
		o = K
		p = N
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cU == 0 {
		cF = l2
		goto G
	}
	ay = l2 + 1
	if ay == 2 {
		o = K
		p = N
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+96+ay<<2)))
	if cV == 0 {
		cF = ay
		goto G
	}
	o = K
	p = N
	goto a
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aZ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	goto C
E:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	goto D
F:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	goto E
Z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto F
M:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	if aA != 0 {
		aE = aA
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	aE = Q
aG:
	if aB != 0 {
		o = aE
		p = aB
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	o = aE
	p = R
	goto a
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	aA = P
	aB = a5
	goto M
av:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a5 = O
	goto N
ab:
	bb = F + 8377
	goto ac
ad:
	bc = 2
	goto ae
ag:
	S = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if S == 0 {
		bg = 0
		af = bg
		ag = bg
		ah = 50
		goto p
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c2)+112))
	if bh != 0 {
		bi = -1
		h = S
		aG = bh
		goto ai
	}
	aF = 0
	X = aF
	Y = aF
	Z = aF
	aa = S
	ab = 50
	goto m
O:
	X = 0
	Y = c
	Z = f
	aa = bZ
	ab = b0
	goto m
e:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c9 = m.G11
	if bs == c9 {
		goto aL
	}
	da = m.G13
	if bs != da {
		goto aM
	}
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		bu = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bt + 1
	bu = 0
aN:
	bw = 0
	d = p
	aL = bu
aO:
	q = bw
	j = f
v:
	if aL != 0 {
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc != dd {
		goto aQ
	}
	if bx <= q {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(de+q<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aM)))
	if by < 1073741824 {
		bA = by
		aO = aM
		goto Q
	}
	aP = aM
R:
	U = q + 1
	k = aP
aR:
	if j == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&16 == 0 {
		goto S
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bL == 0 {
		goto S
	}
	dp = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	e = dp
aS:
	aQ = 58
	aR = 0
	if e == aR {
		goto T
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
aT:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto aU
	}
	n = e
	ac = c
	ad = k
	B = d
	x = aR
	ae = aQ
	goto n
aj:
	bo = m.T0[aG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bo != 0 {
		z = i
		l = bo
		goto al
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto e
	}
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = Fn8906(m, bp, c7)
	a = m.M
	if c8 != 0 {
		goto aV
	}
	bZ = h
	b0 = 50
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
	aK = aJ
	goto I
ak:
	if bk <= i {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+16+i<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bm {
		aK = aI
		goto I
	}
	bn = bm
	aJ = aI
	goto H
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aW:
	bZ = T
	b0 = 57
	goto O
aM:
	T = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if T == 0 {
		af = f
		ag = c
		ah = 57
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if bv == 0 {
		goto aW
	}
	bw = -1
	d = T
	aL = bv
	goto aO
aX:
	n = 0
	ac = c
	ad = k
	B = d
	x = aR
	ae = aQ
	goto n
g:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	di = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[114])))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bG == 0 {
		goto aY
	}
	dk = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, g, bF, y)
	a = m.M
	bH = dk
aZ:
	if 0 <= bH {
		goto a0
	}
	af = j
	ag = c
	ah = 61
	goto p
aP:
	bB = m.T0[aL].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bB != 0 {
		U = q
		k = bB
		goto aR
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto g
	}
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn8906(m, bC, dg)
	a = m.M
	if dh != 0 {
		goto a1
	}
	X = 0
	Y = c
	Z = j
	aa = d
	ab = 57
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bA + 1
	aP = aO
	goto R
aQ:
	if bx <= q {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bz {
		aP = aN
		goto R
	}
	bA = bz
	aO = aN
	goto Q
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aY:
	dl = m.Env.PyObject_SetAttr(m, g, bF, y)
	a = m.M
	bH = dl
	goto aZ
a0:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		C = j
		D = c
		E = g
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bI + 1
	C = j
	D = c
	E = g
	goto L
S:
	dq = m.Env.PyObject_GetAttr(m, g, k)
	a = m.M
	e = dq
	goto aS
T:
	goto aX
aU:
	dr = m.Env.PyObject_GetOptionalAttr(m, y, k, b+64)
	a = m.M
	if dr != 0 {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bN + 1
a3:
	G = r
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if V == 0 {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		q = U
		j = k
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		q = U
		j = k
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = U
	j = k
	goto v
a2:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bO != 0 {
		G = bO
		goto a4
	}
	n = e
	ac = c
	ad = k
	B = d
	x = r
	ae = aQ
	goto n
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b4 + 1
a5:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b5 + 1
a6:
	dw = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = aU
	w = dw
	goto ap
J:
	dB = m.Env.PyObject_GetAttr(m, y, l)
	a = m.M
	s = dB
	goto aq
as:
	W = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = cf
	if W == cf {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		goto x
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	Fn8873(m, A, v, u, w)
	a = m.M
	i = z
	f = l
	goto b
ar:
	if c == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	dF = m.Env.PyObject_SetAttr(m, g, l, s)
	a = m.M
	if dF == -1 {
		ci = s
		cj = 56
		goto at
	}
	if v == 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto A
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if w == 0 {
		i = z
		c = s
		f = l
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		i = z
		c = s
		f = l
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		i = z
		c = s
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = z
	c = s
	f = l
	goto b
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aN, cW, S, aO, ag, aP, ah, aQ, cX, cY, ai, aR, aj, aS int32
	var T, cZ, c0, c1, c2, c3, aT, ak, al, aU, c4, aV, aW, am, z, A int32
	var c5, c6, c7, c8, aX, c9, aY, aZ, a0, da, an, db, K, a1, a2, dc int32
	var dd, de, a3, g, df, a4, dg, a5, dh, di, e, U, a6, a7, dj, dk int32
	var a8, a9, ba, ao, bb, bc, bd, be, B, dl, ap, t, dm, bf, aq, bg int32
	var ar, bh, dn, as, k, l, bi, do, at, dp, L, bj, bk, dq, dr, ds int32
	var bl, h, dt, bm, du, bn, dv, dw, n, V, bo, dx, dy, au, av, bp int32
	var bq, br, bs, i, p, bt, bu, dz, u, bv, v, bw, bx, by, bz, bA int32
	var bB, bC, dA, aw, dB, N, bD, bE, dC, dD, dE, bF, o, dF, bG, dG int32
	var bH, dH, dI, j, ax, bI, bJ, dJ, bK, dK, bL, dL, dM, C, dN, dO int32
	var ay, az, bM, bN, bO, bP, O, bQ, D, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, dP, c, dQ, w, dR, f, dS, dT int32
	var dU, P, aA, aB, b6, b7, aC, aD, b8, aE, dV, aF, b9, dW, ca, aG int32
	var cb, aH, aI, cc, cd, aJ, ce, dX, d, W, dY, dZ, cf, aK, X, Y int32
	var cg, ch, ci, cj, ck, E, F, cl, Z, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, aL, aM, G, H, I, J, cv, aa, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, x, y, cJ, q, r, cK, cL, s, ab int32
	var cM, cN, ac, cO, cP, Q, ad, d0, d1, d2, ae, cQ, cR, af, cS, cT int32
	var cU, R int32
	var d3 int64
	_, _ = c1, d2
	cV = m.G0
	b = cV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	d3 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d3
	if l3 == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto C
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto D
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 40061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29060
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, T+106803, b)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	cU = m.G1
	Fn9226(m, cU+40056, 225, cU+3054)
	a = m.M
	R = 0
g:
	m.G0 = b + 80
	return R
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 40061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 29060
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, ad+106803, b+32)
	a = m.M
	goto e
Z:
	Q = z + 2
	goto d
aa:
	Q = z + 3
	goto d
h:
	c9 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c9 != aZ {
		goto ab
	}
	a0 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[118])))
	an = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[119])))
	db = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, da, an, db)
	a = m.M
	if K == 0 {
		goto ac
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		g = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a1 + 1
	g = K
E:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[120])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto ad
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	e = dh
ae:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto af
	}
	if 1073741823 < U {
		goto F
	}
	a6 = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a8 = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, dk, b+64, int32(-2147483646), a8)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto m
	}
	ao = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		bc = ao
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb
ah:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a9 != 0 {
		s = a9
		goto i
	}
	x = a8
	y = 228
c:
	cJ = m.G1
	Fn9226(m, cJ+40056, y, cJ+3054)
	a = m.M
	q = x
	r = 0
j:
	if q == 0 {
		s = r
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		s = r
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		s = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		R = s
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		R = s
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	if cP != 0 {
		R = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	R = s
	goto g
G:
	aT = (2 - l2) & 3
	if aT == 0 {
		am = l2
		goto ai
	}
	ak = l2
	al = b + 56 + l2<<2
	aU = aT
aj:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c4 == 0 {
		Q = ak
		goto d
	}
	aV = ak + 1
	aW = aU + -1
	if aW != 0 {
		ak = aV
		al = al + 4
		aU = aW
		goto aj
	}
	am = aV
ai:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = am
	A = b + 56 + am<<2
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c5 == 0 {
		Q = z
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c6 != 0 {
		goto al
	}
	Q = z + 1
	goto d
W:
	c2 = m.G1
	c3 = Fn9377(m, l3, aO, b+64, b+56, l2, S, c2+40061)
	a = m.M
	if c3 < 0 {
		goto e
	}
	goto G
C:
	if l2 != 2 {
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto h
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	cX = m.G1
	cY = Fn9377(m, l3, aO, b+64, b+56, l2, S, cX+40061)
	a = m.M
	if cY < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
X:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto D
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c7 == 0 {
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c8 == 0 {
		goto aa
	}
	aX = z + 4
	if aX != 2 {
		z = aX
		A = A + 16
		goto ak
	}
	goto h
o:
	x = 0
	y = 228
	goto c
H:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	x = cG
	y = cI
	goto c
p:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = as
	if aa == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if H == 0 {
		x = G
		y = J
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		x = G
		y = J
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		x = G
		y = J
		goto c
	}
	cG = G
	cH = H
	cI = J
	goto H
u:
	G = v
	H = aL
	I = 0
	J = aM
	goto p
I:
	aL = 0
	aM = 234
	goto u
af:
	if 1073741823 < U {
		goto o
	}
	cs = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	ct = 228
	cu = 0
	if cs != 0 {
		x = cu
		y = ct
		goto c
	}
	cG = cu
	cH = g
	cI = ct
	goto H
ab:
	be = b + 68
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ap = dl
aq:
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	if t == 0 {
		goto ar
	}
	dm = m.G5
	if t != dm {
		goto as
	}
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bf != 0 {
		ap = bf
		goto aq
	}
	aq = 0
	as = aq
	k = aq
	l = aq
at:
	bi = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[118])))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[119])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if L == 0 {
		goto au
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		h = L
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bj + 1
	h = L
J:
	dt = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[122])))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bn == 0 {
		goto av
	}
	dv = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	n = dv
aw:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto ax
	}
	if 1073741823 < V {
		goto K
	}
	bo = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G32
	if dx == dy {
		goto ay
	}
	i = 0
	p = n
	bt = -2147483647
	bu = be
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	dz = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[123])))
	if u == 0 {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
aB:
	v = m.Env.PyObject_Vectorcall(m, p, bu, bt, u)
	a = m.M
	if i == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if v == 0 {
		goto b
	}
	bC = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[118])))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[122])))
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aw, dB)
	a = m.M
	if N == 0 {
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		o = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	o = N
N:
	dF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[124])))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bH == 0 {
		goto aD
	}
	dH = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, o, bG)
	a = m.M
	j = dH
aE:
	ax = 234
	if j != 0 {
		goto aF
	}
	G = v
	H = 0
	I = o
	J = ax
	goto p
ac:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aG
	}
	dc = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a2, dd)
	a = m.M
	if de == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	a3 = Fn9233(m, an)
	a = m.M
	if a3 == 0 {
		goto o
	}
	g = a3
	goto E
ad:
	di = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	e = di
	goto ae
as:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg + 1
aH:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bh {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bh + 1
aI:
	dn = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	as = t
	k = ar
	l = dn
	goto at
w:
	cl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = as
	if Z == 0 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if k == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if l == 0 {
		q = E
		r = F
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cq {
		q = E
		r = F
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	if cr != 0 {
		q = E
		r = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = E
	r = F
	goto j
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if b5 != 0 {
		goto aJ
	}
	c = 0
aK:
	dQ = m.G71
	w = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = m.G34
	if c == w {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(dR)))
	if c == f {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+84))
	if -1 < dT {
		goto O
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dU&64 == 0 {
		goto O
	}
	if w == 0 {
		goto aL
	}
	P = 1
	if c == w {
		d = P
		goto a
	}
	if c == f {
		d = P
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aA != 0 {
		goto aM
	}
	aB = c
aN:
	if aB == 0 {
		goto aO
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b6 != w {
		aB = b6
		goto aN
	}
	d = P
a:
	W = d
z:
	cf = W
aP:
	if cf != 0 {
		goto k
	}
	aK = 0
	G = aK
	H = aK
	I = aK
	J = 230
	goto p
au:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aQ
	}
	dq = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bk, dr)
	a = m.M
	if ds == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bl = Fn9233(m, at)
	a = m.M
	if bl == 0 {
		goto b
	}
	h = bl
	goto J
av:
	dw = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	n = dw
	goto aw
P:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto b
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if i == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto b
	}
	b4 = i
	goto P
ax:
	if 1073741823 < V {
		goto b
	}
	bZ = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ == 0 {
		b4 = h
		goto P
	}
	goto b
ay:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
aS:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	i = av
	p = au
	bt = 2
	bu = b + 64
	goto az
aC:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aT
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bE, dD)
	a = m.M
	if dE == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bF = Fn9233(m, aw)
	a = m.M
	if bF == 0 {
		goto I
	}
	o = bF
	goto N
aD:
	dI = m.Env.PyObject_GetAttr(m, o, bG)
	a = m.M
	j = dI
	goto aE
aF:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	dJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[125])))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bL == 0 {
		goto aU
	}
	dL = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, v, bK)
	a = m.M
	C = dL
aV:
	if C == 0 {
		aL = j
		aM = ax
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = m.G32
	if dN == dO {
		goto aW
	}
	O = j
	bQ = -2147483647
	D = 0
	bR = be
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bS = Fn9219(m, O, bR, bQ)
	a = m.M
	if D == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto A
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	if bS != 0 {
		E = v
		F = bS
		goto w
	}
	aL = 0
	aM = ax
	goto u
aU:
	dM = m.Env.PyObject_GetAttr(m, v, bK)
	a = m.M
	C = dM
	goto aV
aW:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	O = ay
	bQ = 2
	D = az
	bR = b + 64
	goto aX
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	c = dP
	goto aK
k:
	X = *(*int32)(unsafe.Add(a, uint32(B)+88))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = Y
	if X == Y {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	ci = m.G14
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		E = Y
		F = ci
		goto w
	}
	ck = m.G14
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	E = Y
	F = ck
	goto w
O:
	dY = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if dY != 0 {
		goto k
	}
	dZ = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	cf = dZ
	goto aP
aL:
	ca = 1
	if c == f {
		d = ca
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aG == 0 {
		goto a0
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if 1 <= cb {
		goto a1
	}
	W = 0
	goto z
aO:
	dV = m.G23
	if w == dV {
		d = P
		goto a
	}
	aF = c
a2:
	if aF == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if b9 != f {
		aF = b9
		goto a2
	}
	d = P
	goto a
aM:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if !(1 <= b7) {
		W = 0
		goto z
	}
	aC = aA + 16
	aD = b7 + -1
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = base.B2i32(b8 == w) | base.B2i32(b8 == f)
	if aE != 0 {
		d = aE
		goto a
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD + -1
		goto a4
	}
	d = aE
	goto a
a3:
	dW = m.G23
	W = base.B2i32(f == dW)
	goto z
a0:
	aJ = c
a5:
	if aJ == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if ce != f {
		aJ = ce
		goto a5
	}
	d = ca
	goto a
a1:
	aH = aG + 16
	aI = cb + -1
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	cd = base.B2i32(cc == f)
	if cc == f {
		d = cd
		goto a
	}
	if aI != 0 {
		aH = aH + 4
		aI = aI + -1
		goto a7
	}
	d = cd
	goto a
a6:
	dX = m.G23
	d = base.B2i32(f == dX)
	goto a
}
func Fn9430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, am, cE, an, ao, aM, ap, aN, aq, aO, ar, aP, cF, cG, aQ int32
	var cH, aR, cI, aS, z, cJ, as, cK, at, cL, P, aT, au, av, aU, aw int32
	var aV, ax, aW, cM, aX, cN, aY, A, cO, aZ, a0, cP, cQ, cR, w, cS int32
	var cT, cU, B, cV, cW, cX, a1, a2, a3, cY, Q, cZ, d, a4, a5, c0 int32
	var c1, c2, a6, g, c3, a7, c4, a8, c5, c6, C, ay, a9, ba, bb, bc int32
	var c7, c8, c9, bd, h, da, be, db, bf, dc, dd, D, bg, bh, bi, bj int32
	var bk, c, bl, de, az, df, E, bm, bn, dg, dh, di, bo, i, dj, dk int32
	var aA, aB, bp, bq, br, bs, q, x, bt, bu, dl, dm, r, bv, e, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, dn, aC, do, F, bG, bH, dp int32
	var dq, dr, bI, bJ, f, ds, bK, dt, bL, du, dv, j, R, bM, dw, dx int32
	var aD, aE, bN, bO, bP, bQ, y, s, bR, bS, dy, t, bT, k, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, aF, aG, aH, aI, S, T, U, V, W int32
	var b3, b4, G, H, I, J, X, Y, Z, aa, b5, b6, ab, K, L, b7 int32
	var b8, dz, b9, dA, ca, dB, dC, N, ac, cb, cc, cd, ce, cf, aJ, aK int32
	var cg, l, n, o, ch, ci, u, v, cj, ck, p, ad, cl, cm, ae, cn int32
	var co, af, cp, cq, ag, cr, cs, aL, ah, dD, dE, dF, ai, ct, cu, aj int32
	var cv, cw, ak, cx, cy, al, cz, cA, cB, O int32
	var cC, dG, dH int64
	_, _, _ = cO, cR, dF
	cD = m.G0
	b = cD - 112
	m.G0 = b
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	am = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	dG = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto h
	}
	if an == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 47662
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29060
	cO = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto V
	}
	aZ = A + 7696
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 3 {
		goto X
	}
	a0 = 4
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, A+106803, b)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cz {
		goto k
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cA
	if cA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cB = m.G1
	Fn9226(m, cB+47657, 334, cB+3054)
	a = m.M
	O = 0
f:
	m.G0 = b + 112
	return O
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 47662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 29060
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ah+106803, b+32)
	a = m.M
	goto h
b:
	cS = m.G26
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS == B {
		goto B
	}
	cV = m.G14
	if B == cV {
		goto B
	}
	cW = m.G5
	if B != cW {
		goto Z
	}
B:
	cX = m.G26
	a2 = base.B2i32(B == cX)
aa:
	a3 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[118])))
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[129])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, cY, Q, cZ)
	a = m.M
	if a2 == 0 {
		goto ab
	}
	if d == 0 {
		goto ac
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		g = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	g = d
C:
	c3 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[133])))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if a8 == 0 {
		goto ad
	}
	c5 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, g, a7)
	a = m.M
	C = c5
ae:
	if C != 0 {
		goto af
	}
	ay = 0
	S = g
	T = ay
	U = 338
	V = ay
	W = ay
ag:
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		G = T
		H = U
		I = V
		J = W
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		G = T
		H = U
		I = V
		J = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = T
	H = U
	I = V
	J = W
m:
	if G == 0 {
		ab = H
		K = I
		L = J
		goto n
	}
	X = G
	Y = H
	Z = I
	aa = J
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b5 {
		ab = Y
		K = Z
		L = aa
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b6
	if b6 != 0 {
		ab = Y
		K = Z
		L = aa
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	ab = Y
	K = Z
	L = aa
n:
	b7 = m.G1
	Fn9226(m, b7+47657, ab, b7+3054)
	a = m.M
	b8 = 0
	if L != 0 {
		l = b8
		n = K
		o = L
		goto a
	}
	u = b8
	v = K
o:
	if v == 0 {
		p = u
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		p = u
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		p = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = u
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto p
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		O = p
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		O = p
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		O = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	O = p
	goto f
w:
	switch l2 + -3 {
	case 0:
		au = 0
		goto D
	case 1:
		goto ai
	default:
		goto U
	}
x:
	cF = m.G1
	cG = Fn9377(m, l3, l1+l2<<2, b+80, b+64, l2, an, cF+47662)
	a = m.M
	if cG < 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ != 0 {
		z = aQ
		goto aj
	}
	cH = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aR {
		goto ak
	}
	cI = m.G26
	*(*int32)(unsafe.Add(a, uint32(cI))) = aR + 1
ak:
	aS = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	z = aS
aj:
	if 2 < uint32(l2) {
		w = z
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cJ != 0 {
		goto al
	}
	aL = l2
	goto l
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	goto x
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	goto y
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	goto z
T:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	goto A
al:
	as = l2 + 1
	if as == 3 {
		w = z
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+64+as<<2)))
	if cK == 0 {
		aL = as
		goto l
	}
	at = l2 + 2
	if at == 3 {
		w = z
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+at<<2)))
	if cL == 0 {
		aL = at
		goto l
	}
	w = z
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	if au != 0 {
		w = au
		goto b
	}
	cM = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aX {
		goto at
	}
	cN = m.G26
	*(*int32)(unsafe.Add(a, uint32(cN))) = aX + 1
at:
	aY = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	w = aY
	goto b
ai:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	au = P
	goto D
V:
	aZ = A + 8377
	goto W
X:
	a0 = 3
	goto Y
a:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		u = l
		v = n
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		u = l
		v = n
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = l
	v = n
	goto o
s:
	cg = m.G1
	Fn9226(m, cg+47657, aJ, cg+3054)
	a = m.M
	l = 0
	n = aK
	o = c
	goto a
E:
	aJ = 339
	aK = 0
	goto s
av:
	if 1073741823 < R {
		goto F
	}
	ce = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	cf = m.G1
	Fn9226(m, cf+47657, 340, cf+3054)
	a = m.M
	l = 0
	n = e
	o = c
	goto a
aw:
	dz = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[134])))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if ca == 0 {
		goto ax
	}
	dB = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, k, b9)
	a = m.M
	N = dB
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if N == 0 {
		goto az
	}
	if 1073741823 < ac {
		l = N
		n = e
		o = c
		goto a
	}
	cb = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		l = N
		n = e
		o = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = N
	n = e
	o = c
	goto a
G:
	if aF == 0 {
		G = aG
		H = aH
		I = aI
		J = c
		goto m
	}
	S = aF
	T = aG
	U = aH
	V = aI
	W = c
	goto ag
t:
	ds = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[135])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bL == 0 {
		goto aA
	}
	du = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	j = du
aB:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto av
	}
	if 1073741823 < R {
		goto H
	}
	bM = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	dw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dx = m.G32
	if dw == dx {
		goto aC
	}
	y = j
	s = 0
	bR = b + 84
	bS = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	dy = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[136])))
	if t == 0 {
		b1 = y
		b2 = s
		goto aE
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bT + 1
aF:
	k = m.Env.PyObject_Vectorcall(m, y, bR, bS, t)
	a = m.M
	if s == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if k != 0 {
		goto aw
	}
	b0 = 0
	b1 = b0
	b2 = b0
aE:
	aF = b1
	aG = b2
	aH = 340
	aI = e
	goto G
c:
	bJ = m.G1
	Fn9226(m, bJ+47657, 338, bJ+3054)
	a = m.M
	p = 0
	goto g
Z:
	a1 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if a1 < 0 {
		goto c
	}
	a2 = a1
	goto aa
d:
	bl = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[118])))
	az = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[131])))
	df = *(*int32)(unsafe.Add(a, uint32(az)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, de, az, df)
	a = m.M
	if E == 0 {
		goto aG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		i = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bm + 1
	i = E
K:
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = m.G32
	if dj == dk {
		goto aH
	}
	q = 0
	x = i
	bt = b + 80 | 4
	bu = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	dl = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	dm = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[132])))
	if r == 0 {
		bD = q
		bE = x
		goto aJ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aK:
	e = m.Env.PyObject_Vectorcall(m, x, bt, bu, r)
	a = m.M
	if q == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if e != 0 {
		goto aL
	}
	bC = 0
	bD = bC
	bE = bC
aJ:
	aF = bD
	aG = bE
	aH = 339
	aI = 0
	goto G
N:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	c = bk
	goto d
ab:
	if d == 0 {
		goto aM
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		h = d
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
	h = d
O:
	da = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[130])))
	db = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bf == 0 {
		goto aN
	}
	dc = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, h, be)
	a = m.M
	D = dc
aO:
	if D != 0 {
		goto aP
	}
	bg = 0
	X = h
	Y = 338
	Z = bg
	aa = bg
	goto ah
ac:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aQ
	}
	c0 = m.G20
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a5, c1)
	a = m.M
	if c2 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	a6 = Fn9233(m, Q)
	a = m.M
	if a6 == 0 {
		goto c
	}
	g = a6
	goto C
ad:
	c6 = m.Env.PyObject_GetAttr(m, g, a7)
	a = m.M
	C = c6
	goto ae
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		c = C
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba == 0 {
		bj = g
		bk = C
		goto N
	}
	c = C
	goto d
aM:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aR
	}
	c7 = m.G20
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bc, c8)
	a = m.M
	if c9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bd = Fn9233(m, Q)
	a = m.M
	if bd == 0 {
		goto c
	}
	h = bd
	goto O
aN:
	dd = m.Env.PyObject_GetAttr(m, h, be)
	a = m.M
	D = dd
	goto aO
aP:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		c = D
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		c = D
		goto d
	}
	bj = h
	bk = D
	goto N
aG:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aS
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bn, dh)
	a = m.M
	if di == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bo = Fn9233(m, az)
	a = m.M
	if bo == 0 {
		goto E
	}
	i = bo
	goto K
aH:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bp + 1
aT:
	bq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bq {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bq + 1
aU:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	q = aB
	x = aA
	bt = b + 80
	bu = 2
	goto aI
aL:
	bF = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[129])))
	do = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aC, do)
	a = m.M
	if F == 0 {
		goto aV
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		f = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	f = F
	goto t
aV:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto Q
	}
	dp = m.G20
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bH, dq)
	a = m.M
	if dr != 0 {
		goto aW
	}
	aJ = 340
	aK = e
	goto s
Q:
	bI = Fn9233(m, aC)
	a = m.M
	if bI != 0 {
		f = bI
		goto t
	}
	aJ = 340
	aK = e
	goto s
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aA:
	dv = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	j = dv
	goto aB
aC:
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bO {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO + 1
aY:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	y = aD
	s = aE
	bR = b + 80
	bS = 2
	goto aD
ax:
	dC = m.Env.PyObject_GetAttr(m, k, b9)
	a = m.M
	N = dC
	goto ay
az:
	if 1073741823 < ac {
		goto S
	}
	cc = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cd = m.G1
	Fn9226(m, cd+47657, 340, cd+3054)
	a = m.M
	l = 0
	n = e
	o = c
	goto a
}
func Fn10218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bY, b, bZ, Z, aa, at, ab, b0, b1, r, J, b2, b3, b4, K int32
	var au, c, ac, b5, av, b6, aw, b7, L, b8, b9, ca, ax, ay, cb, d int32
	var cc, cd, ce, cf, cg, ch, az, aA, ci, aB, aC, cj, ck, z, aD, aE int32
	var cl, aF, aG, N, cm, ad, s, cn, aH, ae, aI, af, aJ, co, x, k int32
	var l, aK, aL, cp, cq, e, aM, aN, aO, cr, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, cs, aY, aZ, a0, ct, a1, cu, O, P, t, o, cv, a2 int32
	var cw, cx, cy, cz, cA, ag, cB, a3, a4, ah, cC, a5, ai, a6, cD, cE int32
	var aj, a7, cF, cG, cH, cI, a8, cJ, ak, al, cK, am, cL, A, a9, ba int32
	var cM, cN, cO, cP, cQ, bb, n, cR, cS, B, C, bc, bd, an, ao, be int32
	var bf, p, u, Q, R, cT, cU, bg, D, bh, bi, bj, bk, cV, S, ap int32
	var cW, bl, bm, cX, cY, f, g, bn, T, bo, bp, bq, br, bs, bt, bu int32
	var bv, cZ, c0, E, bw, bx, c1, by, bz, bA, bB, c2, c3, F, bC, bD int32
	var c4, bE, bF, c5, bG, c6, bH, c7, bI, c8, c9, v, da, bJ, db, bK int32
	var dc, dd, bL, de, y, bM, bN, h, i, j, U, bO, bP, w, G, H int32
	var V, bQ, bR, W, bS, bT, df, dg, aq, ar, X, bU, q, Y, bV, bW int32
	var bX, I int32
	var dh int64
	var di float64
	_, _ = b4, ca
	as = 0
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bZ = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	if l3 == as {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 12352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107423
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, L+106803, b)
	a = m.M
c:
	bX = m.G1
	Fn10050(m, bX+12327, 602, bX+1036)
	a = m.M
	I = 0
d:
	m.G0 = b + 80
	return I
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cc = m.G1
	if d != 0 {
		goto P
	}
	w = 0
	G = cc + 1036
	H = 608
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bS {
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bT
	if bT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	df = m.G1
	Fn10050(m, df+12327, H, G)
	a = m.M
	if w != 0 {
		goto Q
	}
	q = 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		I = q
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		I = q
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW
	if bW != 0 {
		I = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = q
	goto d
R:
	cb = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	d = cb
	goto v
S:
	if r == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	b5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[138])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aw == ac {
		goto R
	}
	b7 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	d = b7
	goto v
t:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	c = K
	goto l
u:
	ab = 0
	b0 = m.G1
	b1 = Fn10151(m, l3, l1+l2<<2, b+56, ab, b+52, l2, Z, b0+12352, ab)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b1 < ab {
		goto S
	}
	if l2 != 0 {
		c = r
		goto l
	}
	if r != 0 {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 12352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 107423
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+106803, b+32)
	a = m.M
	goto c
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	goto u
w:
	if 1073741823 < aq {
		q = X
		goto f
	}
	bU = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bU
	if bU != 0 {
		q = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	q = X
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cd = m.G26
	if d == cd {
		goto x
	}
	ce = m.G14
	if d == ce {
		goto x
	}
	cf = m.G5
	if d != cf {
		goto V
	}
x:
	cg = m.G26
	aA = base.B2i32(d == cg)
W:
	if aA != 0 {
		y = d
		goto y
	}
	ci = m.G5
	if d == ci {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
X:
	aC = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cl = m.G1
	if z != 0 {
		goto Y
	}
	h = d
	i = cl + 1036
	j = 612
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		w = h
		G = i
		H = j
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		w = h
		G = i
		H = j
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		w = h
		G = i
		H = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	w = h
	G = i
	H = j
	goto e
V:
	ch = m.G1
	az = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= az {
		aA = az
		goto W
	}
	h = d
	i = ch + 1036
	j = 609
	goto b
y:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if bM <= 1073741823 {
		goto Z
	}
	q = y
	goto f
z:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ad = cm
aa:
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	if s == 0 {
		goto ab
	}
	cn = m.G5
	if s != cn {
		goto ac
	}
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aH != 0 {
		ad = aH
		goto aa
	}
	ae = 0
	x = ae
	k = ae
	l = ae
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
ae:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, cq, b+56, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	cr = m.G1
	if e == aO {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	if k == aR {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	cs = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[142])))
	if e != aY {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ai:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c1 = m.G1
	if E != 0 {
		goto aj
	}
	h = e
	i = c1 + 1036
	j = 619
	goto b
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto E
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto z
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ak:
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
al:
	co = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	x = s
	k = af
	l = co
	goto ad
g:
	da = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[138])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if bK == 0 {
		goto am
	}
	dc = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, c, bJ, v)
	a = m.M
	bL = dc
an:
	de = m.G1
	if 0 <= bL {
		y = v
		goto y
	}
	h = v
	i = de + 1036
	j = 623
	goto b
a:
	bn = *(*int32)(unsafe.Add(a, uint32(N)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = x
	if T == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if l == 0 {
		h = d
		i = f
		j = g
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		h = d
		i = f
		j = g
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		h = d
		i = f
		j = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = d
	i = f
	j = g
	goto b
h:
	al = m.G1
	Fn10050(m, al+12327, O, P)
	a = m.M
	Fn10152(m, N, b+76, b+72, b+68)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[145])))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cK, am, cL)
	a = m.M
	if A == 0 {
		goto ao
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		n = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	n = A
F:
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cS = m.G32
	if cR == cS {
		goto ap
	}
	p = 0
	u = n
	Q = -2147483647
	R = b + 60
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	bg = 0
	D = Fn10034(m, u, R, Q, bg)
	a = m.M
	if p == bg {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	cV = m.G1
	S = 616
	if D != 0 {
		goto aq
	}
	f = cV + 1036
	g = S
	goto a
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G27
	if a7 != cF {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = cG & 1
H:
	if ak != 0 {
		goto ah
	}
	v = e
	goto g
af:
	aZ = 614
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	ct = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	cu = m.G34
	if a1 == 0 {
		f = ct + 1036
		g = aZ
		goto a
	}
	if e != 0 {
		goto as
	}
	O = 614
at:
	if e != 0 {
		goto au
	}
	P = cr + 1036
av:
	t = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cu)))
	if t == o {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+84))
	if a2&67108864 == 0 {
		goto aw
	}
	cw = Fn10061(m, t, o)
	a = m.M
	aj = cw
I:
	if aj != 0 {
		goto h
	}
	f = P
	g = O
	goto a
as:
	O = 0
	goto at
au:
	P = 0
	goto av
aw:
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	if -1 < cy {
		goto i
	}
	if -1 < a2 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cz&1073741824 == 0 {
		goto i
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cA&64 == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ag == 0 {
		goto ax
	}
	cB = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if 1 <= a3 {
		goto ay
	}
	f = cB + 1036
	g = aZ
	goto a
i:
	cE = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	aj = cE
	goto I
ax:
	ai = t
az:
	if ai == 0 {
		goto aA
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if a6 == o {
		goto h
	}
	ai = a6
	goto az
ay:
	a4 = a3
	ah = ag + 16
aB:
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cC == o {
		goto h
	}
	a5 = a4 + -1
	if a5 != 0 {
		a4 = a5
		ah = ah + 4
		goto aB
	}
	f = P
	g = O
	goto a
aA:
	cD = m.G23
	aj = base.B2i32(o == cD)
	goto I
ar:
	cH = m.G25
	if a7 == cH {
		di = *(*float64)(unsafe.Add(a, uint32(e)+8))
		ak = base.F64_eq(di, float64(0))
		goto H
	}
	cI = m.Env.PyObject_RichCompare(m, e, aY, int32(2))
	a = m.M
	a8 = Fn10170(m, cI)
	a = m.M
	cJ = m.G1
	if 0 <= a8 {
		ak = a8
		goto H
	}
	h = e
	i = cJ + 1036
	j = 617
	goto b
ao:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto J
	}
	cM = m.G1
	cN = m.G20
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, ba, cO)
	a = m.M
	if cP != 0 {
		goto aC
	}
	f = cM + 1036
	g = 616
	goto a
J:
	cQ = m.G1
	bb = Fn10053(m, am)
	a = m.M
	if bb != 0 {
		n = bb
		goto F
	}
	f = cQ + 1036
	g = 616
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ap:
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bc + 1
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd + 1
aE:
	an = 2
	ao = b + 56
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		p = C
		u = B
		Q = an
		R = ao
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		p = C
		u = B
		Q = an
		R = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = C
	u = B
	Q = an
	R = ao
	goto r
aq:
	ap = 0
	Fn10087(m, D, ap, ap, ap)
	a = m.M
	cW = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(bl <= 1073741823) {
		f = cW + 1036
		g = S
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	cX = m.G1
	if bm != 0 {
		f = cX + 1036
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cY = m.G1
	f = cY + 1036
	g = S
	goto a
aj:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aF:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c4 = m.G1
	if F == 0 {
		h = e
		i = c4 + 1036
		j = 621
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c5 = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bG {
		goto aG
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = m.G5
	if 1073741823 < bH {
		v = c7
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	c8 = m.G5
	if bI != 0 {
		v = c8
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c9 = m.G5
	v = c9
	goto g
am:
	dd = m.Env.PyObject_SetAttr(m, c, bJ, v)
	a = m.M
	bL = dd
	goto an
Z:
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	aq = bN
	ar = y
	X = y
	goto w
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = dg
	ar = w
	X = 0
	goto w
}
func Fn10450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, cm, b, aA, ag, ah, aB, ai, aC, aj, aD, cn, co, aE, cp, aF int32
	var cq, aG, I, cr, ak, cs, J, aH, al, K, aI, L, aJ, ct, aK, cu int32
	var aL, v, cv, aM, aN, cw, cx, cy, N, cz, cA, s, e, O, P, aO int32
	var cB, cC, c, aP, aQ, aR, aS, cD, aT, cE, aU, cF, cG, r, aV, aW int32
	var aX, cH, cI, g, cJ, am, an, Q, cK, cL, cM, aY, t, cN, cO, w int32
	var aZ, a0, cP, cQ, ao, ap, a1, a2, a3, a4, aq, x, a5, a6, y, a7 int32
	var a8, a9, ba, R, bb, bc, bd, be, cR, ar, cS, z, bf, bg, cT, cU int32
	var cV, bh, p, cW, cX, as, at, bi, bj, bk, bl, bm, A, u, bn, j int32
	var bo, bp, bq, br, cY, cZ, c0, c1, bs, bt, bu, bv, c2, c3, d, c4 int32
	var B, au, S, c5, c6, c7, bw, k, c8, av, T, c9, da, db, bx, q int32
	var by, dc, dd, bz, de, df, bA, bB, bC, bD, bE, C, D, bF, bG, h int32
	var l, i, bH, bI, bJ, bK, bL, bM, bN, bO, dg, dh, aw, ax, bP, bQ int32
	var bR, bS, ay, E, bT, bU, F, bV, bW, bX, bY, U, bZ, b0, b1, di int32
	var az, dj, dk, dl, dm, b2, V, W, b3, b4, f, n, o, b5, X, G int32
	var b6, b7, Y, b8, b9, Z, ca, cb, aa, cc, cd, ce, ab, dn, do, dp int32
	var ac, cf, cg, ad, ch, ci, ae, cj, ck, cl, H int32
	var dq, dr int64
	_, _, _, _, _ = cv, cy, dl, dm, dp
	af = 0
	cm = m.G0
	b = cm - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dr
	if l3 == af {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto g
	}
	if ag == 0 {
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
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 11020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	cv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	aM = v + 7696
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 2 {
		goto T
	}
	aN = 3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, v+106803, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
i:
	cl = m.G1
	Fn10331(m, cl+11000, 311, cl+2132)
	a = m.M
	H = 0
e:
	m.G0 = b + 112
	return H
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 11020
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 29060
	dn = m.G16
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ab+106803, b+48)
	a = m.M
	goto g
s:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	if P == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 2
t:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	c = m.Env.PyObject_VectorcallMethod(m, cC, b+96, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c != 0 {
		goto V
	}
	n = 312
	o = e
b:
	b5 = m.G1
	Fn10331(m, b5+11000, n, b5+2132)
	a = m.M
	X = o
	G = 0
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		H = G
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		H = G
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		H = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = G
	goto e
f:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = cA
	e = cz
	O = N
	goto s
n:
	switch l2 + -2 {
	case 0:
		al = af
		goto w
	case 1:
		goto X
	default:
		goto Q
	}
o:
	cn = m.G1
	co = Fn10423(m, l3, l1+l2<<2, b+96, b+72, l2, ag, cn+11020)
	a = m.M
	if co < 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE != 0 {
		I = aE
		goto Y
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto Z
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
Z:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	I = aG
Y:
	if 1 < uint32(l2) {
		N = I
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+72+l2<<2)))
	if cr == 0 {
		ce = l2
		goto r
	}
	ak = l2 + 1
	if ak == 2 {
		N = I
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+72+ak<<2)))
	if cs == 0 {
		ce = ak
		goto r
	}
	N = I
	goto f
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aD + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto o
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto p
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	goto q
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if al != 0 {
		s = L
		e = K
		O = al
		goto s
	}
	ct = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aK {
		goto af
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aK + 1
af:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	N = aL
	goto f
X:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	al = J
	goto w
R:
	aM = v + 8377
	goto S
T:
	aN = 2
	goto U
V:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cD = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[151])))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aU == 0 {
		goto ah
	}
	cF = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, s, aT)
	a = m.M
	r = cF
ai:
	if r != 0 {
		goto aj
	}
	n = 313
	o = c
	goto b
ah:
	cG = m.Env.PyObject_GetAttr(m, s, aT)
	a = m.M
	r = cG
	goto ai
aj:
	aV = m.Env.PySequence_Contains(m, r, c)
	a = m.M
	if 0 <= aV {
		goto ak
	}
	V = 313
	W = r
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b3 {
		f = V
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b4
	if b4 != 0 {
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	n = V
	o = c
	goto b
a:
	n = f
	o = c
	goto b
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if aV != 0 {
		goto am
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[154])))
	g = Fn10321(m, cI)
	a = m.M
	if g != 0 {
		goto an
	}
	n = 314
	o = c
	goto b
l:
	n = 315
	o = c
	goto b
ao:
	di = m.G5
	if s != di {
		goto ap
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 11020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 14262
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, az+107263, b+32)
	a = m.M
aq:
	n = 317
	o = c
	goto b
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G32
	if dg == dh {
		goto as
	}
	ay = 0
	E = d
	bT = b + 92
	bU = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	F = Fn10323(m, E, bT, bU)
	a = m.M
	Fn10305(m, ay)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		goto C
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	U = 316
	if F == 0 {
		f = U
		goto a
	}
	bZ = 0
	Fn10362(m, F, bZ, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		f = U
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		f = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	n = U
	o = c
	goto b
c:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if i == 0 {
		f = h
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		f = h
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = h
	goto a
am:
	be = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[152])))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[153])))
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ar, cS)
	a = m.M
	if z == 0 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		p = z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	p = z
E:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = m.G32
	if cW == cX {
		goto av
	}
	bm = b + 100
	A = p
	u = 0
	bn = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	j = Fn10323(m, A, bm, bn)
	a = m.M
	if u == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if j == 0 {
		goto l
	}
	cY = m.G26
	if j == cY {
		goto G
	}
	cZ = m.G14
	if j == cZ {
		goto G
	}
	c0 = m.G5
	if j != c0 {
		goto ax
	}
G:
	c1 = m.G26
	bt = base.B2i32(j == c1)
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bt == 0 {
		goto ao
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[154])))
	d = Fn10321(m, c3)
	a = m.M
	if d != 0 {
		goto az
	}
	n = 316
	o = c
	goto b
an:
	cJ = m.G1
	am = 314
	an = 0
	Q = m.Env.PyObject_Repr(m, c)
	a = m.M
	if Q == an {
		h = am
		l = g
		i = an
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[155])))
	cL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cM = m.G33
	if cL == cM {
		t = Q
		goto aA
	}
	aY = Fn10441(m, Q, cK)
	a = m.M
	if aY == 0 {
		h = am
		l = g
		i = an
		goto c
	}
	t = aY
aA:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[156])))
	w = m.Env.PyUnicode_Concat(m, cO, t)
	a = m.M
	if w == 0 {
		h = am
		l = g
		i = t
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = m.G32
	if cP == cQ {
		goto aB
	}
	aq = 0
	x = g
	a5 = b + 100
	a6 = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	y = Fn10323(m, x, a5, a6)
	a = m.M
	Fn10305(m, aq)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	R = 314
	if y == 0 {
		f = R
		goto a
	}
	bb = 0
	Fn10362(m, y, bb, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		f = R
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		f = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = R
	o = c
	goto b
aB:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2 + 1
aE:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	aq = ap
	x = ao
	a5 = b + 96
	a6 = 2
	goto aC
au:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aF
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bg, cU)
	a = m.M
	if cV == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bh = Fn10324(m, ar)
	a = m.M
	if bh == 0 {
		goto l
	}
	p = bh
	goto E
av:
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bi + 1
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bm = b + 96
	A = as
	u = at
	bn = 3
	goto aw
ax:
	bs = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bs {
		bt = bs
		goto ay
	}
	V = 315
	W = j
	goto al
az:
	c4 = m.G1
	B = 316
	au = 0
	S = m.Env.PyObject_Repr(m, c)
	a = m.M
	if S == au {
		h = B
		l = d
		i = au
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[155])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c7 = m.G33
	if c6 == c7 {
		k = S
		goto aI
	}
	bw = Fn10441(m, S, c5)
	a = m.M
	if bw == 0 {
		h = B
		l = d
		i = au
		goto c
	}
	k = bw
aI:
	c8 = m.G1
	av = 0
	T = m.Env.PyObject_Repr(m, O)
	a = m.M
	if T == av {
		D = av
		goto N
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[155])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+4))
	db = m.G33
	if da == db {
		q = T
		goto aJ
	}
	bx = Fn10441(m, T, c9)
	a = m.M
	if bx == 0 {
		D = av
		goto N
	}
	q = bx
aJ:
	by = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	df = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bB = 25
	bC = 31
	bD = 2
	bE = 7
	C = Fn10442(m, b+96, 4, de+df+47, bA<<(uint(bB)%32)>>(uint(bC)%32)+int32(uint32(bA)>>(uint(bD)%32))&bE|(bz<<(uint(bB)%32)>>(uint(bC)%32)+int32(uint32(bz)>>(uint(bD)%32))&bE))
	a = m.M
	if C != 0 {
		goto ar
	}
	D = q
N:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		h = B
		l = d
		i = D
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		h = B
		l = d
		i = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = B
	l = d
	i = D
	goto c
as:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aL:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	ay = ax
	E = aw
	bT = b + 88
	bU = 2
	goto at
ap:
	dm = m.Env.PyDict_SetDefaultRef(m, s, c, O, b+96)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b2 == 0 {
		goto aq
	}
	X = c
	G = b2
	goto W
}
func Fn10550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, aD, cA, aj, ak, aE, al, aF, cB, cC, aG, cD, aH, cE, aI int32
	var am, cF, U, cG, cH, cI, V, aJ, aK, W, aL, an, ao, aM, cJ, aN int32
	var cK, aO, r, cL, e, ap, aP, cM, cN, f, aQ, aR, cO, cP, aS, p int32
	var aT, aU, t, cQ, aV, aW, aX, cR, cS, cT, X, aY, aZ, a0, cU, cV int32
	var cW, cX, a1, a2, a3, a4, a5, cY, cZ, c0, c1, a6, a7, a8, c2, a9 int32
	var aq, Y, c3, c4, c5, ba, u, c6, c7, G, bb, bc, bd, c8, c9, H int32
	var be, bf, bg, bh, bi, bj, bk, ar, bl, da, db, bm, bn, bo, Z, dc int32
	var bp, j, as, aa, c, n, s, dd, de, bq, df, at, br, au, bs, av int32
	var bt, aw, bu, bv, dg, dh, di, bw, bx, d, ab, by, bz, dj, bA, dk int32
	var dl, dm, dn, I, ax, bB, bC, do, bD, dp, dq, dr, ds, dt, bE, du int32
	var bF, dv, J, dw, bG, bH, dx, dy, v, ay, bI, bJ, bK, dz, dA, dB int32
	var dC, dD, dE, dF, dG, bL, bM, dH, w, K, bN, bO, bP, bQ, bR, bS int32
	var k, o, bT, dI, az, dJ, L, bU, bV, dK, dL, dM, bW, q, dN, bX int32
	var dO, bY, dP, dQ, l, ac, bZ, b0, aA, dR, b1, b2, N, dS, O, b3 int32
	var b4, dT, dU, aB, aC, b5, b6, b7, b8, b9, x, P, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, dV, dW, dX, dY, dZ, y, z, A, B, ck int32
	var cl, C, D, E, F, cm, cn, ad, ae, af, ag, g, h, i, co, Q int32
	var R, S, cp, cq, cr, cs, ah, ct, cu, ai, cv, cw, T int32
	var d0, d1, d2, cx, cy int64
	var d3 float64
	_, _, _, _ = cI, cQ, cT, dZ
	cz = m.G0
	b = cz - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aD = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	d0 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d0
	if l3 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto n
	}
	if aj == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 70472
	cQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aV = t + 7696
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto Y
	}
	aW = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto aa
	}
	aX = t + 29060
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, t+106803, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	a0 = m.G1
	Fn10501(m, a0+70462, 71, a0+3392)
	a = m.M
	T = 0
d:
	m.G0 = b + 96
	return T
y:
	if R == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		T = Q
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		T = Q
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		T = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = Q
	goto d
a:
	co = m.G1
	Fn10501(m, co+70462, i, co+3392)
	a = m.M
	Q = 0
	R = g
	S = h
	goto y
ac:
	cU = m.G26
	if p == cU {
		goto z
	}
	cV = m.G14
	if p == cV {
		goto z
	}
	cW = m.G5
	if p != cW {
		goto ad
	}
z:
	cX = m.G26
	a3 = base.B2i32(p == cX)
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if a3 != 0 {
		goto af
	}
	k = f
	o = 0
e:
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[161])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[162])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if L == 0 {
		goto ag
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		q = L
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bU + 1
	q = L
B:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[163])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto ah
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, q, bX)
	a = m.M
	l = dP
ai:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if l == 0 {
		goto aj
	}
	if 1073741823 < ac {
		goto C
	}
	bZ = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if aA == 0 {
		goto D
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if dR == 0 {
		goto D
	}
	b1 = 88
	b2 = m.G5
	N = m.Env.PySlice_New(m, k, b2, b2)
	a = m.M
	if N == 0 {
		y = k
		z = o
		A = l
		B = b1
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	O = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto E
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	if O == 0 {
		y = k
		z = o
		A = l
		B = b1
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dU = m.G32
	if dT == dU {
		goto ak
	}
	b9 = b + 80 | 4
	x = 0
	P = l
	ca = -2147483645
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cb = Fn10504(m, P, b9, ca)
	a = m.M
	if x == 0 {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto G
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if cb == 0 {
		goto g
	}
	Q = cb
	R = k
	S = o
	goto y
h:
	cL = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[164])))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		f = ap
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[164])))
	f = cN
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
an:
	aR = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aS = 0
	p = m.Env.PyObject_VectorcallMethod(m, cP, b+80, int32(-2147483646), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if p != 0 {
		goto ac
	}
	g = f
	h = aS
	i = 80
	goto a
v:
	switch l2 + -1 {
	case 0:
		an = 0
		goto I
	case 1:
		goto ao
	default:
		goto V
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
w:
	cB = m.G1
	cC = Fn10551(m, l3, l1+l2<<2, b+80, b+72, l2, aj, cB+70472)
	a = m.M
	if cC < 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG != 0 {
		am = aG
		goto ap
	}
	cD = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aH {
		goto aq
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aH + 1
aq:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	am = aI
ap:
	if l2 != 0 {
		r = am
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cF != 0 {
		r = am
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 70472
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 107423
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, U+106803, b+48)
	a = m.M
	goto n
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	goto w
U:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto x
I:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if an != 0 {
		r = an
		goto h
	}
	cJ = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aN {
		goto au
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aN + 1
au:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	r = aO
	goto h
ao:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	an = W
	goto I
W:
	aV = t + 8377
	goto X
Y:
	aW = 1
	goto Z
aa:
	aX = t + 107423
	goto ab
i:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = ae
	h = af
	i = ag
	goto a
j:
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		g = D
		h = E
		i = F
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cn
	if cn != 0 {
		g = D
		h = E
		i = F
		goto a
	}
	ad = C
	ae = D
	af = E
	ag = F
	goto i
ad:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ae
	}
	C = p
	D = f
	E = a1
	F = 80
	goto j
g:
	g = k
	h = o
	i = 88
	goto a
f:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if ck <= 1073741823 {
		goto aw
	}
	g = y
	h = z
	i = B
	goto a
af:
	cY = m.G26
	if r == cY {
		goto J
	}
	cZ = m.G14
	if r == cZ {
		goto J
	}
	c0 = m.G5
	if r != c0 {
		goto ax
	}
J:
	c1 = m.G26
	a8 = base.B2i32(r == c1)
ay:
	if a8 != 0 {
		goto az
	}
	c2 = m.G1
	a9 = 83
	aq = 0
	Y = m.Env.PyObject_Repr(m, e)
	a = m.M
	if Y == aq {
		g = f
		h = aq
		i = a9
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[167])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = m.G33
	if c4 == c5 {
		u = Y
		goto aA
	}
	ba = Fn10552(m, Y, c3)
	a = m.M
	if ba == 0 {
		g = f
		h = aq
		i = a9
		goto a
	}
	u = ba
aA:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[168])))
	G = m.Env.PyUnicode_Concat(m, c7, u)
	a = m.M
	if G != 0 {
		goto aB
	}
	y = f
	z = 0
	A = u
	B = 82
	goto f
ax:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if a6 <= a7 {
		a8 = a7
		goto ay
	}
	g = f
	h = a6
	i = 81
	goto a
az:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = m.G11
	if bl == da {
		goto aC
	}
	db = m.G13
	if bl != db {
		goto aD
	}
aC:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		j = e
		as = bm
		aa = bm
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bn + 1
	bo = 0
	j = e
	as = bo
	aa = bo
K:
	c = f
	n = 0
	s = as
t:
	if aa != 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dd != de {
		goto aF
	}
	if bq <= s {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(df+s<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if br < 1073741824 {
		av = at
		bt = br
		goto L
	}
	aw = at
M:
	d = aw
	ab = s + 1
aG:
	if n == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	dj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[165])))
	if d == bA {
		goto N
	}
	dk = m.G5
	if d == dk {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G33
	if dl != dm {
		goto aH
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != 1 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = I & 32
	bB = int32(uint32(I)>>2) & 7
	if bB == 1 {
		goto aI
	}
	if bB != 2 {
		goto aJ
	}
	if ax == 0 {
		goto aK
	}
	if I&64 != 0 {
		goto aL
	}
	bC = 28
aM:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(d+bC))))
	J = do
m:
	if J != 46 {
		goto l
	}
N:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G27
	dy = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[169])))
	if bH != dx {
		goto aN
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay&1 == 0 {
		goto aO
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		K = v
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
	K = v
O:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		c = K
		n = d
		s = ab
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		c = K
		n = d
		s = ab
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = K
	n = d
	s = ab
	goto t
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	H = Fn10504(m, c9, b+84, -2147483647)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	bg = 82
	if H == 0 {
		g = f
		h = bd
		i = bg
		goto a
	}
	bh = 0
	Fn10553(m, H, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		g = f
		h = bh
		i = bg
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	bk = 82
	ar = 0
	if bj == ar {
		ad = H
		ae = f
		af = ar
		ag = bk
		goto i
	}
	g = f
	h = ar
	i = bk
	goto a
aD:
	Z = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if Z == 0 {
		g = f
		h = 0
		i = 84
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if bp != 0 {
		j = Z
		as = -1
		aa = bp
		goto K
	}
	C = Z
	D = f
	E = 0
	F = 84
	goto j
R:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = c
	o = bS
	goto e
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto aP
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR == 0 {
		bS = d
		goto R
	}
aP:
	k = c
	o = d
	goto e
aQ:
	C = j
	D = c
	E = d
	F = bP
	goto j
k:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		k = c
		o = n
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		k = c
		o = n
		goto e
	}
	bS = n
	goto R
aE:
	bu = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bu != 0 {
		d = bu
		ab = s
		goto aG
	}
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto k
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = Fn10548(m, bv, dh)
	a = m.M
	if di != 0 {
		goto aR
	}
	C = j
	D = c
	E = n
	F = 84
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(av))) = bt + 1
	aw = av
	goto M
aF:
	if bq <= s {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(j+16+s<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bs {
		aw = au
		goto M
	}
	av = au
	bt = bs
	goto L
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
S:
	goto aQ
aH:
	dw = m.Env.PyObject_RichCompare(m, d, bA, int32(3))
	a = m.M
	bG = Fn10554(m, dw)
	a = m.M
	if 0 <= bG {
		goto aS
	}
	bP = 85
	goto S
aJ:
	if ax == 0 {
		goto aT
	}
	if I&64 != 0 {
		goto aU
	}
	bE = 28
aV:
	bF = d + bE
aW:
	dv = *(*int32)(unsafe.Add(a, uint32(bF)))
	J = dv
	goto m
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	J = dt
	goto m
aI:
	if ax == 0 {
		goto aX
	}
	if I&64 != 0 {
		goto aY
	}
	bD = 28
aZ:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d+bD))))
	J = dp
	goto m
aL:
	bC = 20
	goto aM
aX:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	J = dr
	goto m
aY:
	bD = 20
	goto aZ
aT:
	du = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bF = du
	goto aW
aU:
	bE = 20
	goto aV
aS:
	if bG != 0 {
		goto l
	}
	goto N
b:
	if w != 0 {
		K = w
		goto O
	}
	bP = 87
	goto S
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bJ != 0 {
		goto a1
	}
	bM = bL
a2:
	dH = m.Env.PyLong_FromLong(m, bM+1)
	a = m.M
	w = dH
	goto b
aN:
	dE = m.G25
	if bH != dE {
		goto a3
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dF = m.Env.PyFloat_FromDouble(m, base.F64_add(d3, float64(1)))
	a = m.M
	w = dF
	goto b
aO:
	bJ = ay & 2
	bK = int32(uint32(ay) >> 3)
	if bK == 1 {
		goto a0
	}
	if bK != 2 {
		goto a4
	}
	d1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	d2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cx = d1<<30 | d2
	if bJ != 0 {
		goto a5
	}
	cy = cx
a6:
	dz = m.Env.PyLong_FromLongLong(m, cy+1)
	a = m.M
	w = dz
	goto b
a4:
	dA = m.G27
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	w = dD
	goto b
a5:
	cy = 0 - cx
	goto a6
a3:
	dG = m.Env.PyNumber_InPlaceAdd(m, c, v)
	a = m.M
	w = dG
	goto b
a1:
	bM = 0 - bL
	goto a2
ag:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto a7
	}
	dK = m.G20
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bW = Fn10508(m, az)
	a = m.M
	if bW == 0 {
		goto g
	}
	q = bW
	goto B
ah:
	dQ = m.Env.PyObject_GetAttr(m, q, bX)
	a = m.M
	l = dQ
	goto ai
D:
	dV = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dV
	dW = m.G1
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, dW+71830, b+32)
	a = m.M
	y = k
	z = o
	A = l
	B = 88
	goto f
aj:
	if 1073741823 < ac {
		goto g
	}
	ci = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	cj = 88
	if ci == 0 {
		ad = q
		ae = k
		af = o
		ag = cj
		goto i
	}
	g = k
	h = o
	i = cj
	goto a
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
a8:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6 + 1
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	b9 = b + 80
	x = aC
	P = aB
	ca = 4
	goto al
aw:
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		g = y
		h = z
		i = B
		goto a
	}
	ad = A
	ae = y
	af = z
	ag = B
	goto i
}
func Fn12072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cT, e, b, cU, cV, bf, cW, cX, cY, cZ, bg, bh, aF, bi, bj, V int32
	var aG, c0, bk, c1, c2, c3, c4, aH, W, bl, bm, x, bn, bo, c5, c6 int32
	var bp, bq, br, X, bs, bt, c7, c8, bu, c9, da, y, bv, Y, bw, bx int32
	var db, Z, dc, dd, de, df, dg, dh, by, di, dj, dk, aa, C, bz, ab int32
	var bA, dl, dm, aI, bB, dn, bC, do, dp, dq, r, z, dr, aJ, ds, bD int32
	var dt, aK, du, dv, dw, dx, dy, dz, dA, aL, dB, D, bE, bF, dC, dD int32
	var bG, dE, bH, aM, dF, E, bI, bJ, dG, dH, bK, dI, bL, k, p, bM int32
	var bN, bO, dJ, F, ac, bP, aN, aO, bQ, dK, bR, aP, bS, bT, ad, l int32
	var ae, dL, dM, aQ, bU, af, bV, bW, bX, ag, dN, dO, bY, dP, bZ, dQ int32
	var dR, d, b0, dS, b1, aR, dT, b2, dU, dV, c, G, dW, b3, dX, dY int32
	var dZ, d0, A, b4, d1, H, aS, b5, aT, b6, b7, b8, b9, I, ca, cb int32
	var aU, aV, aW, d2, d3, aX, cc, d4, aY, cd, d5, ce, n, d6, d7, d8 int32
	var d9, ea, ah, cf, cg, eb, ec, ed, ch, ee, ef, J, ci, eg, ai, aZ int32
	var aj, eh, ei, a0, cj, ej, ak, ck, ek, al, a1, am, el, cl, em, a2 int32
	var en, an, cm, eo, K, cn, ep, ao, a3, ap, co, eq, cp, er, a4, es int32
	var aq, cq, et, ar, a5, as, cr, eu, ev, a6, ew, at, cs, o, ex, ey int32
	var ez, eA, eB, au, ct, cu, q, cv, cw, cx, cy, cz, eC, eD, L, cA int32
	var av, f, cB, cC, cD, cE, a7, cF, eE, cG, aw, cH, cI, a8, a9, ba int32
	var bb, cJ, cK, cL, N, O, P, Q, cM, cN, R, S, T, ax, ay, az int32
	var aA, aB, aC, cO, cP, s, t, u, v, w, cQ, cR, g, i, h, j int32
	var bc, eF, cS, U, aD, aE, bd, be int32
	var eG, eH, B float64
	cT = m.G0
	e = cT - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cU {
	case 0:
		goto O
	case 1:
		goto P
	default:
		bd = e
		be = 0
	}
u:
	m.G0 = bd + 16
	return be
g:
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = -1
	Fn11830(m, U)
	a = m.M
	bd = aD
	be = aE
	goto u
b:
	bc = 0
	eF = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if eF == bc {
		U = g
		aD = h
		aE = bc
		goto g
	}
	cS = m.G1
	Fn12027(m)
	a = m.M
	Fn11819(m, cS+54180, j, cS+1278)
	a = m.M
	U = g
	aD = h
	aE = bc
	goto g
h:
	if w == 0 {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = s
	i = t
	h = u
	j = v
	goto b
v:
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		s = ax
		t = ay
		u = az
		v = aB
		w = aC
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cP
	if cP != 0 {
		s = ax
		t = ay
		u = az
		v = aB
		w = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	s = ax
	t = ay
	u = az
	v = aB
	w = aC
	goto h
i:
	if R == 0 {
		s = l0
		t = l1
		u = e
		v = S
		w = T
		goto h
	}
	ax = l0
	ay = l1
	az = e
	aA = R
	aB = S
	aC = T
	goto v
m:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		R = N
		S = O
		T = P
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	if cN != 0 {
		R = N
		S = O
		T = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	R = N
	S = O
	T = P
	goto i
w:
	cL = 0
	N = cL
	O = cJ
	P = cL
	Q = cK
	goto m
x:
	if bb == 0 {
		R = a8
		S = a9
		T = ba
		goto i
	}
	N = a8
	O = a9
	P = ba
	Q = bb
	goto m
j:
	ae = ad
Q:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dL <= ae {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dM+ae<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bU + 1
S:
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	if af == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	bX = ae + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dN = m.G5
	if ag == dN {
		goto y
	}
	dO = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[170])))
	dP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bZ == 0 {
		goto T
	}
	dQ = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, ag, bY)
	a = m.M
	d = dQ
U:
	b0 = 295
	if d == 0 {
		cJ = b0
		cK = l
		goto w
	}
	dS = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[170])))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if b2 == 0 {
		goto V
	}
	dU = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, aR, b1)
	a = m.M
	c = dU
W:
	if c != 0 {
		goto X
	}
	N = d
	O = b0
	P = 0
	Q = l
	goto m
P:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	if l2 != 0 {
		goto Y
	}
	a8 = 0
	a9 = 297
	ba = bP
	bb = ac
	goto x
O:
	cV = m.G5
	if l2 == cV {
		goto Z
	}
	bf = 252
	if l2 == 0 {
		g = l0
		i = l1
		h = e
		j = bf
		goto b
	}
	cW = m.G1
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.Env.PyErr_SetString(m, cY, cW+38801)
	a = m.M
	g = l0
	i = l1
	h = e
	j = bf
	goto b
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = m.Env.PySequence_List(m, cZ)
	a = m.M
	if bg == 0 {
		g = l0
		i = l1
		h = e
		j = 277
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		g = l0
		i = l1
		h = e
		j = 278
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if bi == 0 {
		goto z
	}
	bj = aF + 8
	V = aF
	aG = bi
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aG <= c0>>1 {
		goto ab
	}
	bk = aG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+bk<<2)))
	aH = c2
ac:
	if aH != 0 {
		goto ad
	}
	g = l0
	i = l1
	h = e
	j = 280
	goto b
z:
	dn = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bC {
		goto ae
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = bC + 1
ae:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[171])))
	if z == 0 {
		goto af
	}
	dr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[172])))
	if aJ == 4 {
		goto ag
	}
	switch aJ + -128 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	switch aJ + -1 {
	case 0:
		goto ak
	default:
	case 2:
		goto al
	}
ai:
	aL = m.G1
	dB = m.G0
	D = dB - 16
	m.G0 = D
	bE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[173])))
	if bE != 0 {
		bG = bE
		goto am
	}
	bF = 0
	dC = Fn12077(m, aL+1027952)
	a = m.M
	if dC < bF {
		bH = bF
		goto an
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[173])))
	bG = dD
am:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	dE = Fn11812(m, bG, D+12, -2147483647)
	a = m.M
	bH = dE
an:
	m.G0 = D + 16
	k = bH
e:
	if k != 0 {
		goto ao
	}
	g = l0
	i = l1
	h = e
	j = 291
	goto b
ab:
	c3 = m.G1
	c4 = Fn12073(m, c3+1027972, V)
	a = m.M
	aH = c4
	goto ac
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if W == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bn + 1
ap:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bp = m.Env.PyObject_VectorcallMethod(m, c6, e+8, int32(-2147483647), bo)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if bp == 0 {
		g = l0
		i = l1
		h = e
		j = 281
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	if X == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = m.Env.PyDict_GetItemWithError(m, c7, c8)
	a = m.M
	if bu != 0 {
		y = bu
		goto B
	}
	c9 = m.G5
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		y = c9
		goto B
	}
	g = l0
	i = l1
	h = e
	j = 282
	goto b
B:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bv + 1
aq:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if Y == 0 {
		Z = y
		goto C
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bw {
		Z = y
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bx
	if bx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = db
C:
	dc = m.G5
	if Z != dc {
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = m.Env.PyDict_SetItem(m, dd, de, df)
	a = m.M
	if !(0 <= dg) {
		g = l0
		i = l1
		h = e
		j = 284
		goto b
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bB != 0 {
		bj = aI + 8
		V = aI
		aG = bB
		goto aa
	}
	goto z
as:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = Fn12026(m, Z, dh)
	a = m.M
	if !(0 <= by) {
		g = l0
		i = l1
		h = e
		j = 285
		goto b
	}
	if by == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dk = m.Env.PyDict_DelItem(m, di, dj)
	a = m.M
	if !(0 <= dk) {
		g = l0
		i = l1
		h = e
		j = 287
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bz <= ab {
		goto D
	}
	if ab <= bz>>1 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ab + 1
	dl = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(dl+ab<<2))) = aa
	goto q
D:
	dm = m.Env.PyList_Append(m, C, aa)
	a = m.M
	if dm != -1 {
		goto q
	}
	g = l0
	i = l1
	h = e
	j = 288
	goto b
af:
	aM = m.G1
	dF = m.G0
	E = dF - 16
	m.G0 = E
	bI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[173])))
	if bI != 0 {
		bK = bI
		goto au
	}
	bJ = 0
	dG = Fn12077(m, aM+1027952)
	a = m.M
	if dG < bJ {
		bL = bJ
		goto av
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[173])))
	bK = dH
au:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	dI = Fn11812(m, bK, E+12, -2147483647)
	a = m.M
	bL = dI
av:
	m.G0 = E + 16
	k = bL
	goto e
ak:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[175])))
	dA = m.T0[z].(func(*base.Module, int32, int32) int32)(m, r, dz)
	a = m.M
	k = dA
	goto e
al:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[175])))
	dx = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, r, dw, 0)
	a = m.M
	k = dx
	goto e
aj:
	aK = 0
	du = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, aK, aK, aK)
	a = m.M
	k = du
	goto e
ah:
	bD = 0
	dt = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, r, bD, bD)
	a = m.M
	k = dt
	goto e
ag:
	ds = m.T0[z].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	k = ds
	goto e
ao:
	p = m.Env.PySequence_List(m, k)
	a = m.M
	if p == 0 {
		cJ = 291
		cK = k
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bO = 0
	dJ = m.Env.PyList_Sort(m, p)
	a = m.M
	if !(bO <= dJ) {
		ax = l0
		ay = l1
		az = e
		aA = p
		aB = 291
		aC = bO
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	if F == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	ad = 0
	l = p
	goto j
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bQ {
		bR = aO
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bR = dK
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bS {
		ad = aN
		l = ac
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bT
	if bT != 0 {
		ad = aN
		l = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ad = aN
	l = ac
	goto j
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cF {
		cG = a7
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cF + 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cG = eE
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cH {
		goto s
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cI
	if cI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bd = e
	be = cG
	goto u
a:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto F
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if f != 0 {
		ae = bX
		goto Q
	}
	goto y
k:
	f = int32(uint32(av^-1) >> 31)
	goto a
t:
	if L == 0 {
		f = A
		goto a
	}
	if H&2 != 0 {
		goto ay
	}
	cA = L
az:
	av = cA
	goto k
l:
	a8 = d
	a9 = 295
	ba = c
	bb = l
	goto x
aA:
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = eC - eD
	goto t
R:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		U = l0
		aD = e
		aE = cx
		goto g
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	U = l0
	aD = e
	aE = cz
	goto g
T:
	dR = m.Env.PyObject_GetAttr(m, ag, bY)
	a = m.M
	d = dR
	goto U
V:
	dV = m.Env.PyObject_GetAttr(m, aR, b1)
	a = m.M
	c = dV
	goto W
X:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G25
	if G != dW {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = m.G25
	if b3 != dX {
		goto aC
	}
	eG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(eG, eH) == 0 {
		goto c
	}
	f = 1
	goto a
d:
	if q < 0 {
		goto l
	}
	f = q
	goto a
f:
	o = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if o == 0 {
		goto l
	}
	ex = m.G26
	if o == ex {
		goto I
	}
	ey = m.G14
	if o == ey {
		goto I
	}
	ez = m.G5
	if o != ez {
		goto aD
	}
I:
	eA = m.G26
	au = base.B2i32(o == eA)
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		q = au
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		q = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = au
	goto d
c:
	f = 0
	goto a
aB:
	d0 = m.G27
	if G != d0 {
		goto aF
	}
	A = 1
	if d == c {
		f = A
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G27
	if b4 != d1 {
		goto aG
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != aS {
		goto aH
	}
	I = int32(uint32(H) >> 3)
aI:
	if I == 0 {
		f = A
		goto a
	}
	if I == 1 {
		goto aA
	}
	ca = I << 2
	cb = 8
	aU = d + ca + cb
	aV = I
	aW = c + ca + cb
aJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = d2 - d3
	if uint32(aV) < 2 {
		L = aX
		goto t
	}
	cc = -4
	if aX == 0 {
		aU = aU + cc
		aV = aV + -1
		aW = aW + cc
		goto aJ
	}
	L = aX
	goto t
aC:
	dY = m.G27
	if b3 != dY {
		goto f
	}
	dZ = Fn12075(m, d, c)
	a = m.M
	q = dZ
	goto d
aF:
	eb = m.G33
	if G != eb {
		goto aK
	}
	if d != c {
		goto aL
	}
	f = 1
	goto a
aG:
	d4 = m.G25
	if b4 != d4 {
		goto f
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aY) {
		goto aM
	}
	cd = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(B, base.F64_convert_i32_s(d5*(cd-aY&3))) == 0 {
		goto c
	}
	f = cd
	goto a
aH:
	b5 = 3
	aT = H & b5
	b6 = aS & b5
	if !(uint32(aT) <= uint32(b6)) {
		av = -1
		goto k
	}
	if !(uint32(b6) <= uint32(aT)) {
		av = 1
		goto k
	}
	b7 = 3
	b8 = int32(uint32(H) >> (uint(b7) % 32))
	b9 = (b8 - int32(uint32(aS)>>(uint(b7)%32))) * (1 - aT)
	if b9 != 0 {
		av = b9
		goto k
	}
	I = b8
	goto aI
aM:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto aN
	}
	if base.F64_le(B, float64(0)) == 0 {
		goto c
	}
	f = A
	goto a
aN:
	ce = aY & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aO
	}
	if 1 < uint32(ce) {
		goto c
	}
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		f = A
		goto a
	}
aP:
	n = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if n == 0 {
		goto l
	}
	d6 = m.G26
	if n == d6 {
		goto J
	}
	d7 = m.G14
	if n == d7 {
		goto J
	}
	d8 = m.G5
	if n != d8 {
		goto aQ
	}
J:
	d9 = m.G26
	ah = base.B2i32(n == d9)
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		q = ah
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		q = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = ah
	goto d
aO:
	if ce == 0 {
		f = A
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aP
aQ:
	ea = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ah = ea
	goto aR
aK:
	ef = m.G42
	if G != ef {
		goto aS
	}
	J = 1
	if d == c {
		f = J
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = m.G42
	if ci != eg {
		goto aT
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai < aZ {
		goto aU
	}
	aj = aZ
aV:
	if aj != 0 {
		goto aW
	}
	if ai == 0 {
		goto c
	}
	f = J
	goto a
aL:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = m.G33
	if ec != ed {
		goto f
	}
	ch = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ch != -1 {
		goto aX
	}
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto l
	}
aX:
	f = int32(uint32(ch^-1) >> 31)
	goto a
aS:
	eo = m.G38
	if G != eo {
		goto f
	}
	K = 1
	if d == c {
		f = K
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G38
	if cn != ep {
		goto aY
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao < a3 {
		goto aZ
	}
	ap = a3
a0:
	if ap != 0 {
		goto a1
	}
	if ao == 0 {
		goto c
	}
	f = K
	goto a
aT:
	ek = m.G38
	if ci != ek {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al < a1 {
		goto a2
	}
	am = a1
a3:
	if am != 0 {
		goto a4
	}
	if al == 0 {
		goto c
	}
	f = J
	goto a
aW:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a0 = eh - ei
	if aj < 2 {
		ak = a0
		goto K
	}
	if a0 != 0 {
		ak = a0
		goto K
	}
	cj = 16
	ej = m.Env.Memcmp(m, d+cj, c+cj, aj)
	a = m.M
	ak = ej
K:
	if ak != 0 {
		goto a5
	}
	ck = ai - aZ
a6:
	if ck <= -1 {
		goto c
	}
	f = J
	goto a
aU:
	aj = ai
	goto aV
a5:
	ck = ak
	goto a6
a4:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	a2 = el - em
	if am < 2 {
		an = a2
		goto L
	}
	if a2 != 0 {
		an = a2
		goto L
	}
	en = m.Env.Memcmp(m, d+16, cl, am)
	a = m.M
	an = en
L:
	if an != 0 {
		goto a7
	}
	cm = al - a1
a8:
	if cm <= -1 {
		goto c
	}
	f = J
	goto a
a2:
	am = al
	goto a3
a7:
	cm = an
	goto a8
aY:
	et = m.G42
	if cn != et {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < a5 {
		goto a9
	}
	as = a5
ba:
	if as != 0 {
		goto bb
	}
	if ar == 0 {
		goto c
	}
	f = K
	goto a
a1:
	co = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	a4 = eq - er
	if ap < 2 {
		aq = a4
		goto M
	}
	if a4 != 0 {
		aq = a4
		goto M
	}
	es = m.Env.Memcmp(m, co, cp, ap)
	a = m.M
	aq = es
M:
	if aq != 0 {
		goto bc
	}
	cq = ao - a3
bd:
	if cq <= -1 {
		goto c
	}
	f = K
	goto a
aZ:
	ap = ao
	goto a0
bc:
	cq = aq
	goto bd
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a6 = eu - ev
	if as < 2 {
		at = a6
		goto N
	}
	if a6 != 0 {
		at = a6
		goto N
	}
	ew = m.Env.Memcmp(m, cr, c+16, as)
	a = m.M
	at = ew
N:
	if at != 0 {
		goto be
	}
	cs = ar - a5
bf:
	if -1 < cs {
		f = K
		goto a
	}
	goto c
a9:
	as = ar
	goto ba
be:
	cs = at
	goto bf
aD:
	eB = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	au = eB
	goto aE
ay:
	cA = 0 - L
	goto az
}
func Fn12342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b0, b, g, v, b1, E, R, S, ap, b2, b3, aq, b4, ar, b5 int32
	var as, T, at, b6, au, b7, av, U, aw, b8, ax, b9, ay, V, az, ca int32
	var aA, cb, aB, W, aC, cc, aD, cd, aE, X, aF, ce, aG, cf, aH, Y int32
	var aI, cg, aJ, ch, aK, Z, aL, ci, aM, cj, aN, aa, aO, ck, aP, cl int32
	var aQ, ab, cm, F, cn, co, cp, ac, aR, cq, aS, cr, cs, ct, w, cu int32
	var aT, cv, aU, cw, cx, cy, x, cz, aV, aW, cA, aX, cB, cC, aY, ad int32
	var cD, cE, cF, cG, aZ, cH, ae, af, G, o, h, p, q, r, H, s int32
	var I, J, a0, a1, cI, cJ, cK, cL, K, cM, cN, cO, L, ag, N, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, cP, cQ, cR, cS, ba, bb, cT, cU, cV int32
	var cW, bc, bd, cX, cY, cZ, c0, be, bf, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, bg, c9, da, bh, db, dc, dd, de, t, df, bi, dg, bj, dh, di int32
	var n, dj, bk, bl, dk, dl, ah, ai, bm, bn, bo, bp, y, bq, br, aj int32
	var bs, bt, bu, bv, bw, dm, ak, dn, z, bx, by, do, dp, dq, dr, ds int32
	var bz, al, dt, bA, du, bB, dv, d, c, u, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, am, dU, dV, dW, dX, dY, dZ, bC, d0, d1, l, bD, bE, bF int32
	var d2, d3, bG, bH, an, bI, bJ, bK, O, bL, bM, i, j, k, bN, bO int32
	var bP, bQ, bR, e, f, bS, A, B, bT, bU, ao, P, bV, bW, bX, bY int32
	var bZ, C int32
	var D, d4, d5, d6, d7, d8 int64
	_, _ = cp, cO
	Q = 0
	b0 = m.G0
	b = b0 - 160
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == Q {
		C = Q
		goto d
	}
	v = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	d4 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	if l3 == 0 {
		goto l
	}
	E = 0
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < E {
		L = E
		goto e
	}
	if R == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 20334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 107423
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, K+106803, b)
	a = m.M
	L = 0
e:
	ag = L
J:
	N = *(*int32)(unsafe.Add(a, uint32(b+112+ag)))
	if N == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	a4 = ag + 4
	if a4 == 40 {
		goto K
	}
	ag = a4
	goto J
d:
	m.G0 = b + 160
	return C
g:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	ao = 0
L:
	P = *(*int32)(unsafe.Add(a, uint32(b+112+ao)))
	if P == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bX = ao + 4
	if bX != 40 {
		ao = bX
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		C = B
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	C = B
	goto d
a:
	bS = m.G1
	Fn12287(m, bS+20254, e, bS+3254)
	a = m.M
	A = f
	B = 0
	goto g
o:
	if a9 != 0 {
		goto c
	}
	cP = m.G26
	if q == cP {
		goto p
	}
	cQ = m.G14
	if q == cQ {
		goto p
	}
	cR = m.G5
	if q != cR {
		goto M
	}
p:
	cS = m.G26
	bb = base.B2i32(q == cS)
N:
	if bb == 0 {
		goto c
	}
	cT = m.G26
	if r == cT {
		goto q
	}
	cU = m.G14
	if r == cU {
		goto q
	}
	cV = m.G5
	if r != cV {
		goto O
	}
q:
	cW = m.G26
	bd = base.B2i32(r == cW)
P:
	if bd == 0 {
		goto c
	}
	cX = m.G26
	if p == cX {
		goto r
	}
	cY = m.G14
	if p == cY {
		goto r
	}
	cZ = m.G5
	if p != cZ {
		goto Q
	}
r:
	c0 = m.G26
	bf = base.B2i32(p == c0)
R:
	c1 = m.G5
	if J != c1 {
		goto c
	}
	c2 = m.G5
	if I != c2 {
		goto c
	}
	c3 = m.G5
	if H != c3 {
		goto c
	}
	c4 = m.G5
	if h != c4 {
		goto c
	}
	if bf == 0 {
		goto c
	}
	c5 = m.G26
	if s == c5 {
		goto s
	}
	c6 = m.G14
	if s == c6 {
		goto s
	}
	c7 = m.G5
	if s != c7 {
		goto S
	}
s:
	c8 = m.G26
	bh = base.B2i32(s == c8)
T:
	if bh != 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if db != 0 {
		goto i
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[182])))
	de = m.G5
	t = Fn12284(m, dd)
	a = m.M
	if t != 0 {
		goto U
	}
	e = 234
	f = de
	goto a
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	a8 = m.G1
	Fn12287(m, a8+20254, 184, a8+3254)
	a = m.M
	C = Q
	goto d
V:
	a5 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= a5 {
		a9 = a5
		goto o
	}
	e = 230
	f = h
	goto a
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
W:
	cI = m.G26
	if o == cI {
		goto u
	}
	cJ = m.G14
	if o == cJ {
		goto u
	}
	cK = m.G5
	if o != cK {
		goto V
	}
u:
	cL = m.G26
	a9 = base.B2i32(o == cL)
	goto o
l:
	if l2 != 1 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	cq = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aS {
		goto Y
	}
	cr = m.G14
	*(*int32)(unsafe.Add(a, uint32(cr))) = aS + 1
Y:
	cs = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	ct = m.G26
	w = *(*int32)(unsafe.Add(a, uint32(ct)))
	if w < 1073741824 {
		goto Z
	}
	cu = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
aa:
	cv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cv
v:
	cx = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(cy)))
	if x < 1073741824 {
		goto ab
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
ac:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	ad = cA
ad:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	if 1073741823 < ad {
		goto w
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = ad + 1
w:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = m.G14
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aZ {
		goto ae
	}
	cH = m.G14
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ + 1
ae:
	ae = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	af = m.G26
	G = m.G5
	o = ae
	h = G
	p = af
	q = af
	r = af
	H = G
	s = ae
	I = G
	J = G
	goto j
m:
	b2 = m.G1
	b3 = Fn12327(m, l3, l1+l2<<2, b+64, g, b+112, l2, R, b2+20334, 1)
	a = m.M
	if b3 < 0 {
		L = E
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		T = aq
		goto af
	}
	b4 = m.G14
	ar = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ar {
		goto ag
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar + 1
ag:
	as = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	T = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		U = at
		goto ah
	}
	b6 = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < au {
		goto ai
	}
	b7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b7))) = au + 1
ai:
	av = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	U = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw != 0 {
		V = aw
		goto aj
	}
	b8 = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ax {
		goto ak
	}
	b9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b9))) = ax + 1
ak:
	ay = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	V = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az != 0 {
		W = az
		goto al
	}
	ca = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aA {
		goto am
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = aA + 1
am:
	aB = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	W = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC != 0 {
		X = aC
		goto an
	}
	cc = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aD {
		goto ao
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	X = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF != 0 {
		Y = aF
		goto ap
	}
	ce = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aG {
		goto aq
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	Y = aH
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aI != 0 {
		Z = aI
		goto ar
	}
	cg = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aJ {
		goto as
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aJ + 1
as:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	Z = aK
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aL != 0 {
		aa = aL
		goto at
	}
	ci = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aM {
		goto au
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aM + 1
au:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aa = aN
at:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aO != 0 {
		ab = aO
		goto av
	}
	ck = m.G14
	aP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aP {
		goto aw
	}
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(cl))) = aP + 1
aw:
	aQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	ab = aQ
av:
	if l2 != 0 {
		o = T
		h = X
		p = W
		q = U
		r = V
		H = Y
		s = ab
		I = Z
		J = aa
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cm != 0 {
		o = T
		h = X
		p = W
		q = U
		r = V
		H = Y
		s = ab
		I = Z
		J = aa
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 20334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107423
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, F+106803, b+32)
	a = m.M
	L = E
	goto e
H:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto m
ay:
	aU = m.G26
	*(*int32)(unsafe.Add(a, uint32(aU))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if 1073741821 < w {
		goto v
	}
	cw = m.G26
	*(*int32)(unsafe.Add(a, uint32(cw))) = w + 3
	goto v
Z:
	aT = m.G26
	*(*int32)(unsafe.Add(a, uint32(aT))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	if w != 1073741823 {
		goto ay
	}
	goto aa
az:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = x + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	if x < 1073741822 {
		goto aA
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	goto w
ab:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if x != 1073741823 {
		goto az
	}
	goto ac
aA:
	cC = m.G5
	aY = x + 3
	*(*int32)(unsafe.Add(a, uint32(cC))) = aY
	ad = aY
	goto ad
x:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = bP
	f = bQ
	goto a
b:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		e = i
		f = j
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		e = i
		f = j
		goto a
	}
	bP = i
	bQ = j
	bR = k
	goto x
y:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aB
	}
	e = 238
	f = d
	goto a
i:
	bw = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[183])))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[184])))
	dn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ak, dn)
	a = m.M
	if z == 0 {
		goto aC
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		al = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bx + 1
	al = z
z:
	dt = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bA {
		goto A
	}
	du = m.G5
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bB
	if bB != 0 {
		goto A
	}
	dv = m.G5
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
A:
	d = al
	goto y
c:
	da = m.G5
	if h != da {
		d = h
		goto y
	}
	goto i
M:
	ba = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto N
	}
	e = 230
	f = h
	goto a
O:
	bc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= bc {
		bd = bc
		goto P
	}
	e = 231
	f = h
	goto a
Q:
	be = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= be {
		bf = be
		goto R
	}
	e = 231
	f = h
	goto a
S:
	bg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	c9 = m.G5
	if 0 <= bg {
		bh = bg
		goto T
	}
	e = 233
	f = c9
	goto a
U:
	df = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[185])))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bj == 0 {
		goto aD
	}
	dh = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, t, bi)
	a = m.M
	n = dh
aE:
	dj = m.G5
	if n != 0 {
		goto aF
	}
	i = 234
	j = dj
	k = t
	goto b
aD:
	di = m.Env.PyObject_GetAttr(m, t, bi)
	a = m.M
	n = di
	goto aE
aF:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	dk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dl = m.G32
	if dk == dl {
		goto aG
	}
	y = n
	bq = -2147483647
	br = b + 68
	aj = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	bs = Fn12286(m, y, br, bq, 0)
	a = m.M
	Fn12275(m, aj)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	bv = m.G5
	if bs != 0 {
		A = bv
		B = bs
		goto g
	}
	e = 234
	f = bv
	goto a
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bm {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bm + 1
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	y = ah
	bq = 2
	br = b + 64
	aj = ai
	goto aH
aC:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto E
	}
	do = m.G20
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.G5
	dr = m.Env.PyErr_GivenExceptionMatches(m, by, dp)
	a = m.M
	if dr != 0 {
		goto aK
	}
	e = 236
	f = dq
	goto a
E:
	ds = m.G5
	bz = Fn12289(m, ak)
	a = m.M
	if bz != 0 {
		al = bz
		goto z
	}
	e = 236
	f = ds
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aB:
	u = 238
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[186])))
	dy = m.Env.PyDict_SetItem(m, c, dx, o)
	a = m.M
	if dy < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[187])))
	dB = m.Env.PyDict_SetItem(m, c, dA, q)
	a = m.M
	if dB < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[188])))
	dE = m.Env.PyDict_SetItem(m, c, dD, r)
	a = m.M
	if dE < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[189])))
	dH = m.Env.PyDict_SetItem(m, c, dG, p)
	a = m.M
	if dH < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[190])))
	dK = m.Env.PyDict_SetItem(m, c, dJ, H)
	a = m.M
	if dK < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[191])))
	dN = m.Env.PyDict_SetItem(m, c, dM, I)
	a = m.M
	if dN < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[192])))
	dQ = m.Env.PyDict_SetItem(m, c, dP, J)
	a = m.M
	if dQ < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[193])))
	dT = m.Env.PyDict_SetItem(m, c, dS, s)
	a = m.M
	if dT < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(am)+84))
	dV = m.G10
	if am == dV {
		goto F
	}
	if dU&536870912 != 0 {
		goto F
	}
	dW = m.G10
	dX = m.Env.PyType_IsSubtype(m, am, dW)
	a = m.M
	if dX == 0 {
		goto aL
	}
F:
	dY = Fn12328(m, c, g)
	a = m.M
	bC = dY
aM:
	if 0 <= bC {
		goto aN
	}
	O = 241
aO:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		e = O
		f = d
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		e = O
		f = d
		goto a
	}
	bP = O
	bQ = d
	bR = c
	goto x
aL:
	dZ = Fn12329(m, c, g)
	a = m.M
	bC = dZ
	goto aM
aN:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[194])))
	l = Fn12330(m, d, d1, c)
	a = m.M
	if l == 0 {
		O = 237
		goto aO
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bF + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bG = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto k
	}
	an = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		bJ = an
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI
aQ:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if bG != 0 {
		A = d
		B = bG
		goto g
	}
	e = 241
	f = d
	goto a
}
