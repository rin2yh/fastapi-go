//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p114"
	"unsafe"
)

func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a2, b, a3, E, F, R, G, a4, a5, k, x, a6, a7, a8, y int32
	var S, H, T, a9, I, ba, q, U, z, bb, bc, bd, V, W, X, be int32
	var bf, bg, Y, d, bh, Z, bi, aa, bj, bk, g, A, ab, bl, bm, J int32
	var K, ac, ad, ae, af, p, r, ag, ah, L, c, ai, aj, ak, al, am int32
	var bn, N, bo, s, an, ao, bp, bq, br, ap, h, bs, bt, O, P, aq int32
	var ar, as, at, i, au, e, av, bu, l, aw, f, ax, ay, az, aA, aB int32
	var aC, aD, bv, bw, bx, B, aE, aF, aG, aH, aI, aJ, by, bz, aK, aL int32
	var aM, aN, aO, t, C, aP, aQ, aR, aS, aT, n, o, aU, u, v, aV int32
	var aW, aX, aY, j, D, aZ, a0, a1, w int32
	var bA int64
	_, _ = a8, bd
	Q = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	a3 = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == Q {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 89969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107423
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, z+106803, b)
	a = m.M
b:
	a1 = m.G1
	Fn277(m, a1+89693, 434, a1+2009)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = j
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		w = j
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = j
	goto d
m:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if v == 0 {
		j = u
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		j = u
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = u
	goto c
a:
	aU = m.G1
	Fn277(m, aU+89693, n, aU+2009)
	a = m.M
	u = 0
	v = o
	goto m
e:
	n = 436
	o = 0
	goto a
o:
	j = 0
	goto c
f:
	aT = m.G1
	Fn277(m, aT+89693, 435, aT+2009)
	a = m.M
	goto o
g:
	bh = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aa == 0 {
		goto D
	}
	bj = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	g = bj
E:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto F
	}
	if 1073741823 < A {
		goto p
	}
	ab = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G32
	if bl == bm {
		goto G
	}
	p = 0
	r = g
	ag = b + 68
	ah = -2147483648
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = Fn261(m, r, ag, ah, L)
	a = m.M
	if p == L {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if c == 0 {
		goto f
	}
	am = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4])))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, N, bo)
	a = m.M
	if s == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		h = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	h = s
r:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = m.G32
	if bs == bt {
		goto J
	}
	i = h
	au = b + 68
	e = 0
	av = -2147483648
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bu = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
	if l == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
M:
	f = m.Env.PyObject_Vectorcall(m, i, au, av, l)
	a = m.M
	if e == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if f == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
N:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	B = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483645), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if B != 0 {
		goto O
	}
	n = 437
	o = f
	goto a
P:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Q
	}
	be = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, X, bf)
	a = m.M
	if bg == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	Y = Fn278(m, I)
	a = m.M
	if Y == 0 {
		goto f
	}
	d = Y
	goto g
R:
	if k == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	T = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	I = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a9, I, ba)
	a = m.M
	if q == 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		d = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	d = q
	goto g
k:
	if l2 != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	H = y
	goto j
l:
	G = 0
	a4 = m.G1
	a5 = Fn411(m, l3, l1+l2<<2, b+64, G, b+60, l2, E, a4+89969, G)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 < G {
		goto R
	}
	if l2 != 0 {
		H = k
		goto j
	}
	if k != 0 {
		H = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107423
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+106803, b+32)
	a = m.M
	goto b
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
D:
	bk = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	g = bk
	goto E
F:
	if 1073741823 < A {
		goto v
	}
	aR = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aS = m.G1
	Fn277(m, aS+89693, 435, aS+2009)
	a = m.M
	goto o
G:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
U:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
V:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto w
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	p = K
	r = J
	ag = b + 64
	ah = 1
	goto H
I:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto W
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ao, bq)
	a = m.M
	if br == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ap = Fn278(m, N)
	a = m.M
	if ap == 0 {
		goto e
	}
	h = ap
	goto r
J:
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
Y:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	i = O
	au = b + 64
	e = P
	av = 1
	goto K
L:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	t = 0
	C = 436
	if e == t {
		n = C
		o = t
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		n = C
		o = t
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		n = C
		o = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = C
	o = t
	goto a
O:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
Z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483647), aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if aK != 0 {
		u = aK
		v = f
		goto m
	}
	n = 438
	o = f
	goto a
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bk, f, bl, T, p, U, g, bm, G, V, bn, bo, v, r, W, bp int32
	var bq, br, H, X, bs, bt, Y, Z, aa, ab, y, ac, bu, ad, d, I int32
	var ae, b, q, bv, bw, af, bx, J, ag, K, ah, ai, L, N, aj, ak int32
	var by, bz, bA, al, am, an, ao, ap, z, A, aq, ar, as, B, at, au int32
	var av, bB, bC, s, O, aw, ax, ay, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var az, aA, bL, t, n, aB, aC, bM, bN, aD, bO, bP, bQ, aE, C, D int32
	var bR, bS, bT, c, bU, o, bV, bW, aF, bX, aG, bY, aH, aI, aJ, bZ int32
	var aK, aL, b0, b1, aM, b2, aN, aO, b3, aP, aQ, b4, aR, b5, aS, b6 int32
	var aT, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, w, aU, ch, P, E int32
	var Q, aV, e, ci, cj, ck, cl, aW, aX, aY, aZ, a0, F, cm, R, a1 int32
	var cn, co, a2, a3, a4, a5, h, i, j, k, l, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, u, S, cp, bg, x, bh int32
	var cq, cr, bi, bj int64
	var cs float64
	_, _, _ = br, bQ, cf
	bk = m.G0
	f = bk - 48
	m.G0 = f
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bl != 0 {
		bh = 0
		goto C
	}
	T = 636
	if l2 == 0 {
		u = T
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 0
	g = m.Env.PyList_New(m, U)
	a = m.M
	if g == U {
		u = T
		goto b
	}
	bm = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[8])))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		v = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	v = bo
D:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if r != 0 {
		goto E
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 98613
	bp = m.G43
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, W+10539, f)
	a = m.M
	H = 0
	h = 636
	i = H
	j = H
	k = v
	l = H
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if k == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if l == 0 {
		u = h
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		u = h
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		u = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = h
b:
	S = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == S {
		x = S
		goto d
	}
	bg = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, bg+37159, u, bg+2009)
	a = m.M
	x = S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	bh = x
C:
	m.G0 = f + 48
	return bh
E:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = m.G11
	if X == bs {
		goto F
	}
	bt = m.G13
	if X != bt {
		goto G
	}
F:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		Z = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	Z = 0
H:
	d = r
	I = Z
	ae = 0
I:
	b = v
	q = ae
l:
	if I != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G11
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != bw {
		goto K
	}
	if af <= q {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bx+q<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag < 1073741824 {
		ai = ag
		L = J
		goto q
	}
	N = J
r:
	ap = N
	z = q + 1
L:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ap
	if A == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
M:
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	if B == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G27
	bC = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[9])))
	if av != bB {
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O&1 == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		n = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	n = s
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bN != 0 {
		goto P
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD + 58299
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aD+67870, f+16)
	a = m.M
	aE = 0
	h = 637
	i = aE
	j = d
	k = n
	l = aE
	goto a
u:
	h = a3
	i = a4
	j = a5
	k = a2
	l = 0
	goto a
G:
	aa = 636
	ab = 0
	y = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if y == 0 {
		ac = 0
		h = aa
		i = ab
		j = ac
		k = v
		l = ac
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if ad == 0 {
		a2 = v
		a3 = aa
		a4 = ab
		a5 = y
		goto u
	}
	d = y
	I = ad
	ae = -1
	goto I
v:
	a2 = b
	a3 = 636
	a4 = 0
	a5 = d
	goto u
w:
	h = 636
	i = 0
	j = d
	k = n
	l = C
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		x = g
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	x = g
	goto d
J:
	aj = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aj != 0 {
		ap = aj
		z = q
		goto L
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto e
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn276(m, ak, bz)
	a = m.M
	if bA == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
	N = L
	goto r
K:
	if af <= q {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		N = K
		goto r
	}
	ai = ah
	L = K
	goto q
c:
	if t == 0 {
		goto v
	}
	n = t
	goto s
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax != 0 {
		goto R
	}
	aA = az
S:
	bL = m.Env.PyLong_FromLong(m, aA+1)
	a = m.M
	t = bL
	goto c
N:
	bI = m.G25
	if av != bI {
		goto T
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bJ = m.Env.PyFloat_FromDouble(m, base.F64_add(cs, float64(1)))
	a = m.M
	t = bJ
	goto c
O:
	ax = O & 2
	ay = int32(uint32(O) >> 3)
	if ay == 1 {
		goto Q
	}
	if ay != 2 {
		goto U
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bi = cq<<30 | cr
	if ax != 0 {
		goto V
	}
	bj = bi
W:
	bD = m.Env.PyLong_FromLongLong(m, bj+1)
	a = m.M
	t = bD
	goto c
U:
	bE = m.G27
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	t = bH
	goto c
V:
	bj = 0 - bi
	goto W
T:
	bK = m.Env.PyNumber_Add(m, b, s)
	a = m.M
	t = bK
	goto c
R:
	aA = 0 - az
	goto S
P:
	C = 0
	D = 637
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[9])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = m.Env.PyNumber_Lshift(m, bS, bT)
	a = m.M
	if c == 0 {
		h = D
		i = 0
		j = d
		k = n
		l = C
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	o = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bW = m.G27
	if bV != bW {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G27
	if aF != bX {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(aG) {
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = bY * (1 - aG&3)
	if aH != 0 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
aa:
	aU = o
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aU
	Q = ch
ac:
	if 1073741823 < Q {
		e = E
		goto f
	}
	aV = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		e = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = E
f:
	ci = m.G26
	if e == ci {
		goto y
	}
	cj = m.G14
	if e == cj {
		goto y
	}
	ck = m.G5
	if e != ck {
		goto ad
	}
y:
	cl = m.G26
	aY = base.B2i32(e == cl)
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aY == 0 {
		b = n
		q = z
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cm <= R {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R + 1
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cn+R<<2))) = F
	b = n
	q = z
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	E = c
	Q = P
	goto ac
g:
	if w == 0 {
		h = D
		i = c
		j = d
		k = n
		l = C
		goto a
	}
	aU = w
	goto ab
X:
	cg = m.Env.PyNumber_And(m, o, c)
	a = m.M
	w = cg
	goto g
o:
	aP = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	if aP == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	if aQ == 0 {
		goto h
	}
	b4 = m.G39
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	if b4 != aR {
		w = aR
		goto g
	}
	b5 = m.G39
	aS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aS {
		goto h
	}
	b6 = m.G39
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT
	if aT != 0 {
		goto h
	}
	b7 = m.G39
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 38
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = b9
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 44
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+107203, f+32)
	a = m.M
	h = D
	i = c
	j = d
	k = n
	l = C
	goto a
B:
	b2 = m.G27
	aN = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if aO == 0 {
		goto o
	}
	b3 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	w = b3
	goto g
Y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b1&1 == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto ah
	}
	e = c
	goto f
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aJ) {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = bZ * (1 - aJ&3)
	if aK != 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 1073741823 {
		goto aj
	}
	e = c
	goto f
ai:
	b0 = m.Env.PyLong_FromSsize_t(m, aK&aH)
	a = m.M
	w = b0
	goto g
aj:
	P = aL + 1
	goto A
ah:
	P = aM + 1
	goto A
ad:
	aW = 0
	aX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aW <= aX {
		aY = aX
		goto ae
	}
	h = D
	i = aW
	j = d
	k = n
	l = e
	goto a
af:
	co = m.Env.PyList_Append(m, g, F)
	a = m.M
	if co == 0 {
		b = n
		q = z
		goto l
	}
	goto w
	goto w
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, S, b, T, l, n, q, U, V, e, g, W, X, Y, h, r int32
	var c, Z, s, aa, t, u, ab, ac, d, v, w, x, y, ad, ae, f int32
	var z, o, A, B, C, af, ag, D, E, F, ah, G, ai, H, I, i int32
	var aj, ak, al, J, K, am, L, an, N, ao, O, j, P, Q, R, k int32
	var ap int64
	_, _ = Y, al
	p = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	T = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == p {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 81541
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107423
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, i+106803, b)
	a = m.M
a:
	R = m.G1
	Fn619(m, R+81349, 65, R+2155)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		k = j
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	O = m.G1
	Fn619(m, O+81349, 65, O+2155)
	a = m.M
	j = 0
	goto h
i:
	am = m.G42
	L = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < L {
		goto b
	}
	an = m.G42
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = N
	if N != 0 {
		goto b
	}
	ao = m.G42
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto b
o:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	Z = m.G42
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto p
	}
	aa = m.G42
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
p:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
q:
	u = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ac, b+56, int32(-2147483646), int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
r:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		B = o
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto e
	}
	B = A
s:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	D = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < F {
		goto k
	}
	ah = m.G42
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = G
	if G != 0 {
		goto k
	}
	ai = m.G42
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if E == 0 {
		goto b
	}
	j = E
	goto h
f:
	if l2 != 1 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto c
g:
	U = m.G1
	V = Fn705(m, l3, l1+l2<<2, b+56, b+52, l2, l, U+81541)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V < 0 {
		goto o
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 81541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107423
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+106803, b+32)
	a = m.M
	goto a
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, O, a3, s, P, D, Q, E, R, a4, a5, F, S, G, T int32
	var t, a6, a7, a8, a9, ba, U, H, I, V, bb, W, X, J, i, j int32
	var bc, bd, be, bf, Y, Z, k, c, bg, K, bh, o, aa, ab, bi, bj int32
	var bk, ac, e, bl, ad, bm, ae, bn, bo, f, u, af, bp, bq, L, N int32
	var ag, ah, ai, aj, p, l, ak, al, v, am, an, ao, ap, aq, ar, br int32
	var bs, bt, bu, as, at, au, av, aw, ax, bv, bw, g, ay, az, bx, aA int32
	var by, aB, bz, bA, aC, aD, aE, h, bB, aF, bC, aG, bD, bE, aH, aI int32
	var aJ, aK, aL, aM, aN, w, x, aO, aP, aQ, aR, d, aS, n, y, aT int32
	var aU, z, aV, aW, q, A, bF, bG, bH, B, aX, aY, C, aZ, a0, a1 int32
	var r int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+106803, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn1193(m, a1+83292, 520, a1+2429)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29060
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, A+106803, b+32)
	a = m.M
	goto d
D:
	q = i + 2
	goto b
E:
	q = i + 3
	goto b
g:
	Z = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[17])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if o == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		e = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	e = o
m:
	bl = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[19])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ae == 0 {
		goto G
	}
	bn = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	f = bn
H:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto I
	}
	if 1073741823 < u {
		goto n
	}
	af = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = m.G32
	if bp == bq {
		goto J
	}
	p = f
	l = 0
	ak = b + 68
	al = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	v = Fn1200(m, p, ak, al)
	a = m.M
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
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if v != 0 {
		goto L
	}
	d = 521
a:
	aS = m.G1
	Fn1193(m, aS+83292, d, aS+2429)
	a = m.M
	n = 0
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = n
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		r = n
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		r = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = n
	goto f
q:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto M
	}
	H = l2
	I = b + 56 + l2<<2
	V = U
N:
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if bb == 0 {
		q = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto N
	}
	J = W
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = J
	j = b + 56 + J<<2
O:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if bc == 0 {
		q = i
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bd != 0 {
		goto P
	}
	q = i + 1
	goto b
A:
	a9 = m.G1
	ba = Fn1234(m, l3, P, b+64, b+56, l2, s, a9+87280)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto q
k:
	if l2 != 2 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a4 = m.G1
	a5 = Fn1234(m, l3, P, b+64, b+56, l2, s, a4+87280)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
P:
	be = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bf == 0 {
		goto E
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto O
	}
	goto g
F:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ab, bj)
	a = m.M
	if bk != 0 {
		goto U
	}
	d = 521
	goto a
r:
	ac = Fn1199(m, K)
	a = m.M
	if ac != 0 {
		e = ac
		goto m
	}
	d = 521
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
G:
	bo = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	f = bo
	goto H
s:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	goto a
t:
	if av == 0 {
		goto V
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
W:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g != 0 {
		goto X
	}
	d = 523
	goto a
I:
	if u <= 1073741823 {
		goto Y
	}
	d = 521
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	p = L
	l = N
	ak = b + 64
	al = 3
	goto K
L:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	br = m.G26
	if k == br {
		goto x
	}
	bs = m.G14
	if k == bs {
		goto x
	}
	bt = m.G5
	if k != bt {
		goto ab
	}
x:
	bu = m.G26
	av = base.B2i32(k == bu)
	goto t
ab:
	as = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= as {
		av = as
		goto t
	}
	d = 522
	goto a
Y:
	at = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 521
	if at != 0 {
		d = au
		goto a
	}
	aQ = au
	aR = e
	goto s
y:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		d = w
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		d = w
		goto a
	}
	aQ = w
	aR = x
	goto s
c:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		n = aL
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	n = aN
	goto p
z:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto c
V:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h != 0 {
		goto ac
	}
	d = 525
	goto a
X:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aB == 0 {
		goto ad
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, g)
	a = m.M
	aC = bz
ae:
	if 0 <= aC {
		goto af
	}
	w = 523
	x = g
	goto y
ad:
	bA = m.Env.PyObject_SetAttr(m, c, aA, g)
	a = m.M
	aC = bA
	goto ae
af:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE == 0 {
		aK = g
		goto z
	}
	goto c
ac:
	bB = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[21])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aG == 0 {
		goto ag
	}
	bD = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, h)
	a = m.M
	aH = bD
ah:
	if 0 <= aH {
		goto ai
	}
	w = 525
	x = h
	goto y
ag:
	bE = m.Env.PyObject_SetAttr(m, c, aF, h)
	a = m.M
	aH = bE
	goto ah
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto c
	}
	aK = h
	goto z
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, ae, bh, z, af, R, ag, S, ah, bi, bj, T, ai, U, aj int32
	var A, bk, bl, bm, bn, bo, ak, V, W, al, bp, am, an, X, k, l int32
	var bq, br, bs, bt, ao, bu, ap, i, Y, bv, aq, bw, bx, e, ar, by int32
	var bz, as, at, au, av, aw, B, bA, ax, bB, Z, C, D, E, ay, F int32
	var c, q, g, h, bC, bD, az, bE, aa, aA, ab, aB, ac, aC, ad, aD int32
	var aE, bF, bG, bH, aF, aG, aH, d, r, aI, aJ, bI, aK, bJ, aL, bK int32
	var bL, j, aM, aN, aO, bM, aP, bN, aQ, bO, bP, f, bQ, bR, aR, G int32
	var aS, bS, bT, bU, bV, aT, H, aU, aV, aW, aX, aY, aZ, I, s, J int32
	var K, a0, a1, n, o, p, a2, a3, t, u, a4, v, w, a5, a6, L int32
	var a7, a8, N, a9, ba, x, O, bW, bX, bY, P, bb, bc, Q, bd, be int32
	var bf, y int32
	var bZ int64
	_, _ = bm, bY
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bZ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto r
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto s
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 96382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29060
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, A+106803, b)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bf = m.G1
	Fn1193(m, bf+96353, 539, bf+2429)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 96382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29060
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, O+106803, b+32)
	a = m.M
	goto b
F:
	x = k + 2
	goto a
G:
	x = k + 3
	goto a
e:
	bu = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[21])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aq == 0 {
		goto H
	}
	bw = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, Y, ap)
	a = m.M
	e = bw
I:
	if e != 0 {
		goto J
	}
	t = 0
	u = 541
f:
	a4 = m.G1
	Fn1193(m, a4+96353, u, a4+2429)
	a = m.M
	v = t
	w = 0
K:
	if v == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		y = w
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		y = w
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = w
	goto d
t:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto L
	}
	V = l2
	W = b + 72 + l2<<2
	al = ak
M:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if bp == 0 {
		x = V
		goto a
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto M
	}
	X = am
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = X
	l = b + 72 + X<<2
N:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if bq == 0 {
		x = k
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if br != 0 {
		goto O
	}
	x = k + 1
	goto a
C:
	bn = m.G1
	bo = Fn1234(m, l3, af, b+56, b+72, l2, z, bn+96382)
	a = m.M
	if bo < 0 {
		goto b
	}
	goto t
r:
	if l2 != 2 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	bi = m.G1
	bj = Fn1234(m, l3, af, b+56, b+72, l2, z, bi+96382)
	a = m.M
	if bj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
D:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto s
O:
	bs = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bs == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bt == 0 {
		goto G
	}
	ao = k + 4
	if ao != 2 {
		k = ao
		l = l + 16
		goto N
	}
	goto e
H:
	bx = m.Env.PyObject_GetAttr(m, Y, ap)
	a = m.M
	e = bx
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G11
	if ar == by {
		goto T
	}
	bz = m.G13
	if ar != bz {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	F = 0
	c = e
	q = 0
m:
	g = 0
	h = F
g:
	if q != 0 {
		goto W
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto X
	}
	if az <= h {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		ac = aa
		aC = aA
		goto u
	}
	ad = aa
v:
	d = ad
	r = h + 1
Y:
	if g == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bI = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[21])))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aL == 0 {
		goto Z
	}
	bK = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = bK
aa:
	if j != 0 {
		goto ab
	}
	n = d
	o = 542
	p = c
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		t = n
		u = o
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		t = n
		u = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = n
	u = o
	goto f
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if K == 0 {
		t = I
		u = J
		goto f
	}
	n = I
	o = J
	p = K
	goto o
x:
	if 1073741823 < Z {
		F = C
		c = D
		q = E
		goto m
	}
	ay = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		F = C
		c = D
		q = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = C
	c = D
	q = E
	goto m
U:
	av = 0
	aw = 541
	B = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if B != 0 {
		goto ac
	}
	I = av
	s = e
	J = aw
	K = 0
	goto p
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	Z = at
	C = au
	D = e
	E = au
	goto x
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ax == 0 {
		I = av
		s = e
		J = aw
		K = B
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bB
	C = -1
	D = B
	E = ax
	goto x
y:
	I = d
	s = aY
	J = aZ
	K = c
	goto p
ad:
	aY = f
	aZ = 543
	goto y
h:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aH + 1
ae:
	v = g
	w = i
	goto K
W:
	aD = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aD != 0 {
		d = aD
		r = h
		goto Y
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto h
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn1272(m, aE, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	n = g
	o = 541
	p = c
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto v
X:
	if az <= h {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto v
	}
	ac = ab
	aC = aB
	goto u
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
Z:
	bL = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = bL
	goto aa
ab:
	aM = m.Env.PySequence_Contains(m, j, d)
	a = m.M
	if !(0 <= aM) {
		aY = j
		aZ = 542
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aM != 0 {
		g = d
		h = r
		goto g
	}
	bM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[21])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aQ == 0 {
		goto ag
	}
	bO = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	f = bO
ah:
	if f != 0 {
		goto ai
	}
	n = d
	o = 543
	p = c
	goto o
ag:
	bP = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	f = bP
	goto ah
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G11
	if bQ != bR {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR <= G {
		goto B
	}
	if G <= aR>>1 {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G + 1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bS+G<<2))) = d
i:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		g = d
		h = r
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		g = d
		h = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = d
	h = r
	goto g
q:
	goto ad
aj:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aT = 0
	H = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), aT)
	a = m.M
	if H == aT {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto i
B:
	bT = m.Env.PyList_Append(m, f, d)
	a = m.M
	if 0 <= bT {
		goto i
	}
	goto q
	goto q
}
func Fn1310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, b, ae, bg, z, af, Q, ag, R, ah, bh, bi, S, ai, T, aj int32
	var A, bj, bk, bl, bm, bn, ak, U, V, al, bo, am, an, W, o, p int32
	var bp, bq, br, bs, ao, bt, ap, i, X, bu, aq, bv, bw, d, ar, bx int32
	var by, as, at, au, av, aw, B, bz, ax, bA, Y, C, D, E, ay, F int32
	var c, q, g, h, bB, bC, az, bD, Z, aA, aa, aB, ab, aC, ac, aD int32
	var aE, bE, bF, bG, aF, aG, aH, e, r, aI, aJ, bH, aK, bI, aL, bJ int32
	var bK, j, aM, aN, aO, bL, aP, bM, aQ, bN, bO, f, aR, aS, bP, bQ int32
	var G, aT, ad, aU, aV, aW, aX, aY, H, s, I, J, aZ, a0, k, l int32
	var n, a1, a2, t, u, a3, v, w, a4, a5, K, a6, a7, L, a8, a9 int32
	var x, N, bR, bS, bT, O, ba, bb, P, bc, bd, be, y int32
	var bU int64
	_, _ = bl, bT
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	bU = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 96563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29060
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, A+106803, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	be = m.G1
	Fn1193(m, be+96534, 554, be+2429)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 96563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 29060
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, N+106803, b+32)
	a = m.M
	goto b
C:
	x = o + 2
	goto a
D:
	x = o + 3
	goto a
e:
	bt = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[21])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aq == 0 {
		goto E
	}
	bv = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, X, ap)
	a = m.M
	d = bv
F:
	if d != 0 {
		goto G
	}
	t = 0
	u = 556
f:
	a3 = m.G1
	Fn1193(m, a3+96534, u, a3+2429)
	a = m.M
	v = t
	w = 0
H:
	if v == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		y = w
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		y = w
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = w
	goto d
s:
	ak = (2 - l2) & 3
	if ak == 0 {
		W = l2
		goto I
	}
	U = l2
	V = b + 72 + l2<<2
	al = ak
J:
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if bo == 0 {
		x = U
		goto a
	}
	am = U + 1
	an = al + -1
	if an != 0 {
		U = am
		V = V + 4
		al = an
		goto J
	}
	W = am
I:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = W
	p = b + 72 + W<<2
K:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp == 0 {
		x = o
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bq != 0 {
		goto L
	}
	x = o + 1
	goto a
z:
	bm = m.G1
	bn = Fn1234(m, l3, af, b+56, b+72, l2, z, bm+96563)
	a = m.M
	if bn < 0 {
		goto b
	}
	goto s
q:
	if l2 != 2 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	bh = m.G1
	bi = Fn1234(m, l3, af, b+56, b+72, l2, z, bh+96563)
	a = m.M
	if bi < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto r
L:
	br = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if br == 0 {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bs == 0 {
		goto D
	}
	ao = o + 4
	if ao != 2 {
		o = ao
		p = p + 16
		goto K
	}
	goto e
E:
	bw = m.Env.PyObject_GetAttr(m, X, ap)
	a = m.M
	d = bw
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G11
	if ar == bx {
		goto Q
	}
	by = m.G13
	if ar != by {
		goto R
	}
Q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto S
	}
	F = 0
	c = d
	q = 0
m:
	g = 0
	h = F
g:
	if q != 0 {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB != bC {
		goto U
	}
	if az <= h {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bD+h<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aA < 1073741824 {
		ab = Z
		aC = aA
		goto t
	}
	ac = Z
u:
	e = ac
	r = h + 1
V:
	if g == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bH = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[21])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aL == 0 {
		goto W
	}
	bJ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = bJ
X:
	if j != 0 {
		goto Y
	}
	k = e
	l = c
	n = 557
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		t = k
		u = n
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		t = k
		u = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = k
	u = n
	goto f
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if I == 0 {
		t = H
		u = J
		goto f
	}
	k = H
	l = I
	n = J
	goto i
w:
	if 1073741823 < Y {
		F = C
		c = D
		q = E
		goto m
	}
	ay = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		F = C
		c = D
		q = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = C
	c = D
	q = E
	goto m
R:
	av = 0
	aw = 556
	B = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if B != 0 {
		goto Z
	}
	H = av
	s = d
	I = 0
	J = aw
	goto o
S:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = 0
	Y = at
	C = au
	D = d
	E = au
	goto w
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	if ax == 0 {
		H = av
		s = d
		I = B
		J = aw
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bA
	C = -1
	D = B
	E = ax
	goto w
h:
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
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aH + 1
aa:
	v = g
	w = i
	goto H
T:
	aD = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aD != 0 {
		e = aD
		r = h
		goto V
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto h
	}
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = Fn1272(m, aE, bF)
	a = m.M
	if bG != 0 {
		goto ab
	}
	k = g
	l = c
	n = 556
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
	ac = ab
	goto u
U:
	if az <= h {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		ac = aa
		goto u
	}
	ab = aa
	aC = aB
	goto t
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
W:
	bK = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = bK
	goto X
Y:
	aM = m.Env.PySequence_Contains(m, j, e)
	a = m.M
	if !(0 <= aM) {
		H = e
		s = j
		I = c
		J = 557
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if aM != 1 {
		g = e
		h = r
		goto g
	}
	bL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[21])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aQ == 0 {
		goto ac
	}
	bN = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	f = bN
ad:
	aR = 558
	if f != 0 {
		goto ae
	}
	k = e
	l = c
	n = aR
	goto i
ac:
	bO = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	f = bO
	goto ad
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	G = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto p
	}
	ad = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		aV = ad
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU
ag:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if G == 0 {
		k = e
		l = c
		n = aR
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		g = e
		h = r
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		g = e
		h = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	g = e
	h = r
	goto g
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a8, b, a9, D, E, L, ba, bb, g, x, bc, bd, be, y, N int32
	var c, O, bf, F, bg, p, P, z, bh, bi, bj, Q, R, S, bk, bl int32
	var bm, T, U, e, bn, bo, A, h, V, W, X, Y, Z, bp, aa, G int32
	var ab, bq, ac, i, q, r, ad, ae, af, j, ag, ah, ai, aj, ak, al int32
	var br, am, bs, an, bt, bu, ao, ap, aq, ar, bv, H, bw, s, as, at int32
	var bx, by, bz, au, av, aw, B, ax, ay, az, f, bA, bB, I, J, aA int32
	var aB, aC, aD, t, aE, n, aF, aG, k, aH, aI, aJ, aK, bC, aL, bD int32
	var aM, bE, bF, aN, aO, aP, l, bG, aQ, bH, aR, bI, bJ, aS, aT, aU int32
	var bK, aV, bL, aW, bM, bN, bO, bP, aX, aY, aZ, a0, u, v, a1, a2 int32
	var a3, a4, d, a5, o, C, a6, a7, w int32
	var bQ int64
	_, _ = be, bj
	K = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	a9 = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	if l3 == K {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107423
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, z+106803, b)
	a = m.M
b:
	U = m.G1
	Fn1914(m, U+86619, 54, U+2217)
	a = m.M
	w = 0
c:
	m.G0 = b + 64
	return w
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		w = o
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		w = o
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		w = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = o
	goto c
a:
	a5 = m.G1
	Fn1914(m, a5+86619, d, a5+2217)
	a = m.M
	o = 0
	goto d
e:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn != bo {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
C:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
D:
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	Z = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[30])))
	if aa == 0 {
		goto E
	}
	i = aa
	q = A
	r = h
	ad = b + 56
	ae = 1
F:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
G:
	j = m.Env.PyObject_Vectorcall(m, q, ad, ae, i)
	a = m.M
	if r == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j != 0 {
		goto H
	}
	d = 57
	goto a
I:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	bk = m.G20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, S, bl)
	a = m.M
	if bm != 0 {
		goto J
	}
	d = 57
	goto a
K:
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
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27])))
	F = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bf, F, bg)
	a = m.M
	if p == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		e = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	e = p
	goto e
k:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	c = y
	goto g
l:
	ba = m.G1
	bb = Fn2001(m, l3, l1+l2<<2, b+56, b+52, l2, D, ba+87280)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < 0 {
		goto K
	}
	if l2 != 0 {
		c = g
		goto g
	}
	if g != 0 {
		c = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107423
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+106803, b+32)
	a = m.M
	goto b
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto l
p:
	T = Fn1917(m, F)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	d = 57
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
q:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = a3
	goto a
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		d = u
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		d = u
		goto a
	}
	a3 = u
	a4 = v
	goto q
i:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G32
	if bA == bB {
		goto N
	}
	t = f
	aE = b + 60
	n = 0
	aF = -2147483648
O:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	k = Fn1906(m, t, aE, aF)
	a = m.M
	if n == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if k != 0 {
		goto P
	}
	d = 59
	goto a
s:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax <= 1073741823 {
		goto Q
	}
	d = 57
	goto a
E:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	B = A
	goto s
B:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	ab = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
	if ac == G {
		B = e
		goto s
	}
	i = ac
	q = e
	r = G
	ad = b + 60
	ae = -2147483648
	goto F
H:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[31])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if an == 0 {
		goto R
	}
	bt = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, j)
	a = m.M
	ao = bt
S:
	if 0 <= ao {
		goto T
	}
	u = 57
	v = j
	goto h
R:
	bu = m.Env.PyObject_SetAttr(m, c, am, j)
	a = m.M
	ao = bu
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ar = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bv, H, bw)
	a = m.M
	if s == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		f = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	f = s
	goto i
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto v
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, at, by)
	a = m.M
	if bz != 0 {
		goto V
	}
	d = 59
	goto a
v:
	au = Fn1917(m, H)
	a = m.M
	if au != 0 {
		f = au
		goto i
	}
	d = 59
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ay
	az = 57
	if ay != 0 {
		d = az
		goto a
	}
	a3 = az
	a4 = B
	goto q
N:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
W:
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	t = I
	aE = b + 56
	n = J
	aF = 1
	goto O
P:
	bC = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if aM == 0 {
		goto Y
	}
	bE = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, k)
	a = m.M
	aN = bE
Z:
	if 0 <= aN {
		goto aa
	}
	u = 59
	v = k
	goto h
Y:
	bF = m.Env.PyObject_SetAttr(m, c, aL, k)
	a = m.M
	aN = bF
	goto Z
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		d = 61
		goto a
	}
	bG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[34])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bH)+76))
	if aR == 0 {
		goto ab
	}
	bI = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, l)
	a = m.M
	aS = bI
ac:
	if 0 <= aS {
		goto ad
	}
	u = 61
	v = l
	goto h
ab:
	bJ = m.Env.PyObject_SetAttr(m, c, aQ, l)
	a = m.M
	aS = bJ
	goto ac
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bK = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[35])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if aW == 0 {
		goto ae
	}
	bM = m.G14
	bN = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, bM)
	a = m.M
	aX = bN
af:
	if 0 <= aX {
		goto ag
	}
	d = 63
	goto a
ae:
	bO = m.G14
	bP = m.Env.PyObject_SetAttr(m, c, aV, bO)
	a = m.M
	aX = bP
	goto af
ag:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		o = aY
		goto d
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	o = a0
	goto d
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aZ, b, d, a0, E, F, K, a1, a2, i, w, a3, a4, a5, x int32
	var L, y, N, a6, a7, O, z, a8, a9, ba, P, Q, bb, f, R, S int32
	var bc, G, bd, q, T, U, be, bf, bg, V, g, bh, bi, H, I, W int32
	var X, Y, Z, r, p, aa, ab, ac, s, ad, ae, af, ag, ah, bj, bk int32
	var A, ai, aj, ak, al, am, an, j, bl, bm, bn, ao, ap, aq, B, J int32
	var bo, bp, bq, ar, as, br, bs, h, at, au, bt, av, bu, aw, bv, bw int32
	var c, ax, ay, e, bx, az, by, aA, bz, bA, aB, bB, bC, bD, bE, aC int32
	var C, aD, aE, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO, l, n int32
	var aP, aQ, o, aR, t, D, aS, aT, aU, aV, aW, aX, aY, u int32
	var bF int64
	_, _ = a5, ba
	v = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == v {
		u = v
		goto d
	}
	a0 = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107423
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, z+106803, b)
	a = m.M
b:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aY = m.G1
	Fn2925(m, aY+83222, 99, aY+873)
	a = m.M
	u = v
d:
	m.G0 = b + 80
	return u
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		u = t
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		u = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = t
	goto d
a:
	aR = m.G1
	Fn2925(m, aR+83222, o, aR+873)
	a = m.M
	t = N
	goto g
E:
	if O != 0 {
		goto e
	}
	bb = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[40])))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
F:
	S = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[41])))
	G = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[42])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bc, G, bd)
	a = m.M
	if q == 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		g = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	g = q
n:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G32
	if bh == bi {
		goto H
	}
	r = g
	p = 0
	aa = b + 68
	ab = -2147483648
I:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	s = Fn2918(m, r, aa, ab)
	a = m.M
	if p == ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s != 0 {
		goto J
	}
	l = 103
	n = f
f:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		o = l
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
K:
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	N = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[37])))
	O = m.Env.PyDict_Contains(m, d, a7)
	a = m.M
	if N <= O {
		goto E
	}
	o = 102
	goto a
k:
	if l2 != 1 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = x
	goto j
l:
	a1 = m.G1
	a2 = Fn3010(m, l3, l1+l2<<2, b+64, d, b+60, l2, E, a1+87280, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 < 0 {
		goto K
	}
	if l2 != 0 {
		y = i
		goto j
	}
	if i != 0 {
		y = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107423
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+106803, b+32)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
p:
	o = 104
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto N
	}
	bl = m.G1
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+53166)
	a = m.M
	goto p
G:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto q
	}
	be = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, U, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	l = 103
	n = f
	goto f
q:
	V = Fn2928(m, G)
	a = m.M
	if V != 0 {
		g = V
		goto n
	}
	l = 103
	n = f
	goto f
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	r = H
	p = I
	aa = b + 64
	ab = 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	ah = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	A = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483644), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if A == 0 {
		o = 103
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
N:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[38])))
	J = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[39])))
	if J != bo {
		goto S
	}
	ar = 24
T:
	as = *(*int32)(unsafe.Add(a, uint32(B+ar)))
	if as == 0 {
		goto u
	}
	br = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, ap, -2147483646, 0)
	a = m.M
	h = br
U:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if h == 0 {
		goto p
	}
	bt = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[44])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aw == 0 {
		goto V
	}
	bv = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	c = bv
W:
	if c == 0 {
		k = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e != 0 {
		goto X
	}
	l = 104
	n = c
	goto f
u:
	bs = m.Env.PyObject_VectorcallDict(m, B, ap, int32(-2147483646), int32(0))
	a = m.M
	h = bs
	goto U
S:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bp&8 == 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bq
	goto T
V:
	bw = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	c = bw
	goto W
c:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aO = 104
	if c == 0 {
		o = aO
		goto a
	}
	l = aO
	n = c
	goto f
X:
	bx = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[45])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if aA == 0 {
		goto Y
	}
	bz = m.G1
	bA = m.Env.Py_EnterRecursiveCall(m, bz+14034)
	a = m.M
	if bA != 0 {
		k = e
		goto c
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		C = aB
		goto y
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB != 0 {
		k = e
		goto c
	}
	bC = m.G1
	bD = m.G24
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+53319)
	a = m.M
	k = e
	goto c
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		t = aJ
		goto g
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	t = aL
	goto g
Y:
	aC = m.Env.PyObject_Call(m, c, az, e)
	a = m.M
	if aC == 0 {
		k = e
		goto c
	}
	C = aC
	goto y
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a6, b, aa, s, ab, F, ac, G, ad, H, ae, I, a7, a8, J int32
	var af, K, ag, L, ah, t, a9, ba, bb, N, bc, bd, ai, aj, O, P int32
	var be, Q, R, j, k, bf, bg, bh, bi, ak, c, al, bj, l, bk, bl int32
	var bm, am, an, ao, bn, S, bo, o, ap, aq, bp, bq, br, ar, d, bs int32
	var as, bt, at, bu, bv, e, u, au, bw, bx, T, U, av, aw, ax, ay int32
	var az, p, n, aA, h, aB, aC, aD, aE, V, by, bz, v, w, aF, aG int32
	var aH, aI, bA, bB, aJ, aK, aL, aM, aN, aO, aP, f, g, aQ, aR, W int32
	var bC, x, X, Y, aS, i, y, aT, aU, z, aV, aW, A, aX, aY, q int32
	var B, bD, bE, bF, C, aZ, a0, D, a1, a2, E, a3, a4, a5, r int32
	var bG, bH int64
	_, _ = bb, bF
	Z = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == Z {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 64306
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+106803, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	a5 = m.G1
	Fn2925(m, a5+64191, 157, a5+873)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 64306
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29060
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, B+106803, b+32)
	a = m.M
	goto c
E:
	q = k + 2
	goto b
F:
	q = k + 3
	goto b
G:
	q = l2 + P
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48])))
	bm = m.Env.PyObject_HasAttrWithError(m, c, bl)
	a = m.M
	switch bm + 1 {
	case 0:
		f = 166
		g = c
		goto a
	case 1:
		goto I
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	i = c
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		r = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		r = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = i
	goto e
q:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		R = l2
		goto K
	}
	O = b + 80 + l2<<2
	P = 0
L:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if be == 0 {
		goto G
	}
	Q = P + 1
	if aj^Q != 3 {
		O = O + 4
		P = Q
		goto L
	}
	R = l2 + Q
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + R<<2
	k = R
M:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		q = k
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bg != 0 {
		goto N
	}
	q = k + 1
	goto b
B:
	N = 0
	bc = m.G1
	bd = Fn3010(m, l3, ab, b+64, N, b+80, l2, s, bc+64306, N)
	a = m.M
	if bd < N {
		goto c
	}
	goto q
n:
	if l2 != 3 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = 0
	a7 = m.G1
	a8 = Fn3010(m, l3, ab, b+64, I, b+80, l2, s, a7+64306, I)
	a = m.M
	if a8 < I {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto p
N:
	bh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bi == 0 {
		goto F
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto M
	}
	goto f
r:
	if 1073741823 < X {
		i = x
		goto i
	}
	aS = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS
	if aS != 0 {
		i = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = x
	goto i
s:
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	x = aR
	X = bC
	Y = W
	goto r
a:
	aQ = m.G1
	Fn2925(m, aQ+64191, f, aQ+873)
	a = m.M
	aR = 0
	W = g
	goto s
I:
	ao = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[41])))
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[49])))
	bo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bn, S, bo)
	a = m.M
	if o == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	d = o
t:
	bs = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[50])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if at == 0 {
		goto V
	}
	bu = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	e = bu
W:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto X
	}
	if 1073741823 < u {
		goto u
	}
	au = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = m.G32
	if bw == bx {
		goto Y
	}
	az = b + 68
	p = e
	n = 0
	aA = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	h = Fn2918(m, p, az, aA)
	a = m.M
	if n == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	V = 169
	if h == 0 {
		f = V
		g = c
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[51])))
	v = m.Env.PyUnicode_Join(m, bz, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto aa
	}
	if 1073741823 < w {
		goto w
	}
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aJ = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aJ == 0 {
		goto ac
	}
	aR = aJ
	W = v
	goto s
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	x = c
	X = an
	Y = c
	goto r
m:
	f = 169
	g = c
	goto a
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ad
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ar = Fn2928(m, S)
	a = m.M
	if ar == 0 {
		goto m
	}
	d = ar
	goto t
V:
	bv = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	e = bv
	goto W
z:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto m
X:
	aN = 169
	if 1073741823 < u {
		f = aN
		g = c
		goto a
	}
	aO = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		f = aN
		g = c
		goto a
	}
	aP = d
	goto z
Y:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
af:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	az = b + 64
	p = T
	n = U
	aA = 2
	goto Z
aa:
	if 1073741823 < w {
		f = V
		g = c
		goto a
	}
	aM = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM == 0 {
		aP = h
		goto z
	}
	f = V
	g = c
	goto a
ac:
	f = 170
	g = v
	goto a
}
func Fn3356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, U, a7, y, V, G, W, H, X, a8, a9, I, Y, J, Z int32
	var z, ba, bb, bc, bd, be, aa, K, L, ab, bf, ac, ad, N, j, k int32
	var bg, bh, bi, bj, ae, bk, p, O, af, ag, bl, P, bm, q, ah, ai int32
	var bn, bo, bp, aj, c, ak, bq, Q, br, r, al, am, bs, bt, bu, an int32
	var d, bv, bw, R, S, ao, ap, aq, ar, s, as, l, at, e, au, av int32
	var aw, ax, bx, by, A, f, ay, az, aA, aB, bz, aC, T, bA, aD, g int32
	var aE, t, aF, u, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var v, n, o, aS, aT, aU, aV, h, aW, i, B, aX, aY, C, aZ, a0 int32
	var w, D, bB, bC, bD, E, a1, a2, F, a3, a4, a5, x int32
	var bE int64
	_, _ = bc, bD
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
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
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 11850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29060
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, z+106803, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a5 = m.G1
	Fn3230(m, a5+11830, 53, a5+1058)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 11850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+106803, b+32)
	a = m.M
	goto c
E:
	w = j + 2
	goto b
F:
	w = j + 3
	goto b
f:
	bk = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk != O {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		i = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	i = p
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		x = i
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		x = i
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		x = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = i
	goto e
p:
	aa = (2 - l2) & 3
	if aa == 0 {
		N = l2
		goto H
	}
	K = l2
	L = b + 56 + l2<<2
	ab = aa
I:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if bf == 0 {
		w = K
		goto b
	}
	ac = K + 1
	ad = ab + -1
	if ad != 0 {
		K = ac
		L = L + 4
		ab = ad
		goto I
	}
	N = ac
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 56 + N<<2
J:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if bg == 0 {
		w = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bh != 0 {
		goto K
	}
	w = j + 1
	goto b
B:
	bd = m.G1
	be = Fn3343(m, l3, V, b+64, b+56, l2, y, bd+11850)
	a = m.M
	if be < 0 {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	a8 = m.G1
	a9 = Fn3343(m, l3, V, b+64, b+56, l2, y, a8+11850)
	a = m.M
	if a9 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto o
K:
	bi = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bi == 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bj == 0 {
		goto F
	}
	ae = j + 4
	if ae != 2 {
		j = ae
		k = k + 16
		goto J
	}
	goto f
G:
	ag = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	P = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[55])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if q == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		c = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	c = q
q:
	ak = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[54])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[56])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if r == 0 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		d = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	d = r
r:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G32
	if bv == bw {
		goto R
	}
	s = d
	as = b + 68
	l = 0
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	e = Fn3260(m, s, as, at)
	a = m.M
	if l == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if e == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G32
	if bx != by {
		goto T
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
V:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bz = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[57])))
	if aC == 0 {
		goto W
	}
	g = aC
	aE = b + 64
	t = A
	aF = 2
	u = f
X:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
Y:
	aH = m.Env.PyObject_Vectorcall(m, t, aE, aF, g)
	a = m.M
	if u == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if aH != 0 {
		i = aH
		goto h
	}
	h = 56
a:
	aW = m.G1
	Fn3230(m, aW+11830, h, aW+1058)
	a = m.M
	i = 0
	goto h
P:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto x
	}
	bn = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	h = 56
	goto a
x:
	aj = Fn3233(m, P)
	a = m.M
	if aj != 0 {
		c = aj
		goto q
	}
	h = 56
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
m:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if o == 0 {
		h = n
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		h = n
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
	goto a
k:
	v = c
	n = 57
	o = 0
	goto m
Q:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto aa
	}
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	an = Fn3233(m, Q)
	a = m.M
	if an == 0 {
		goto k
	}
	d = an
	goto r
R:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ac:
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
	s = R
	as = b + 64
	l = S
	at = 2
	goto S
ad:
	v = c
	n = 56
	o = e
	goto m
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	v = A
	n = 56
	o = e
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bA = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[57])))
	if aD == T {
		goto ad
	}
	g = aD
	aE = b + 68
	t = c
	aF = -2147483647
	u = T
	goto X
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, Z, bm, x, aa, H, ab, I, ac, bn, bo, J, ad, K, ae int32
	var y, bp, bq, br, bs, bt, af, L, N, ag, bu, ah, ai, O, j, k int32
	var bv, bw, bx, by, aj, r, s, ak, bz, bA, al, am, z, bB, an, ao int32
	var c, P, e, d, bC, bD, ap, bE, Q, aq, R, ar, as, S, T, at int32
	var au, bF, bG, bH, av, aw, ax, ay, A, g, az, aA, aB, bI, U, bJ int32
	var t, aC, aD, bK, bL, bM, aE, f, bN, bO, V, W, aF, aG, aH, aI int32
	var l, h, aJ, aK, bP, i, aL, B, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, X, n, Y, o, u, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, p, q, ba, bb, C, bc, bd, D, be, bf, v int32
	var E, bQ, bR, bS, F, bg, bh, G, bi, bj, bk, w int32
	var bT int64
	_, _ = br, bS
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	bT = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto o
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 27909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29060
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+106803, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bk = m.G1
	Fn3552(m, bk+27890, 541, bk+3459)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 27909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29060
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+106803, b+32)
	a = m.M
	goto b
G:
	v = j + 2
	goto a
H:
	v = j + 3
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bz = m.G11
	if ak == bz {
		goto I
	}
	bA = m.G13
	if ak != bA {
		goto J
	}
I:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		am = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	am = 0
K:
	ao = 0
	c = s
	P = am
L:
	e = ao
	d = 0
h:
	if P != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto N
	}
	if ap <= e {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+e<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq < 1073741824 {
		as = aq
		S = Q
		goto q
	}
	T = Q
r:
	A = e + 1
	g = T
O:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[60])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61])))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, U, bJ)
	a = m.M
	if t == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		f = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	f = t
s:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = m.G32
	if bN == bO {
		goto Q
	}
	l = f
	h = 0
	aJ = -2147483647
	aK = b + 68
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bP = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[62])))
	if i == 0 {
		aT = l
		aU = h
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
T:
	B = m.Env.PyObject_Vectorcall(m, l, aK, aJ, i)
	a = m.M
	if h == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if B != 0 {
		goto U
	}
	aS = 0
	aT = aS
	aU = aS
S:
	X = 545
	n = aT
	Y = g
	o = aU
	u = c
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if o == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	a7 = X
	a8 = Y
V:
	a9 = m.G1
	Fn3552(m, a9+27890, a7, a9+3459)
	a = m.M
	p = a8
	q = 0
x:
	if p == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = q
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		w = q
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = q
	goto d
y:
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto W
	}
	L = l2
	N = b + 56 + l2<<2
	ag = af
X:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if bu == 0 {
		v = L
		goto a
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto X
	}
	O = ah
W:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = O
	k = b + 56 + O<<2
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if bv == 0 {
		v = j
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bw != 0 {
		goto Z
	}
	v = j + 1
	goto a
D:
	bs = m.G1
	bt = Fn3650(m, l3, aa, b+64, b+56, l2, x, bs+27909)
	a = m.M
	if bt < 0 {
		goto b
	}
	goto y
o:
	if l2 != 2 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto e
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bn = m.G1
	bo = Fn3650(m, l3, aa, b+64, b+56, l2, x, bn+27909)
	a = m.M
	if bo < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto p
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bx == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if by == 0 {
		goto H
	}
	aj = j + 4
	if aj != 2 {
		j = aj
		k = k + 16
		goto Y
	}
	goto e
z:
	a0 = 0
	X = aX
	n = a0
	Y = aY
	o = a0
	u = aZ
	goto v
J:
	z = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if z == 0 {
		a7 = 544
		a8 = 0
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	if an != 0 {
		ao = -1
		c = z
		P = an
		goto L
	}
	aX = 544
	aY = 0
	aZ = z
	goto z
ae:
	aX = 545
	aY = g
	aZ = c
	goto z
f:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		p = d
		q = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	p = d
	q = r
	goto x
M:
	at = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if at != 0 {
		A = e
		g = at
		goto O
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto f
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn3576(m, au, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	av = 0
	X = 544
	n = av
	Y = d
	o = av
	u = c
	goto v
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
	T = S
	goto r
N:
	if ap <= e {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		T = R
		goto r
	}
	as = ar
	S = R
	goto q
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	goto ae
P:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ag
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aD, bL)
	a = m.M
	if bM == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aE = Fn3555(m, U)
	a = m.M
	if aE == 0 {
		goto B
	}
	f = aE
	goto s
Q:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	l = V
	h = W
	aJ = 2
	aK = b + 64
	goto R
U:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		e = A
		d = g
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		e = A
		d = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = A
	d = g
	goto h
}
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, bb, b, n, bc, bd, U, be, bf, bg, bh, V, E, bi, W, bj int32
	var bk, f, r, bl, X, bm, Y, bn, bo, h, w, Z, bp, aa, bq, ab int32
	var br, bs, ac, bt, bu, bv, bw, ad, ae, g, af, ag, ah, ai, bx, by int32
	var aj, ak, F, al, am, an, bz, x, ao, bA, bB, bC, bD, ap, bE, aq int32
	var bF, bG, o, bH, ar, as, at, au, av, bI, G, bJ, s, aw, ax, bK int32
	var bL, bM, ay, az, d, bN, y, aA, bO, bP, bQ, bR, aB, bS, aC, bT int32
	var bU, e, H, I, bV, aD, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, z, aE, aF, b7, b8, p, J, aG, aH, aI, b9, ca, K, L, aJ int32
	var aK, aL, aM, aN, aO, i, q, cb, cc, t, aP, cd, aQ, aR, aS, aT int32
	var aU, aV, N, aW, aX, aY, aZ, a0, O, P, A, Q, a1, a2, j, k int32
	var l, a3, a4, u, v, B, C, a5, a6, c, D, a7, a8, R, ce, a9 int32
	var S, ba int32
	_, _ = bC, bQ
	T = 0
	bb = m.G0
	b = bb - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bc != 0 {
		ba = T
		goto x
	}
	bd = m.G5
	if l2 == bd {
		goto y
	}
	U = 1198
	if l2 == 0 {
		c = U
		goto a
	}
	be = m.G1
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+68460)
	a = m.M
	c = U
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if D == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	R = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ce == R {
		S = R
		goto i
	}
	a9 = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, a9+53140, c, a9+1634)
	a = m.M
	S = R
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3822(m, l0)
	a = m.M
	ba = S
x:
	m.G0 = b + 48
	return ba
y:
	bh = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[63])))
	E = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if W == 0 {
		goto z
	}
	bj = m.T0[W].(func(*base.Module, int32, int32) int32)(m, E, V)
	a = m.M
	f = bj
A:
	r = 1199
	if f == 0 {
		c = r
		goto a
	}
	bl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[64])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if Y == 0 {
		goto B
	}
	bn = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	h = bn
C:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto D
	}
	if 1073741823 < w {
		goto j
	}
	Z = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bp = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[65])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if ab == 0 {
		goto E
	}
	br = m.G1
	bs = m.Env.Py_EnterRecursiveCall(m, br+14034)
	a = m.M
	if bs != 0 {
		goto e
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, h, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		g = ac
		goto k
	}
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		goto e
	}
	bu = m.G1
	bv = m.G24
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+53319)
	a = m.M
e:
	B = h
	C = 1199
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = C
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
z:
	bk = m.Env.PyObject_GetAttr(m, E, V)
	a = m.M
	f = bk
	goto A
B:
	bo = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	h = bo
	goto C
c:
	if u != 0 {
		B = u
		C = v
		goto F
	}
	c = v
	goto a
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		u = j
		v = k
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		u = j
		v = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = j
	v = k
	goto c
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if Q == 0 {
		u = O
		v = P
		goto c
	}
	j = O
	k = P
	l = Q
	goto b
f:
	bN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if y != 0 {
		goto G
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 59568
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aA+67870, b+16)
	a = m.M
	j = 0
	k = 1202
	l = d
	goto b
D:
	if 1073741823 < w {
		c = r
		goto a
	}
	az = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = r
	goto a
k:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
H:
	ai = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aj = m.Env.PyObject_VectorcallMethod(m, by, b+32, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto g
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		am = F
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto g
	}
	am = al
I:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if aj == 0 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if x != 0 {
		goto J
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 59568
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, ao+67870, b)
	a = m.M
	c = 1200
	goto a
E:
	ad = 0
	ae = m.Env.PyObject_Call(m, h, aa, ad)
	a = m.M
	if ae == ad {
		goto e
	}
	g = ae
	goto k
J:
	bD = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[68])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aq == 0 {
		goto K
	}
	bF = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, x, ap)
	a = m.M
	o = bF
L:
	if o != 0 {
		goto M
	}
	c = 1200
	goto a
K:
	bG = m.Env.PyObject_GetAttr(m, x, ap)
	a = m.M
	o = bG
	goto L
M:
	bH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ar = Fn3997(m, bH, o)
	a = m.M
	if ar == 0 {
		as = 0
		O = as
		P = 1200
		A = o
		Q = as
		goto l
	}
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
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69])))
	G = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bI, G, bJ)
	a = m.M
	if s == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		d = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	d = s
	goto f
N:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto p
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ax, bL)
	a = m.M
	if bM != 0 {
		goto O
	}
	c = 1201
	goto a
p:
	ay = Fn3814(m, G)
	a = m.M
	if ay != 0 {
		d = ay
		goto f
	}
	c = 1201
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
G:
	bR = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[71])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aC == 0 {
		goto P
	}
	bT = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, y, aB)
	a = m.M
	e = bT
Q:
	H = 1202
	if e != 0 {
		goto R
	}
	j = 0
	k = H
	l = d
	goto b
P:
	bU = m.Env.PyObject_GetAttr(m, y, aB)
	a = m.M
	e = bU
	goto Q
R:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G33
	if I != bV {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
U:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[72])))
	p = Fn3998(m, b+44, b8)
	a = m.M
	if p != 0 {
		goto V
	}
	j = 0
	k = H
	l = d
	goto b
S:
	bW = m.G27
	if I != bW {
		goto W
	}
	bX = m.G27
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = bZ
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z == 0 {
		j = e
		k = H
		l = d
		goto b
	}
	goto U
W:
	b0 = m.G25
	if I == b0 {
		b1 = m.G25
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		z = b3
		goto r
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[73])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	z = b6
	goto r
V:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G32
	if b9 == ca {
		goto X
	}
	aN = b + 36
	aO = -2147483648
	i = aI
	q = d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb
	cc = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if t == 0 {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		aQ = t
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = cd
aa:
	aR = m.Env.PyObject_Vectorcall(m, q, aN, aO, aQ)
	a = m.M
	if i == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if aR != 0 {
		S = aR
		goto i
	}
	c = 1201
	goto a
X:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aN = b + 32
	aO = 1
	i = L
	q = K
	goto Y
Z:
	a0 = 1201
	if i == 0 {
		j = p
		k = a0
		l = q
		goto b
	}
	O = p
	P = a0
	A = i
	Q = q
	goto l
}
func Fn5048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bu, c, bv, v, l, Z, bw, bx, by, aa, bz, bA, ab, ac, E, bB int32
	var ad, b, L, ae, af, h, bC, bD, ag, bE, N, ah, O, ai, P, aj int32
	var Q, ak, al, bF, bG, bH, am, an, ao, ap, aq, ar, R, F, as, at int32
	var au, bI, S, bJ, w, av, aw, bK, bL, bM, ax, f, bN, bO, T, U int32
	var ay, az, aA, aB, x, aC, n, aD, bP, aE, e, aF, aG, aH, aI, i int32
	var o, bQ, bR, bS, bT, aJ, aK, aL, aM, aN, aO, bU, V, bV, y, aP int32
	var aQ, bW, bX, bY, aR, d, bZ, aS, W, b0, aT, b1, b2, g, b3, aU int32
	var b4, aV, b5, b6, p, aW, aX, b7, b8, X, Y, aY, aZ, a0, a1, z int32
	var q, a2, a3, a4, r, a5, a6, a7, a8, a9, ba, bb, b9, ca, bc, bd int32
	var be, cb, bf, cc, bg, cd, bh, ce, cf, bi, s, t, u, G, H, I int32
	var J, A, B, C, K, D, bj, bk, bl, bm, bn, bo, bp, bq, j, cg int32
	var br, bs, k, bt int32
	_ = by
	bu = m.G0
	c = bu - 16
	m.G0 = c
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bv != 0 {
		bt = 0
		goto C
	}
	if l2 != 0 {
		goto D
	}
	j = 1497
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg != 0 {
		goto E
	}
	k = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	bt = k
C:
	m.G0 = c + 16
	return bt
D:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if l == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = Z + 98613
		bw = m.G43
		bx = *(*int32)(unsafe.Add(a, uint32(bw)))
		by = m.Env.PyErr_Format(m, bx, Z+10539, c)
		a = m.M
		j = 1498
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bz = m.G11
	if aa == bz {
		goto F
	}
	bA = m.G13
	if aa != bA {
		goto G
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		ac = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	ac = 0
H:
	b = l
	L = ac
	ae = 0
I:
	af = c + 12
	h = ae
k:
	if L != 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC != bD {
		goto K
	}
	if ag <= h {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if ah < 1073741824 {
		P = N
		aj = ah
		goto l
	}
	Q = N
m:
	ar = Q
	R = h + 1
L:
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ar
	if F == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	au = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[75])))
	S = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bI, S, bJ)
	a = m.M
	if w == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		f = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
	f = w
n:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = m.G32
	if bN == bO {
		goto N
	}
	x = f
	aC = -2147483647
	n = 0
	aD = af
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	bP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	aE = 0
	e = Fn4655(m, x, aD, aC, aE)
	a = m.M
	if n == aE {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	i = 1497
	o = 0
	if e == o {
		s = i
		t = b
		u = o
		goto c
	}
	bQ = m.G26
	if e == bQ {
		goto p
	}
	bR = m.G14
	if e == bR {
		goto p
	}
	bS = m.G5
	if e != bS {
		goto P
	}
p:
	bT = m.G26
	aL = base.B2i32(e == bT)
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if aL == 0 {
		h = R
		goto k
	}
	aO = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[75])))
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[77])))
	bV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bU, V, bV)
	a = m.M
	if y == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		d = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	d = y
r:
	bZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[78])))
	W = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aT == 0 {
		goto S
	}
	b1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, W, aS)
	a = m.M
	g = b1
T:
	if g == 0 {
		G = d
		H = i
		I = b
		J = o
		goto g
	}
	b3 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[79])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aV == 0 {
		goto U
	}
	b5 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, g, aU)
	a = m.M
	p = b5
V:
	if p == 0 {
		A = d
		B = g
		C = i
		K = b
		D = o
		goto W
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = m.G32
	if b7 == b8 {
		goto X
	}
	z = d
	q = 0
	a2 = -2147483647
	a3 = af
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	a4 = 0
	r = Fn4655(m, z, a3, a2, a4)
	a = m.M
	if q == a4 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if r != 0 {
		goto Z
	}
	s = i
	t = b
	u = 0
c:
	G = 0
	H = s
	I = t
	J = u
g:
	A = G
	B = 0
	C = H
	K = I
	D = J
W:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if B == 0 {
		j = C
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		j = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		j = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = C
	goto a
w:
	s = 1498
	t = bi
	u = 0
	goto c
G:
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if E == 0 {
		j = 1498
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	if ad == 0 {
		bi = E
		goto w
	}
	b = E
	L = ad
	ae = -1
	goto I
x:
	s = 1497
	t = b
	u = 0
	goto c
aa:
	cb = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < bf {
		goto ab
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = bf + 1
ab:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = m.G26
	if 1073741823 < bg {
		k = cd
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	ce = m.G26
	if bh != 0 {
		k = ce
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cf = m.G26
	k = cf
	goto b
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		k = ao
		goto b
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	k = aq
	goto b
J:
	ak = m.T0[L].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ak != 0 {
		ar = ak
		R = h
		goto L
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto d
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn4694(m, al, bG)
	a = m.M
	if bH == 0 {
		bi = b
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
	Q = P
	goto m
K:
	if ag <= h {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		Q = O
		goto m
	}
	P = O
	aj = ai
	goto l
M:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aw, bL)
	a = m.M
	if bM == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ax = Fn4666(m, S)
	a = m.M
	if ax == 0 {
		goto x
	}
	f = ax
	goto n
N:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	x = T
	aC = 2
	n = U
	aD = c + 8
	goto O
P:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto Q
	}
	G = aJ
	H = i
	I = b
	J = e
	goto g
R:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto af
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aQ, bX)
	a = m.M
	if bY == 0 {
		s = i
		t = b
		u = o
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aR = Fn4666(m, V)
	a = m.M
	if aR == 0 {
		s = i
		t = b
		u = o
		goto c
	}
	d = aR
	goto r
S:
	b2 = m.Env.PyObject_GetAttr(m, W, aS)
	a = m.M
	g = b2
	goto T
U:
	b6 = m.Env.PyObject_GetAttr(m, g, aU)
	a = m.M
	p = b6
	goto V
X:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY + 1
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ + 1
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	z = X
	q = Y
	a2 = 2
	a3 = c + 8
	goto Y
Z:
	bb = 0
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	bc = m.Env.PySequence_Contains(m, r, ca)
	a = m.M
	if bc < bb {
		G = bb
		H = i
		I = b
		J = r
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bc != 1 {
		h = R
		goto k
	}
	goto aa
E:
	br = 0
	Fn4949(m, br)
	a = m.M
	bs = m.G1
	Fn4659(m, bs+37159, j, bs+1823)
	a = m.M
	k = br
	goto b
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, S, a7, N, x, a8, a9, c, f, T, U, ba, bb, bc, bd int32
	var be, V, W, O, bf, bg, bh, bi, d, bj, X, bk, Y, bl, bm, l int32
	var bn, bo, bp, Z, aa, ab, ac, bq, br, bs, bt, ad, ae, y, bu, bv int32
	var bw, af, ag, bx, ah, by, ai, bz, bA, h, bB, aj, bC, ak, bD, bE int32
	var q, al, am, e, bF, bG, bH, bI, bJ, an, bK, ao, bL, bM, i, bN int32
	var ap, bO, aq, bP, bQ, g, ar, as, bR, bS, bT, bU, at, au, av, aw int32
	var bV, ax, bW, ay, bX, bY, j, bZ, az, b0, aA, b1, b2, n, aB, aC int32
	var aD, b3, b4, b5, aE, aF, aG, aH, z, aI, aJ, aK, A, B, C, r int32
	var D, aL, aM, E, F, G, H, aN, aO, s, t, I, aP, aQ, u, v int32
	var aR, P, aS, b6, Q, aT, aU, R, aV, o, p, aW, aX, aY, k, J int32
	var aZ, a0, K, a1, a2, L, a3, a4, a5, w int32
	var b7 int64
	_, _, _ = be, bi, bw
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b7 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	x = 0
	a8 = m.G1
	a9 = Fn6687(m, l3, l1+l2<<2, b+56, x, b+72, x, N, a8+23264, x)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 < x {
		goto D
	}
	if c != 0 {
		goto E
	}
	T = b + 56
F:
	U = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 23264
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, U+96915, b+48)
	a = m.M
D:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	a5 = m.G1
	Fn6255(m, a5+23248, 417, a5+2714)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		w = k
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		w = k
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a2
	if a2 != 0 {
		w = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = k
	goto d
G:
	aY = m.G1
	Fn6255(m, aY+23248, 421, aY+2714)
	a = m.M
	k = 0
	goto b
j:
	if o == 0 {
		k = p
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		k = p
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = p
	goto b
n:
	if 1073741823 < R {
		goto o
	}
	aV = R + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	o = aU
	p = aT
	goto j
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	aT = 0
	aU = aS
	R = b6
	goto n
c:
	aR = m.G1
	Fn6255(m, aR+23248, v, aR+2714)
	a = m.M
	P = d
	aS = u
	goto p
q:
	u = aQ
	v = 426
	goto c
e:
	aP = m.G1
	Fn6255(m, aP+23248, I, aP+2714)
	a = m.M
	if s == 0 {
		goto H
	}
	P = s
	aS = t
	goto p
r:
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		s = E
		t = F
		I = H
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		s = E
		t = F
		I = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	s = E
	t = F
	I = H
	goto e
k:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if C == 0 {
		s = A
		t = B
		I = D
		goto e
	}
	E = A
	F = B
	G = C
	H = D
	goto r
t:
	if af == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		e = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	e = c
f:
	bF = m.G5
	if e == bF {
		goto u
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[82])))
	bI = m.Env.PyDict_SetItem(m, d, bH, e)
	a = m.M
	if 0 <= bI {
		goto u
	}
	u = e
	v = 429
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 23264
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 29060
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, y+106803, b+16)
	a = m.M
	goto a
J:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto G
	}
	bj = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if Y == 0 {
		goto K
	}
	bl = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	l = bl
L:
	if l != 0 {
		goto M
	}
	Z = 0
N:
	aa = 0
	A = aa
	B = aa
	C = Z
	r = d
	D = 421
	goto k
l:
	if l2 != 0 {
		goto m
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 23264
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, O+96915, b)
	a = m.M
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f != 0 {
		goto J
	}
	T = b + 56 | 4
	goto F
K:
	bm = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	l = bm
	goto L
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bq = m.G26
	if c == bq {
		goto w
	}
	br = m.G14
	if c == br {
		goto w
	}
	bs = m.G5
	if c != bs {
		goto P
	}
w:
	bt = m.G26
	af = base.B2i32(c == bt)
	goto t
M:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[84])))
	bp = m.Env.PyDict_SetItem(m, d, bo, l)
	a = m.M
	if 0 <= bp {
		goto O
	}
	Z = l
	goto N
P:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ad <= ae {
		af = ae
		goto t
	}
	aQ = ad
	goto q
I:
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[85])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == 0 {
		goto Q
	}
	bz = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	h = bz
R:
	if h != 0 {
		goto S
	}
	aQ = 0
	goto q
Q:
	bA = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	h = bA
	goto R
S:
	bB = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[82])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ak == 0 {
		goto T
	}
	bD = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, aj)
	a = m.M
	q = bD
U:
	if q != 0 {
		goto V
	}
	E = d
	F = 0
	G = h
	H = 426
	goto r
T:
	bE = m.Env.PyObject_GetAttr(m, h, aj)
	a = m.M
	q = bE
	goto U
V:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		e = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = q
	goto f
u:
	bJ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[85])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ao == 0 {
		goto W
	}
	bL = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	i = bL
X:
	if i != 0 {
		goto Y
	}
	u = e
	v = 430
	goto c
W:
	bM = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	i = bM
	goto X
Y:
	bN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[82])))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aq == 0 {
		goto Z
	}
	bP = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, i, ap)
	a = m.M
	g = bP
aa:
	if g != 0 {
		goto ab
	}
	A = d
	B = e
	C = 0
	r = i
	D = 430
	goto k
Z:
	bQ = m.Env.PyObject_GetAttr(m, i, ap)
	a = m.M
	g = bQ
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto x
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bR = m.G26
	if g == bR {
		goto y
	}
	bS = m.G14
	if g == bS {
		goto y
	}
	bT = m.G5
	if g != bT {
		goto ac
	}
y:
	bU = m.G26
	au = base.B2i32(g == bU)
ad:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if au == 0 {
		goto g
	}
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[85])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto ae
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	j = bX
af:
	if j != 0 {
		goto ag
	}
	u = e
	v = 431
	goto c
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	u = e
	v = aI
	goto c
ac:
	at = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= at {
		au = at
		goto ad
	}
	z = g
	aI = 430
	goto A
g:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG <= 1073741823 {
		goto ah
	}
	o = e
	p = d
	goto j
ae:
	bY = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	j = bY
	goto af
ag:
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[82])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aA == 0 {
		goto ai
	}
	b1 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	n = b1
aj:
	if n != 0 {
		goto ak
	}
	z = j
	aI = 431
	goto A
ai:
	b2 = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	n = b2
	goto aj
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto C
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aD = 0
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[82])))
	b5 = m.Env.PyDict_SetItem(m, d, b4, n)
	a = m.M
	if !(aD <= b5) {
		A = d
		B = e
		C = aD
		r = n
		D = 431
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
ah:
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	Q = d
	aT = d
	aU = e
	R = aH
	goto n
H:
	o = t
	p = 0
	goto j
}
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, ba, b, i, bb, bc, N, bd, be, bf, O, bg, z, bh, o, P int32
	var Q, bi, bj, bk, R, d, bl, S, A, bm, T, bn, bo, e, bp, U int32
	var bq, V, br, bs, k, W, X, bt, bu, B, C, Y, Z, aa, ab, l int32
	var p, ac, ad, bv, ae, w, af, ag, ah, ai, aj, ak, al, am, an, bw int32
	var D, bx, q, ao, ap, by, bz, bA, aq, ar, as, x, at, au, g, bB int32
	var bC, E, F, av, aw, ax, ay, n, r, az, aA, bD, aB, h, aC, aD int32
	var aE, aF, s, aG, bE, G, bF, t, aH, aI, bG, bH, bI, aJ, j, bJ int32
	var bK, aK, aL, aM, aN, bL, aO, H, bM, aP, bN, u, aQ, aR, aS, aT int32
	var bO, f, I, aU, bP, bQ, bR, v, aV, J, aW, aX, aY, aZ, a0, a1 int32
	var K, a2, a3, a4, a5, bS, y, a6, a7, c, bT, a8, bU, a9 int32
	var bV int64
	L = 0
	ba = m.G0
	b = ba - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bb {
	case 0:
		goto B
	case 1:
		goto C
	default:
		a9 = L
	}
D:
	m.G0 = b + 32
	return a9
j:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = bU
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto j
a:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bT == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	a8 = m.G1
	Fn6255(m, a8+71397, c, a8+2714)
	a = m.M
	goto b
E:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
c:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		goto b
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = a5 + 1
	goto b
e:
	bl = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if T == 0 {
		goto F
	}
	bn = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	e = bn
G:
	if e == 0 {
		goto k
	}
	bp = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[89])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if V == 0 {
		goto H
	}
	br = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	k = br
I:
	if k == 0 {
		goto k
	}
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
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G32
	if bt == bu {
		goto J
	}
	l = 0
	p = d
	ac = b + 4
	ad = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	ae = 0
	w = Fn6235(m, p, ac, ad, ae)
	a = m.M
	if l == ae {
		goto f
	}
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
f:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if w != 0 {
		goto L
	}
	c = 2092
	goto a
C:
	if l2 != 0 {
		goto c
	}
	c = 2094
	goto a
B:
	bc = m.G5
	if l2 == bc {
		goto M
	}
	N = 2091
	if l2 == 0 {
		c = N
		goto a
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+68460)
	a = m.M
	c = N
	goto a
M:
	O = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[86])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, z, bh)
	a = m.M
	if o == 0 {
		goto N
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		d = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	d = o
	goto e
N:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto o
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, Q, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	c = 2092
	goto a
o:
	R = Fn6258(m, z)
	a = m.M
	if R != 0 {
		d = R
		goto e
	}
	c = 2092
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
F:
	bo = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	e = bo
	goto G
g:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bC = m.G32
	if bB == bC {
		goto P
	}
	n = 0
	r = g
	az = -2147483647
	aA = b + 4
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	aB = 0
	h = Fn6235(m, r, aA, az, aB)
	a = m.M
	if n == aB {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = 2093
	if h == 0 {
		c = s
		goto a
	}
	aG = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86])))
	G = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[90])))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bE, G, bF)
	a = m.M
	if t == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		j = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
	j = t
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bK = m.Env.PyObject_SetItem(m, h, j, bJ)
	a = m.M
	if bK < 0 {
		u = j
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bL = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[91])))
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aP == 0 {
		goto S
	}
	bN = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, H, aO)
	a = m.M
	f = bN
T:
	I = 2094
	if f == 0 {
		c = I
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
U:
	bV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bV, int64(32))
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	v = m.Env.PyObject_VectorcallMethod(m, bR, b, int32(-2147483644), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto i
	}
	J = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aX = J
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW
V:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if v == 0 {
		c = I
		goto a
	}
	aZ = Fn6701(m, l0, v, b+28)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if aZ == 1 {
		goto E
	}
	if aZ != 0 {
		c = I
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
k:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	x = 2092
	if e == 0 {
		c = x
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		c = x
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = x
	goto a
H:
	bs = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	k = bs
	goto I
J:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
W:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
X:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto w
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	l = C
	p = B
	ac = b
	ad = 3
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	an = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[86])))
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[93])))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bw, D, bx)
	a = m.M
	if q == 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		g = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	g = q
	goto g
Y:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto y
	}
	by = m.G20
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ap, bz)
	a = m.M
	if bA != 0 {
		goto Z
	}
	c = 2093
	goto a
y:
	aq = Fn6258(m, D)
	a = m.M
	if aq != 0 {
		g = aq
		goto g
	}
	c = 2093
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
P:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	n = F
	r = E
	az = 2
	aA = b
	goto Q
S:
	bO = m.Env.PyObject_GetAttr(m, H, aO)
	a = m.M
	f = bO
	goto T
r:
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
	if u == 0 {
		c = s
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		c = s
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = s
	goto a
R:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ac
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aI, bH)
	a = m.M
	if bI == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aJ = Fn6258(m, G)
	a = m.M
	if aJ != 0 {
		j = aJ
		goto q
	}
ad:
	u = 0
	goto r
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, bP, w, b, bQ, bR, as, bS, bT, bU, x, at, bV, bW, au, av int32
	var A, bX, aw, ax, ay, B, az, bY, bZ, b0, b1, aA, C, b2, b3, Y int32
	var Z, aa, ab, aB, aC, c, aD, y, aE, aF, d, j, ac, D, t, b4 int32
	var b5, aG, b6, ad, aH, ae, aI, aJ, af, ag, aK, E, aL, F, aM, aN int32
	var aO, b7, ah, b8, z, aP, aQ, b9, ca, cb, aR, aS, cc, cd, ce, aT int32
	var n, cf, aU, aV, aW, u, aX, ai, cg, ch, e, aY, aZ, aj, a0, ci int32
	var cj, a1, a2, a3, G, ck, a4, cl, a5, ak, a6, a7, a8, H, k, l int32
	var cm, cn, a9, co, al, ba, am, bb, an, bc, ao, bd, be, cp, cq, cr int32
	var I, o, J, bf, bg, K, ap, bh, cs, bi, ct, bj, cu, cv, L, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, N, bv, bw, O, bx, by int32
	var cw, bz, aq, cx, bA, cy, cz, P, bB, Q, ar, bC, cA, bD, R, bE int32
	var bF, bG, f, g, h, i, S, T, U, V, bH, bI, p, q, r, bJ int32
	var bK, bL, bM, s, cB, bN, bO, W, X int32
	v = 0
	bP = m.G0
	w = bP - 16
	m.G0 = w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bQ {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		X = v
	}
g:
	m.G0 = w + 16
	return X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	X = W
	goto g
b:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cB != 0 {
		goto H
	}
	W = 0
	goto c
d:
	if r == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if q == 0 {
		s = p
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		s = p
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		s = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = p
	goto b
o:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		p = S
		q = T
		r = V
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		p = S
		q = T
		r = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = S
	q = T
	r = V
	goto d
a:
	if h == 0 {
		p = f
		q = g
		r = i
		goto d
	}
	S = f
	T = g
	U = h
	V = i
	goto o
p:
	bG = 0
	f = 2219
	g = bG
	h = c
	i = bG
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	if O == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	cw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[94])))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if bA == 0 {
		goto I
	}
	cy = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aq, bz)
	a = m.M
	P = cy
J:
	bB = 2221
	if P != 0 {
		goto K
	}
	f = bB
	g = N
	h = c
	i = 0
	goto a
r:
	f = 2223
	g = br
	h = bs
	i = 0
	goto a
s:
	d = aB
	j = aC
	ac = aD
	D = aE
	t = aF
t:
	switch ac {
	case 0:
		goto L
	default:
	}
	if D != 0 {
		goto M
	}
	H = d
	k = j
	l = t
N:
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cn = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cm != cn {
		goto O
	}
	if a9 <= l {
		I = H
		o = k
		J = l
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(co+l<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if ba < 1073741824 {
		an = al
		bc = ba
		goto u
	}
	ao = al
v:
	bt = H
	bu = ao
	N = k
	bv = 0
	bw = l + 1
	goto q
j:
	aB = Y
	aC = Z
	c = aa
	aD = 0
	y = ab
	aE = v
	aF = v
	goto s
P:
	aB = b1
	aC = az
	c = ay
	aD = 1
	y = b0
	aE = bY
	aF = bZ
	goto s
Q:
	f = 2221
	g = az
	h = ay
	i = B
	goto a
G:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if l2 == C {
		br = C
		bs = aA
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = b3
	Z = C
	aa = aA
	ab = b2
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	if l2 == B {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	goto P
E:
	bR = m.G5
	if l2 == bR {
		goto R
	}
	as = 2215
	if l2 == 0 {
		s = as
		goto b
	}
	bS = m.G1
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+38801)
	a = m.M
	s = as
	goto b
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G11
	if at == bV {
		goto S
	}
	bW = m.G13
	if at != bW {
		goto T
	}
S:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		av = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
	av = 0
U:
	Y = 0
	Z = v
	aa = x
	ab = av
	goto j
T:
	A = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if A == 0 {
		s = 2218
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if aw != 0 {
		Y = -1
		Z = v
		aa = A
		ab = aw
		goto j
	}
	ax = 0
	S = 2218
	T = ax
	U = A
	V = ax
	goto o
k:
	d = I
	j = o
	ac = 0
	t = J
	goto t
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		W = bo
		goto c
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	W = bq
	goto c
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
W:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto X
	}
	br = 0
	bs = c
	goto r
e:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto k
M:
	bd = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bd != 0 {
		bt = d
		bu = bd
		N = j
		bv = D
		bw = t
		goto q
	}
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		I = d
		o = j
		J = t
		goto e
	}
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn6292(m, be, cq)
	a = m.M
	if cr != 0 {
		goto Y
	}
	f = 2220
	g = j
	h = c
	i = 0
	goto a
L:
	if y != 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 != b5 {
		goto aa
	}
	if aG <= d {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b6+d<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aH < 1073741824 {
		aJ = aH
		af = ad
		goto x
	}
	ag = ad
y:
	E = d + 1
	aL = ag
ab:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if F == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aO = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[86])))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[95])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ah, b8)
	a = m.M
	if z == 0 {
		goto ac
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		n = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
	n = z
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = m.Env.PyObject_IsInstance(m, cf, n)
	a = m.M
	if aU != -1 {
		goto ad
	}
	f = 2219
	g = 0
	h = c
	i = n
	goto a
ac:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ae
	}
	cc = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aS, cd)
	a = m.M
	if ce == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aT = Fn6258(m, ah)
	a = m.M
	if aT == 0 {
		goto p
	}
	n = aT
	goto z
af:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto f
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn6292(m, aQ, ca)
	a = m.M
	if cb != 0 {
		goto V
	}
	aR = 0
	f = 2218
	g = aR
	h = c
	i = aR
	goto a
Z:
	aK = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aK == 0 {
		goto af
	}
	E = d
	aL = aK
	goto ab
x:
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
	ag = af
	goto y
aa:
	if aG <= d {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		ag = ae
		goto y
	}
	aJ = aI
	af = ae
	goto x
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if aU == 0 {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
ag:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	e = m.Env.PyObject_VectorcallMethod(m, ch, w+8, int32(-2147483647), ai)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aj = 2220
	if e == 0 {
		f = aj
		g = 0
		h = c
		i = ai
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G11
	if a0 == ci {
		goto ah
	}
	cj = m.G13
	if a0 != cj {
		goto ai
	}
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 <= 1073741823 {
		goto aj
	}
	H = E
	k = e
	l = 0
	goto N
C:
	if 1073741823 < ak {
		goto D
	}
	a8 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	d = E
	j = a5
	ac = 1
	D = a6
	t = a7
	goto t
ai:
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G != 0 {
		goto ak
	}
	f = aj
	g = 0
	h = c
	i = e
	goto a
aj:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	a3 = 0
	a5 = e
	ak = a2
	a6 = a3
	a7 = a3
	goto C
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+112))
	if a4 == 0 {
		f = aj
		g = G
		h = c
		i = e
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = G
	ak = cl
	a6 = a4
	a7 = -1
	goto C
u:
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
	ao = an
	goto v
O:
	if a9 <= l {
		I = H
		o = k
		J = l
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(k+l<<2+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bb {
		ao = am
		goto v
	}
	an = am
	bc = bb
	goto u
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	I = d
	o = j
	J = t
	goto e
X:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bh {
		bi = ap
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bh + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = cs
al:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bi
	ct = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < bj {
		goto am
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = bj + 1
am:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	X = K
	goto g
I:
	cz = m.Env.PyObject_GetAttr(m, aq, bz)
	a = m.M
	P = cz
	goto J
K:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q == 0 {
		f = bB
		g = N
		h = c
		i = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = P
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bC {
		bD = ar
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bC + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = cA
an:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	X = Q
	goto g
H:
	bN = 0
	Fn6696(m, bN)
	a = m.M
	bO = m.G1
	Fn6255(m, bO+6388, s, bO+2714)
	a = m.M
	W = bN
	goto c
}
func Fn7996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, t, K, D, L, aV, aW, E, aX, aY, aZ, a0, u int32
	var a1, a2, a3, a4, a5, a6, v, a7, a8, a9, d, N, ba, bb, bc, bd int32
	var be, w, O, P, x, Q, R, S, bf, T, c, bg, U, bh, bi, k int32
	var V, W, X, Y, bj, F, bk, q, Z, aa, bl, bm, bn, ab, f, ac int32
	var bo, G, bp, r, ad, ae, bq, br, bs, af, h, ag, bt, i, ah, bu int32
	var bv, g, ai, aj, ak, al, am, an, ao, ap, y, bw, aq, bx, ar, by int32
	var bz, as, z, at, bA, au, bB, av, bC, bD, aw, bE, bF, bG, ax, bH int32
	var ay, bI, bJ, l, az, aA, aB, bK, bL, bM, aC, bN, aD, bO, aE, bP int32
	var bQ, H, aF, aG, n, o, p, aH, aI, aJ, aK, aL, aM, e, aN, I int32
	var aO, A, B, aP, aQ, j, C, aR, aS, s int32
	var bR int64
	_, _, _, _ = a0, a3, a9, be
	aT = m.G0
	b = aT - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto i
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 44496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 107423
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+106803, b+16)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	S = m.G1
	Fn7830(m, S+44456, 232, S+2662)
	a = m.M
	s = 0
d:
	m.G0 = b + 112
	return s
B:
	bf = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[100])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if U == 0 {
		goto C
	}
	bh = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	k = bh
D:
	if k != 0 {
		goto E
	}
	e = 233
a:
	aN = m.G1
	Fn7830(m, aN+44456, e, aN+2662)
	a = m.M
	I = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == I {
		j = I
		goto f
	}
	A = I
	B = aO
F:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		j = A
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		j = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = A
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if C == 0 {
		s = j
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		s = j
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		s = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = j
	goto d
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto B
	}
	N = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 44496
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, N+96915, b+48)
	a = m.M
	goto b
y:
	a4 = m.G1
	a5 = Fn7962(m, l3, K, b+96, b+88, l2, t, a4+44496)
	a = m.M
	if a5 < 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a6 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 44496
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 107423
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+106803, b+64)
	a = m.M
	goto b
i:
	if l2 != 1 {
		goto A
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 44496
	aX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, E+96915, b)
	a = m.M
	goto b
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	aV = m.G1
	aW = Fn7962(m, l3, K, b+96, b+88, l2, t, aV+44496)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto j
C:
	bi = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	k = bi
	goto D
E:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if d == k {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
H:
	Y = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[101])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	bk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, F, bk)
	a = m.M
	if q == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		f = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
	f = q
m:
	ac = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[103])))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, G, bp)
	a = m.M
	if r == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		h = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	h = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ag = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	i = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	if i == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
L:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[106])))
	g = m.Env.PyObject_VectorcallMethod(m, bv, b+96, int32(-2147483645), i)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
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
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	y = 234
	if g == 0 {
		e = y
		goto a
	}
	bw = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[107])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if ar == 0 {
		goto M
	}
	by = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, g)
	a = m.M
	as = by
N:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if as < 0 {
		goto O
	}
	if 1073741823 < z {
		goto s
	}
	at = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bA = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[100])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if av == 0 {
		goto P
	}
	bC = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, d)
	a = m.M
	aw = bC
Q:
	if 0 <= aw {
		goto l
	}
	e = 237
	goto a
g:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if n == 0 {
		e = p
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		e = p
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = p
	goto a
u:
	aG = 0
	n = aG
	o = aG
	p = 235
	goto g
v:
	n = 0
	o = f
	p = 235
	goto g
K:
	n = h
	o = f
	p = 234
	goto g
O:
	if 1073741823 < z {
		e = y
		goto a
	}
	aF = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = y
	goto a
l:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[108])))
	if bF == 0 {
		goto w
	}
	bG = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[107])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ay == 0 {
		goto R
	}
	bI = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	l = bI
S:
	az = 238
	if l == 0 {
		e = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bK = m.G5
	if l != bK {
		goto w
	}
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aC = 0
	Fn7865(m, bM, aC, aC)
	a = m.M
	e = az
	goto a
I:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	bl = m.G20
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, aa, bm)
	a = m.M
	if bn == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn7833(m, F)
	a = m.M
	if ab == 0 {
		goto u
	}
	f = ab
	goto m
J:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto U
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ae, br)
	a = m.M
	if bs == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	af = Fn7833(m, G)
	a = m.M
	if af == 0 {
		goto v
	}
	h = af
	goto n
M:
	bz = m.Env.PyObject_SetAttr(m, c, aq, g)
	a = m.M
	as = bz
	goto N
P:
	bD = m.Env.PyObject_SetAttr(m, c, au, d)
	a = m.M
	aw = bD
	goto Q
w:
	bN = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[107])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aE == 0 {
		goto V
	}
	bP = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	H = bP
W:
	if H != 0 {
		A = H
		B = c
		goto F
	}
	e = 239
	goto a
R:
	bJ = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	l = bJ
	goto S
V:
	bQ = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	H = bQ
	goto W
}
func Fn8367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, Q, a2, r, R, C, S, D, T, a3, a4, E, U, F, V int32
	var s, a5, a6, a7, a8, a9, W, G, H, X, ba, Y, Z, I, i, j int32
	var bb, bc, bd, be, aa, g, bf, bg, bh, h, ab, ac, ad, ae, t, J int32
	var bi, bj, bk, af, ag, bl, bm, c, ah, ai, aj, ak, al, bn, bo, u int32
	var am, K, an, ao, ap, aq, ar, as, bp, L, bq, n, at, au, br, bs int32
	var bt, av, e, bu, bv, N, O, aw, ax, ay, az, aA, k, aB, o, P int32
	var f, aC, aD, aE, aF, v, bw, aG, bx, aH, by, bz, aI, w, aJ, bA int32
	var aK, bB, aL, bC, bD, aM, aN, aO, aP, aQ, d, aR, l, x, aS, aT int32
	var y, aU, aV, p, z, bE, bF, bG, A, aW, aX, B, aY, aZ, a0, q int32
	var bH int64
	_, _ = a7, bG
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bH = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+106803, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a0 = m.G1
	Fn8163(m, a0+85240, 73, a0+1010)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29060
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, z+106803, b+32)
	a = m.M
	goto c
z:
	p = i + 2
	goto b
A:
	p = i + 3
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto B
	}
	bf = m.G1
	bg = m.G6
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+53166)
	a = m.M
	d = 74
a:
	aR = m.G1
	Fn8163(m, aR+85240, d, aR+1010)
	a = m.M
	l = 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = l
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		q = l
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = l
	goto e
n:
	W = (2 - l2) & 3
	if W == 0 {
		I = l2
		goto C
	}
	G = l2
	H = b + 56 + l2<<2
	X = W
D:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		p = G
		goto b
	}
	Y = G + 1
	Z = X + -1
	if Z != 0 {
		G = Y
		H = H + 4
		X = Z
		goto D
	}
	I = Y
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
E:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if bb == 0 {
		p = i
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bc != 0 {
		goto F
	}
	p = i + 1
	goto b
w:
	a8 = m.G1
	a9 = Fn8352(m, l3, R, b+64, b+56, l2, r, a8+87280)
	a = m.M
	if a9 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a3 = m.G1
	a4 = Fn8352(m, l3, R, b+64, b+56, l2, r, a3+87280)
	a = m.M
	if a4 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
F:
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bd == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if be == 0 {
		goto A
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto E
	}
	goto f
B:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[111])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[112])))
	if J != bi {
		goto L
	}
	af = 24
M:
	ag = *(*int32)(unsafe.Add(a, uint32(t+af)))
	if ag == 0 {
		goto o
	}
	bl = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ad, -2147483646, 0)
	a = m.M
	c = bl
N:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aj = 74
	if c == 0 {
		d = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
O:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto i
	}
	K = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		ao = K
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto i
	}
	ao = an
P:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if u == 0 {
		d = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	as = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if n == 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	e = n
r:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G32
	if bu == bv {
		goto R
	}
	aA = -2147483648
	k = 0
	aB = b + 68
	o = e
S:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	f = Fn8156(m, o, aB, aA, P)
	a = m.M
	if k == P {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	v = 75
	if f == 0 {
		d = v
		goto a
	}
	bw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[116])))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aH == 0 {
		goto T
	}
	by = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, h, aG, f)
	a = m.M
	aI = by
U:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI < 0 {
		goto V
	}
	if 1073741823 < w {
		goto t
	}
	aJ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bA = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[117])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if aL == 0 {
		goto W
	}
	bC = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, h, aK, ac)
	a = m.M
	aM = bC
X:
	if 0 <= aM {
		goto Y
	}
	d = 76
	goto a
o:
	bm = m.Env.PyObject_VectorcallDict(m, t, ad, int32(-2147483646), int32(0))
	a = m.M
	c = bm
	goto N
L:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bj&8 == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)+28))
	af = bk
	goto M
Q:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	br = m.G20
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, au, bs)
	a = m.M
	if bt != 0 {
		goto Z
	}
	d = 75
	goto a
u:
	av = Fn8166(m, L)
	a = m.M
	if av != 0 {
		e = av
		goto r
	}
	d = 75
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
R:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aA = 1
	k = O
	aB = b + 64
	o = N
	goto S
T:
	bz = m.Env.PyObject_SetAttr(m, h, aG, f)
	a = m.M
	aI = bz
	goto U
V:
	if 1073741823 < w {
		d = v
		goto a
	}
	aQ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = v
	goto a
W:
	bD = m.Env.PyObject_SetAttr(m, h, aK, ac)
	a = m.M
	aM = bD
	goto X
Y:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		l = aN
		goto m
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	l = aP
	goto m
}
func Fn9376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a9, b, A, B, C, U, ba, bb, V, bc, W, bd, X, D, Y int32
	var be, Z, bf, aa, E, ab, bg, ac, bh, ad, F, ae, bi, af, bj, ag int32
	var G, bk, k, bl, bm, bn, l, ah, ai, H, aj, bo, n, bp, ak, bq int32
	var br, bs, o, bt, al, bu, I, am, J, K, L, N, an, bv, bw, O int32
	var bx, i, ao, p, by, bz, bA, q, ap, aq, r, ar, as, s, at, au int32
	var t, av, aw, ax, ay, bB, bC, bD, az, e, bE, bF, P, Q, aA, aB int32
	var aC, aD, d, f, aE, aF, bG, h, aG, c, aH, aI, aJ, aK, aL, aM int32
	var bH, bI, bJ, aN, aO, aP, R, S, u, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, g, v, aY, aZ, w, a0, a1, x, a2, a3, y, a4, a5, z, a6 int32
	var a7, j int32
	var a8, bK, bL, bM int64
	_, _ = bn, bA
	T = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	A = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == T {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107423
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, p+106803, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ax = m.G1
	Fn9226(m, ax+80491, 16, ax+3054)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		j = g
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		j = g
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = g
	goto d
a:
	aX = m.G1
	Fn9226(m, aX+80491, 43, aX+3054)
	a = m.M
	g = 0
	goto b
n:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = m.G32
	if bE == bF {
		goto D
	}
	d = 0
	f = e
	aE = b + 96 | 4
	aF = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bG = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[123])))
	if h == 0 {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
G:
	c = m.Env.PyObject_Vectorcall(m, f, aE, aF, h)
	a = m.M
	if d == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G11
	if bH != bI {
		goto v
	}
	bJ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if bJ == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 1073741823 {
		goto H
	}
	g = c
	goto b
I:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto J
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ay, bC)
	a = m.M
	if bD == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	az = Fn9233(m, O)
	a = m.M
	if az == 0 {
		goto a
	}
	e = az
	goto n
p:
	an = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[121])))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[122])))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bw, O, bx)
	a = m.M
	if i == 0 {
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	e = i
	goto n
r:
	if l2 != 1 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bo = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	if n < 1073741824 {
		goto L
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
w:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = m.G14
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	if o < 1073741824 {
		goto M
	}
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
x:
	I = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	am = m.G5
	J = I
	K = am
	L = am
	N = I
	goto p
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
s:
	ba = m.G1
	bb = Fn9377(m, l3, l1+l2<<2, b+96, b+64, l2, B, ba+80506)
	a = m.M
	if bb < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V != 0 {
		D = V
		goto N
	}
	bc = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < W {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = W + 1
O:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	D = X
N:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		E = Y
		goto P
	}
	be = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Z {
		goto Q
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z + 1
Q:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	E = aa
P:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		F = ab
		goto R
	}
	bg = m.G14
	ac = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ac {
		goto S
	}
	bh = m.G14
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac + 1
S:
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	F = ad
R:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae != 0 {
		G = ae
		goto T
	}
	bi = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < af {
		goto U
	}
	bj = m.G14
	*(*int32)(unsafe.Add(a, uint32(bj))) = af + 1
U:
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	G = ag
T:
	if l2 != 0 {
		J = G
		K = D
		L = E
		N = F
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk != 0 {
		J = G
		K = D
		L = E
		N = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 80506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107423
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, k+106803, b+32)
	a = m.M
	goto e
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto s
L:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	if n == 1073741823 {
		goto w
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = n + 2
	goto w
M:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(al))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if o == 1073741823 {
		goto x
	}
	bu = m.G14
	*(*int32)(unsafe.Add(a, uint32(bu))) = o + 2
	goto x
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA + 1
W:
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	d = Q
	f = P
	aE = b + 96
	aF = 2
	goto E
z:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto a
F:
	if d == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto a
	}
	aW = f
	goto z
Y:
	if 1073741823 < R {
		goto a
	}
	aR = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR == 0 {
		aW = c
		goto z
	}
	goto a
A:
	if 1073741823 < S {
		g = u
		goto b
	}
	aQ = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		g = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	goto b
v:
	aP = m.Env.PySequence_List(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP == 0 {
		goto Y
	}
	S = R
	u = aP
	goto A
H:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	S = aO
	u = c
	goto A
}
func Fn9452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, a3, b, d, a4, a5, K, a6, a7, a8, a9, h, L, ba, bb, bc int32
	var N, bd, be, bf, A, O, P, B, Q, l, R, bg, bh, bi, bj, S int32
	var bk, bl, bm, T, e, n, bn, bo, C, D, U, V, W, X, i, Y int32
	var o, Z, bp, f, aa, ab, ac, ad, ae, af, bq, br, bs, bt, ag, s int32
	var ah, ai, aj, ak, al, bu, am, t, an, bv, bw, bx, ao, by, bz, g int32
	var bA, bB, E, F, ap, aq, ar, as, at, j, au, p, bC, bD, q, av int32
	var aw, ax, ay, az, aA, aB, aC, G, aD, aE, u, v, aF, aG, H, aH int32
	var bE, aI, bF, aJ, aK, I, aL, bG, bH, k, bI, aM, aN, bJ, bK, bL int32
	var bM, r, aO, aP, aQ, aR, aS, w, aT, aU, J, aV, aW, bN, aX, aY int32
	var bO, x, y, aZ, a0, c, bP, a1, bQ, a2 int32
	_, _, _, _ = bc, bi, bx, bL
	z = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		a2 = z
	}
E:
	m.G0 = b + 80
	return a2
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = bQ
	goto E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9237(m, l0)
	a = m.M
	goto c
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bP == 0 {
		goto b
	}
	a1 = m.G1
	Fn9394(m)
	a = m.M
	Fn9226(m, a1+60370, c, a1+3054)
	a = m.M
	goto b
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		c = y
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
j:
	I = aJ
	aL = aK
k:
	switch I {
	case 0:
		goto F
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = 0
	aL = bN
	goto k
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		aI = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = bE
H:
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	aJ = 0
	aK = u
	goto j
I:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
e:
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u != 0 {
		goto G
	}
	c = 491
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if t != 0 {
		goto J
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 7252
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, an+67870, b+32)
	a = m.M
	c = 490
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = bu
	goto l
K:
	aJ = 1
	aK = z
	goto j
L:
	s = 489
	if e == 0 {
		c = s
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		c = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = s
	goto a
D:
	if l2 != 0 {
		goto K
	}
	c = 493
	goto a
C:
	if l2 != 0 {
		goto e
	}
	c = 490
	goto a
B:
	a5 = m.G5
	if l2 == a5 {
		goto M
	}
	K = 486
	if l2 == 0 {
		c = K
		goto a
	}
	a6 = m.G1
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+38801)
	a = m.M
	c = K
	goto a
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if h == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = L + 59568
		ba = m.G17
		bb = *(*int32)(unsafe.Add(a, uint32(ba)))
		bc = m.Env.PyErr_Format(m, bb, L+67870, b)
		a = m.M
		c = 487
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
N:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	A = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if A == 0 {
		c = 487
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	B = m.Env.PyObject_Size(m, A)
	a = m.M
	if B == -1 {
		c = 488
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 58141
		bg = m.G17
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		bi = m.Env.PyErr_Format(m, bh, R+67870, b+16)
		a = m.M
		c = 489
		goto a
	}
	bj = m.G5
	if l == bj {
		am = Q
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		T = B
		e = l
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	T = bk
	e = bm
O:
	n = m.Env.PyLong_FromSsize_t(m, T)
	a = m.M
	if n == 0 {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn == bo {
		goto P
	}
	i = 0
	Y = b + 68
	o = e
	Z = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	f = Fn9219(m, o, Y, Z)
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
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if f != 0 {
		goto R
	}
	c = 489
	goto a
P:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	i = D
	Y = b + 64
	o = C
	Z = 3
	goto Q
R:
	bq = m.G26
	if f == bq {
		goto s
	}
	br = m.G14
	if f == br {
		goto s
	}
	bs = m.G5
	if f != bs {
		goto U
	}
s:
	bt = m.G26
	aj = base.B2i32(f == bt)
	goto m
U:
	ag = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ag {
		aj = ag
		goto m
	}
	x = f
	y = 489
	goto i
J:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		g = t
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+20))
	g = bz
V:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = m.G32
	if bA == bB {
		goto W
	}
	at = b + 68
	j = 0
	au = -2147483646
	p = g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	q = Fn9219(m, p, at, au)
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
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	az = 490
	if q == 0 {
		c = az
		goto a
	}
	aA = Fn9392(m, l0, q, b+76)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aA == 1 {
		goto I
	}
	if aA != 0 {
		c = az
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto e
W:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	at = b + 64
	j = F
	au = 3
	p = E
	goto X
x:
	x = k
	y = 493
	goto i
aa:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		goto b
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aY + 1
	goto b
F:
	bG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if bG == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = m.Env.PyLong_FromSsize_t(m, bH)
	a = m.M
	if k == 0 {
		c = 493
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(bI)+24))
	if aM == 0 {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 46554
		bJ = m.G17
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, aN+67870, b+48)
		a = m.M
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = Fn9453(m, aM, bM, k)
	a = m.M
	if r == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aQ = Fn9392(m, l0, r, b+76)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if aQ == 1 {
		goto ab
	}
	if aQ != 0 {
		c = 493
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	I = 1
	goto k
ab:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn10302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bf, b, c, K, L, n, N, O, bg, D, E, P, Q, R, bh int32
	var bi, k, S, T, U, V, W, X, Y, Z, aa, ab, w, ac, x, bj int32
	var bk, bl, p, ad, bm, F, bn, t, ae, af, bo, bp, bq, ag, f, br int32
	var ah, bs, ai, bt, bu, l, y, aj, bv, bw, G, H, ak, al, am, an int32
	var s, u, ao, ap, bx, by, aq, z, ar, as, at, au, av, aw, bz, ax int32
	var bA, I, bB, ay, bC, bD, d, J, q, az, aA, e, aB, aC, g, bE int32
	var aD, bF, bG, aE, bH, bI, bJ, bK, aF, A, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, h, i, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, j, a2, v, B, a3, a4, a5, a6, a7, a8, a9, C, bL, bM int32
	var bN, ba, bb, bc, bd, be, r int32
	var bO int64
	_, _ = bl, bN
	o = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == o {
		r = o
		goto d
	}
	K = 1
	if K < l2 {
		goto D
	}
	L = K
E:
	n = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if n != 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		r = o
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		a9 = o
		goto i
	}
	r = o
d:
	m.G0 = b + 80
	return r
b:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	be = m.G1
	Fn10050(m, be+87006, 1609, be+1036)
	a = m.M
	r = o
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 107423
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+106803, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = a9
	goto d
F:
	bg = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto m
	}
	if l2 == 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
G:
	Q = 1
	if l2 < Q {
		goto I
	}
	R = Q
J:
	bh = m.G1
	bi = Fn10151(m, l3, l1+l2<<2, b+64, c, b+60, R, D, bh+87280, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto K
	}
	if 0 < l2 {
		p = k
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto L
	}
	T = l2
	U = S
M:
	if k == 0 {
		goto l
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto M
	}
	X = V
L:
	if uint32(l2+6) < 7 {
		p = k
		goto e
	}
	Y = X + -1
N:
	if k == 0 {
		goto l
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto N
	}
	p = k
e:
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[126])))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[127])))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, F, bn)
	a = m.M
	if t == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		f = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	f = t
n:
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[128])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto P
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	l = bt
Q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto R
	}
	if 1073741823 < y {
		goto o
	}
	aj = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = m.G32
	if bv == bw {
		goto S
	}
	s = 0
	u = l
	ao = -2147483646
	ap = b + 68
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	aq = 0
	z = Fn10034(m, u, ap, ao, aq)
	a = m.M
	if s == aq {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if z != 0 {
		goto U
	}
	j = 1610
a:
	a2 = m.G1
	Fn10050(m, a2+87006, j, a2+1036)
	a = m.M
	v = 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		r = v
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		r = v
		goto d
	}
	a9 = v
	goto i
D:
	L = l2
	goto E
m:
	if l2 < 1 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	p = w
	goto e
I:
	R = l2
	goto J
K:
	if k == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107423
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, x+106803, b)
	a = m.M
	goto b
O:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, af, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	j = 1610
	goto a
s:
	ag = Fn10053(m, F)
	a = m.M
	if ag != 0 {
		f = ag
		goto n
	}
	j = 1610
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
P:
	bu = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	l = bu
	goto Q
t:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	j = a1
	goto a
c:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if h == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		j = J
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		j = J
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	aZ = 1611
	if aY != 0 {
		j = aZ
		goto a
	}
	a0 = i
	a1 = aZ
	goto t
R:
	if y <= 1073741823 {
		goto Y
	}
	j = 1610
	goto a
S:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
Z:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	s = H
	u = G
	ao = 3
	ap = b + 64
	goto T
U:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[128])))
	bA = m.G78
	I = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ay == 0 {
		goto ab
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, I, ax)
	a = m.M
	d = bC
ac:
	J = 1611
	if d == 0 {
		j = J
		goto a
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q != 0 {
		goto ad
	}
	az = 0
	h = az
	i = az
	goto c
ab:
	bD = m.Env.PyObject_GetAttr(m, I, ax)
	a = m.M
	d = bD
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p
	e = m.Env.PyNumber_Add(m, q, n)
	a = m.M
	if e == 0 {
		h = 0
		i = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	g = m.Env.PyDict_Copy(m, c)
	a = m.M
	if g == 0 {
		h = e
		i = 0
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if aD == 0 {
		goto af
	}
	bF = m.G1
	bG = m.Env.Py_EnterRecursiveCall(m, bF+14034)
	a = m.M
	if bG != 0 {
		h = e
		i = g
		goto c
	}
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, e, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aE != 0 {
		A = aE
		goto y
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH != 0 {
		h = e
		i = g
		goto c
	}
	bI = m.G1
	bJ = m.G24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+53319)
	a = m.M
	h = e
	i = g
	goto c
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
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
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		v = aO
		goto q
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	v = aQ
	goto q
af:
	aF = m.Env.PyObject_Call(m, d, e, g)
	a = m.M
	if aF == 0 {
		h = e
		i = g
		goto c
	}
	A = aF
	goto y
Y:
	aR = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 1610
	if aR != 0 {
		j = aS
		goto a
	}
	a0 = f
	a1 = aS
	goto t
}
func Fn10421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, h, bH, E, b, aa, bI, bJ, bK, ab, H, ac, ad, bL, I, ae int32
	var F, af, ag, ah, bM, J, bN, y, ai, aj, bO, bP, bQ, ak, k, bR int32
	var al, bS, am, bT, bU, i, an, ao, p, bV, bW, ap, aq, ar, as, at int32
	var au, av, aw, q, bX, bY, K, L, ax, ay, az, aA, aB, z, r, aC int32
	var j, aD, aE, aF, aG, aH, aI, bZ, b0, b1, b2, aJ, aK, aL, aM, aN int32
	var b3, aO, b4, aP, b5, aQ, b6, b7, aR, aS, aT, s, t, u, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, b8, A, N, b9, c, ca, d, cb, cc, cd int32
	var ce, a2, cf, a3, O, a4, P, Q, a5, a6, R, a7, cg, B, a8, S int32
	var T, a9, ch, ba, U, v, ci, cj, ck, G, V, bb, W, bc, cl, bd int32
	var X, be, cm, bf, C, Y, cn, Z, co, e, bg, bh, cp, bi, f, bj int32
	var g, bk, bl, bm, bn, D, bo, bp, bq, br, l, n, o, bs, bt, bu int32
	var bv, bw, bx, by, cq, cr, w, bz, bA, cs, ct, bB, bC, bD, bE, x int32
	var bF int32
	_ = bK
	bG = m.G0
	h = bG - 32
	m.G0 = h
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bH != 0 {
		bF = 0
		goto H
	}
	if l2 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if b != 0 {
		goto I
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa + 98613
	bI = m.G43
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aa+10539, h+16)
	a = m.M
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b8 == 0 {
		goto J
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if N != 0 {
		goto K
	}
	c = 0
L:
	ca = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(ca)))
	if c == d {
		e = N
		goto M
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+84))
	if -1 < cc {
		goto h
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cd&64 == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	if -1 < a2 {
		goto r
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cf&64 == 0 {
		goto r
	}
	a3 = 1
	if c == d {
		B = a3
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if O == 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if 1 <= a4 {
		goto O
	}
	a8 = 0
P:
	Z = a8
s:
	if Z == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(A)+88))
	e = co
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bg
	if e != 0 {
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	l = bg
	n = bi
	o = cp
d:
	if o == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 49344
	cq = m.G6
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	w = m.Env.PyObject_CallFunction(m, cr, by+29060, h)
	a = m.M
	if w != 0 {
		goto R
	}
	if e == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA == 0 {
		bD = e
		goto t
	}
a:
	bE = m.G1
	Fn10331(m, bE+37159, 181, bE+2132)
	a = m.M
J:
	x = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10343(m, l0)
	a = m.M
	bF = x
H:
	m.G0 = h + 32
	return bF
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
S:
	H = b + 16
	ac = -1
T:
	ad = ac + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL <= ad {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
V:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = I
	if F == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	ah = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[130])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[131])))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bM, J, bN)
	a = m.M
	if y == 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		k = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
	k = y
u:
	bR = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[132])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if am == 0 {
		goto X
	}
	bT = m.T0[am].(func(*base.Module, int32, int32) int32)(m, k, al)
	a = m.M
	i = bT
Y:
	if i != 0 {
		goto Z
	}
	aS = k
	aT = 0
aa:
	s = aS
	t = aT
	u = 0
v:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if t == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	aR = 0
	aS = aR
	aT = aR
	goto aa
ab:
	b3 = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aO {
		goto ac
	}
	b4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b4))) = aO + 1
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = m.G26
	if 1073741823 < aP {
		x = b5
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	b6 = m.G26
	if aQ != 0 {
		x = b6
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b7 = m.G26
	x = b7
	goto e
p:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G32
	if bX == bY {
		goto ad
	}
	aB = -2147483647
	z = i
	r = 0
	aC = h + 28
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	j = Fn10323(m, z, aC, aB)
	a = m.M
	if r == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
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
	if j == 0 {
		goto o
	}
	bZ = m.G26
	if j == bZ {
		goto z
	}
	b0 = m.G14
	if j == b0 {
		goto z
	}
	b1 = m.G5
	if j != b1 {
		goto af
	}
z:
	b2 = m.G26
	aL = base.B2i32(j == b2)
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aL == 0 {
		H = H + 4
		ac = ad
		goto T
	}
	goto ab
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	au = m.G14
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		x = au
		goto e
	}
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	x = aw
	goto e
W:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto ah
	}
	bO = m.G20
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aj, bP)
	a = m.M
	if bQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	ak = Fn10324(m, J)
	a = m.M
	if ak == 0 {
		goto o
	}
	k = ak
	goto u
X:
	bU = m.Env.PyObject_GetAttr(m, k, al)
	a = m.M
	i = bU
	goto Y
Z:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto C
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	p = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = m.G33
	if bV != bW {
		goto ai
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		q = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	q = p
	goto p
ai:
	aq = m.Env.PyObject_Str(m, p)
	a = m.M
	if aq != 0 {
		q = aq
		goto p
	}
	ar = 0
	s = ar
	t = ar
	u = i
	goto v
ad:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
ak:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto D
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aB = 2
	z = K
	r = L
	aC = h + 24
	goto ae
af:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto ag
	}
	s = 0
	t = j
	u = aJ
	goto v
K:
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = b9
	goto L
h:
	cn = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	Z = cn
	goto s
r:
	if a2&67108864 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= S {
		goto al
	}
	Y = 0
E:
	Z = Y
	goto s
c:
	a8 = B
	goto P
N:
	R = c
am:
	if R == 0 {
		goto an
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if a7 != d {
		R = a7
		goto am
	}
	B = a3
	goto c
O:
	P = O + 16
	Q = a4 + -1
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	a6 = base.B2i32(a5 == d)
	if a5 == d {
		B = a6
		goto c
	}
	if Q != 0 {
		P = P + 4
		Q = Q + -1
		goto ao
	}
	B = a6
	goto c
an:
	cg = m.G23
	B = base.B2i32(d == cg)
	goto c
al:
	T = d + 16
	a9 = S
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if c == ch {
		goto aq
	}
	ba = a9 + -1
	if ba != 0 {
		T = T + 4
		a9 = ba
		goto ap
	}
	U = 0
ar:
	v = *(*int32)(unsafe.Add(a, uint32(d+16+U<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if ck&64 == 0 {
		goto f
	}
	G = 1
	if c == v {
		C = G
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bb < 1 {
		goto f
	}
	W = V + 16
	bc = bb
at:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if cl == v {
		C = G
		goto g
	}
	bd = bc + -1
	if bd == 0 {
		goto f
	}
	W = W + 4
	bc = bd
	goto at
aq:
	Y = 1
	goto E
g:
	Y = C
	goto E
au:
	C = 0
	goto g
f:
	bf = U + 1
	if bf != S {
		U = bf
		goto ar
	}
	goto au
as:
	X = c
av:
	if X == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if be != v {
		X = be
		goto av
	}
	C = G
	goto g
aw:
	cm = m.G23
	if v == cm {
		C = G
		goto g
	}
	goto f
Q:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bj + 1
ax:
	g = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if g == 0 {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
F:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
az:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+92))
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = e
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if g == 0 {
		l = f
		n = 0
		o = D
		goto d
	}
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		l = f
		n = g
		o = D
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		l = f
		n = g
		o = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	n = g
	o = D
	goto d
G:
	if g != 0 {
		goto aA
	}
	l = f
	n = 0
	o = D
	goto d
t:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto a
R:
	m.Env.PyException_SetCause(m, w, e)
	a = m.M
	cs = m.G6
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetObject(m, ct, w)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto a
	}
	bD = w
	goto t
}
func Fn11009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bM, d, b, bN, bO, ar, bP, bQ, bR, k, as, bS, bT, bU, J, bV int32
	var bW, at, au, K, bX, av, A, L, aw, ax, ay, bY, Z, h, l, bZ int32
	var az, b0, aa, aA, ab, aB, aC, ac, ad, x, aD, ae, aE, aF, b1, b2 int32
	var b3, y, aG, aH, aI, aJ, aK, aL, n, aM, aN, N, aO, aP, aQ, b4 int32
	var af, b5, B, aR, aS, b6, b7, b8, aT, c, b9, aU, ag, ca, aV, cb int32
	var cc, f, O, aW, cd, aX, ce, aY, cf, cg, e, aZ, a0, a1, ch, a2 int32
	var ah, ci, a3, cj, ck, g, cl, a4, cm, a5, cn, co, i, a6, a7, cp int32
	var a8, ai, cq, a9, cr, cs, o, ct, cu, aj, ak, ba, bb, bc, bd, be int32
	var p, z, bf, cv, q, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, P, bu, bv, al, am, an, ao, bw, bx, by, Q, C, D int32
	var E, F, G, H, I, R, S, T, U, V, W, X, bz, bA, r, s int32
	var t, u, v, w, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, j, ap int32
	var cw, bL, Y, aq int32
	_ = bU
	bM = m.G0
	d = bM - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bN {
	case 0:
		goto H
	case 1:
		goto I
	default:
		aq = 0
	}
o:
	m.G0 = d + 32
	return aq
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10773(m, l0)
	a = m.M
	aq = Y
	goto o
a:
	ap = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cw == ap {
		Y = ap
		goto b
	}
	bL = m.G1
	Fn10963(m)
	a = m.M
	Fn10762(m, bL+37159, j, bL+3421)
	a = m.M
	Y = ap
	goto b
c:
	if t == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if u == 0 {
		j = s
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		j = s
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		j = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = s
	goto a
p:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = R
	s = S
	t = U
	u = V
	v = W
	w = X
	goto c
d:
	if E == 0 {
		r = C
		s = D
		t = F
		u = G
		v = H
		w = I
		goto c
	}
	R = C
	S = D
	T = E
	U = F
	V = G
	W = H
	X = I
	goto p
q:
	Q = 0
	C = Q
	D = bw
	E = bx
	F = Q
	G = Q
	H = Q
	I = by
	goto d
j:
	bw = an
	bx = ao
	by = 0
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	if N == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	aQ = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[133])))
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[134])))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b4, af, b5)
	a = m.M
	if B == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		c = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aR + 1
	c = B
s:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[135])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto K
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ag, aU)
	a = m.M
	f = cb
L:
	O = 368
	aW = 0
	if f != 0 {
		goto M
	}
	aZ = 0
N:
	al = aZ
	am = 0
t:
	C = al
	D = O
	E = n
	F = aW
	G = 0
	H = am
	I = c
	goto d
e:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Y = aI
		goto b
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Y = aK
	goto b
v:
	aE = m.T0[ae].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aE != 0 {
		aL = aE
		n = x
		aM = aD
		aN = ae
		goto r
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		y = x
		goto e
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn10785(m, aF, b2)
	a = m.M
	if b3 != 0 {
		goto O
	}
	an = 369
	ao = x
	goto j
l:
	bZ = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z != bZ {
		goto P
	}
	if az <= l {
		y = h
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0+l<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		aC = aA
		ac = aa
		goto w
	}
	ad = aa
x:
	aL = ad
	n = h
	aM = l + 1
	aN = 0
	goto r
I:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	if l2 != 0 {
		goto Q
	}
	bw = 368
	bx = L
	by = aw
	goto q
H:
	bO = m.G5
	if l2 == bO {
		goto R
	}
	ar = 368
	if l2 == 0 {
		j = ar
		goto a
	}
	bP = m.G1
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+38801)
	a = m.M
	j = ar
	goto a
R:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		as = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = as + 98613
		bS = m.G43
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, as+10539, d)
		a = m.M
		j = 369
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G11
	if J == bV {
		goto S
	}
	bW = m.G13
	if J != bW {
		goto T
	}
S:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		Z = J
		h = k
		l = at
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
	Z = J
	h = k
	l = at
	goto l
T:
	K = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if K == 0 {
		j = 369
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if av != 0 {
		x = K
		aD = -1
		ae = av
		goto v
	}
	A = 0
	R = A
	S = 369
	T = K
	U = A
	V = A
	W = A
	X = A
	goto p
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ay != 0 {
		x = L
		aD = ax
		ae = ay
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Z = bY
	h = L
	l = ax
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto x
P:
	if az <= l {
		y = h
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h+l<<2+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto x
	}
	aC = aB
	ac = ab
	goto w
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = x
	goto e
y:
	an = 368
	ao = n
	goto j
J:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto U
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aS, b7)
	a = m.M
	if b8 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aT = Fn10769(m, af)
	a = m.M
	if aT == 0 {
		goto y
	}
	c = aT
	goto s
K:
	cc = m.Env.PyObject_GetAttr(m, ag, aU)
	a = m.M
	f = cc
	goto L
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[135])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto W
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, ah, a2)
	a = m.M
	g = cj
X:
	if g != 0 {
		goto Y
	}
	al = 0
	am = e
	goto t
M:
	cd = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[136])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aY == 0 {
		goto Z
	}
	cf = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, aX)
	a = m.M
	e = cf
aa:
	if e != 0 {
		goto V
	}
	aZ = f
	goto N
Z:
	cg = m.Env.PyObject_GetAttr(m, f, aX)
	a = m.M
	e = cg
	goto aa
W:
	ck = m.Env.PyObject_GetAttr(m, ah, a2)
	a = m.M
	g = ck
	goto X
Y:
	cl = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[135])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a5 == 0 {
		goto ab
	}
	cn = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	i = cn
ac:
	if i == 0 {
		al = g
		am = e
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cp = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[136])))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a9 == 0 {
		goto ad
	}
	cr = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ai, a8)
	a = m.M
	o = cr
ae:
	if o != 0 {
		goto af
	}
	C = 0
	D = O
	E = n
	F = aW
	G = i
	H = e
	I = c
	goto d
ab:
	co = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	i = co
	goto ac
ad:
	cs = m.Env.PyObject_GetAttr(m, ai, a8)
	a = m.M
	o = cs
	goto ae
af:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G32
	if ct == cu {
		goto ag
	}
	be = d + 16 | 4
	p = 0
	z = c
	bf = -2147483648
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	cv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[137])))
	if q == 0 {
		C = o
		D = O
		E = n
		F = p
		G = i
		H = e
		I = z
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ai:
	bh = m.Env.PyObject_Vectorcall(m, z, be, bf, q)
	a = m.M
	if p == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if bh == 0 {
		an = O
		ao = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aq = bh
	goto o
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + 1
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	be = d + 16
	p = ak
	z = aj
	bf = 1
	goto ah
}
func Fn11069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a8, b, a9, K, L, R, N, ba, bb, n, D, bc, bd, be, E int32
	var S, k, q, bf, bg, e, T, bh, U, bi, V, bj, F, bk, bl, bm int32
	var W, X, bn, r, Y, bo, bp, c, Z, aa, ab, ac, ad, bq, ae, br int32
	var af, bs, bt, f, ag, ah, ai, bu, bv, d, aj, O, ak, al, am, bw int32
	var an, bx, ao, by, bz, j, ap, bA, aq, bB, ar, bC, bD, as, G, at int32
	var bE, au, bF, av, H, aw, bG, ax, ay, o, bH, bI, az, aA, aB, aC int32
	var aD, aE, aF, p, aG, bJ, w, bK, bL, bM, bN, bO, x, aH, aI, bP int32
	var bQ, aJ, aK, aL, bR, aM, bS, aN, aO, y, I, aP, aQ, bT, aR, bU int32
	var bV, s, t, u, v, aS, aT, aU, aV, aW, aX, g, h, i, aY, z int32
	var A, B, aZ, a0, a1, a2, a3, a4, l, J, a5, a6, a7, C int32
	var bW, P int64
	_, _, _ = be, bm, bH
	Q = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a9 = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == Q {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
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
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 50709
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 107423
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, F+106803, b)
	a = m.M
b:
	a7 = m.G1
	Fn10762(m, a7+50681, 852, a7+3421)
	a = m.M
	C = 0
d:
	m.G0 = b + 64
	return C
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		C = l
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		C = l
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		C = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = l
	goto d
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if z == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if A == 0 {
		l = B
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		l = B
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		l = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = B
	goto c
a:
	aY = m.G1
	Fn10762(m, aY+50681, i, aY+3421)
	a = m.M
	z = g
	A = h
	B = 0
	goto l
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	g = aU
	h = aV
	i = aX
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		g = s
		h = t
		i = v
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		g = s
		h = t
		i = v
		goto a
	}
	aU = s
	aV = t
	aW = u
	aX = v
	goto n
g:
	I = 860
	aP = m.G1
	Fn10762(m, aP+35592, I, aP+3421)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	bT = m.G9
	if 1073741823 < aQ {
		s = c
		t = d
		u = bT
		v = I
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	bU = m.G9
	if aR != 0 {
		s = c
		t = d
		u = bU
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bV = m.G9
	s = c
	t = d
	u = bV
	v = I
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
z:
	bJ = m.G2
	w = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	x = Fn10962(m, bK, bJ+6121, bL, p, bM, bN, bO)
	a = m.M
	if x == 0 {
		y = p
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[148])))
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto q
	}
	bR = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM
	if aM != 0 {
		goto q
	}
	bS = m.G9
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aK != 0 {
		z = c
		A = d
		B = aK
		goto l
	}
	g = c
	h = d
	i = 860
	goto a
A:
	aF = m.G1
	Fn10762(m, aF+50681, 854, aF+3421)
	a = m.M
	l = q
	goto c
s:
	if r != 0 {
		goto B
	}
	Y = 0
	s = Y
	t = Y
	u = e
	v = 856
	goto e
C:
	bn = m.Env.PyObject_GetAttr(m, k, U)
	a = m.M
	r = bn
	goto s
D:
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	q = 0
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[139])))
	e = Fn10747(m, bg, q, q, q, q)
	a = m.M
	if e == q {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
E:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[140])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if V == 0 {
		goto C
	}
	bj = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	r = bj
	goto s
j:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	k = E
	goto h
k:
	N = 0
	ba = m.G1
	bb = Fn10951(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, ba+50709, N)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < N {
		goto D
	}
	if l2 != 0 {
		k = n
		goto h
	}
	if n != 0 {
		k = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 50709
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 107423
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, D+106803, b+32)
	a = m.M
	goto b
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	ad = 0
	if c == 0 {
		g = 0
		h = ad
		i = 856
		goto a
	}
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[140])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto H
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = bs
I:
	ag = 857
	if f == 0 {
		g = c
		h = ad
		i = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
J:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	O = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		al = O
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
K:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if d != 0 {
		goto L
	}
	g = c
	h = 0
	i = ag
	goto a
H:
	bt = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bt
	goto I
L:
	bw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[149])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ao == 0 {
		goto M
	}
	by = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	j = by
N:
	ap = 858
	if j == 0 {
		g = c
		h = d
		i = ap
		goto a
	}
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[149])))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ar == 0 {
		goto O
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, k, aq, j)
	a = m.M
	as = bC
P:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if as < 0 {
		goto Q
	}
	if 1073741823 < G {
		goto v
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bE = m.G9
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < au {
		goto R
	}
	bF = m.G9
	*(*int32)(unsafe.Add(a, uint32(bF))) = au + 1
R:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[150])))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[151])))
	if aw < 1 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bG != 28 {
		goto w
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[151]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+1019348+ay<<2)+3976))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(o))) = P
	bH = m.Env.PyObject_Init(m, o, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
	goto o
M:
	bz = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	j = bz
	goto N
O:
	bD = m.Env.PyObject_SetAttr(m, k, aq, j)
	a = m.M
	as = bD
	goto P
Q:
	if 1073741823 < G {
		g = c
		h = d
		i = ap
		goto a
	}
	aD = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	aE = 858
	if aD != 0 {
		g = c
		h = d
		i = aE
		goto a
	}
	aU = c
	aV = d
	aW = j
	aX = aE
	goto n
w:
	bI = *(*int32)(unsafe.Add(a, uint32(H)+152))
	az = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if az != 0 {
		p = az
		goto o
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		y = aA
		goto g
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	y = aC
	goto g
}
func Fn12216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a3, b, a4, F, G, P, a5, a6, j, B, a7, a8, a9, C, Q int32
	var c, ba, R, bb, S, bc, D, bd, be, bf, T, U, bg, f, V, bh int32
	var H, bi, v, W, X, bj, bk, bl, Y, g, bm, bn, I, J, Z, aa int32
	var ab, ac, w, ad, n, ae, bo, bp, o, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, bq, ap, br, aq, bs, bt, e, ar, bu, K, bv, x, as int32
	var at, bw, bx, by, au, h, bz, bA, L, N, av, aw, ax, ay, y, az int32
	var p, aA, bB, bC, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, bD, aN, bE, aO, bF, bG, d, bH, bI, bJ, bK, aP, aQ, aR, aS int32
	var aT, bL, bM, z, aU, r, s, k, aV, aW, t, u, aX, aY, l, aZ int32
	var i, E, a0, a1, a2, A int32
	var bN int64
	_, _ = a9, bf
	O = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	a4 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == O {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 54689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107423
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+106803, b)
	a = m.M
a:
	a2 = m.G1
	Fn11819(m, a2+54667, 1551, a2+1278)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
l:
	if f != 0 {
		goto E
	}
	l = 1561
b:
	aZ = m.G1
	Fn11819(m, aZ+54667, l, aZ+1278)
	a = m.M
	i = 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		A = i
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		A = i
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		A = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	A = i
	goto c
F:
	bg = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = bg
	goto l
G:
	if j == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[153])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if S == 0 {
		goto F
	}
	bc = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = bc
	goto l
j:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto f
k:
	a5 = m.G1
	a6 = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, F, a5+54689)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 54689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107423
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+106803, b+32)
	a = m.M
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
E:
	V = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if v == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		g = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	g = v
m:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = m.G32
	if bm == bn {
		goto K
	}
	w = g
	ad = b + 60
	n = 0
	ae = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	o = Fn11812(m, w, ad, ae)
	a = m.M
	if n == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	aj = 1561
	if o != 0 {
		goto M
	}
	r = aj
	s = 0
	k = f
e:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if s == 0 {
		l = r
		goto b
	}
	t = r
	u = s
h:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		l = t
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		l = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto b
p:
	r = 1561
	s = 0
	k = f
	goto e
J:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto N
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, X, bk)
	a = m.M
	if bl == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Y = Fn11826(m, H)
	a = m.M
	if Y == 0 {
		goto p
	}
	g = Y
	goto m
K:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
O:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	w = I
	ad = b + 56
	n = J
	ae = 2
	goto L
M:
	ak = m.Env.PySequence_Contains(m, o, f)
	a = m.M
	if ak < 0 {
		r = aj
		s = o
		k = f
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if ak != 1 {
		goto t
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[157])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto Q
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	e = bs
R:
	if e != 0 {
		goto S
	}
	l = 1562
	goto b
t:
	bD = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[158])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aO == 0 {
		goto T
	}
	bF = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	d = bF
U:
	if d != 0 {
		goto V
	}
	l = 1563
	goto b
Q:
	bt = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	e = bt
	goto R
S:
	ar = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[154])))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[155])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if x == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		h = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
	h = x
u:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = m.G32
	if bz == bA {
		goto X
	}
	y = h
	az = b + 60
	p = 0
	aA = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	q = Fn11812(m, y, az, aA)
	a = m.M
	if p == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if q != 0 {
		goto Z
	}
	t = 1562
	u = e
	goto h
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, at, bx)
	a = m.M
	if by != 0 {
		goto aa
	}
	t = 1562
	u = e
	goto h
w:
	au = Fn11826(m, K)
	a = m.M
	if au != 0 {
		h = au
		goto u
	}
	t = 1562
	u = e
	goto h
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
X:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	y = L
	az = b + 56
	p = N
	aA = 2
	goto Y
Z:
	aF = m.Env.PySequence_Contains(m, q, e)
	a = m.M
	if !(0 <= aF) {
		r = 1562
		s = e
		k = q
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if aF != 1 {
		goto t
	}
	aK = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		i = aK
		goto d
	}
	aM = m.G14
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	i = aM
	goto d
T:
	bG = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	d = bG
	goto U
V:
	bH = m.G26
	if d == bH {
		goto A
	}
	bI = m.G14
	if d == bI {
		goto A
	}
	bJ = m.G5
	if d != bJ {
		goto ad
	}
A:
	bK = m.G26
	aR = base.B2i32(d == bK)
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	bL = m.G26
	bM = m.G14
	if aR != 0 {
		goto af
	}
	z = bL
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		i = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aU + 1
	i = z
	goto d
ad:
	aP = 0
	aQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aP <= aQ {
		aR = aQ
		goto ae
	}
	r = 1563
	s = aP
	k = d
	goto e
af:
	z = bM
	goto ag
}
func Fn12224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, u, P, z, Q, A, R, aT, aU, B, S, C, T int32
	var v, aV, aW, aX, aY, aZ, U, D, E, V, a0, W, X, F, i, j int32
	var a1, a2, a3, a4, Y, a5, Z, c, k, a6, aa, a7, a8, e, ab, ac int32
	var a9, ba, d, ad, G, ae, af, ag, bb, bc, bd, be, ah, ai, aj, ak int32
	var bf, H, bg, al, bh, bi, bj, bk, l, o, bl, bm, p, am, an, I int32
	var ao, ap, aq, bn, J, ar, bo, bp, h, bq, as, br, bs, bt, bu, n int32
	var bv, bw, q, at, au, K, av, aw, ax, r, ay, az, aA, bx, aB, by int32
	var bz, L, bA, bB, aC, bC, aD, bD, bE, bF, bG, N, aE, aF, aG, f int32
	var aH, g, aI, aJ, aK, aL, s, w, bH, bI, bJ, x, aM, aN, y, aO int32
	var aP, aQ, t int32
	var bK int64
	_, _ = aX, bJ
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+106803, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn11819(m, aQ+12368, 1761, aQ+1278)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 12386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29060
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, w+106803, b+32)
	a = m.M
	goto d
z:
	s = i + 2
	goto b
A:
	s = i + 3
	goto b
g:
	a5 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[161])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aa == 0 {
		goto B
	}
	a7 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, k, Z)
	a = m.M
	e = a7
C:
	ab = 1777
	if e == 0 {
		f = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	G = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		af = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto j
	}
	af = ae
E:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if d == 0 {
		f = ab
		goto a
	}
	bb = m.G26
	if d == bb {
		goto m
	}
	bc = m.G14
	if d == bc {
		goto m
	}
	bd = m.G5
	if d != bd {
		goto F
	}
m:
	be = m.G26
	ai = base.B2i32(d == be)
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if ai != 0 {
		goto H
	}
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[163])))
	bg = m.G5
	if H == bg {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+84))
	bi = m.G33
	if al == bi {
		goto o
	}
	if bh&268435456 == 0 {
		goto o
	}
I:
	bj = m.Env.PyNumber_Remainder(m, H, c)
	a = m.M
	l = bj
J:
	o = 1778
	if l == 0 {
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bl = m.G34
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = Fn11812(m, bm, b+68, -2147483647)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if p == 0 {
		f = o
		goto a
	}
	I = 0
	Fn11853(m, p, I, I, I)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		f = o
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = o
a:
	aH = m.G1
	Fn11819(m, aH+12368, f, aH+1278)
	a = m.M
K:
	g = 0
c:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if c == 0 {
		t = g
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		t = g
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		t = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = g
	goto f
r:
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	V = U
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		s = D
		goto b
	}
	W = D + 1
	X = V + -1
	if X != 0 {
		D = W
		E = E + 4
		V = X
		goto M
	}
	F = W
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = F
	j = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		s = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	s = i + 1
	goto b
w:
	aY = m.G1
	aZ = Fn12005(m, l3, P, b+64, b+56, l2, u, aY+12386)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn12005(m, l3, P, b+64, b+56, l2, u, aT+12386)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto N
	}
	goto g
B:
	a8 = m.Env.PyObject_GetAttr(m, k, Z)
	a = m.M
	e = a8
	goto C
T:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aG = m.G1
	Fn11819(m, aG+12368, 1777, aG+1278)
	a = m.M
	goto K
F:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto T
	}
	ai = ah
	goto G
H:
	aq = m.Env.PyObject_Size(m, c)
	a = m.M
	if aq != -1 {
		goto U
	}
	f = 1781
	goto a
o:
	bk = m.Env.PyUnicode_Format(m, H, c)
	a = m.M
	l = bk
	goto J
U:
	if aq < 5 {
		goto V
	}
	bn = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[164])))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		h = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[164])))
	h = bp
W:
	bq = m.G5
	if h == bq {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)+84))
	bs = m.G33
	if as == bs {
		goto t
	}
	if br&268435456 == 0 {
		goto t
	}
X:
	bt = m.Env.PyNumber_Remainder(m, h, c)
	a = m.M
	n = bt
Y:
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bv = m.G34
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	q = Fn11812(m, bw, b+68, -2147483647)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if q == 0 {
		goto h
	}
	K = 0
	Fn11853(m, q, K, K, K)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ax = m.G1
	Fn11819(m, ax+12368, 1783, ax+1278)
	a = m.M
	r = 0
	if h == r {
		g = r
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		g = r
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		g = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	aB = b + 68
	by = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[166])))
	bz = m.G27
	L = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if by != L {
		goto Z
	}
	aC = 24
aa:
	bC = m.G27
	aD = *(*int32)(unsafe.Add(a, uint32(bC+aC)))
	if aD == 0 {
		goto v
	}
	bD = m.G27
	bE = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, bD, aB, -2147483646, 0)
	a = m.M
	N = bE
ab:
	if N != 0 {
		g = N
		goto c
	}
	f = 1785
	goto a
t:
	bu = m.Env.PyUnicode_Format(m, h, c)
	a = m.M
	n = bu
	goto Y
v:
	bF = m.G27
	bG = m.Env.PyObject_VectorcallDict(m, bF, aB, int32(-2147483646), int32(0))
	a = m.M
	N = bG
	goto ab
Z:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bA&8 == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)+28))
	aC = bB
	goto aa
}
func Fn12270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bf, b, c, bg, bh, ad, J, bi, bj, bk, bl, ae, K, bm, af int32
	var bn, bo, e, bp, bq, ag, ah, ai, br, L, y, aj, z, ak, bs, al int32
	var N, bt, am, bu, bv, d, bw, bx, O, an, ao, P, A, Q, ap, j int32
	var aq, by, bz, p, R, ar, as, at, bA, bB, bC, bD, bE, bF, bG, bH int32
	var au, S, bI, T, av, aw, ax, bJ, q, n, k, ay, bK, bL, r, U int32
	var az, aA, aB, bM, bN, bO, bP, bQ, bR, bS, bT, aC, aD, bU, s, t int32
	var aE, bV, bW, bX, V, bY, bZ, aF, b0, aG, b1, b2, b3, b4, o, aH int32
	var aI, aJ, aK, W, B, u, b5, C, aL, aM, f, w, x, aN, b6, b7 int32
	var b8, aO, b9, ca, aP, cb, cc, X, D, aQ, aR, v, aS, cd, ce, cf int32
	var aT, Y, aU, aV, E, aW, aX, aY, aZ, a0, a1, a2, Z, a3, F, G int32
	var g, h, i, H, a4, a5, a6, a7, a8, a9, l, aa, cg, ba, I, ab int32
	var ch, ci, bb, bc, cj, ck, bd, be int64
	var cl, cm float64
	ac = 0
	bf = m.G0
	b = bf - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bg {
	case 0:
		goto A
	case 1:
		goto B
	default:
		ab = ac
	}
p:
	m.G0 = b + 16
	return ab
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11830(m, l0)
	a = m.M
	ab = I
	goto p
a:
	aa = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == aa {
		I = aa
		goto e
	}
	ba = m.G1
	Fn12027(m)
	a = m.M
	Fn11819(m, ba+15415, l, ba+1278)
	a = m.M
	I = aa
	goto e
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		l = g
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		l = g
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = g
	goto a
f:
	g = F
	h = G
	i = 0
	goto b
j:
	a3 = 0
	g = Z
	h = a3
	i = a3
	goto b
g:
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if x != 0 {
		goto C
	}
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto q
	}
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = Fn11842(m, aN, b7)
	a = m.M
	if b8 != 0 {
		goto D
	}
	g = 2355
	h = 0
	i = f
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = m.G27
	bL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[167])))
	if ay != bK {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if U&1 == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		t = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	t = r
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aE = b + 4
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[166])))
	bX = m.G41
	V = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bW != V {
		goto G
	}
	aF = 24
H:
	b0 = m.G41
	aG = *(*int32)(unsafe.Add(a, uint32(b0+aF)))
	if aG == 0 {
		goto s
	}
	b1 = m.G41
	b2 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b1, aE, -2147483646, 0)
	a = m.M
	o = b2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	W = 2355
	B = 0
	if o == B {
		F = W
		G = B
		goto f
	}
	u = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if u == 0 {
		F = W
		G = B
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	if C == 0 {
		g = W
		h = B
		i = u
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		f = u
		w = C
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		f = u
		w = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = u
	w = C
	goto g
c:
	if q != 0 {
		n = q
		goto k
	}
	Z = 2355
	goto j
J:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as != 0 {
		goto K
	}
	ax = aw
L:
	bJ = m.Env.PyLong_FromLong(m, ax+1)
	a = m.M
	q = bJ
	goto c
M:
	T = 2354
	if 1073741823 < P {
		l = T
		goto a
	}
	av = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = T
	goto a
B:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	if l2 == S {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = au
	w = bI
	goto g
A:
	bh = m.G5
	if l2 == bh {
		goto O
	}
	ad = 2346
	J = 0
	if l2 == J {
		F = ad
		G = J
		goto f
	}
	bi = m.G1
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+38801)
	a = m.M
	F = ad
	G = J
	goto f
O:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[153])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto P
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, K, ae)
	a = m.M
	e = bn
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto R
	}
	l = 2353
	goto a
P:
	bo = m.Env.PyObject_GetAttr(m, K, ae)
	a = m.M
	e = bo
	goto Q
R:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G27
	if bp != bq {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag <= 1073741823 {
		goto T
	}
	z = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[157])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == ak {
		goto U
	}
	bu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, N, al)
	a = m.M
	d = bu
V:
	if d != 0 {
		goto W
	}
	Z = 2354
	goto j
v:
	if 1073741823 < L {
		z = y
		goto l
	}
	aj = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		z = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = y
	goto l
S:
	ai = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ai != 0 {
		goto X
	}
	Z = 2353
	goto j
T:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	L = ah
	y = e
	goto v
X:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	L = br
	y = ai
	goto v
U:
	bv = m.Env.PyObject_GetAttr(m, N, al)
	a = m.M
	d = bv
	goto V
W:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G27
	if bw != bx {
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O <= 1073741823 {
		goto Z
	}
	A = O
	Q = d
w:
	if 1073741823 < A {
		goto x
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = m.G27
	bz = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[167])))
	if aq != by {
		goto aa
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&1 == 0 {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		n = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	n = p
	goto k
Y:
	ao = m.Env.PyNumber_Long(m, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == 0 {
		goto M
	}
	A = P
	Q = ao
	goto w
Z:
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	A = an
	Q = d
	goto w
aa:
	bF = m.G25
	if aq != bF {
		goto ac
	}
	cl = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_add(cl, float64(1)))
	a = m.M
	q = bG
	goto c
ab:
	as = R & 2
	at = int32(uint32(R) >> 3)
	if at == 1 {
		goto J
	}
	if at != 2 {
		goto ad
	}
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bb = ch<<30 | ci
	if as != 0 {
		goto ae
	}
	bc = bb
af:
	bA = m.Env.PyLong_FromLongLong(m, bc+1)
	a = m.M
	q = bA
	goto c
ad:
	bB = m.G27
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	q = bE
	goto c
ae:
	bc = 0 - bb
	goto af
ac:
	bH = m.Env.PyNumber_Add(m, j, p)
	a = m.M
	q = bH
	goto c
N:
	g = 2356
	h = S
	i = au
	goto b
K:
	ax = 0 - aw
	goto L
d:
	if s != 0 {
		t = s
		goto r
	}
	g = 2355
	h = n
	i = 0
	goto b
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aA != 0 {
		goto ah
	}
	aD = aC
ai:
	bU = m.Env.PyLong_FromLong(m, aD+1)
	a = m.M
	s = bU
	goto d
E:
	bR = m.G25
	if ay != bR {
		goto aj
	}
	cm = *(*float64)(unsafe.Add(a, uint32(k)+8))
	bS = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(1)))
	a = m.M
	s = bS
	goto d
F:
	aA = U & 2
	aB = int32(uint32(U) >> 3)
	if aB == 1 {
		goto ag
	}
	if aB != 2 {
		goto ak
	}
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	bd = cj<<30 | ck
	if aA != 0 {
		goto al
	}
	be = bd
am:
	bM = m.Env.PyLong_FromLongLong(m, be+1)
	a = m.M
	s = bM
	goto d
ak:
	bN = m.G27
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, k, r)
	a = m.M
	s = bQ
	goto d
al:
	be = 0 - bd
	goto am
aj:
	bT = m.Env.PyNumber_Add(m, k, r)
	a = m.M
	s = bT
	goto d
ah:
	aD = 0 - aC
	goto ai
s:
	b3 = m.G41
	b4 = m.Env.PyObject_VectorcallDict(m, b3, aE, int32(-2147483646), int32(0))
	a = m.M
	o = b4
	goto I
G:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if bY&8 == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+28))
	aF = bZ
	goto H
q:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		I = a0
		goto e
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	I = a2
	goto e
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	aO = m.G5
	if x == aO {
		X = aO
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = m.G27
	if b9 == ca {
		X = x
		goto m
	}
	aP = 0
	cb = Fn12135(m, b+12)
	a = m.M
	if aP <= cb {
		goto an
	}
	g = 2355
	h = aP
	i = f
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	if D == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aT = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cf, b, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if Y != 0 {
		goto ap
	}
	g = 2356
	h = aT
	i = f
	goto b
an:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = cc
	goto m
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ab = Y
	goto p
}
func Fn12546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aQ, d, aR, A, B, S, aS, aT, n, v, aU, aV, aW, w, T int32
	var c, U, x, V, aX, W, X, i, aY, y, aZ, a0, a1, Y, Z, C int32
	var a2, aa, ab, ac, ad, ae, af, b, a3, ag, a4, ah, a5, a6, D, h int32
	var a7, ai, a8, aj, a9, ba, E, bb, ak, bc, al, bd, be, F, am, bf int32
	var G, bg, q, an, ao, bh, bi, bj, ap, j, bk, aq, bl, ar, bm, bn int32
	var H, as, at, bo, au, bp, av, bq, br, I, bs, aw, bt, ax, bu, bv int32
	var J, bw, ay, bx, az, by, bz, K, bA, aA, bB, aB, bC, bD, L, bE int32
	var aC, bF, aD, bG, bH, N, bI, aE, bJ, aF, bK, bL, O, bM, aG, bN int32
	var aH, bO, bP, P, bQ, aI, bR, aJ, bS, bT, Q, r, bU, bV, bW, bX int32
	var aK, s, bY, bZ, b0, b1, k, t, e, f, g, aL, l, o, aM, aN int32
	var z, aO, aP, u int32
	var b2, p int64
	_, _, _ = aW, aY, a1
	R = 0
	aQ = m.G0
	d = aQ - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
	aR = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = b2
	if l3 == R {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 42018
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 107423
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+106803, d)
	a = m.M
b:
	af = m.G1
	Fn12490(m, af+42005, 15, af+2304)
	a = m.M
	u = 0
d:
	m.G0 = d + 80
	return u
c:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if z == 0 {
		u = l
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		u = l
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		u = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = l
	goto d
a:
	Fn12480(m, g)
	a = m.M
	aL = m.G1
	Fn12490(m, aL+42005, e, aL+2304)
	a = m.M
	l = 0
	o = f
	goto c
i:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[172])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto p
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	D = a5
q:
	h = 0
	if D != 0 {
		goto r
	}
	e = 16
	f = b
	g = h
	goto a
j:
	C = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aa = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, x, C)
	a = m.M
	if aa != 0 {
		b = aa
		goto i
	}
	ab = 15
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		e = ab
		f = ac
		g = C
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	e = ab
	f = ae
	g = C
	goto a
s:
	if n == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
e:
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
	if V < 1 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aX != 60 {
		goto j
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[171]))) = X
	i = *(*int32)(unsafe.Add(a, uint32(W+1033876+X<<2)+472))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	aY = m.Env.PyObject_Init(m, i, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
	goto i
f:
	if l2 != 1 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = w
	c = w
	goto e
g:
	aS = m.G1
	aT = Fn12547(m, l3, l1+l2<<2, d+64, d+76, l2, A, aS+42018)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aT < 0 {
		goto s
	}
	if l2 != 0 {
		c = n
		goto e
	}
	if n != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v + 42018
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v + 107423
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+106803, d+32)
	a = m.M
	goto b
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
	goto g
p:
	a6 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	D = a6
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[173])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto v
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	E = a9
w:
	if E != 0 {
		goto x
	}
	e = 17
	f = b
	g = h
	goto a
v:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	E = ba
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	bb = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if al == 0 {
		goto y
	}
	bd = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	F = bd
z:
	if F != 0 {
		goto A
	}
	e = 18
	f = b
	g = h
	goto a
y:
	be = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	F = be
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	am = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[176])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if q == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		j = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
	j = q
k:
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[177])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto C
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, j, aq)
	a = m.M
	H = bm
D:
	if H != 0 {
		goto E
	}
	e = 19
	f = b
	g = j
	goto a
B:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bh = m.G20
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ao, bi)
	a = m.M
	if bj != 0 {
		goto F
	}
	e = 19
	f = b
	g = h
	goto a
l:
	ap = Fn12500(m, G)
	a = m.M
	if ap != 0 {
		j = ap
		goto k
	}
	e = 19
	f = b
	g = h
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
C:
	bn = m.Env.PyObject_GetAttr(m, j, aq)
	a = m.M
	H = bn
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[178])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto G
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	I = bq
H:
	if I != 0 {
		goto I
	}
	e = 20
	f = b
	g = h
	goto a
G:
	br = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	I = br
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[179])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto J
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	J = bu
K:
	if J != 0 {
		goto L
	}
	e = 21
	f = b
	g = h
	goto a
J:
	bv = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	J = bv
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	bw = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[180])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if az == 0 {
		goto M
	}
	by = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	K = by
N:
	if K != 0 {
		goto O
	}
	e = 22
	f = b
	g = h
	goto a
M:
	bz = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	K = bz
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[181])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aB == 0 {
		goto P
	}
	bC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	L = bC
Q:
	if L != 0 {
		goto R
	}
	e = 23
	f = b
	g = h
	goto a
P:
	bD = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	L = bD
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	bE = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[182])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aD == 0 {
		goto S
	}
	bG = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	N = bG
T:
	if N != 0 {
		goto U
	}
	e = 24
	f = b
	g = h
	goto a
S:
	bH = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	N = bH
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[183])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto V
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	O = bK
W:
	if O != 0 {
		goto X
	}
	e = 25
	f = b
	g = h
	goto a
V:
	bL = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	O = bL
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[184])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aH == 0 {
		goto Y
	}
	bO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	P = bO
Z:
	if P != 0 {
		goto aa
	}
	e = 26
	f = b
	g = h
	goto a
Y:
	bP = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	P = bP
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bQ = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[185])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aJ == 0 {
		goto ab
	}
	bS = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	Q = bS
ac:
	if Q != 0 {
		goto ad
	}
	e = 27
	f = b
	g = h
	goto a
ab:
	bT = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	Q = bT
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	r = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	aK = Fn12496(m, r+907768, bU, b, bV, bW, bX)
	a = m.M
	if aK == 0 {
		e = 29
		f = b
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	s = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	k = Fn12496(m, s+907784, bY, b, bZ, b0, b1)
	a = m.M
	if k == 0 {
		e = 66
		f = b
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= t {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	if t == 1073741823 {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		l = k
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	o = b
	goto c
}
