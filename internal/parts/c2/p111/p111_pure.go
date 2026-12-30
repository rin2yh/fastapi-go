//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p110"
	"unsafe"
)

func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, bc, b, S, T, h, U, E, F, V, G, W, H, X, Y, Z int32
	var bd, be, aa, ab, I, J, bf, K, L, n, o, bg, bh, bi, bj, ac int32
	var N, ad, O, ae, P, af, s, bk, bl, bm, bn, Q, c, ag, ah, ai int32
	var aj, ak, al, bo, bp, t, am, an, ao, ap, aq, bq, R, br, p, ar int32
	var as, bs, bt, bu, at, f, bv, au, bw, av, bx, by, d, aw, ax, k int32
	var ay, e, az, aA, bz, aB, bA, bB, aC, bC, bD, bE, bF, aD, aE, u int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, v, aO, aP, i, aQ, aR, w int32
	var aS, aT, g, aU, bG, j, l, aV, aW, x, aX, aY, y, aZ, a0, a1 int32
	var a2, q, z, bH, bI, bJ, A, a3, a4, B, a5, a6, C, a7, a8, a9 int32
	var ba, bb, r int32
	var bK, bL int64
	_, _ = bm, bJ
	D = 0
	bc = m.G0
	b = bc - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = 3
	if S < l2 {
		goto D
	}
	T = S
E:
	h = m.Env.PyTuple_FromArray(m, l1+12, T+-3)
	a = m.M
	if h == 0 {
		r = D
		goto b
	}
	U = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto o
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
H:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
F:
	Y = 3
	if l2 < Y {
		goto L
	}
	Z = Y
M:
	bd = m.G1
	be = Fn1090(m, l3, l1+l2<<2, b+64, b+80, Z, E, bd+67381)
	a = m.M
	if be < 0 {
		goto o
	}
	if 2 < l2 {
		goto c
	}
	aa = 3
	ab = l2 & aa
	if ab == aa {
		L = l2
		goto N
	}
	I = b + 80 + l2<<2
	J = 0
O:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if bf == 0 {
		goto P
	}
	K = J + 1
	if ab^K != 3 {
		I = I + 4
		J = K
		goto O
	}
	L = l2 + K
N:
	if uint32(l2) < 3 {
		goto c
	}
	n = L
	o = b + 80 + L<<2
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if bg == 0 {
		q = n
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bh != 0 {
		goto R
	}
	q = n + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67381
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, z+124398, b+32)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bb = m.G1
	Fn992(m, bb+67347, 37, bb+4056)
	a = m.M
	r = D
b:
	m.G0 = b + 96
	return r
D:
	T = l2
	goto E
S:
	q = n + 2
	goto d
T:
	q = n + 3
	goto d
P:
	q = l2 + J
	goto d
c:
	bn = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bn == c {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = m.Env.PySequence_Contains(m, c, ag)
	a = m.M
	if 0 <= ah {
		goto U
	}
	g = 45
a:
	aU = m.G1
	Fn992(m, aU+67347, g, aU+4056)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = bG
	l = 0
g:
	if j == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a1 {
		r = l
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		r = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = l
	goto b
n:
	if l2 < 3 {
		goto V
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto c
L:
	Z = l2
	goto M
R:
	bi = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bi == 0 {
		goto S
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bj == 0 {
		goto T
	}
	ac = n + 4
	if ac != 3 {
		n = ac
		o = o + 16
		goto Q
	}
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 67381
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, s+124398, b)
	a = m.M
	goto e
f:
	aq = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bq, R, br)
	a = m.M
	if p == 0 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		f = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	f = p
q:
	bv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if av == 0 {
		goto aa
	}
	bx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	d = bx
ab:
	if d == 0 {
		v = f
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	e = m.Env.PyNumber_Add(m, k, h)
	a = m.M
	if e == 0 {
		v = k
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if aB == 0 {
		goto ad
	}
	bA = m.G1
	bB = m.Env.Py_EnterRecursiveCall(m, bA+12755)
	a = m.M
	if bB != 0 {
		i = e
		goto h
	}
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, d, e, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aC != 0 {
		u = aC
		goto v
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC != 0 {
		i = e
		goto h
	}
	bD = m.G1
	bE = m.G20
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+51292)
	a = m.M
	i = e
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	w = 48
	if i == 0 {
		g = w
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		g = w
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = w
	goto a
U:
	if ah != 1 {
		goto ae
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		j = c
		l = ai
		goto g
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	j = c
	l = ak
	goto g
ae:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if t == 0 {
		g = 47
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
Z:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto y
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, as, bt)
	a = m.M
	if bu != 0 {
		goto ag
	}
	g = 48
	goto a
y:
	at = Fn995(m, R)
	a = m.M
	if at != 0 {
		f = at
		goto q
	}
	g = 48
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aa:
	by = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	d = by
	goto ab
ah:
	g = 48
	goto a
t:
	i = 0
	goto h
r:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if d == 0 {
		goto ah
	}
	goto t
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		j = c
		l = aL
		goto g
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	j = c
	l = aN
	goto g
ad:
	aD = 0
	aE = m.Env.PyObject_Call(m, d, e, aD)
	a = m.M
	if aE == aD {
		i = e
		goto h
	}
	u = aE
	goto v
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bE, d, b, bF, bG, an, bH, bI, bJ, p, C, bK, bL, ao, ap, D int32
	var bM, aq, E, w, R, S, i, ar, bN, bO, q, T, as, at, au, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, av, aw, bX, r, U, V, ax, ay, az int32
	var aA, bY, k, W, j, bZ, aB, b0, X, aC, Y, aD, aE, Z, aa, aF int32
	var s, ab, aG, aH, b1, b2, b3, t, aI, aJ, aK, aL, aM, x, aN, y int32
	var z, F, aO, aP, b4, ac, aQ, b5, b6, aR, G, aS, aT, aU, aV, aW int32
	var aX, l, c, n, u, aY, b7, aZ, b8, b9, a0, a1, a2, H, a3, a4 int32
	var ca, v, a5, a6, cb, cc, cd, ce, cf, a7, ad, a8, a9, ae, af, cg int32
	var ag, ch, ba, A, ci, g, bb, bc, bd, be, cj, ck, bf, bg, ah, bh int32
	var bi, bj, I, bk, bl, bm, bn, ai, aj, cl, ak, cm, cn, co, B, cp int32
	var h, bo, bp, bq, br, cq, cr, bs, bt, al, bu, bv, bw, J, bx, by int32
	var K, L, cs, ct, cu, cv, cw, e, f, N, O, bz, bA, o, am, cx int32
	var bB, P, Q int32
	var cy, cz, bC, bD int64
	var cA, cB float64
	_ = cw
	bE = m.G0
	d = bE - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bF {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		Q = 0
	}
h:
	m.G0 = d + 16
	return Q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1003(m, l0)
	a = m.M
	Q = P
	goto h
b:
	am = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == am {
		P = am
		goto e
	}
	bB = m.G1
	Fn1103(m)
	a = m.M
	Fn992(m, bB+25300, o, bB+4056)
	a = m.M
	P = am
	goto e
p:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		o = N
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		o = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	o = N
	goto b
a:
	if f == 0 {
		o = e
		goto b
	}
	N = e
	O = f
	goto p
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b7
	aZ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	a0 = m.Env.PyObject_VectorcallMethod(m, b9, d+4, int32(-2147483645), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if a0 != 0 {
		goto G
	}
	e = 224
	f = c
	goto a
r:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	l = aU
	c = aW
	n = aX
	goto c
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	if F == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	b4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[6])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		aR = ac
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[6])))
	aR = b6
H:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	if G == 0 {
		l = x
		c = y
		n = z
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		l = x
		c = y
		n = z
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		l = x
		c = y
		n = z
		goto c
	}
	aU = x
	aV = G
	aW = y
	aX = z
	goto r
f:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		P = aK
		goto e
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	P = aM
	goto e
u:
	aG = m.T0[ab].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aG != 0 {
		x = aF
		aN = aG
		y = s
		z = ab
		goto s
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		t = s
		goto f
	}
	b1 = m.G25
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn1014(m, aH, b2)
	a = m.M
	if b3 != 0 {
		goto I
	}
	e = 221
	f = s
	goto a
j:
	bZ = m.G14
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if W != bZ {
		goto J
	}
	if aB <= k {
		t = j
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b0+k<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if aC < 1073741824 {
		aE = aC
		Z = X
		goto v
	}
	aa = X
w:
	x = k + 1
	aN = aa
	y = j
	z = 0
	goto s
K:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aA != 0 {
		aF = az
		s = E
		ab = aA
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = az
	W = bY
	j = E
	goto j
E:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto L
	}
	e = 228
	f = w
	goto a
D:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto K
	}
	e = 226
	f = E
	goto a
C:
	bG = m.G5
	if l2 == bG {
		goto M
	}
	an = 219
	if l2 == 0 {
		o = an
		goto b
	}
	bH = m.G1
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+36494)
	a = m.M
	o = an
	goto b
M:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = m.G14
	if C == bK {
		goto N
	}
	bL = m.G13
	if C != bL {
		goto O
	}
N:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		k = ao
		W = C
		j = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	k = ao
	W = C
	j = p
	goto j
O:
	D = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if D == 0 {
		o = 221
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	if aq != 0 {
		aF = -1
		s = D
		ab = aq
		goto u
	}
	N = 221
	O = D
	goto p
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = m.G26
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[10])))
	if ar != bN {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T&1 == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		U = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	U = q
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		l = S
		c = w
		n = R
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ay
	if ay == 0 {
		aU = S
		aV = V
		aW = w
		aX = R
		goto r
	}
	l = S
	c = w
	n = R
	goto c
d:
	if r != 0 {
		U = r
		goto x
	}
	e = 229
	f = w
	goto a
R:
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if at != 0 {
		goto S
	}
	aw = av
T:
	bX = m.Env.PyLong_FromLong(m, aw+1)
	a = m.M
	r = bX
	goto d
P:
	bU = m.G10
	if ar != bU {
		goto U
	}
	cA = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bV = m.Env.PyFloat_FromDouble(m, base.F64_add(cA, float64(1)))
	a = m.M
	r = bV
	goto d
Q:
	at = T & 2
	au = int32(uint32(T) >> 3)
	if au == 1 {
		goto R
	}
	if au != 2 {
		goto V
	}
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	bC = cy<<30 | cz
	if at != 0 {
		goto W
	}
	bD = bC
X:
	bP = m.Env.PyLong_FromLongLong(m, bD+1)
	a = m.M
	r = bP
	goto d
V:
	bQ = m.G26
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+48))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, i, q)
	a = m.M
	r = bT
	goto d
W:
	bD = 0 - bC
	goto X
U:
	bW = m.Env.PyNumber_Add(m, i, q)
	a = m.M
	r = bW
	goto d
S:
	aw = 0 - av
	goto T
v:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
	aa = Z
	goto w
J:
	if aB <= k {
		t = j
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+k<<2+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		aa = Y
		goto w
	}
	aE = aD
	Z = Y
	goto v
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	t = s
	goto f
G:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	if H == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	ca = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[9])))
	if v == a5 {
		goto Y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cb = m.G26
	if a6 != cb {
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cc&-6 != 10 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ad = base.B2i32(cd == 1)
z:
	if ad == 0 {
		goto y
	}
Y:
	a8 = 226
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if af == 0 {
		K = ae
		L = a8
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cg == 0 {
		K = ae
		L = a8
		goto g
	}
	ag = 226
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = m.G5
	A = m.Env.PySlice_New(m, ch, ba, ba)
	a = m.M
	if A == 0 {
		e = ag
		f = c
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)+4))
	g = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, a9, A)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if g == 0 {
		e = ag
		f = c
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
aa:
	be = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	bf = m.Env.PyObject_VectorcallMethod(m, ck, d+4, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto l
	}
	ah = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		bi = ah
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh
ab:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if bf == 0 {
		e = ag
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = bf
	goto h
g:
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	ct = m.G1
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+65605, d)
	a = m.M
	e = L
	f = c
	goto a
y:
	bm = 228
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aj == 0 {
		K = ai
		L = bm
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cl == 0 {
		K = ai
		L = bm
		goto g
	}
	ak = 228
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	co = m.G5
	B = m.Env.PySlice_New(m, cm, cn, co)
	a = m.M
	if B == 0 {
		e = ak
		f = c
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, bn, B)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if h == 0 {
		e = ak
		f = c
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + 1
ac:
	br = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	bs = m.Env.PyObject_VectorcallMethod(m, cr, d+4, int32(-2147483646), int32(0))
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto n
	}
	al = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		bv = al
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu
ad:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if bs == 0 {
		e = ak
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Q = bs
	goto h
Z:
	ce = m.G10
	if a6 == ce {
		cB = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ad = base.F64_eq(cB, float64(-1))
		goto z
	}
	cf = m.Env.PyObject_RichCompare(m, v, a5, int32(2))
	a = m.M
	a7 = Fn1092(m, cf)
	a = m.M
	if 0 <= a7 {
		ad = a7
		goto z
	}
	e = 225
	f = c
	goto a
}
func Fn1200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, bg, b, T, D, E, U, F, V, G, W, bh, bi, X, bj, Y int32
	var bk, Z, r, bl, H, bm, s, aa, I, J, ab, K, ac, bn, ad, bo int32
	var ae, j, bp, af, ag, bq, br, bs, f, bt, bu, ah, bv, ai, bw, L int32
	var bx, k, aj, ak, by, bz, bA, bB, bC, al, d, bD, bE, N, O, am int32
	var an, ao, ap, g, l, aq, ar, as, t, at, au, av, aw, bF, bG, ax int32
	var bH, ay, bI, c, az, aA, bJ, bK, h, aB, aC, bL, aD, bM, P, bN int32
	var n, aE, aF, bO, bP, bQ, aG, e, bR, bS, Q, R, aH, aI, aJ, aK int32
	var aL, o, i, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, S, aX int32
	var aY, aZ, u, p, a0, a1, v, a2, a3, w, a4, a5, x, a6, a7, a8 int32
	var y, bT, bU, bV, z, a9, ba, A, bb, bc, B, bd, be, bf, q int32
	var bW, bX int64
	_, _, _ = bp, bs, bV
	C = 0
	bg = m.G0
	b = bg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 58497
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	af = j + 6718
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 2 {
		goto G
	}
	ag = 3
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, j+124398, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	bf = m.G1
	Fn1148(m, bf+58475, 74, bf+3837)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 58497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+124398, b+32)
	a = m.M
	goto d
a:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
I:
	bv = m.G5
	if f != bv {
		c = f
		goto g
	}
	ai = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[16])))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	bx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bw, L, bx)
	a = m.M
	if k == 0 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	d = k
r:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G12
	if bD == bE {
		goto K
	}
	g = 0
	l = d
	aq = b + 68
	ar = -2147483648
L:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = Fn1145(m, l, aq, ar)
	a = m.M
	if g == as {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bF = m.G5
	if t == 0 {
		S = bF
		goto i
	}
	bG = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ax {
		c = t
		goto g
	}
	bH = m.G5
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ay
	if ay != 0 {
		c = t
		goto g
	}
	bI = m.G5
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	c = t
g:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
M:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h != 0 {
		goto N
	}
	aX = c
	aY = 90
O:
	aZ = m.G1
	Fn1148(m, aZ+58475, aY, aZ+3837)
	a = m.M
	u = aX
	p = 0
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = p
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		q = p
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = p
	goto c
m:
	switch l2 + -2 {
	case 0:
		I = C
		goto v
	case 1:
		goto Q
	default:
		goto D
	}
n:
	bh = m.G1
	bi = Fn1194(m, l3, l1+l2<<2, b+64, b+80, l2, D, bh+58497)
	a = m.M
	if bi < 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != 0 {
		r = X
		goto R
	}
	bj = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Y {
		goto S
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y + 1
S:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	r = Z
R:
	if 1 < uint32(l2) {
		f = r
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bl == 0 {
		a8 = l2
		goto q
	}
	H = l2 + 1
	if H == 2 {
		f = r
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+80+H<<2)))
	if bm == 0 {
		a8 = H
		goto q
	}
	f = r
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		f = I
		goto a
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto Y
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = ae
	goto a
Q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	I = s
	goto v
E:
	af = j + 7192
	goto F
G:
	ag = 2
	goto H
i:
	aX = S
	aY = 89
	goto O
J:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto aa
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.G5
	bB = m.Env.PyErr_GivenExceptionMatches(m, ak, bz)
	a = m.M
	if bB == 0 {
		S = bA
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	bC = m.G5
	al = Fn1150(m, L)
	a = m.M
	if al == 0 {
		S = bC
		goto i
	}
	d = al
	goto r
K:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g = O
	l = N
	aq = b + 64
	ar = 1
	goto L
N:
	bL = m.Env.PyObject_SetItem(m, h, bu, bt)
	a = m.M
	if 0 <= bL {
		goto ad
	}
	aS = 91
ae:
	aT = m.G1
	Fn1148(m, aT+58475, aS, aT+3837)
	a = m.M
	aU = 0
af:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	u = c
	p = aU
	goto P
ad:
	aD = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16])))
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17])))
	bN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bM, P, bN)
	a = m.M
	if n == 0 {
		goto ag
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		e = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
	e = n
y:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G12
	if bR == bS {
		goto ah
	}
	aL = b + 68
	o = e
	i = 0
	aM = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aN = Fn1145(m, o, aL, aM)
	a = m.M
	if i == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aN != 0 {
		aU = aN
		goto af
	}
A:
	aS = 92
	goto ae
ag:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto aj
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aF, bP)
	a = m.M
	if bQ == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aG = Fn1150(m, P)
	a = m.M
	if aG == 0 {
		goto A
	}
	e = aG
	goto y
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI + 1
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aL = b + 64
	o = Q
	i = R
	aM = 2
	goto ai
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, i, ba, j, C, Z, D, aa, E, ab, F, ac, bb, bc, G int32
	var ad, H, I, J, ae, af, K, L, ag, bd, ah, ai, be, bf, N, aj int32
	var O, ak, bg, al, bh, bi, am, bj, k, an, l, bk, bl, P, ao, bm int32
	var bn, ap, bo, bp, bq, br, aq, bs, bt, ar, Q, as, R, bu, at, au int32
	var S, c, d, bv, bw, bx, by, av, aw, T, ax, ay, n, az, aA, U int32
	var V, aB, W, aC, bz, o, aD, aE, bA, X, aF, bB, p, bC, aG, bD int32
	var bE, e, bF, aH, bG, q, aI, aJ, r, aK, aL, aM, aN, s, aO, aP int32
	var t, aQ, aR, bH, u, aS, bI, aT, bJ, bK, f, bL, aU, aV, bM, bN int32
	var bO, g, v, bP, bQ, bR, w, aW, aX, x, aY, aZ, y, a0, a1, z int32
	var a2, a3, A, a4, a5, B, a6, a7, a8, h int32
	var Y, bS, bT, bU int64
	_, _, _ = bL, bO, bR
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	i = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bS = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 50802
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27538
	bL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aU = f + 6718
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto C
	}
	aV = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, f+124398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a8 = m.G1
	Fn1486(m, a8+50764, 478, a8+4243)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 50802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27538
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, v+124398, b+32)
	a = m.M
	goto b
E:
	g = c + 2
	goto a
F:
	g = c + 3
	goto a
e:
	bF = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aH {
		goto G
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH + 1
G:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bH = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		h = bH
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	bI = m.G5
	if 1073741823 < aS {
		h = bI
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	bJ = m.G5
	if aT != 0 {
		h = bJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bK = m.G5
	h = bK
	goto d
o:
	aw = 1
	switch l2 + -2 {
	case 0:
		aA = aw
		U = 0
		goto u
	case 1:
		ay = aw
		goto v
	case 2:
		goto H
	default:
		goto z
	}
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto I
	}
	G = l2 << 2
	ad = l1 + G
	H = b + 64 + G
	I = 0
J:
	J = I << 2
	ae = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af == 0 {
		goto K
	}
	K = H + 4
	L = b + 96 + G
	ag = af
L:
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bd == ae {
		goto M
	}
	ah = 4
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if ai != 0 {
		K = K + ah
		L = L + ah
		ag = ai
		goto L
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	be = m.G1
	bf = Fn1533(m, ae, b+64, H, b+124, be+50802)
	a = m.M
	switch bf + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto N
	}
w:
	al = I + 1
	if al != j {
		I = al
		goto J
	}
O:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		l = am
		goto P
	}
	bj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	l = k
P:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bk != 0 {
		goto R
	}
	bl = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
R:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto T
	}
	bn = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ap {
		goto U
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ap + 1
U:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
T:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq != 0 {
		goto V
	}
	br = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aq {
		goto W
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aq + 1
W:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
V:
	if 1 < l2 {
		e = l
		goto e
	}
	ar = (2 - l2) & 3
	if ar == 0 {
		S = l2
		goto X
	}
	Q = l2
	as = ar
	R = b + 96 + l2<<2
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if bu == 0 {
		g = Q
		goto a
	}
	at = Q + 1
	au = as + -1
	if au != 0 {
		Q = at
		as = au
		R = R + 4
		goto Y
	}
	S = at
X:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv == 0 {
		g = c
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bw != 0 {
		goto aa
	}
	g = c + 1
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto q
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	goto r
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto s
I:
	bh = m.G1
	bi = Fn1534(m, l3, b+64, b+96, l2, j, bh+50802, 1)
	a = m.M
	if bi < 0 {
		goto b
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
af:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bg<<2))) = O
	goto w
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto w
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if by == 0 {
		goto F
	}
	av = c + 4
	if av != 2 {
		c = av
		d = d + 16
		goto Z
	}
	e = l
	goto e
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	if U != 0 {
		aE = U
		goto aj
	}
	bz = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[23])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	aE = o
aj:
	if aA == 0 {
		goto al
	}
	bA = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[23])))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
al:
	bB = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(bB)))
	if p < 1073741824 {
		goto an
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
x:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	e = aE
	goto e
v:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = ay
	U = n
	goto u
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	ay = 0
	goto v
an:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	if p == 1073741823 {
		goto x
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = p + 2
	goto x
A:
	aU = f + 7192
	goto B
C:
	aV = 2
	goto D
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, at, bC, I, au, X, av, Y, aw, Z, bD, bE, aa, ax, ab int32
	var ay, J, bF, bG, bH, ac, bI, bJ, az, ad, ae, aA, bK, aB, aC, af int32
	var s, t, bL, bM, bN, bO, aD, bP, aE, w, ag, aF, bQ, bR, ah, aG int32
	var bS, bT, aH, aI, K, bU, aJ, aK, aL, d, ai, aM, g, aj, c, ak int32
	var e, al, f, am, bV, bW, aN, bX, an, aO, ao, aP, ap, aQ, aq, aR int32
	var aS, bY, bZ, b0, aT, aU, L, b1, b2, N, b3, b4, x, y, aV, aW int32
	var h, aX, aY, aZ, a0, a1, a2, a3, b5, b6, u, ar, a4, a5, a6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, a7, a8, cf, v, i, a9, ba, bb, bc int32
	var bd, be, bf, bg, j, k, l, n, o, z, A, B, C, D, bh, bi int32
	var p, E, F, O, bj, bk, bl, as, P, Q, R, bm, bn, q, r, bo int32
	var bp, S, bq, br, T, bs, bt, G, U, cg, ch, ci, V, bu, bv, W int32
	var bw, bx, by, H int32
	var cj, ck, cl, bz, bA int64
	var cm float64
	_, _ = bH, ci
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	at = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	cj = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	if l3 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto s
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto t
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 57882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27538
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, J+124398, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	by = m.G1
	Fn3188(m, by+57873, 181, by+2677)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 57882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27538
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, U+124398, b+32)
	a = m.M
	goto d
F:
	G = s + 2
	goto b
G:
	G = s + 3
	goto b
g:
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[26])))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		ah = ag
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[26])))
	ah = bR
H:
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = m.G14
	if aG == bS {
		goto I
	}
	bT = m.G13
	if aG != bT {
		goto J
	}
I:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		aI = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
	aI = 0
K:
	aL = 0
	d = w
	ai = aI
L:
	aM = 0
	aj = aL
	ak = ah
	al = aM
	am = aM
	g = aj
	c = ak
	e = al
	f = am
M:
	if ai != 0 {
		goto N
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G14
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bV != bW {
		goto O
	}
	if aN <= g {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(bX+g<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if aO < 1073741824 {
		ap = an
		aQ = aO
		goto u
	}
	aq = an
v:
	h = aq
	aX = g + 1
P:
	if e == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
Q:
	if f == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G26
	b6 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[27])))
	if a3 != b5 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		i = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a4 + 1
	i = u
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if h == aE {
		goto l
	}
	bb = Fn3365(m, h, aE)
	a = m.M
	if 0 <= bb {
		goto T
	}
	z = i
	A = d
	B = h
	C = c
	D = 184
y:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		p = A
		E = B
		F = C
		O = D
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		p = A
		E = B
		F = C
		O = D
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = A
	E = B
	F = C
	O = D
m:
	if p == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bl = m.G1
	Fn3188(m, bl+57873, O, bl+2677)
	a = m.M
	as = 0
	if F == as {
		q = as
		r = E
		goto o
	}
	P = as
	Q = E
	R = F
U:
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		q = P
		r = Q
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		q = P
		r = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	q = P
	r = Q
o:
	if r == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		H = q
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		H = q
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		H = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = q
	goto f
z:
	az = (2 - l2) & 3
	if az == 0 {
		af = l2
		goto V
	}
	ad = l2
	ae = b + 72 + l2<<2
	aA = az
W:
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bK == 0 {
		G = ad
		goto b
	}
	aB = ad + 1
	aC = aA + -1
	if aC != 0 {
		ad = aB
		ae = ae + 4
		aA = aC
		goto W
	}
	af = aB
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = af
	t = b + 72 + af<<2
X:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if bL == 0 {
		G = s
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bM != 0 {
		goto Y
	}
	G = s + 1
	goto b
C:
	ac = 0
	bI = m.G1
	bJ = Fn3302(m, l3, au, b+56, ac, b+72, l2, I, bI+57882, ac)
	a = m.M
	if bJ < ac {
		goto d
	}
	goto z
s:
	if l2 != 2 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto g
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = 0
	bD = m.G1
	bE = Fn3302(m, l3, au, b+56, Z, b+72, l2, I, bD+57882, Z)
	a = m.M
	if bE < Z {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
D:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto t
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bN == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bO == 0 {
		goto G
	}
	aD = s + 4
	if aD != 2 {
		s = aD
		t = t + 16
		goto X
	}
	goto g
r:
	P = c
	Q = h
	R = c
	goto U
a:
	if j == 0 {
		p = k
		E = l
		F = n
		O = o
		goto m
	}
	z = j
	A = k
	B = l
	C = n
	D = o
	goto y
J:
	K = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if K != 0 {
		goto ad
	}
	aK = 0
ae:
	j = ah
	k = aK
	l = 0
	n = 0
	o = 183
	goto a
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	if aJ != 0 {
		aL = -1
		d = K
		ai = aJ
		goto L
	}
	aK = K
	goto ae
af:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto r
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	N = 187
	b3 = m.G9
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	x = Fn3215(m, b4, b+60, -2147483647, L)
	a = m.M
	if x == L {
		j = c
		k = L
		l = e
		n = f
		o = N
		goto a
	}
	y = 0
	Fn3223(m, x, y, y)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		j = c
		k = y
		l = e
		n = f
		o = N
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		j = c
		k = y
		l = e
		n = f
		o = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = c
	k = y
	l = e
	n = f
	o = N
	goto a
N:
	aR = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aR != 0 {
		h = aR
		aX = g
		goto P
	}
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto h
	}
	bY = m.G25
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = Fn3213(m, aS, bZ)
	a = m.M
	if b0 != 0 {
		goto ah
	}
	j = c
	k = d
	l = e
	n = f
	o = 183
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
	aq = ap
	goto v
O:
	if aN <= g {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		aq = ao
		goto v
	}
	ap = ao
	aQ = aP
	goto u
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
c:
	if v != 0 {
		i = v
		goto w
	}
	z = c
	A = d
	B = h
	C = c
	D = 183
	goto y
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 != 0 {
		goto aj
	}
	a8 = a7
ak:
	cf = m.Env.PyLong_FromLong(m, a8+1)
	a = m.M
	v = cf
	goto c
R:
	cc = m.G10
	if a3 != cc {
		goto al
	}
	cm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cd = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(1)))
	a = m.M
	v = cd
	goto c
S:
	a5 = ar & 2
	a6 = int32(uint32(ar) >> 3)
	if a6 == 1 {
		goto ai
	}
	if a6 != 2 {
		goto am
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bz = ck<<30 | cl
	if a5 != 0 {
		goto an
	}
	bA = bz
ao:
	b7 = m.Env.PyLong_FromLongLong(m, bA+1)
	a = m.M
	v = b7
	goto c
am:
	b8 = m.G26
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	v = cb
	goto c
an:
	bA = 0 - bz
	goto ao
al:
	ce = m.Env.PyNumber_Add(m, c, u)
	a = m.M
	v = ce
	goto c
aj:
	a8 = 0 - a7
	goto ak
l:
	goto af
T:
	if bb == 0 {
		aj = aX
		ak = i
		al = h
		am = c
		g = aj
		c = ak
		e = al
		f = am
		goto M
	}
	goto l
	goto l
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, F, aK, w, x, G, y, H, z, aL, aM, I, aN, J, aO int32
	var K, A, aP, o, aQ, aR, aS, p, L, N, q, O, B, C, P, aT int32
	var Q, aU, R, r, d, S, T, aV, D, aW, j, U, i, aX, V, W int32
	var X, aY, aZ, a0, s, Y, Z, aa, ab, a1, a2, a3, ac, e, a4, ad int32
	var a5, ae, a6, a7, c, af, ag, ah, a8, g, ai, a9, ba, k, aj, ak int32
	var al, am, an, ao, ap, l, f, aq, ar, as, at, au, av, aw, ax, bb int32
	var bc, ay, az, aA, aB, aC, aD, E, aE, t, u, aF, aG, h, v, aH int32
	var aI, n int32
	var bd int64
	_, _, _ = aS, aX, a0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 58132
	aX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	V = i + 6718
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 1 {
		goto D
	}
	W = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if l2 < 1 {
		goto F
	}
	X = i + 27538
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, i+124398, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aa = m.G1
	Fn3445(m, aa+58119, 1131, aa+4445)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		n = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = h
	goto c
o:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		h = t
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		h = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto d
a:
	aD = m.G1
	Fn3445(m, aD+58119, 1137, aD+4445)
	a = m.M
	E = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == E {
		h = E
		goto d
	}
	t = E
	u = aE
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ay != 0 {
		t = ay
		u = d
		goto o
	}
	goto a
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if f == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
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
	if f == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
t:
	l = 0
	f = ap
	goto r
e:
	ap = 0
	goto t
k:
	a4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[33])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ae == 0 {
		goto I
	}
	a6 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a6
J:
	if c != 0 {
		goto K
	}
	l = e
	f = 0
	goto r
L:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto M
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ab, a2)
	a = m.M
	if a3 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn3464(m, D)
	a = m.M
	if ac == 0 {
		goto e
	}
	e = ac
	goto k
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
N:
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aV, D, aW)
	a = m.M
	if j == 0 {
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		e = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	e = j
	goto k
l:
	switch l2 + -1 {
	case 0:
		B = 0
		goto u
	case 1:
		goto O
	default:
		goto A
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aL = m.G1
	aM = Fn3571(m, l3, l1+l2<<2, b+64, z, b+56, l2, w, aL+58132, z)
	a = m.M
	if aM < z {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I != 0 {
		A = I
		goto P
	}
	aN = m.G17
	J = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < J {
		goto Q
	}
	aO = m.G17
	*(*int32)(unsafe.Add(a, uint32(aO))) = J + 1
Q:
	K = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	A = K
P:
	if l2 != 0 {
		r = A
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP != 0 {
		r = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+124398, b+32)
	a = m.M
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	goto m
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto n
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	if B != 0 {
		r = B
		goto f
	}
	aT = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Q {
		goto U
	}
	aU = m.G17
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q + 1
U:
	R = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	r = R
	goto f
O:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	B = q
	goto u
B:
	V = i + 7192
	goto C
D:
	W = 1
	goto E
F:
	X = i + 124857
	goto G
I:
	a7 = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = a7
	goto J
K:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[34])))
	if g == 0 {
		ap = c
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
X:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[36])))
	k = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), g)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if k != 0 {
		goto H
	}
	goto e
	goto e
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a6, b, a7, A, B, L, C, a8, a9, j, q, ba, bb, bc, r int32
	var N, c, O, P, bd, be, e, Q, R, S, bf, bg, bh, bi, s, bj int32
	var bk, bl, T, U, V, W, X, Y, Z, D, aa, bm, bn, f, ab, ac int32
	var bo, bp, bq, br, ad, ae, af, ag, ah, E, F, ai, bs, bt, t, aj int32
	var ak, al, am, an, bu, bv, g, ao, ap, bw, bx, by, bz, aq, ar, as int32
	var at, au, bA, G, bB, n, av, aw, bC, bD, bE, ax, ay, az, bF, bG int32
	var u, aA, aB, aC, aD, h, bH, aE, bI, aF, bJ, bK, i, v, aG, bL int32
	var bM, H, I, aH, aI, aJ, aK, o, aL, k, aM, aN, w, aO, aP, aQ int32
	var aR, aS, aT, J, aU, aV, aW, aX, aY, x, y, aZ, a0, a1, a2, d int32
	var a3, l, z, a4, a5, p int32
	var bN int64
	_, _ = bc, bl
	K = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	a7 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == K {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 59683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 124857
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+124398, b)
	a = m.M
c:
	W = m.G1
	Fn3445(m, W+59670, 1256, W+4445)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		p = l
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		p = l
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = l
	goto d
a:
	a3 = m.G1
	Fn3445(m, a3+59670, d, a3+4445)
	a = m.M
	l = 0
	goto e
k:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = a1
	goto a
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		d = x
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		d = x
		goto a
	}
	a1 = x
	a2 = y
	goto k
I:
	if v <= 1073741823 {
		goto J
	}
	d = 1263
	goto a
b:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		l = aU
		goto e
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	l = aW
	goto e
f:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
K:
	if 1073741823 < E {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
L:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g != 0 {
		goto M
	}
	d = 1262
	goto a
n:
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
N:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if t != 0 {
		goto O
	}
	d = 1261
	goto a
p:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if af == 0 {
		goto K
	}
	F = E
	goto n
r:
	x = 1260
	y = ae
	goto l
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if X != 0 {
		F = D
		goto n
	}
	if 1073741823 < D {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
P:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if f == 0 {
		d = S
		goto a
	}
	bo = m.G18
	if f == bo {
		goto v
	}
	bp = m.G17
	if f == bp {
		goto v
	}
	bq = m.G5
	if f != bq {
		goto Q
	}
v:
	br = m.G18
	af = base.B2i32(f == br)
	goto p
R:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= V {
		X = V
		goto s
	}
	ae = e
	goto r
S:
	if j == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
g:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
T:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	S = 1260
	if e == 0 {
		d = S
		goto a
	}
	bf = m.G18
	if e == bf {
		goto x
	}
	bg = m.G17
	if e == bg {
		goto x
	}
	bh = m.G5
	if e != bh {
		goto R
	}
x:
	bi = m.G18
	X = base.B2i32(e == bi)
	goto s
i:
	if l2 != 1 {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
j:
	C = 0
	a8 = m.G1
	a9 = Fn3571(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, a8+59683, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 < C {
		goto S
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 124857
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, q+124398, b+32)
	a = m.M
	goto c
G:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
Q:
	ad = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ad {
		af = ad
		goto p
	}
	ae = f
	goto r
O:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am == 0 {
		J = t
		goto f
	}
	goto b
M:
	bw = m.G18
	if g == bw {
		goto y
	}
	bx = m.G17
	if g == bx {
		goto y
	}
	by = m.G5
	if g != by {
		goto W
	}
y:
	bz = m.G18
	ar = base.B2i32(g == bz)
X:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if ar == 0 {
		goto Y
	}
	au = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[31])))
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	bB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bA, G, bB)
	a = m.M
	if n == 0 {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		h = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	h = n
A:
	bH = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aF == 0 {
		goto aa
	}
	bJ = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	i = bJ
ab:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto I
	}
	if 1073741823 < v {
		goto B
	}
	aG = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = m.G12
	if bL == bM {
		goto ac
	}
	o = i
	aL = b + 60
	k = 0
	aM = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aN = 0
	w = Fn3456(m, o, aL, aM, aN)
	a = m.M
	if k == aN {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if w != 0 {
		goto ae
	}
	d = 1263
	goto a
W:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto X
	}
	x = 1262
	y = g
	goto l
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
af:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto D
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if u != 0 {
		goto ag
	}
	d = 1265
	goto a
Z:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aw, bD)
	a = m.M
	if bE != 0 {
		goto ah
	}
	d = 1263
	goto a
E:
	ax = Fn3464(m, G)
	a = m.M
	if ax != 0 {
		h = ax
		goto A
	}
	d = 1263
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto b
	}
	J = u
	goto f
aa:
	bK = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	i = bK
	goto ab
ac:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto F
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	o = H
	aL = b + 56
	k = I
	aM = 2
	goto ad
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto b
	}
	J = w
	goto f
J:
	aX = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	aY = 1263
	if aX != 0 {
		d = aY
		goto a
	}
	a1 = aY
	a2 = h
	goto k
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bd, b, S, z, A, T, B, U, C, V, D, be, bf, bg, bh int32
	var W, bi, bj, bk, E, bl, F, X, Y, G, Z, H, aa, bm, ab, bn int32
	var bo, i, bp, ac, ad, bq, br, bs, bt, ae, bu, af, I, bv, ag, bw int32
	var bx, c, ah, ai, J, by, aj, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, p, ak, al, bK, bL, g, K, am, an, ao, ap, bM, L, bN int32
	var j, aq, ar, bO, bP, bQ, as, f, N, bR, bS, k, bT, bU, O, P int32
	var at, au, av, aw, l, ax, ay, bV, az, n, q, aA, aB, aC, aD, aE int32
	var aF, o, aG, aH, aI, aJ, aK, aL, aM, Q, aN, aO, aP, aQ, aR, d int32
	var e, h, r, aS, aT, aU, aV, aW, aX, aY, s, aZ, a0, t, a1, a2 int32
	var u, a3, a4, a5, v, bW, bX, bY, w, a6, a7, x, a8, a9, y, ba int32
	var bb, bc int32
	var bZ, b0 int64
	_, _, _ = bp, bs, bY
	R = 0
	bd = m.G0
	b = bd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == R {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto f
	}
	if z == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 45727
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ac = i + 6718
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto H
	}
	ad = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, i+124398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bc = m.G1
	Fn3445(m, bc+45714, 1416, bc+4445)
	a = m.M
d:
	m.G0 = b + 96
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 45727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27538
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, v+124398, b+32)
	a = m.M
	goto f
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[46])))
	I = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == ae {
		goto J
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, I, af)
	a = m.M
	c = bw
K:
	ah = 1421
	ai = 0
	if c != 0 {
		goto L
	}
	d = ai
	e = 0
	h = ah
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aW = m.G1
	Fn3445(m, aW+45714, h, aW+4445)
	a = m.M
	if e == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
n:
	switch l2 + -2 {
	case 0:
		Y = 1
		goto s
	case 1:
		goto M
	default:
		goto E
	}
o:
	D = 0
	be = m.G1
	bf = Fn3571(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, be+45727, D)
	a = m.M
	if bf < D {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bg != 0 {
		goto N
	}
	bh = m.G17
	W = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < W {
		goto O
	}
	bi = m.G17
	*(*int32)(unsafe.Add(a, uint32(bi))) = W + 1
O:
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
N:
	if 1 < uint32(l2) {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bk == 0 {
		a5 = l2
		goto r
	}
	E = l2 + 1
	if E == 2 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if bl == 0 {
		a5 = E
		goto r
	}
	goto b
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto p
D:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if Y == 0 {
		goto b
	}
	bm = m.G17
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto U
	}
	bn = m.G17
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
U:
	bo = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	goto b
M:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	Y = 0
	goto s
F:
	ac = i + 7192
	goto G
H:
	ad = 2
	goto I
J:
	bx = m.Env.PyObject_GetAttr(m, I, af)
	a = m.M
	c = bx
	goto K
L:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G27
	if J != by {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
Y:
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
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[48])))
	g = Fn3655(m, b+92, bL)
	a = m.M
	if g != 0 {
		goto Z
	}
	d = ai
	e = 0
	h = ah
	goto a
u:
	d = 0
	e = g
	h = 1422
	goto a
v:
	d = 0
	e = aQ
	h = aR
	goto a
w:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aO
	aR = aP
	goto v
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ < 1073741824 {
		goto ab
	}
	aK = m.G1
	Fn3445(m, aK+45714, 1421, aK+4445)
	a = m.M
	goto e
W:
	bz = m.G26
	if J != bz {
		goto ac
	}
	bA = m.G26
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = bC
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p == 0 {
		goto aa
	}
	goto Y
ac:
	bD = m.G10
	if J == bD {
		bE = m.G10
		bF = *(*int32)(unsafe.Add(a, uint32(bE)+44))
		bG = m.T0[bF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = bG
		goto x
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[47])))
	bJ = m.Env.PyObject_Format(m, c, bI)
	a = m.M
	p = bJ
	goto x
Z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[49])))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bM, L, bN)
	a = m.M
	if j == ao {
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		f = j
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aq + 1
	f = j
z:
	N = 1422
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[50])))
	k = m.Env.PyUnicode_Concat(m, g, bS)
	a = m.M
	if k == 0 {
		d = f
		e = g
		h = N
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = m.G12
	if bT == bU {
		goto ae
	}
	l = f
	ax = b + 68
	ay = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	az = 0
	n = Fn3456(m, l, ax, ay, az)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == az {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if n == 0 {
		aQ = g
		aR = N
		goto v
	}
	o = 0
	Fn3493(m, n, o, o, o)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		d = o
		e = g
		h = N
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 1422
	if aH == 0 {
		aN = n
		aO = g
		aP = aI
		goto w
	}
	d = o
	e = g
	h = aI
	goto a
ad:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ag
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	as = Fn3464(m, L)
	a = m.M
	if as == 0 {
		goto u
	}
	f = as
	goto z
ae:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto C
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	l = P
	ax = b + 64
	ay = 2
	goto af
ab:
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 1421
	Q = 0
	if aL != 0 {
		d = Q
		e = Q
		h = aM
		goto a
	}
	aN = c
	aO = Q
	aP = aM
	goto w
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bf, b, bg, R, S, ad, bh, bi, o, D, bj, bk, bl, E, ae int32
	var v, af, T, ag, bm, f, w, bn, U, p, bo, ah, V, F, bp, bq int32
	var br, ai, aj, ak, W, al, bs, X, g, h, bt, am, bu, an, bv, bw int32
	var c, G, bx, by, bz, ao, bA, bB, s, t, ap, aq, Y, Z, ar, as int32
	var q, k, H, I, u, at, au, av, aw, ax, ay, J, az, aA, aB, aC int32
	var aD, x, aE, aF, aa, aG, bC, aH, bD, bE, d, ab, bF, aI, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, K, r, y, bR, bS, z, aJ int32
	var aK, aL, bT, bU, A, aM, aN, B, bV, aO, aP, i, e, j, aQ, L int32
	var aR, aS, aT, aU, aV, aW, N, aX, aY, O, aZ, a0, P, a1, a2, a3 int32
	var a4, a5, l, n, a6, a7, a8, a9, ba, bb, Q, bc, bd, be, C int32
	var bW int64
	_, _ = bl, br
	ac = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bg = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == ac {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 53054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 124857
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, F+124398, b)
	a = m.M
b:
	be = m.G1
	Fn3777(m, be+53042, 250, be+1905)
	a = m.M
	C = 0
c:
	m.G0 = b + 80
	return C
u:
	bt = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[52])))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if an == 0 {
		goto D
	}
	bv = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	c = bv
E:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	if c != 0 {
		goto F
	}
	bx = m.G4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn3776(m, w, by)
	a = m.M
	if bz != 0 {
		goto G
	}
	i = 0
	e = G
	j = 256
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = X
	if L == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if h == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	if e == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a5 = m.G1
	Fn3777(m, a5+53042, j, a5+1905)
	a = m.M
	l = i
	n = 0
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if c == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		C = n
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bc {
		C = n
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bd
	if bd != 0 {
		C = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = n
	goto c
H:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
J:
	bs = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	X = p
	g = W
	h = bs
	goto u
K:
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
n:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		f = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
	bm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bm
L:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(w)+92))
	U = bn
M:
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	if p == 0 {
		goto N
	}
	bo = m.G5
	if p != bo {
		goto H
	}
N:
	ah = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ah != 0 {
		U = ah
		goto M
	}
	V = 0
	X = V
	g = V
	h = V
	goto u
s:
	if l2 != 1 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	v = E
	goto n
t:
	bh = m.G1
	bi = Fn3858(m, l3, l1+l2<<2, b+56, b+52, l2, R, bh+53054)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi < 0 {
		goto K
	}
	if l2 != 0 {
		v = o
		goto n
	}
	if o != 0 {
		v = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 53054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 124857
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+124398, b+32)
	a = m.M
	goto b
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto t
D:
	bw = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	c = bw
	goto E
G:
	aa = m.G1
	Fn3777(m, aa+53042, 256, aa+1905)
	a = m.M
	Fn3778(m, w, b+76, b+68, b+72)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aH == 0 {
		goto Q
	}
	bD = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	d = bD
R:
	if d != 0 {
		goto S
	}
	i = 0
	e = G
	j = 258
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G12
	if bA == bB {
		goto U
	}
	q = c
	k = 0
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	u = Fn3807(m, q, H, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	if k == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if u != 0 {
		goto V
	}
	i = 0
	e = av
	j = 261
	goto a
U:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	Y = 2
	Z = b + 56
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		q = t
		k = s
		H = Z
		I = Y
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		q = t
		k = s
		H = Z
		I = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = t
	k = s
	H = Z
	I = Y
	goto o
V:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+92))
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if J == az {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	x = 0
	if h == x {
		l = x
		n = u
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		l = x
		n = u
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		l = x
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = x
	n = u
	goto d
Q:
	bE = m.Env.PyObject_GetAttr(m, f, aG)
	a = m.M
	d = bE
	goto R
S:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G27
	if ab != bF {
		goto Y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		r = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	r = d
x:
	y = 259
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[54])))
	z = m.Env.PyUnicode_Concat(m, bS, r)
	a = m.M
	if z != 0 {
		goto Z
	}
	i = d
	e = r
	j = y
	goto a
Y:
	bG = m.G26
	if ab != bG {
		goto aa
	}
	bH = m.G26
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	K = bJ
y:
	if K != 0 {
		r = K
		goto x
	}
	i = d
	e = G
	j = 259
	goto a
aa:
	bK = m.G10
	if ab == bK {
		bL = m.G10
		bM = *(*int32)(unsafe.Add(a, uint32(bL)+44))
		bN = m.T0[bM].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		K = bN
		goto y
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[55])))
	bQ = m.Env.PyObject_Format(m, d, bP)
	a = m.M
	K = bQ
	goto y
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	A = Fn3807(m, bU, b+60, -2147483647)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if A == 0 {
		i = d
		e = aL
		j = y
		goto a
	}
	B = 0
	bV = m.G5
	Fn3815(m, A, B, B, bV)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		i = d
		e = B
		j = y
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		i = d
		e = B
		j = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = d
	e = B
	j = y
	goto a
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, ab, aY, x, ac, F, ad, G, ae, H, aZ, a0, I, af, J int32
	var ag, y, a1, a2, a3, K, a4, a5, ah, L, N, ai, a6, aj, ak, O int32
	var l, n, a7, a8, a9, ba, al, c, e, p, bb, am, bc, bd, be, P int32
	var an, bf, bg, ao, bh, bi, ap, bj, z, Q, aq, ar, as, at, q, bk int32
	var au, R, S, T, bl, bm, U, av, bn, V, aw, bo, bp, ax, bq, br int32
	var bs, bt, bu, bv, bw, ay, bx, by, az, bz, W, bA, bB, bC, X, bD int32
	var bE, aA, bF, bG, bH, bI, bJ, aB, bK, bL, bM, bN, bO, bP, bQ, aC int32
	var Y, bR, bS, o, aD, f, aE, Z, bT, bU, aF, d, g, j, aG, bV int32
	var aH, bW, aI, bX, bY, k, aJ, aK, aL, bZ, b0, r, aM, aa, aN, i int32
	var h, A, aO, aP, B, aQ, aR, s, C, b1, b2, b3, D, aS, aT, E int32
	var aU, aV, aW, t, u int32
	var b4 int64
	var b5, b6, v, w float64
	_, _ = a3, b3
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	b4 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto g
	}
	if x == 0 {
		goto q
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto r
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 45823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+124398, b)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	aW = m.G1
	Fn3922(m, aW+45795, 259, aW+2454)
	a = m.M
	t = 0
	u = b
i:
	m.G0 = u + 80
	return t
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 45823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27538
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, C+124398, b+32)
	a = m.M
	goto g
z:
	s = l + 2
	goto f
A:
	s = l + 3
	goto f
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G10
	if p != bb {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G10
	if am != bc {
		goto C
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bd = m.G18
	if base.F64_ne(b6, b5) != 0 {
		goto a
	}
	d = bd
	g = 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto D
	}
	if 1073741823 < j {
		goto s
	}
	aG = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bV = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[58])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aI == 0 {
		goto E
	}
	bX = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	k = bX
F:
	if k == 0 {
		goto t
	}
	aJ = m.Env.PySequence_Contains(m, k, e)
	a = m.M
	if aJ < 0 {
		aa = k
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bZ = m.G17
	b0 = m.G18
	if aJ == 1 {
		goto G
	}
	r = bZ
H:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		i = r
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
	i = r
	h = b
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if A == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if B == 0 {
		t = i
		u = h
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = i
		u = h
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = i
		u = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = i
	u = h
	goto i
v:
	ah = (2 - l2) & 3
	if ah == 0 {
		O = l2
		goto I
	}
	L = l2
	N = b + 72 + l2<<2
	ai = ah
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a6 == 0 {
		s = L
		goto f
	}
	aj = L + 1
	ak = ai + -1
	if ak != 0 {
		L = aj
		N = N + 4
		ai = ak
		goto J
	}
	O = aj
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	l = O
	n = b + 72 + O<<2
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		s = l
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a8 != 0 {
		goto L
	}
	s = l + 1
	goto f
w:
	K = 0
	a4 = m.G1
	a5 = Fn4005(m, l3, ac, b+56, K, b+72, l2, x, a4+45823, K)
	a = m.M
	if a5 < K {
		goto g
	}
	goto v
q:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto j
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	aZ = m.G1
	a0 = Fn4005(m, l3, ac, b+56, H, b+72, l2, x, aZ+45823, H)
	a = m.M
	if a0 < H {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto v
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto r
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a9 == 0 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ba == 0 {
		goto A
	}
	al = l + 4
	if al != 2 {
		l = al
		n = n + 16
		goto K
	}
	goto j
l:
	Fn3904(m, aa)
	a = m.M
	aN = m.G1
	Fn3922(m, aN+45795, 262, aN+2454)
	a = m.M
	i = 0
	h = b
	goto e
t:
	aa = 0
	goto l
d:
	aE = m.G18
	Z = base.B2i32(f == aE)
	if f == aE {
		d = f
		g = Z
		goto b
	}
	bT = m.G17
	if f == bT {
		d = f
		g = Z
		goto b
	}
	bU = m.G5
	if f == bU {
		d = f
		g = Z
		goto b
	}
	aF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aF < 0 {
		aa = f
		goto l
	}
	d = f
	g = aF
	goto b
n:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		f = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
	f = o
	goto d
o:
	bS = m.G17
	o = bS
	goto n
p:
	bR = m.G18
	if Y == 0 {
		o = bR
		goto n
	}
	goto o
c:
	aC = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if aC != 0 {
		f = aC
		goto d
	}
	goto t
a:
	bQ = m.G17
	d = bQ
	g = 0
	goto b
B:
	bh = m.G26
	if p != bh {
		goto Q
	}
	bi = m.G18
	if e != c {
		goto R
	}
	d = bi
	g = 1
	goto b
C:
	be = m.G26
	if am != be {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto S
	}
	an = 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = m.G18
	if base.F64_ne(v, base.F64_convert_i32_s(bf*(an-P&3))) != 0 {
		goto a
	}
	d = bg
	g = an
	goto b
S:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto a
	}
	ao = P & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto T
	}
	if 1 < uint32(ao) {
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto a
T:
	if ao == 0 {
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
U:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = bO - bP
	goto p
Q:
	bq = m.G27
	if p != bq {
		goto V
	}
	br = m.G18
	if e != c {
		goto W
	}
	d = br
	g = 1
	goto b
R:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G26
	if ap != bj {
		goto X
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != Q {
		goto Y
	}
	q = int32(uint32(z) >> 3)
Z:
	bk = m.G18
	if q == 0 {
		o = bk
		goto n
	}
	if q == 1 {
		goto U
	}
	au = q<<2 + 8
	R = e + au
	S = q
	T = c + au
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bl - bm
	if uint32(S) < 2 {
		Y = U
		goto p
	}
	av = -4
	if U == 0 {
		R = R + av
		S = S + -1
		T = T + av
		goto aa
	}
	Y = U
	goto p
X:
	bn = m.G10
	if ap != bn {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(V) {
		goto ab
	}
	aw = 1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = m.G18
	if base.F64_ne(w, base.F64_convert_i32_s(bo*(aw-V&3))) != 0 {
		goto a
	}
	d = bp
	g = aw
	goto b
Y:
	aq = 3
	ar = z & aq
	if ar != Q&aq {
		goto o
	}
	as = 3
	at = int32(uint32(z) >> (uint(as) % 32))
	if base.B2i32(at-int32(uint32(Q)>>(uint(as)%32)) != 0)&base.B2i32(ar != 1) != 0 {
		goto o
	}
	q = at
	goto Z
ab:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto a
	}
	ax = V & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ac
	}
	if 1 < uint32(ax) {
		goto a
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto c
ac:
	if ax == 0 {
		goto a
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
V:
	bx = m.G31
	if p != bx {
		goto ad
	}
	by = m.G18
	if e != c {
		goto ae
	}
	d = by
	g = 1
	goto b
W:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G27
	if bs != bt {
		goto c
	}
	bu = m.G17
	bv = m.G18
	bw = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	if bw != 0 {
		goto af
	}
	ay = bu
ag:
	f = ay
	goto d
af:
	ay = bv
	goto ag
ad:
	bI = m.G32
	if p != bI {
		goto c
	}
	bJ = m.G18
	if e != c {
		goto ah
	}
	d = bJ
	g = 1
	goto b
ae:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G31
	if az != bz {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W != bA {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bB != bC {
		goto a
	}
	X = 1
	bD = m.G18
	if W == X {
		d = bD
		g = X
		goto b
	}
	bE = m.G18
	aA = 16
	bF = m.Env.Memcmp(m, e+aA, c+aA, W)
	a = m.M
	if bF != 0 {
		goto a
	}
	d = bE
	g = X
	goto b
ai:
	bG = m.G32
	if az != bG {
		goto c
	}
	bH = Fn4063(m, e, c)
	a = m.M
	f = bH
	goto d
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G32
	if aB == bK {
		bL = Fn4064(m, e, c)
		a = m.M
		f = bL
		goto d
	}
	bM = m.G31
	if aB != bM {
		goto c
	}
	bN = Fn4065(m, e, c)
	a = m.M
	f = bN
	goto d
D:
	if 1073741823 < j {
		i = d
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		i = d
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		i = d
		h = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = d
	h = b
	goto e
E:
	bY = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	k = bY
	goto F
G:
	r = b0
	goto H
}
func Fn4287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, o, U, D, V, E, W, bd, be, F, X, G, Y int32
	var p, bf, bg, bh, bi, bj, Z, H, I, aa, bk, ab, ac, J, i, j int32
	var bl, bm, bn, bo, ad, bp, ae, d, c, bq, af, br, bs, f, ag, bt int32
	var bu, ah, q, ai, r, bv, bw, bx, by, aj, ak, bz, al, bA, K, bB int32
	var s, am, an, bC, bD, bE, ao, bF, L, bG, t, ap, aq, bH, bI, bJ int32
	var ar, bK, bL, bM, bN, as, at, bO, au, bP, N, bQ, u, av, aw, bR int32
	var bS, bT, ax, bU, O, bV, v, ay, az, bW, bX, bY, aA, aB, aC, aD int32
	var aE, aF, P, aG, g, bZ, b0, w, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, Q, R, S, aQ, h, b1, b2, x, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, e, a1, k, y, a2, a3, z, a4, a5, l, A, b3, b4 int32
	var b5, B, a6, a7, C, a8, a9, ba, n int32
	var b6 int64
	_, _ = bh, b5
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	b6 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto g
	}
	if o == 0 {
		goto o
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 51147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, p+124398, b)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	ba = m.G1
	Fn4106(m, ba+51131, 815, ba+3479)
	a = m.M
	n = 0
i:
	m.G0 = b + 80
	return n
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 51147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, A+124398, b+32)
	a = m.M
	goto g
E:
	l = i + 2
	goto b
F:
	l = i + 3
	goto b
j:
	bp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if af == 0 {
		goto G
	}
	br = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = br
H:
	ag = 816
	if f == 0 {
		e = ag
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[62])))
	ah = Fn4277(m, f, bu)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah < 0 {
		goto I
	}
	if 1073741823 < q {
		goto q
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah == 0 {
		goto J
	}
	if 1073741823 < r {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
K:
	bv = m.G18
	if d == bv {
		goto r
	}
	bw = m.G17
	if d == bw {
		goto r
	}
	bx = m.G5
	if d != bx {
		goto L
	}
r:
	by = m.G18
	ak = base.B2i32(d == by)
M:
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[63])))
	if ak == 0 {
		goto N
	}
	bA = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[64])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, al, K, bB)
	a = m.M
	if s == 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= am {
		h = s
		goto k
	}
	S = s
	aQ = am
P:
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
	h = S
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if x != 0 {
		goto Q
	}
	e = 817
a:
	a1 = m.G1
	Fn4106(m, a1+51131, e, a1+3479)
	a = m.M
	k = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		n = k
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		n = k
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		n = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = k
	goto i
v:
	Z = (2 - l2) & 3
	if Z == 0 {
		J = l2
		goto R
	}
	H = l2
	I = b + 72 + l2<<2
	aa = Z
S:
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if bk == 0 {
		l = H
		goto b
	}
	ab = H + 1
	ac = aa + -1
	if ac != 0 {
		H = ab
		I = I + 4
		aa = ac
		goto S
	}
	J = ab
R:
	if uint32(l2+1) < 3 {
		goto j
	}
	i = J
	j = b + 72 + J<<2
T:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if bl == 0 {
		l = i
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bm != 0 {
		goto U
	}
	l = i + 1
	goto b
B:
	bi = m.G1
	bj = Fn4198(m, l3, U, b+56, b+72, l2, o, bi+51147)
	a = m.M
	if bj < 0 {
		goto g
	}
	goto v
o:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bd = m.G1
	be = Fn4198(m, l3, U, b+56, b+72, l2, o, bd+51147)
	a = m.M
	if be < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto v
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto p
U:
	bn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bo == 0 {
		goto F
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto T
	}
	goto j
G:
	bs = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bs
	goto H
c:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		k = aY
		goto u
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	k = a0
	goto u
w:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto c
n:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = R
	goto a
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 1073741823 {
		goto Z
	}
	e = 817
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	w = m.Env.PyObject_VectorcallMethod(m, b0, b+56, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if w != 0 {
		goto aa
	}
	e = 819
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	g = P
	goto e
f:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto ab
	}
	e = 819
	goto a
I:
	if 1073741823 < q {
		e = ag
		goto a
	}
	aB = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = 816
	if aB == 0 {
		Q = f
		R = aC
		goto n
	}
	e = aC
	goto a
J:
	if 1073741823 < r {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
ac:
	bK = m.G18
	if d == bK {
		goto A
	}
	bL = m.G17
	if d == bL {
		goto A
	}
	bM = m.G5
	if d != bM {
		goto ad
	}
A:
	bN = m.G18
	at = base.B2i32(d == bN)
ae:
	bO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[63])))
	if at == 0 {
		goto af
	}
	bP = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[66])))
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, au, N, bQ)
	a = m.M
	if u == 0 {
		goto ag
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= av {
		g = u
		goto e
	}
	P = u
	aG = av
	goto z
L:
	aj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aj < 0 {
		goto d
	}
	ak = aj
	goto M
N:
	bF = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[67])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, al, L, bG)
	a = m.M
	if t == 0 {
		goto ah
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap < 1073741824 {
		S = t
		aQ = ap
		goto P
	}
	h = t
	goto k
O:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto ai
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, an, bD)
	a = m.M
	if bE == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ao = Fn4119(m, K)
	a = m.M
	if ao != 0 {
		h = ao
		goto k
	}
	goto d
ah:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto aj
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aq, bI)
	a = m.M
	if bJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ar = Fn4119(m, L)
	a = m.M
	if ar == 0 {
		goto d
	}
	h = ar
	goto k
ad:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto f
	}
	at = as
	goto ae
af:
	bU = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[68])))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, au, O, bV)
	a = m.M
	if v == 0 {
		goto ak
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if ay < 1073741824 {
		P = v
		aG = ay
		goto z
	}
	g = v
	goto e
ag:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto al
	}
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aw, bS)
	a = m.M
	if bT == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	ax = Fn4119(m, N)
	a = m.M
	if ax != 0 {
		g = ax
		goto e
	}
	goto f
ak:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto am
	}
	bW = m.G22
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, az, bX)
	a = m.M
	if bY == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aA = Fn4119(m, O)
	a = m.M
	if aA == 0 {
		goto f
	}
	g = aA
	goto e
ab:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = 819
	if aE != 0 {
		e = aF
		goto a
	}
	Q = c
	R = aF
	goto n
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto c
	}
	aX = w
	goto w
Z:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	aP = 817
	if aO != 0 {
		e = aP
		goto a
	}
	Q = c
	R = aP
	goto n
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto c
	}
	aX = x
	goto w
}
func Fn4408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bB, b, bC, Y, Z, al, bD, bE, l, E, bF, bG, bH, F, am int32
	var g, an, o, bI, bJ, e, ao, ap, G, bK, bL, bM, aq, ar, bN, as int32
	var bO, at, bP, bQ, j, au, av, aw, d, H, ax, ay, bR, bS, bT, az int32
	var bU, bV, aA, I, aB, aC, aD, aE, aF, u, bW, aG, bX, aH, bY, bZ int32
	var c, aI, b0, b1, aJ, aK, aL, J, b2, aM, aN, aO, v, aP, f, aa int32
	var K, h, i, b3, b4, aQ, b5, ab, aR, ac, aS, aT, ad, ae, aU, aV int32
	var b6, b7, b8, aW, aX, p, L, aY, aZ, a0, b9, ca, w, x, a1, a2 int32
	var af, ag, a3, a4, n, k, N, O, P, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, y, z, bg, bh, bi, A, B, C, bj, bk, bl, bm int32
	var bn, bo, Q, R, S, ah, ai, aj, T, U, V, W, bp, q, r, s int32
	var t, bq, br, bs, bt, bu, bv, bw, bx, X, by, bz, bA, D int32
	var cb int64
	_, _ = bH, bM
	ak = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	bC = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	if l3 == ak {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 19792
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 124857
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+124398, b)
	a = m.M
a:
	bA = m.G1
	Fn4106(m, bA+19774, 1843, bA+3479)
	a = m.M
	D = 0
b:
	m.G0 = b + 64
	return D
g:
	if e == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if t == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		D = r
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < by {
		D = r
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bz
	if bz != 0 {
		D = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	D = r
	goto b
c:
	bp = m.G1
	Fn4106(m, bp+19774, W, bp+3479)
	a = m.M
	q = T
	r = 0
	s = U
	t = V
	goto g
H:
	d = Fn4116(m, j, -1, 1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto I
	}
	if 1073741823 < H {
		goto u
	}
	ax = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G55
	if ay == bR {
		goto J
	}
	bS = m.G55
	bT = m.Env.PyType_IsSubtype(m, ay, bS)
	a = m.M
	if bT == 0 {
		goto K
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aA = 0
	I = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if I != 0 {
		goto M
	}
	ah = aA
	ai = 0
	aj = 1847
w:
	T = ah
	U = ai
	V = d
	W = aj
	goto c
x:
	aw = 0
	T = o
	U = aw
	V = aw
	W = av
	goto c
N:
	bN = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[71])))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if at == 0 {
		goto O
	}
	bP = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	j = bP
P:
	au = 1845
	if j != 0 {
		goto H
	}
	av = au
	goto x
Q:
	if l == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
l:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
R:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483647), o)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto y
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if e != 0 {
		goto N
	}
	av = 1844
	goto x
s:
	if l2 != 1 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	g = F
	goto l
t:
	bD = m.G1
	bE = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, Y, bD+19792)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < 0 {
		goto Q
	}
	if l2 != 0 {
		g = l
		goto l
	}
	if l != 0 {
		g = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 19792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 124857
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+124398, b+32)
	a = m.M
	goto a
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto t
O:
	bQ = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	j = bQ
	goto P
d:
	ah = Q
	ai = R
	aj = S
	goto w
z:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	Q = bm
	R = bn
	S = bo
	goto d
m:
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		Q = B
		R = c
		S = C
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		Q = B
		R = c
		S = C
		goto d
	}
	bl = A
	bm = B
	bn = c
	bo = C
	goto z
e:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh <= 1073741823 {
		goto U
	}
	q = y
	r = bg
	s = z
	t = d
	goto g
A:
	y = be
	z = bf
	goto e
B:
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	be = bc
	bf = bd
	goto A
n:
	h = 0
	i = aa
o:
	if K != 0 {
		goto V
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = m.G14
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b3 != b4 {
		goto W
	}
	if aQ <= i {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b5+i<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR < 1073741824 {
		aT = aR
		ad = ab
		goto C
	}
	ae = ab
D:
	p = ae
	L = i + 1
X:
	if h == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G12
	if b9 == ca {
		goto Z
	}
	n = c
	k = 0
	N = -2147483647
	O = b + 60
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	P = Fn4115(m, n, O, N)
	a = m.M
	if k == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if P != 0 {
		goto aa
	}
	A = f
	B = p
	C = 1851
	goto m
I:
	aN = 0
	if 1073741823 < H {
		T = o
		U = aN
		V = aN
		W = au
		goto c
	}
	aO = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	v = 0
	aP = 1845
	if aO != 0 {
		T = v
		U = v
		V = v
		W = aP
		goto c
	}
	bl = j
	bm = v
	bn = v
	bo = aP
	goto z
K:
	bW = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[73])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aH == 0 {
		goto ab
	}
	bY = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bY
ac:
	if c != 0 {
		goto ad
	}
	ah = o
	ai = 0
	aj = 1849
	goto w
M:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		y = aD
		z = aD
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	u = 0
	if aF == u {
		bb = I
		bc = u
		bd = u
		goto B
	}
	y = u
	z = u
	goto e
ab:
	bZ = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	c = bZ
	goto ac
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G14
	if aI == b0 {
		goto ae
	}
	b1 = m.G13
	if aI != b1 {
		goto af
	}
ae:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		f = e
		aa = aJ
		K = aJ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
	aL = 0
	f = e
	aa = aL
	K = aL
	goto n
af:
	J = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if J == 0 {
		Q = o
		R = c
		S = 1850
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	if aM != 0 {
		f = J
		aa = -1
		K = aM
		goto n
	}
	A = J
	B = 0
	C = 1850
	goto m
f:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		be = h
		bf = c
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		y = h
		z = c
		goto e
	}
	bb = f
	bc = h
	bd = c
	goto B
V:
	aU = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aU != 0 {
		p = aU
		L = i
		goto X
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto f
	}
	b6 = m.G25
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = Fn4144(m, aV, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	A = f
	B = h
	C = 1850
	goto m
C:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aT + 1
	ae = ad
	goto D
W:
	if aQ <= i {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+16+i<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		ae = ac
		goto D
	}
	aT = aS
	ad = ac
	goto C
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
Z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
ai:
	af = 2
	ag = b + 56
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		n = w
		k = x
		N = af
		O = ag
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		n = w
		k = x
		N = af
		O = ag
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = w
	k = x
	N = af
	O = ag
	goto q
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		h = p
		i = L
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		h = p
		i = L
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = p
	i = L
	goto o
U:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	q = y
	r = bi
	s = z
	t = d
	goto g
}
func Fn5144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, ae, bo, z, af, P, ag, Q, ah, bp, bq, R, ai, S, aj int32
	var A, br, bs, bt, bu, bv, ak, T, U, al, bw, am, an, V, l, n int32
	var bx, by, bz, bA, ao, bB, W, X, bC, ap, bD, aq, bE, bF, c, ar int32
	var bG, as, bH, bI, bJ, at, bK, bL, au, bM, av, aw, ax, ay, h, az int32
	var aA, bN, bO, Y, Z, aB, aC, bP, B, C, r, aa, ab, e, aD, aE int32
	var aF, aG, D, f, g, bQ, ac, aH, aI, aJ, s, aK, aL, aM, bR, aN int32
	var bS, aO, bT, bU, d, aP, bV, bW, t, aQ, ad, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, E, F, G, a1, a2, a3, a4, i, j, k, H int32
	var a5, a6, u, v, w, I, a7, a8, a9, o, p, q, ba, bb, bc, bd int32
	var J, be, bf, K, bg, bh, x, L, bX, bY, bZ, N, bi, bj, O, bk int32
	var bl, bm, y int32
	var b0 int64
	_, _, _ = bt, bJ, bZ
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	b0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 56160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+124398, b+16)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bm = m.G1
	Fn5002(m, bm+56066, 522, bm+1555)
	a = m.M
	y = 0
d:
	m.G0 = b + 112
	return y
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 56160
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 27538
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, L+124398, b+48)
	a = m.M
	goto b
F:
	x = l + 2
	goto a
G:
	x = l + 3
	goto a
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[76])))
	bD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aq == X {
		goto H
	}
	bE = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, W, ap)
	a = m.M
	c = bE
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if c != 0 {
		goto J
	}
	ar = 0
	u = ar
	v = 524
	w = ar
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	a9 = m.G1
	Fn5002(m, a9+56066, v, a9+1555)
	a = m.M
	o = u
	p = w
	q = 0
s:
	if o == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		y = q
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		y = q
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		y = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = q
	goto d
t:
	ak = (2 - l2) & 3
	if ak == 0 {
		V = l2
		goto K
	}
	T = l2
	U = b + 80 + l2<<2
	al = ak
L:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if bw == 0 {
		x = T
		goto a
	}
	am = T + 1
	an = al + -1
	if an != 0 {
		T = am
		U = U + 4
		al = an
		goto L
	}
	V = am
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = V
	n = b + 80 + V<<2
M:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx == 0 {
		x = l
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if by != 0 {
		goto N
	}
	x = l + 1
	goto a
C:
	bu = m.G1
	bv = Fn5104(m, l3, af, b+88, b+80, l2, z, bu+56160)
	a = m.M
	if bv < 0 {
		goto b
	}
	goto t
q:
	if l2 != 2 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto e
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bp = m.G1
	bq = Fn5104(m, l3, af, b+88, b+80, l2, z, bp+56160)
	a = m.M
	if bq < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto r
N:
	bz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bz == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bA == 0 {
		goto G
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto M
	}
	goto e
H:
	bF = m.Env.PyObject_GetAttr(m, W, ap)
	a = m.M
	c = bF
	goto I
J:
	bG = m.G5
	if c != bG {
		goto S
	}
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 20011
	bH = m.G4
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, as+124562, b)
	a = m.M
T:
	a3 = 0
	a4 = 524
U:
	i = a3
	j = a4
	k = 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		u = i
		v = j
		w = k
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		u = i
		v = j
		w = k
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		u = i
		v = j
		w = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = i
	v = j
	w = k
	goto f
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	f = D
	g = D
V:
	bQ = Fn5135(m, e, aE, b+108, b+100, b+104, aD)
	a = m.M
	switch bQ + 1 {
	case 0:
		E = f
		F = 524
		G = g
		goto w
	case 1:
		goto W
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g == aJ {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	bR = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[77])))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aO == aM {
		goto X
	}
	bT = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, s, aN)
	a = m.M
	d = bT
Y:
	if d == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bW, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ < 1073741824 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
p:
	if t == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f = ac
	g = s
	goto V
z:
	e = h
	aD = ay
	aE = 0
	goto u
S:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G16
	bL = m.G1
	if at == bK {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	bM = m.G35
	if at != bM {
		goto ac
	}
ab:
	av = m.Env.PyDict_Size(m, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw <= 1073741823 {
		goto ad
	}
	r = c
	aa = 1
	ab = av
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r != 0 {
		e = r
		aD = aa
		aE = ab
		goto u
	}
	goto T
ac:
	if au == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ay = 0
	h = m.Env.PyObject_VectorcallMethod(m, au, b+88, int32(-2147483647), ay)
	a = m.M
	if h != 0 {
		goto af
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	a3 = az
	a4 = 524
	goto U
ad:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + ax
	r = c
	aa = ax
	ab = av
	goto A
g:
	r = B
	aa = 0
	ab = C
	goto A
ae:
	bP = m.Env.PyObject_GetIter(m, c)
	a = m.M
	B = bP
	C = 0
	goto g
af:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = m.G13
	if aA == bN {
		goto z
	}
	bO = m.G14
	if aA == bO {
		goto z
	}
	Y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = 0
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		B = Y
		C = Z
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		B = Y
		C = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = Y
	C = Z
	goto g
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		i = E
		j = F
		k = G
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		i = E
		j = F
		k = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = E
	j = F
	k = G
	goto m
x:
	E = ac
	F = 525
	G = s
	goto w
W:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		o = f
		p = g
		q = aY
		goto s
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	o = f
	p = g
	q = a0
	goto s
X:
	bU = m.Env.PyObject_GetAttr(m, s, aN)
	a = m.M
	d = bU
	goto Y
aa:
	ad = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aS = ad
ah:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto p
ag:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR
	goto ah
}
func Fn5153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, P, a3, s, Q, B, R, C, S, a4, a5, D, T, E, U int32
	var t, a6, a7, a8, a9, ba, V, F, G, W, bb, X, Y, H, l, n int32
	var bc, bd, be, bf, Z, bg, o, bh, c, d, bi, I, bj, bk, bl, bm int32
	var aa, i, bn, bo, bp, bq, br, J, ab, ac, ad, ae, bs, af, ag, bt int32
	var bu, bv, bw, ah, bx, ai, by, bz, u, k, bA, bB, aj, bC, v, bD int32
	var bE, bF, ak, j, al, bG, bH, bI, am, p, an, ao, w, bJ, bK, ap int32
	var aq, bL, ar, as, bM, bN, bO, bP, at, bQ, au, K, av, aw, ax, bR int32
	var ay, az, bS, bT, bU, bV, aA, bW, aB, L, aC, aD, aE, N, aF, aG int32
	var aH, bX, aI, aJ, bY, bZ, b0, b1, aK, b2, aL, g, h, aM, b3, O int32
	var aN, aO, aP, aQ, aR, aS, e, f, aT, aU, x, aV, aW, q, y, b4 int32
	var b5, b6, z, aX, aY, A, aZ, a0, a1, r int32
	var b7 int64
	var b8, b9, ca, cb float64
	_, _ = a8, b6
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	b7 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto n
	}
	Q = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 54508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+124398, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a1 = m.G1
	Fn5002(m, a1+54477, 718, a1+1555)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 54508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, y+124398, b+32)
	a = m.M
	goto d
E:
	q = l + 2
	goto c
F:
	q = l + 3
	goto c
g:
	bg = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	bh = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o != bh {
		goto G
	}
	bi = m.G5
	if d != bi {
		goto h
	}
k:
	bs = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[83])))
	if c == af {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G26
	if ag != bt {
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu&-6 != 8 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = base.B2i32(bv == 1)
q:
	if N == 0 {
		goto p
	}
H:
	aF = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		e = aF
		f = d
		goto b
	}
	aH = m.G17
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	e = aH
	f = d
b:
	if f == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = e
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		r = e
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		r = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto f
r:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto J
	}
	F = l2
	G = b + 56 + l2<<2
	W = V
K:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		q = F
		goto c
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto K
	}
	H = X
J:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = H
	n = b + 56 + H<<2
L:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc == 0 {
		q = l
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bd != 0 {
		goto M
	}
	q = l + 1
	goto c
B:
	a9 = m.G1
	ba = Fn5104(m, l3, Q, b+64, b+56, l2, s, a9+54508)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn5104(m, l3, Q, b+64, b+56, l2, s, a4+54508)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto o
M:
	be = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bf == 0 {
		goto F
	}
	Z = l + 4
	if Z != 2 {
		l = Z
		n = n + 16
		goto L
	}
	goto g
i:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		e = aQ
		f = d
		goto b
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	e = aS
	f = d
	goto b
s:
	aN = m.G18
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		e = aN
		f = d
		goto b
	}
	aP = m.G18
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	e = aP
	f = d
	goto b
m:
	if O == 0 {
		goto i
	}
	goto s
a:
	Fn4980(m, g)
	a = m.M
	aM = m.G1
	Fn5002(m, aM+54477, h, aM+1555)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = 0
	f = b3
	goto b
p:
	bX = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[84])))
	if c == aI {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G26
	if aJ != bY {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ&-6 != 8 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = base.B2i32(b0 == 2)
	goto m
S:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
	if bz == 0 {
		goto t
	}
	u = 0
	k = 727
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[86])))
	aj = Fn5148(m, d, bB)
	a = m.M
	if aj < u {
		g = u
		h = k
		goto a
	}
	if aj != 0 {
		goto t
	}
	bC = m.G1
	v = m.Env.PyObject_Repr(m, d)
	a = m.M
	if v == 0 {
		g = u
		h = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[87])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bF = m.G27
	if bE == bF {
		j = v
		goto T
	}
	ak = Fn5143(m, v, bD)
	a = m.M
	if ak == 0 {
		g = u
		h = k
		goto a
	}
	j = ak
T:
	al = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	p = Fn5129(m, b+64, 3, bI+42, am<<25>>31+int32(uint32(am)>>2)&7)
	a = m.M
	if p != 0 {
		goto U
	}
	g = j
	h = k
	goto a
u:
	if ae == 0 {
		goto S
	}
	goto k
h:
	aa = 719
	i = m.Env.PyObject_RichCompare(m, d, o, int32(2))
	a = m.M
	if i != 0 {
		goto V
	}
	g = 0
	h = aa
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G10
	if I == bj {
		goto h
	}
	bk = m.G26
	if I != bk {
		goto W
	}
	if d == o {
		goto k
	}
	goto h
W:
	bl = m.G27
	if I != bl {
		goto h
	}
	if d == o {
		goto k
	}
	bm = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	ae = base.B2i32(bm != 0)
	goto u
V:
	bn = m.G18
	if i == bn {
		goto v
	}
	bo = m.G17
	if i == bo {
		goto v
	}
	bp = m.G5
	if i != bp {
		goto X
	}
v:
	bq = m.G18
	J = base.B2i32(i == bq)
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto w
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ad = 0
	if J < ad {
		g = ad
		h = aa
		goto a
	}
	ae = J
	goto u
X:
	br = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	J = br
	goto Y
I:
	bw = m.G10
	if ag == bw {
		b8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		N = base.F64_eq(b8, float64(1))
		goto q
	}
	ah = 0
	bx = m.Env.PyObject_RichCompare(m, c, af, int32(2))
	a = m.M
	ai = Fn5127(m, bx)
	a = m.M
	if ah <= ai {
		N = ai
		goto q
	}
	g = ah
	h = 720
	goto a
t:
	bL = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[84])))
	if c == ar {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G26
	if as != bM {
		goto aa
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN&-6 != 8 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.B2i32(bO == 2)
y:
	if K == 0 {
		goto x
	}
Z:
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		e = av
		f = d
		goto b
	}
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	e = ax
	f = d
	goto b
U:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	w = 0
	bJ = m.G57
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Fn5037(m, bK, p, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		g = w
		h = k
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		g = w
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = w
	h = k
	goto a
x:
	bR = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[90])))
	if c == ay {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G26
	if az != bS {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT&-6 != 8 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = base.B2i32(bU == 3)
A:
	if L == 0 {
		goto i
	}
ab:
	aC = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		e = aC
		f = d
		goto b
	}
	aE = m.G18
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	e = aE
	f = d
	goto b
aa:
	bP = m.G10
	if as == bP {
		b9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		K = base.F64_eq(b9, float64(2))
		goto y
	}
	at = 0
	bQ = m.Env.PyObject_RichCompare(m, c, ar, int32(2))
	a = m.M
	au = Fn5127(m, bQ)
	a = m.M
	if at <= au {
		K = au
		goto y
	}
	g = at
	h = 728
	goto a
ac:
	bV = m.G10
	if az == bV {
		ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
		L = base.F64_eq(ca, float64(3))
		goto A
	}
	aA = 0
	bW = m.Env.PyObject_RichCompare(m, c, ay, int32(2))
	a = m.M
	aB = Fn5127(m, bW)
	a = m.M
	if aA <= aB {
		L = aB
		goto A
	}
	g = aA
	h = 731
	goto a
R:
	b1 = m.G10
	if aJ == b1 {
		cb = *(*float64)(unsafe.Add(a, uint32(c)+8))
		O = base.F64_eq(cb, float64(2))
		goto m
	}
	aK = 0
	b2 = m.Env.PyObject_RichCompare(m, c, aI, int32(2))
	a = m.M
	aL = Fn5127(m, b2)
	a = m.M
	if aK <= aL {
		O = aL
		goto m
	}
	g = aK
	h = 723
	goto a
}
func Fn5529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, t, Z, F, aa, bN, ab, ac, u, bO, bP, ad, ae, af, ag, ah int32
	var b, ai, bQ, R, bR, w, aj, ak, bS, bT, bU, al, j, bV, bW, S int32
	var T, am, an, ao, ap, x, v, aq, ar, as, at, au, av, aw, ax, ay int32
	var bX, U, bY, y, az, aA, bZ, b0, b1, aB, c, aC, G, aD, b2, aE int32
	var aF, p, b3, b4, aG, aH, aI, aJ, l, aK, aL, b5, z, b6, b7, b8 int32
	var b9, ca, d, aM, aN, aO, aP, cb, cc, aQ, A, aR, aS, aT, aU, aV int32
	var cd, V, H, aW, i, aX, ce, W, cf, B, aY, aZ, cg, ch, ci, a0 int32
	var e, a1, I, a2, cj, a3, a4, q, ck, cl, a5, a6, a7, a8, a9, ba int32
	var X, n, bb, bc, cm, C, cn, co, cp, cq, cr, f, bd, be, bf, bg int32
	var cs, ct, bh, D, bi, bj, bk, bl, bm, bn, bo, bp, cu, Y, J, bq int32
	var E, K, br, bs, bt, bu, bv, bw, bx, by, bz, bA, r, s, o, k int32
	var bB, bC, bD, bE, L, N, bF, bG, g, h, bH, O, bI, bJ, bK int32
	var bL, P, Q int64
	_, _, _ = bO, b3, ck
	bM = m.G0
	t = bM - 16
	m.G0 = t
	Z = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	if aa < 1 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bN != 20 {
		goto i
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[92]))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(ab+992884+ac<<2)+1964))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(u))) = bL
	bO = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	b = u
D:
	ai = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[93])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[94])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if w == 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		j = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
	j = w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = m.G12
	if bV == bW {
		goto F
	}
	x = j
	v = 0
	aq = t + 12
	ar = -2147483648
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	at = Fn5388(m, x, aq, ar)
	a = m.M
	if v == as {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if at != 0 {
		goto H
	}
	g = b
	h = 263
a:
	bH = m.G1
	Fn5391(m, bH+27006, h, bH+2478)
	a = m.M
	O = g
	bI = 0
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	m.G0 = t + 16
	return bI
i:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+152))
	ad = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if ad != 0 {
		b = ad
		goto D
	}
	ae = 255
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		g = af
		h = ae
		goto a
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	g = ah
	h = ae
	goto a
E:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto m
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ak, bT)
	a = m.M
	if bU != 0 {
		goto J
	}
	g = b
	h = 263
	goto a
m:
	al = Fn5394(m, R)
	a = m.M
	if al != 0 {
		j = al
		goto j
	}
	g = b
	h = 263
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
F:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
K:
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	x = S
	v = T
	aq = t + 8
	ar = 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[93])))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bX, U, bY)
	a = m.M
	if y == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		c = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	c = y
o:
	aC = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[96])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[97])))
	if aD < 1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b2 != 32 {
		goto p
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[97]))) = aF
	p = *(*int32)(unsafe.Add(a, uint32(aE+992884+aF<<2)+2000))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(p))) = P
	b3 = m.Env.PyObject_Init(m, p, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	l = p
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 1
O:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
P:
	b5 = m.G2
	z = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	d = Fn5531(m, b6, b5+2844, b7, l, b8, b9, ca)
	a = m.M
	if d == 0 {
		A = l
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G48
	if cb != cc {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ <= 1073741823 {
		goto R
	}
	i = d
e:
	aX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[93])))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[103])))
	cf = *(*int32)(unsafe.Add(a, uint32(W)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ce, W, cf)
	a = m.M
	if B == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		e = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aY + 1
	e = B
s:
	a1 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[104])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[105])))
	if a2 < 1 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cj != 32 {
		goto t
	}
	a3 = m.G1
	a4 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[105]))) = a4
	q = *(*int32)(unsafe.Add(a, uint32(a3+992884+a4<<2)+2036))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(q))) = Q
	ck = m.Env.PyObject_Init(m, q, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	n = q
T:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bb {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 1
U:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
V:
	cm = m.G2
	C = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	co = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	cp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[100])))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	f = Fn5531(m, cn, cm+2845, co, n, cp, cq, cr)
	a = m.M
	if f == 0 {
		D = n
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = m.G48
	if cs != ct {
		goto W
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto X
	}
	E = f
g:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto Y
	}
	bv = E
	bw = 265
	bx = i
Z:
	r = bv
	s = bw
	o = bx
	k = 0
b:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if k == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if r == 0 {
		g = b
		h = s
		goto a
	}
	L = r
	N = s
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		g = b
		h = N
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		g = b
		h = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	g = b
	h = N
	goto a
M:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aA, b0)
	a = m.M
	if b1 != 0 {
		goto ab
	}
	g = b
	h = 266
	goto a
x:
	aB = Fn5394(m, U)
	a = m.M
	if aB != 0 {
		c = aB
		goto o
	}
	g = b
	h = 266
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	bA = 0
	r = bA
	s = by
	o = bz
	k = bA
	goto b
z:
	by = 270
	bz = i
	goto y
A:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bv = bs
	bw = bt
	bx = bu
	goto Z
B:
	if 1073741823 < Y {
		E = J
		goto g
	}
	bq = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		E = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = J
	goto g
W:
	bp = m.Env.PyFrozenSet_New(m, f)
	a = m.M
	if bp != 0 {
		goto ac
	}
	r = 0
	s = 268
	o = i
	k = f
	goto b
X:
	bo = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	Y = bo
	J = f
	goto B
f:
	bi = 269
	bj = m.G1
	Fn5391(m, bj+33412, bi, bj+2478)
	a = m.M
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		r = e
		s = bi
		o = i
		k = bk
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	bn = 269
	if bm == 0 {
		br = D
		bs = e
		bt = bn
		bu = i
		goto A
	}
	r = e
	s = bn
	o = i
	k = bk
	goto b
ad:
	a9 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	ba = 266
	X = 0
	if a9 != 0 {
		r = X
		s = ba
		o = c
		k = X
		goto b
	}
	br = A
	bs = X
	bt = ba
	bu = c
	goto A
C:
	if 1073741823 < V {
		i = H
		goto e
	}
	aW = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		i = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = H
	goto e
Q:
	aV = m.Env.PyFrozenSet_New(m, d)
	a = m.M
	if aV != 0 {
		goto ae
	}
	L = d
	N = 265
	goto aa
R:
	aU = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	V = aU
	H = d
	goto C
d:
	aR = 266
	aS = m.G1
	Fn5391(m, aS+33412, aR, aS+2478)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if aT <= 1073741823 {
		goto ad
	}
	by = aR
	bz = c
	goto y
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aG = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aG != 0 {
		l = aG
		goto N
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		A = aH
		goto d
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	A = aJ
	goto d
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	V = cd
	H = aV
	goto C
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto af
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aZ, ch)
	a = m.M
	if ci == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	a0 = Fn5394(m, W)
	a = m.M
	if a0 == 0 {
		goto z
	}
	e = a0
	goto s
t:
	cl = *(*int32)(unsafe.Add(a, uint32(I)+152))
	a5 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if a5 != 0 {
		n = a5
		goto T
	}
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		D = a6
		goto f
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	D = a8
	goto f
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = cu
	J = bp
	goto B
Y:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = i
	O = b
	bI = K
	goto I
}
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, V, bh, w, W, G, X, H, Y, bi, bj, I, Z, J, aa int32
	var x, bk, bl, bm, bn, bo, ab, K, L, ac, bp, ad, ae, N, i, j int32
	var bq, br, bs, bt, af, ag, bu, k, bv, O, bw, o, ah, ai, bx, by int32
	var bz, aj, d, bA, ak, bB, al, bC, bD, c, am, an, ao, bE, bF, ap int32
	var e, aq, ar, as, bG, P, bH, p, at, au, bI, bJ, bK, av, f, bL int32
	var aw, bM, ax, bN, bO, g, ay, az, bP, bQ, Q, R, aA, aB, aC, aD int32
	var l, q, aE, aF, aG, r, aH, aI, aJ, aK, bR, bS, S, T, aL, aM int32
	var aN, aO, aP, s, n, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, y int32
	var U, z, a0, a1, A, a2, a3, h, a4, a5, a6, t, B, a7, a8, C int32
	var a9, ba, u, D, bT, bU, bV, E, bb, bc, F, bd, be, bf, v int32
	var bW int64
	_, _ = bm, bV
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto m
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 77956
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+124398, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bf = m.G1
	Fn5680(m, bf+77905, 560, bf+3791)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 77956
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+124398, b+32)
	a = m.M
	goto c
G:
	u = i + 2
	goto b
H:
	u = i + 3
	goto b
f:
	ag = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[110])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if o == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	d = o
o:
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[111])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if al == 0 {
		goto J
	}
	bC = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	c = bC
K:
	if c == 0 {
		y = d
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ap = 0
	e = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if e == 0 {
		A = ap
		goto r
	}
	as = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[109])))
	P = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[110])))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bG, P, bH)
	a = m.M
	if p == 0 {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		f = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
	f = p
s:
	bL = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[113])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ax == 0 {
		goto N
	}
	bN = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, aw)
	a = m.M
	g = bN
O:
	if g == 0 {
		U = f
		z = e
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = m.G12
	if bP == bQ {
		goto P
	}
	l = 0
	q = g
	aE = b + 68
	aF = -2147483648
Q:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	r = Fn5667(m, q, aE, aF)
	a = m.M
	if l == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if r == 0 {
		y = e
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G12
	if bR == bS {
		goto R
	}
	aP = b + 68
	s = c
	n = 0
	aQ = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aR = Fn5667(m, s, aP, aQ)
	a = m.M
	if n == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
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
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aR != 0 {
		t = aR
		goto T
	}
a:
	a6 = m.G1
	Fn5680(m, a6+77905, 561, a6+3791)
	a = m.M
	t = 0
T:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		v = t
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		v = t
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = t
	goto e
z:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto U
	}
	K = l2
	L = b + 56 + l2<<2
	ac = ab
V:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if bp == 0 {
		u = K
		goto b
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto V
	}
	N = ad
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = N
	j = b + 56 + N<<2
W:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		u = i
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto X
	}
	u = i + 1
	goto b
D:
	bn = m.G1
	bo = Fn5882(m, l3, W, b+64, b+56, l2, w, bn+77956)
	a = m.M
	if bo < 0 {
		goto c
	}
	goto z
m:
	if l2 != 2 {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bi = m.G1
	bj = Fn5882(m, l3, W, b+64, b+56, l2, w, bi+77956)
	a = m.M
	if bj < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
E:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
X:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto H
	}
	af = i + 4
	if af != 2 {
		i = af
		j = j + 16
		goto W
	}
	goto f
I:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ac
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ai, by)
	a = m.M
	if bz == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aj = Fn5683(m, O)
	a = m.M
	if aj == 0 {
		goto a
	}
	d = aj
	goto o
J:
	bD = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	c = bD
	goto K
h:
	if h == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		h = A
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		h = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
	goto h
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if c == 0 {
		h = U
		goto h
	}
	A = U
	goto r
g:
	U = 0
	z = y
	goto t
M:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, au, bJ)
	a = m.M
	if bK == 0 {
		y = e
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn5683(m, P)
	a = m.M
	if av == 0 {
		y = e
		goto g
	}
	f = av
	goto s
N:
	bO = m.Env.PyObject_GetAttr(m, f, aw)
	a = m.M
	g = bO
	goto O
P:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
af:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	l = R
	q = Q
	aE = b + 64
	aF = 1
	goto Q
R:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aP = b + 64
	s = S
	n = T
	aQ = 3
	goto S
}
func Fn6128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, bb, b, e, bc, bd, Q, be, bf, bg, bh, R, C, bi, S, bj int32
	var bk, l, q, bl, T, U, V, bm, W, D, bn, X, bo, bp, n, bq int32
	var Y, Z, aa, ab, br, E, bs, r, ac, ad, bt, bu, bv, ae, bw, af int32
	var F, bx, ag, by, bz, f, ah, ai, bA, bB, bC, t, aj, G, ak, al int32
	var am, an, ao, bD, ap, bE, u, aq, ar, bF, o, as, bG, at, H, bH int32
	var au, av, bI, aw, I, bJ, ax, bK, bL, g, ay, az, bM, bN, bO, v int32
	var aA, J, aB, aC, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, h, aM int32
	var bP, bQ, bR, x, aN, K, aO, aP, aQ, aR, aS, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, i, b4, aT, b5, aU, b6, b7, j, y int32
	var aV, b8, b9, L, N, aW, aX, aY, aZ, s, a0, p, a1, ca, a2, a3 int32
	var a4, a5, a6, z, a7, a8, O, a9, c, d, P, cb, ba, A, B int32
	k = 0
	bb = m.G0
	b = bb - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		B = k
	}
d:
	m.G0 = b + 32
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5693(m, l0)
	a = m.M
	B = A
	goto d
a:
	P = 0
	cb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cb == P {
		A = P
		goto b
	}
	ba = m.G1
	Fn6027(m)
	a = m.M
	Fn5680(m, ba+81606, d, ba+3791)
	a = m.M
	A = P
	goto b
e:
	b4 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[115])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aU == 0 {
		goto z
	}
	b6 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, i, aT)
	a = m.M
	j = b6
A:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto B
	}
	if 1073741823 < y {
		goto m
	}
	aV = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b9 = m.G12
	if b8 == b9 {
		goto C
	}
	s = j
	a0 = b + 4
	p = 0
	a1 = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	a2 = Fn5667(m, s, a0, a1)
	a = m.M
	if p == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if a2 != 0 {
		goto E
	}
	c = l1
	d = 2893
	goto a
g:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5994(m, o, bY, bZ, b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5630(m, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5630(m, b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5630(m, b3)
	a = m.M
	c = o
	d = 2899
	goto a
o:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
F:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	x = m.Env.PyObject_VectorcallMethod(m, bR, b, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto h
	}
	K = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		aP = K
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
G:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if x == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5994(m, o, bS, bT, bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5705(m, o, bV, bW, bX)
	a = m.M
	c = o
	d = 2897
	goto a
q:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		c = l1
		d = q
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		c = l1
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = l1
	d = q
	goto a
H:
	aJ = m.Env.PyObject_GetAttr(m, H, at)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto o
	}
	goto g
c:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		goto b
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	goto b
y:
	if l2 != 0 {
		goto I
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	Fn5993(m, o, b+16, b+12, b+8)
	a = m.M
	Fn5990(m, o, b+28, b+24, b+20)
	a = m.M
	bG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[114])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if au == as {
		goto H
	}
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, H, at)
	a = m.M
	if av == 0 {
		goto g
	}
	h = av
	goto o
J:
	bw = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[114])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ag == 0 {
		goto K
	}
	by = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, F, af)
	a = m.M
	f = by
L:
	ah = 2895
	if f == 0 {
		c = l1
		d = ah
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
M:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	t = m.Env.PyObject_VectorcallMethod(m, bC, b, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	G = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		al = G
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
N:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if t == 0 {
		c = l1
		d = ah
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bD = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ap {
		goto O
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ap + 1
O:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bF = m.G5
	B = bF
	goto d
x:
	if l2 != 0 {
		goto c
	}
	c = l1
	d = 2893
	goto a
w:
	bd = m.G5
	if l2 == bd {
		goto P
	}
	Q = 2874
	if l2 == 0 {
		c = l1
		d = Q
		goto a
	}
	be = m.G1
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+36494)
	a = m.M
	c = l1
	d = Q
	goto a
P:
	bh = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if S == 0 {
		goto Q
	}
	bj = m.T0[S].(func(*base.Module, int32, int32) int32)(m, C, R)
	a = m.M
	l = bj
R:
	q = 2892
	if l == 0 {
		c = l1
		d = q
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = m.Env.PySequence_Contains(m, l, bl)
	a = m.M
	if T < 0 {
		w = l
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if T == 1 {
		goto S
	}
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[118])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if X == 0 {
		goto T
	}
	bo = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	n = bo
U:
	if n == 0 {
		c = l1
		d = q
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = m.Env.PySequence_Contains(m, n, bq)
	a = m.M
	if Y < 0 {
		w = n
		goto q
	}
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
	if Y != 1 {
		goto J
	}
S:
	ab = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109])))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[110])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if r == 0 {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		i = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	i = r
	goto e
Q:
	bk = m.Env.PyObject_GetAttr(m, C, R)
	a = m.M
	l = bk
	goto R
T:
	bp = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	n = bp
	goto U
V:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto u
	}
	bt = m.G22
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ad, bu)
	a = m.M
	if bv != 0 {
		goto W
	}
	c = l1
	d = 2893
	goto a
u:
	ae = Fn5683(m, E)
	a = m.M
	if ae != 0 {
		i = ae
		goto e
	}
	c = l1
	d = 2893
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
K:
	bz = m.Env.PyObject_GetAttr(m, F, af)
	a = m.M
	f = bz
	goto L
I:
	bI = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[114])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ax == 0 {
		goto X
	}
	bK = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, I, aw)
	a = m.M
	g = bK
Y:
	ay = 2899
	if g == 0 {
		c = l1
		d = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	v = m.Env.PyObject_VectorcallMethod(m, bO, b, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto k
	}
	J = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		aC = J
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB
aa:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if v == 0 {
		c = l1
		d = ay
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
X:
	bL = m.Env.PyObject_GetAttr(m, I, aw)
	a = m.M
	g = bL
	goto Y
z:
	b7 = m.Env.PyObject_GetAttr(m, i, aT)
	a = m.M
	j = b7
	goto A
B:
	O = 2893
	if 1073741823 < y {
		c = l1
		d = O
		goto a
	}
	a9 = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		c = l1
		d = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = l1
	d = O
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	s = L
	a0 = b
	p = N
	a1 = 2
	goto D
E:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = a2
	goto d
}
func Fn6470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bf, b, bg, F, G, S, bh, bi, l, z, bj, bk, bl, A, T int32
	var c, bm, U, bn, V, bo, B, bp, bq, br, W, X, bs, q, Y, Z int32
	var bt, bu, C, bv, aa, bw, bx, H, by, ab, bz, bA, f, ac, bB, bC int32
	var bD, bE, ad, ae, af, ag, ah, ai, I, bF, bG, j, aj, ak, al, bH int32
	var am, bI, an, bJ, bK, ao, ap, aq, ar, as, J, h, at, bL, K, bM int32
	var s, au, av, bN, bO, bP, aw, g, bQ, ax, bR, ay, bS, bT, i, L int32
	var bU, az, bV, aA, bW, bX, k, bY, bZ, D, n, aB, aC, aD, aE, b0 int32
	var aF, N, b1, aG, aH, o, t, u, aI, aJ, v, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, p, r, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, O, P, Q, d, e, a8, w, a9, ba, bb, x int32
	var E, bc, bd, be, y int32
	var b2 int64
	_, _ = bl, br
	R = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bg = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == R {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 9934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+124398, b)
	a = m.M
b:
	be = m.G1
	Fn6377(m, be+9886, 54, be+2793)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
l:
	if q != 0 {
		goto C
	}
	d = 0
	e = 55
a:
	a8 = m.G1
	Fn6377(m, a8+9886, e, a8+2793)
	a = m.M
	w = d
	a9 = 0
D:
	if w == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = a9
E:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		y = x
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		y = x
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		y = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = x
	goto c
F:
	bs = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	q = bs
	goto l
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
f:
	bm = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[120])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if V == 0 {
		goto F
	}
	bo = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	q = bo
	goto l
j:
	if l2 != 1 {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	c = A
	goto f
k:
	bh = m.G1
	bi = Fn6461(m, l3, l1+l2<<2, b+64, b+60, l2, F, bh+9934)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto G
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 9934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, z+124398, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto k
C:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if q == bt {
		goto J
	}
	bv = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	if C == 0 {
		goto K
	}
	bw = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	H = bw
L:
	if H != 0 {
		x = H
		goto E
	}
	d = 0
	e = 56
	goto a
J:
	by = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[121])))
	if C == 0 {
		goto M
	}
	bz = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = bz
N:
	ac = 58
	if f != 0 {
		goto O
	}
	d = 0
	e = ac
	goto a
K:
	bx = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	H = bx
	goto L
M:
	bA = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = bA
	goto N
O:
	bB = m.G18
	if f == bB {
		goto n
	}
	bC = m.G17
	if f == bC {
		goto n
	}
	bD = m.G5
	if f != bD {
		goto P
	}
n:
	bE = m.G18
	af = base.B2i32(f == bE)
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if af != 0 {
		goto R
	}
	h = 0
S:
	at = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[122])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[123])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bL, K, bM)
	a = m.M
	if s == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		g = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	g = s
p:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[124])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto U
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	i = bS
V:
	L = 0
	if i == L {
		p = L
		r = g
		goto d
	}
	bU = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[125])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aA == 0 {
		goto W
	}
	bW = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	k = bW
X:
	if k == 0 {
		p = L
		r = g
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G12
	if bY != bZ {
		goto Y
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	b0 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[126])))
	if aF == 0 {
		goto ab
	}
	aH = b + 64
	o = aF
	t = D
	u = n
	aI = 2
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
ad:
	v = m.Env.PyObject_Vectorcall(m, t, aH, aI, o)
	a = m.M
	if u == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aU = 63
	if v == 0 {
		d = h
		e = aU
		goto a
	}
	Fn6471(m, v)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		d = h
		e = aU
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	aX = 63
	if aW == 0 {
		O = h
		P = v
		Q = aX
		goto h
	}
	d = h
	e = aX
	goto a
h:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = O
	e = Q
	goto a
v:
	w = j
	a9 = j
	goto D
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		d = ad
		e = ac
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	as = 58
	J = 0
	if ar == J {
		O = J
		P = f
		Q = as
		goto h
	}
	d = J
	e = as
	goto a
P:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ae < ad {
		goto ae
	}
	af = ae
	goto Q
R:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
af:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), I)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if j == 0 {
		d = I
		e = 59
		goto a
	}
	al = m.G5
	if j == al {
		h = al
		goto S
	}
	bH = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[120])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if an == 0 {
		goto ag
	}
	bJ = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, j)
	a = m.M
	ao = bJ
ah:
	if 0 <= ao {
		goto ai
	}
	d = j
	e = 61
	goto a
ag:
	bK = m.Env.PyObject_SetAttr(m, c, am, j)
	a = m.M
	ao = bK
	goto ah
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
	goto v
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto x
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP != 0 {
		goto aj
	}
	d = h
	e = 63
	goto a
x:
	aw = Fn6380(m, K)
	a = m.M
	if aw != 0 {
		g = aw
		goto p
	}
	d = h
	e = 63
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	bT = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	i = bT
	goto V
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if i == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a4 = 63
	if p == 0 {
		d = h
		e = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		d = h
		e = a4
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	a7 = 63
	if a6 != 0 {
		d = h
		e = a7
		goto a
	}
	O = h
	P = p
	Q = a7
	goto h
W:
	bX = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	k = bX
	goto X
ak:
	p = k
	r = g
	goto d
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	p = k
	r = D
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	b1 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[126])))
	if aG == N {
		goto ak
	}
	aH = b + 68
	o = aG
	t = g
	u = N
	aI = -2147483647
	goto ac
}
func Fn6475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ad, br, N, O, ae, bs, bt, af, bu, z, ag, P, bv, A int32
	var bw, bx, by, B, ah, ai, Q, aj, bz, C, ak, R, bA, al, c, bB int32
	var am, bC, D, bD, bE, bF, E, an, ao, ap, bG, d, bH, bI, bJ, bK int32
	var aq, ar, as, at, au, bL, h, av, bM, bN, i, aw, ax, ay, az, aA int32
	var F, bO, aB, aC, bP, bQ, e, bR, aD, bS, aE, bT, bU, g, aF, aG int32
	var bV, aH, bW, aI, bX, aJ, bY, bZ, j, b0, b1, b2, S, T, aK, aL int32
	var aM, aN, aO, G, aP, p, b3, k, aQ, q, aR, aS, aT, aU, aV, aW int32
	var aX, aY, H, aZ, a0, a1, a2, b4, U, V, W, X, Y, Z, r, s int32
	var t, u, v, w, a3, a4, l, x, n, o, I, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, b5, aa, b6, bf, bg, bh, bi, bj, bk, ab, J int32
	var ac, bl, f, K, bm, bn, L, bo, bp, y int32
	var b7 int64
	_, _ = by, bF
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 69449
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 124857
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+124398, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	ap = m.G1
	Fn6377(m, ap+69349, 111, ap+2793)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
p:
	if d == 0 {
		goto d
	}
	bH = m.G18
	if d == bH {
		goto q
	}
	bI = m.G17
	if d == bI {
		goto q
	}
	bJ = m.G5
	if d != bJ {
		goto E
	}
q:
	bK = m.G18
	ar = base.B2i32(d == bK)
F:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if ar == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[130])))
	if h == 0 {
		aA = c
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
J:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[121])))
	i = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483647), h)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if i != 0 {
		goto K
	}
	aA = 0
I:
	F = 0
	U = F
	V = aA
	W = F
	X = F
	Y = F
	Z = 113
L:
	if V == 0 {
		l = U
		x = W
		n = X
		o = Y
		I = Z
		goto h
	}
	r = U
	s = V
	t = W
	u = X
	v = Y
	w = Z
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		l = r
		x = t
		n = u
		o = v
		I = w
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		l = r
		x = t
		n = u
		o = v
		I = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = r
	x = t
	n = u
	o = v
	I = w
h:
	if o == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	bb = m.G1
	Fn6377(m, bb+69349, I, bb+2793)
	a = m.M
	if x != 0 {
		aa = x
		goto v
	}
M:
	f = 0
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		y = f
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		y = f
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		y = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = f
	goto c
N:
	bG = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bG
	goto p
m:
	bA = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[121])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if am == 0 {
		goto N
	}
	bC = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bC
	goto p
n:
	if l2 != 1 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bz = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[129])))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	R = C
	goto m
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
o:
	bs = m.G1
	bt = Fn6461(m, l3, l1+l2<<2, b+64, b+56, l2, N, bs+69449)
	a = m.M
	if bt < 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		P = af
		goto Q
	}
	bu = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[129])))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	P = z
Q:
	if l2 != 0 {
		R = P
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv != 0 {
		R = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 69449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+124398, b+32)
	a = m.M
	goto f
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	goto o
w:
	if 1073741823 < ab {
		f = J
		goto a
	}
	bl = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl
	if bl != 0 {
		f = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	f = J
	goto a
d:
	bk = m.G1
	Fn6377(m, bk+69349, 112, bk+2793)
	a = m.M
	goto M
T:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
E:
	aq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aq < 0 {
		goto T
	}
	ar = aq
	goto F
G:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		f = bf
		goto a
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	f = bh
	goto a
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = b6
	J = 0
	ac = aa
	goto w
e:
	be = m.G1
	Fn6377(m, be+69349, 117, be+2793)
	a = m.M
	b5 = m.G5
	aa = b5
	goto v
U:
	Fn6471(m, q)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
K:
	bO = m.G5
	if i == bO {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB <= 1073741823 {
		goto W
	}
	f = i
	goto a
V:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[123])))
	e = Fn6368(m, bQ)
	a = m.M
	if e == 0 {
		goto e
	}
	bR = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aE == 0 {
		goto X
	}
	bT = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	g = bT
Y:
	aF = 0
	aG = 117
	bV = m.G5
	if g != 0 {
		goto Z
	}
	aH = 0
	r = aH
	s = e
	t = bV
	u = aH
	v = aF
	w = aG
	goto u
W:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	ab = aC
	J = i
	ac = i
	goto w
X:
	bU = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	g = bU
	goto Y
Z:
	bW = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[125])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aJ == 0 {
		goto aa
	}
	bY = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	j = bY
ab:
	b0 = m.G5
	if j != 0 {
		goto ac
	}
	r = g
	s = e
	t = b0
	u = 0
	v = aF
	w = aG
	goto u
aa:
	bZ = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	j = bZ
	goto ab
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G12
	if b1 == b2 {
		goto ad
	}
	aO = b + 68
	G = 0
	aP = -2147483647
	p = e
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	b3 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[126])))
	if k != 0 {
		goto af
	}
	aZ = g
	a0 = p
	a1 = j
	a2 = G
ag:
	b4 = m.G5
	U = aZ
	V = a0
	W = b4
	X = a1
	Y = a2
	Z = 117
	goto L
ad:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aO = b + 64
	G = T
	aP = 2
	p = S
	goto ae
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
aj:
	q = m.Env.PyObject_Vectorcall(m, p, aO, aP, k)
	a = m.M
	Fn6354(m, G)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if q != 0 {
		goto U
	}
	H = 0
	aZ = H
	a0 = H
	a1 = H
	a2 = H
	goto ag
}
func Fn6676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, W, bd, w, X, E, Y, F, Z, G, be, bf, H, aa, I int32
	var ab, x, bg, bh, bi, J, bj, bk, ac, K, L, ad, bl, ae, af, N int32
	var j, k, bm, bn, bo, bp, ag, bq, br, y, bs, ah, ai, bt, bu, aj int32
	var bv, bw, bx, O, ak, by, P, bz, p, al, am, bA, bB, bC, an, d int32
	var bD, bE, Q, R, ao, ap, aq, ar, l, q, as, at, S, i, au, av int32
	var aw, ax, ay, bF, T, bG, r, az, aA, bH, bI, bJ, aB, e, bK, bL int32
	var U, V, aC, aD, aE, aF, aG, s, n, aH, bM, bN, aI, c, aJ, aK int32
	var aL, aM, bO, aN, bP, aO, bQ, bR, o, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, g, h, aY, aZ, a0, a1, t, a2, f, z, a3, a4, A, a5 int32
	var a6, u, B, bS, bT, bU, C, a7, a8, D, a9, ba, bb, v int32
	var bV int64
	_, _ = bi, bU
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	bV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 10262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, x+124398, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	bb = m.G1
	Fn6524(m, bb+10223, 385, bb+2958)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 10262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, B+124398, b+32)
	a = m.M
	goto c
C:
	u = j + 2
	goto a
D:
	u = j + 3
	goto a
f:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[133])))
	ah = m.Env.PySequence_Contains(m, y, bs)
	a = m.M
	if 0 <= ah {
		goto E
	}
	t = 387
g:
	a2 = m.G1
	Fn6524(m, a2+10223, t, a2+2958)
	a = m.M
	f = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = f
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		v = f
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		v = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = f
	goto e
p:
	ac = (2 - l2) & 3
	if ac == 0 {
		N = l2
		goto F
	}
	K = l2
	L = b + 56 + l2<<2
	ad = ac
G:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if bl == 0 {
		u = K
		goto a
	}
	ae = K + 1
	af = ad + -1
	if af != 0 {
		K = ae
		L = L + 4
		ad = af
		goto G
	}
	N = ae
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 56 + N<<2
H:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if bm == 0 {
		u = j
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bn != 0 {
		goto I
	}
	u = j + 1
	goto a
z:
	J = 0
	bj = m.G1
	bk = Fn6625(m, l3, X, b+64, J, b+56, l2, w, bj+10262, J)
	a = m.M
	if bk < J {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = 0
	be = m.G1
	bf = Fn6625(m, l3, X, b+64, G, b+56, l2, w, be+10262, G)
	a = m.M
	if bf < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
I:
	bo = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bo == 0 {
		goto C
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bp == 0 {
		goto D
	}
	ag = j + 4
	if ag != 2 {
		j = ag
		k = k + 16
		goto H
	}
	goto f
E:
	if ah != 1 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bt = m.G16
	bu = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[133])))
	if ai == bt {
		goto O
	}
	bv = m.G35
	if ai != bv {
		goto P
	}
O:
	bw = Fn6677(m, y, aj)
	a = m.M
	O = bw
Q:
	if O != 0 {
		f = O
		goto b
	}
	t = 388
	goto g
N:
	ak = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[134])))
	P = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[135])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if p == 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		d = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	d = p
q:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G12
	if bD == bE {
		goto S
	}
	l = 0
	q = d
	as = b + 68
	at = -2147483648
T:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn6515(m, q, as, at, S)
	a = m.M
	if l == S {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if i != 0 {
		goto U
	}
	t = 390
	goto g
P:
	bx = m.Env.PyObject_GetItem(m, y, aj)
	a = m.M
	O = bx
	goto Q
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto s
	}
	bA = m.G22
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, am, bB)
	a = m.M
	if bC != 0 {
		goto V
	}
	t = 390
	goto g
s:
	an = Fn6527(m, P)
	a = m.M
	if an != 0 {
		d = an
		goto q
	}
	t = 390
	goto g
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
W:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	l = R
	q = Q
	as = b + 64
	at = 1
	goto T
U:
	ay = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[134])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[136])))
	bG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, T, bG)
	a = m.M
	if r == 0 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		e = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	e = r
u:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = m.G12
	if bK == bL {
		goto Z
	}
	aG = b + 68
	s = e
	n = 0
	aH = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	aI = 0
	c = Fn6515(m, s, aG, aH, aI)
	a = m.M
	if n == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if c == 0 {
		goto m
	}
	bO = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[133])))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aO == 0 {
		goto ab
	}
	bQ = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, i, aN)
	a = m.M
	o = bQ
ac:
	if o != 0 {
		goto ad
	}
	aV = c
	aW = 393
ae:
	aX = m.G1
	Fn6524(m, aX+10223, aW, aX+2958)
	a = m.M
	g = aV
	h = 0
h:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if g == 0 {
		f = h
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		f = h
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = h
	goto b
m:
	aV = 0
	aW = 392
	goto ae
Y:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto af
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aA, bI)
	a = m.M
	if bJ == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aB = Fn6527(m, T)
	a = m.M
	if aB == 0 {
		goto m
	}
	e = aB
	goto u
Z:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aG = b + 64
	s = U
	n = V
	aH = 3
	goto aa
ab:
	bR = m.Env.PyObject_GetAttr(m, i, aN)
	a = m.M
	o = bR
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if c == o {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR <= 1073741823 {
		goto aj
	}
	g = c
	h = c
	goto h
ai:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		g = c
		h = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	g = c
	h = aU
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	g = c
	h = c
	goto h
}
func Fn9091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bh, b, V, G, H, W, I, X, J, Y, bi, bj, Z, bk, aa int32
	var bl, ab, v, bm, K, bn, w, ac, L, N, ad, O, ae, bo, af, bp int32
	var ag, p, bq, ah, ai, br, bs, bt, k, l, P, bu, bv, aj, bw, Q int32
	var bx, q, ak, al, by, bz, bA, am, f, bB, an, bC, ao, bD, bE, c int32
	var ap, aq, ar, bF, R, bG, r, as, at, bH, bI, bJ, au, d, bK, bL int32
	var S, T, av, aw, ax, ay, g, e, az, aA, U, bM, bN, i, aB, x int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bO, aM, bP, aN, bQ, bR int32
	var aO, bS, aP, bT, aQ, bU, bV, aR, aS, aT, aU, aV, aW, j, n, aX int32
	var aY, aZ, s, t, a0, a1, h, a2, o, y, a3, a4, z, a5, a6, A int32
	var a7, a8, a9, B, bW, bX, bY, C, ba, bb, D, bc, bd, E, be, bf int32
	var bg, u int32
	var bZ, b0 int64
	_, _, _ = bq, bt, bY
	F = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	if l3 == F {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto g
	}
	if G == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	bq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	ah = p + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto I
	}
	ai = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, p+124398, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bg = m.G1
	Fn8736(m, bg+88417, 3090, bg+3760)
	a = m.M
	u = 0
d:
	m.G0 = b + 96
	return u
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, B+124398, b+32)
	a = m.M
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+87)))
	if bv&32 == 0 {
		goto e
	}
	aj = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[141])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[142])))
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bw, Q, bx)
	a = m.M
	if q == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		f = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	f = q
r:
	bB = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[143])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ao == 0 {
		goto L
	}
	bD = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	c = bD
M:
	if c != 0 {
		goto N
	}
	j = f
	n = 0
f:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aZ = 3094
	if n == 0 {
		h = aZ
		goto a
	}
	s = aZ
	t = n
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		h = s
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = s
a:
	a2 = m.G1
	Fn8736(m, a2+88417, h, a2+3760)
	a = m.M
	o = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		u = o
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		u = o
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		u = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = o
	goto d
m:
	switch l2 + -2 {
	case 0:
		L = F
		goto v
	case 1:
		goto O
	default:
		goto F
	}
n:
	bi = m.G1
	bj = Fn8873(m, l3, l1+l2<<2, b+80, b+64, l2, G, bi+93776)
	a = m.M
	if bj < 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		v = Z
		goto P
	}
	bk = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < aa {
		goto Q
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa + 1
Q:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	v = ab
P:
	if 1 < uint32(l2) {
		k = v
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bm == 0 {
		a9 = l2
		goto q
	}
	K = l2 + 1
	if K == 2 {
		k = v
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bn == 0 {
		a9 = K
		goto q
	}
	k = v
	goto b
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto o
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto p
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	if L != 0 {
		k = L
		goto b
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto W
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
W:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	k = ag
	goto b
O:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	L = w
	goto v
G:
	ah = p + 7192
	goto H
I:
	ai = 2
	goto J
Y:
	if e == 0 {
		j = d
		n = g
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		j = d
		n = g
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		j = d
		n = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	n = g
	goto f
e:
	bO = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[139])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if aN == 0 {
		goto Z
	}
	bQ = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l, aM, P)
	a = m.M
	aO = bQ
aa:
	if 0 <= aO {
		goto ab
	}
	h = 3099
	goto a
K:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto w
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, al, bz)
	a = m.M
	if bA != 0 {
		goto ac
	}
	h = 3094
	goto a
w:
	am = Fn8739(m, Q)
	a = m.M
	if am != 0 {
		f = am
		goto r
	}
	h = 3094
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
L:
	bE = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	c = bE
	goto M
N:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ar = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[141])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[144])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if r == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		d = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	d = r
y:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G12
	if bK == bL {
		goto ae
	}
	g = c
	e = 0
	az = b + 80 | 4
	aA = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	U = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	i = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147])))
	if i == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
ag:
	x = m.Env.PyObject_Vectorcall(m, g, az, aA, i)
	a = m.M
	if e == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if x != 0 {
		goto ah
	}
	h = 3094
	goto a
ad:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto C
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, at, bI)
	a = m.M
	if bJ != 0 {
		goto ai
	}
	s = 3096
	t = c
	goto t
C:
	au = Fn8739(m, R)
	a = m.M
	if au != 0 {
		d = au
		goto y
	}
	s = 3096
	t = c
	goto t
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ae:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	g = S
	e = T
	az = b + 80
	aA = 3
	goto af
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
Z:
	bR = m.Env.PyObject_SetAttr(m, l, aM, P)
	a = m.M
	aO = bR
	goto aa
ab:
	bS = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[140])))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aQ == 0 {
		goto al
	}
	bU = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l, aP, k)
	a = m.M
	aR = bU
am:
	if 0 <= aR {
		goto an
	}
	h = 3100
	goto a
al:
	bV = m.Env.PyObject_SetAttr(m, l, aP, k)
	a = m.M
	aR = bV
	goto am
an:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		o = aS
		goto u
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	o = aU
	goto u
}
func Fn9187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, br, b, bs, R, S, af, bt, bu, t, H, bv, bw, bx, I, ag int32
	var v, T, o, ah, by, U, bz, B, ai, J, bA, bB, bC, aj, ak, al int32
	var bD, bE, bF, am, p, bG, bH, V, W, an, ao, ap, aq, ar, w, C int32
	var as, h, at, au, av, aw, X, ax, bI, bJ, ay, az, aA, K, aB, bK int32
	var aC, bL, Y, L, N, O, aD, P, d, D, aE, c, f, i, bM, bN int32
	var aF, bO, Z, aG, aa, aH, ab, aI, ac, aJ, aK, bP, bQ, bR, aL, aM int32
	var aN, aO, ad, g, E, aP, aQ, bS, aR, bT, aS, bU, bV, q, aT, bW int32
	var bX, bY, aU, bZ, b0, e, aV, aW, aX, aY, aZ, a0, a1, b1, b2, a2 int32
	var b3, a3, b4, b5, u, b6, a4, a5, a6, x, y, z, A, a7, a8, a9 int32
	var ba, bb, bc, j, k, l, n, bd, be, bf, bg, bh, bi, bj, bk, F int32
	var bl, r, s, bm, bn, Q, bo, bp, bq, G int32
	var b7 int64
	_, _ = bx, bC
	ae = 0
	br = m.G0
	b = br - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	bs = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == ae {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 14592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 124857
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, J+124398, b)
	a = m.M
b:
	bq = m.G1
	Fn9125(m, bq+14559, 137, bq+2093)
	a = m.M
	G = 0
e:
	m.G0 = b + 64
	return G
c:
	if r == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		G = s
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		G = s
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		G = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = s
	goto e
d:
	bl = m.G1
	Fn9125(m, bl+14559, 140, bl+2093)
	a = m.M
	r = F
	s = T
	goto c
a:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if j == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		F = k
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		F = k
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = k
	goto d
u:
	bc = 0
	j = bc
	k = bc
	l = ba
	n = bb
	goto a
v:
	a9 = 0
	ba = a9
	bb = a9
	goto u
k:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = m.G12
	if bG == bH {
		goto H
	}
	ar = b + 60
	w = 0
	C = p
	as = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	h = Fn9118(m, C, ar, as)
	a = m.M
	if w == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	X = 0
	if h != 0 {
		goto J
	}
	ba = X
	bb = 0
	goto u
K:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto L
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, al, bE)
	a = m.M
	if bF == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	am = Fn9128(m, U)
	a = m.M
	if am == 0 {
		goto v
	}
	p = am
	goto k
M:
	if t == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
m:
	T = 0
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == T {
		F = T
		goto d
	}
	ah = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[149])))
	U = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[150])))
	bz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, by, U, bz)
	a = m.M
	if B == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		p = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
	p = B
	goto k
r:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	v = I
	goto m
s:
	bt = m.G1
	bu = Fn9182(m, l3, l1+l2<<2, b+56, b+52, l2, R, bt+14592)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto M
	}
	if l2 != 0 {
		v = t
		goto m
	}
	if t != 0 {
		v = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 14592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 124857
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, H+124398, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto s
H:
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	ar = b + 56
	w = W
	C = V
	as = 2
	goto I
J:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = m.G14
	if ax == bI {
		goto R
	}
	bJ = m.G13
	if ax != bJ {
		goto S
	}
R:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay <= 1073741823 {
		goto T
	}
	P = 0
	d = h
	D = 0
n:
	aE = 0
	c = aE
	f = aE
	i = P
f:
	if D != 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G14
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM != bN {
		goto V
	}
	if aF <= i {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bO+i<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aG < 1073741824 {
		ab = Z
		aI = aG
		goto y
	}
	ac = Z
z:
	g = ac
	E = i + 1
W:
	if f == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[151])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aS == 0 {
		goto X
	}
	bU = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	q = bU
Y:
	aT = 0
	if q != 0 {
		goto Z
	}
	a6 = c
aa:
	x = 0
	y = a6
	z = g
	A = aT
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		j = x
		k = y
		l = A
		n = d
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		j = x
		k = y
		l = A
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = x
	k = y
	l = A
	n = d
	goto a
A:
	if 1073741823 < Y {
		P = L
		d = N
		D = O
		goto n
	}
	aD = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		P = L
		d = N
		D = O
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	P = L
	d = N
	D = O
	goto n
S:
	K = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if K != 0 {
		goto ab
	}
	aB = 0
	j = h
	k = aB
	l = X
	n = aB
	goto a
T:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	aA = 0
	Y = az
	L = aA
	N = h
	O = aA
	goto A
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	if aC == 0 {
		j = h
		k = 0
		l = X
		n = K
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = bL
	L = -1
	N = K
	O = aC
	goto A
ac:
	ad = 0
	if f != 0 {
		x = ad
		y = c
		z = f
		A = ad
		goto p
	}
	j = ad
	k = c
	l = 0
	n = d
	goto a
g:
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
	if f != 0 {
		goto ad
	}
	r = c
	s = o
	goto c
U:
	aJ = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aJ != 0 {
		g = aJ
		E = i
		goto W
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto g
	}
	bP = m.G25
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn9188(m, aK, bQ)
	a = m.M
	if bR == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
	ac = ab
	goto z
V:
	if aF <= i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		ac = aa
		goto z
	}
	ab = aa
	aI = aH
	goto y
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aN <= 1073741823) {
		r = c
		s = o
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		r = c
		s = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = c
	s = o
	goto c
X:
	bV = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	q = bV
	goto Y
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+87)))
	if bX&16 == 0 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto C
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, v, q)
	a = m.M
	e = bZ
ae:
	if e != 0 {
		goto af
	}
	x = q
	y = c
	z = g
	A = aT
	goto p
C:
	b0 = m.Env.PyObject_GetAttr(m, v, q)
	a = m.M
	e = b0
	goto ae
af:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
ag:
	if c == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	b1 = m.G5
	if e == b1 {
		c = e
		f = g
		i = E
		goto f
	}
	b2 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[151])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if a3 == 0 {
		goto ah
	}
	b4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	u = b4
ai:
	if u != 0 {
		goto aj
	}
	a6 = e
	goto aa
ah:
	b5 = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	u = b5
	goto ai
aj:
	b6 = m.Env.PyDict_SetItem(m, o, u, e)
	a = m.M
	if b6 != 0 {
		x = 0
		y = e
		z = g
		A = u
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		c = e
		f = g
		i = E
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		c = e
		f = g
		i = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = e
	f = g
	i = E
	goto f
}
func Fn9379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aW, b, e, C, D, O, E, P, aX, aY, Q, aZ, R, a0, S int32
	var g, a1, a2, T, a3, a4, a5, a6, U, a7, a8, a9, ba, V, bb, bc int32
	var bd, be, W, bf, bg, bh, bi, X, bj, bk, bl, bm, Y, bn, bo, bp int32
	var F, bq, G, Z, H, aa, br, c, bs, ab, ac, bt, ad, bu, bv, ae int32
	var I, bw, bx, af, h, by, bz, bA, bB, bC, J, bD, bE, ag, bF, bG int32
	var K, bH, bI, ah, bJ, bK, L, bL, bM, ai, d, bN, aj, bO, i, ak int32
	var al, j, am, an, ao, ap, k, aq, ar, l, as, at, n, au, av, o int32
	var aw, ax, p, ay, az, bP, q, aA, bQ, aB, bR, bS, aC, r, bT, bU int32
	var bV, s, aD, aE, t, aF, aG, u, aH, aI, v, aJ, aK, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, A, aT, aU, aV, f int32
	var B, bW, bX, bY, bZ, b0 int64
	_, _ = bA, bV
	N = 0
	aW = m.G0
	b = aW - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	e = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == N {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 40825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, h+124398, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aV = m.G1
	Fn9325(m, aV+40779, 110, aV+4160)
	a = m.M
	f = 0
b:
	m.G0 = b + 160
	return f
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 40825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, r+124398, b+32)
	a = m.M
	goto d
c:
	bN = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aj {
		goto C
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l == 0 {
		goto p
	}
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n == 0 {
		goto q
	}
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
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if p == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bP = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == 0 {
		f = bP
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = m.G5
	if 1073741823 < aA {
		f = bQ
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	bR = m.G5
	if aB != 0 {
		f = bR
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bS = m.G5
	f = bS
	goto b
y:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	if 1073741823 < J {
		goto D
	}
	bE = m.G5
	ag = J + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ag
	K = ag
E:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	if 1073741823 < K {
		goto F
	}
	bI = m.G5
	ah = K + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ah
	L = ah
G:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	if 1073741823 < L {
		goto H
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = L + 1
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	d = ai
	goto c
z:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	J = bC
	goto y
t:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	br = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(br)))
	if c < 1073741824 {
		goto K
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	I = bt
M:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	if 1073741823 < I {
		goto z
	}
	bx = m.G5
	af = I + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = af
	J = af
	goto y
u:
	aX = m.G1
	aY = Fn9371(m, l3, l1+l2<<2, b+64, b+112, l2, C, aX+40825)
	a = m.M
	if aY < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q != 0 {
		g = Q
		goto N
	}
	aZ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < R {
		goto O
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	g = S
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a1 != 0 {
		goto P
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto Q
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
Q:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a5 != 0 {
		goto R
	}
	a6 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < U {
		goto S
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = U + 1
S:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a9 != 0 {
		goto T
	}
	ba = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < V {
		goto U
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = V + 1
U:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
T:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd != 0 {
		goto V
	}
	be = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < W {
		goto W
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = W + 1
W:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
V:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bh != 0 {
		goto X
	}
	bi = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < X {
		goto Y
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = X + 1
Y:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
X:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bl != 0 {
		goto Z
	}
	bm = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Y {
		goto aa
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = Y + 1
aa:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
Z:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bp == 0 {
		aC = l2
		goto w
	}
	F = l2 + 1
	if F == 2 {
		d = g
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+112+F<<2)))
	if bq == 0 {
		aC = F
		goto w
	}
	d = g
	goto c
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto u
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto v
ad:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	if c < 1073741822 {
		goto ae
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto z
K:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	if c != 1073741823 {
		goto ad
	}
	goto L
ae:
	bv = m.G5
	ae = c + 3
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	I = ae
	goto M
D:
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = bG
	goto E
F:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	L = bK
	goto G
}
func Fn9884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, ba, b, V, u, W, E, X, F, Y, G, Z, bb, bc, H, aa int32
	var I, ab, J, ac, v, bd, be, bf, bg, bh, ad, ae, K, L, bi, N int32
	var O, k, l, bj, bk, bl, bm, af, ag, e, bn, bo, P, bp, p, ah int32
	var ai, bq, br, bs, aj, f, bt, ak, bu, al, bv, bw, c, am, an, ao int32
	var bx, by, Q, R, ap, aq, ar, as, at, q, n, au, g, av, aw, ax int32
	var ay, bz, bA, S, T, az, aA, aB, aC, h, aD, d, aE, aF, bB, i int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, j, o, aS, aT int32
	var w, aU, aV, aW, r, x, aX, aY, y, aZ, a0, z, a1, a2, s, A int32
	var bC, bD, bE, B, a3, a4, C, a5, a6, D, a7, a8, a9, t int32
	var bF, bG int64
	_, _ = bf, bE
	U = 0
	ba = m.G0
	b = ba - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == U {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27538
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+124398, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a9 = m.G1
	Fn9626(m, a9+107434, 3308, a9+2429)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+124398, b+32)
	a = m.M
	goto c
D:
	s = l + 2
	goto b
E:
	s = l + 3
	goto b
F:
	s = l2 + L
	goto b
f:
	ag = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[159])))
	P = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[160])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if p == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		f = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	f = p
q:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[161])))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto H
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, ak)
	a = m.M
	c = bv
I:
	if c != 0 {
		goto J
	}
	j = f
	o = 0
g:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto r
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if o == 0 {
		goto a
	}
	w = o
K:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a:
	aW = m.G1
	Fn9626(m, aW+107434, 3313, aW+2429)
	a = m.M
	r = 0
L:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		t = r
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		t = r
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = r
	goto e
s:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto M
	}
	K = b + 80 + l2<<2
	L = 0
N:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		goto F
	}
	N = L + 1
	if ae^N != 3 {
		K = K + 4
		L = N
		goto N
	}
	O = l2 + N
M:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + O<<2
	l = O
O:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		s = l
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto P
	}
	s = l + 1
	goto b
A:
	bg = m.G1
	bh = Fn9730(m, l3, W, b+64, b+80, l2, u, bg+109564)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto s
n:
	if l2 != 3 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bb = m.G1
	bc = Fn9730(m, l3, W, b+64, b+80, l2, u, bb+109564)
	a = m.M
	if bc < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
P:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	af = l + 4
	if af != 3 {
		k = k + 16
		l = af
		goto O
	}
	goto f
G:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto W
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aj = Fn9629(m, P)
	a = m.M
	if aj == 0 {
		goto a
	}
	f = aj
	goto q
H:
	bw = m.Env.PyObject_GetAttr(m, f, ak)
	a = m.M
	c = bw
	goto I
J:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
X:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G12
	if bx == by {
		goto Y
	}
	at = b + 68
	q = e
	n = 0
	au = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn9612(m, q, at, au)
	a = m.M
	if n == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if g == 0 {
		w = c
		goto K
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G12
	if bz == bA {
		goto aa
	}
	h = c
	aD = b + 68
	d = 0
	aE = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	i = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[163])))
	if i == 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ad:
	aH = m.Env.PyObject_Vectorcall(m, h, aD, aE, i)
	a = m.M
	if d == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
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
	if aH == 0 {
		goto a
	}
	r = aH
	goto L
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
af:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	at = b + 64
	q = Q
	n = R
	au = 2
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	h = S
	aD = b + 64
	d = T
	aE = 1
	goto ab
ac:
	if d == 0 {
		j = g
		o = h
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		j = g
		o = h
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		j = g
		o = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
	o = h
	goto g
}
func Fn10186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, aj, bA, E, ak, W, al, X, am, bB, bC, Y, an, Z, ao int32
	var F, bD, bE, bF, bG, bH, ap, aa, ab, aq, bI, ar, as, ac, q, r int32
	var bJ, bK, bL, bM, at, d, e, G, bN, au, bO, bP, bQ, av, aw, bR int32
	var bS, ax, bT, ay, az, aA, aB, k, aC, aD, bU, bV, ad, ae, aE, aF int32
	var bW, H, I, x, af, ag, aG, aH, aI, f, aJ, aK, J, g, h, bX int32
	var c, aL, aM, aN, ah, aO, aP, aQ, aR, aS, s, aT, bY, aU, aV, aW int32
	var aX, aY, aZ, a0, bZ, b0, b1, b2, i, ai, t, a1, a2, a3, b3, a4 int32
	var a5, a6, a7, a8, a9, ba, y, bb, bc, K, L, N, O, bd, be, l int32
	var n, o, p, P, bf, bg, z, A, B, j, Q, bh, bi, bj, bk, bl int32
	var u, v, w, bm, bn, bo, bp, R, bq, br, S, bs, bt, C, T, b4 int32
	var b5, b6, U, bu, bv, V, bw, bx, by, D int32
	var b7 int64
	_, _, _ = bF, bQ, b6
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	b7 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	if l3 == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto s
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto t
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 17087
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 27538
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, F+124398, b+16)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	by = m.G1
	Fn10027(m, by+17058, 234, by+1596)
	a = m.M
	D = 0
d:
	m.G0 = b + 112
	return D
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 17087
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 27538
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, T+124398, b+48)
	a = m.M
	goto b
I:
	C = q + 2
	goto a
J:
	C = q + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	bN = m.G5
	if e != bN {
		goto K
	}
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 20011
	bO = m.G4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, au+124562, b)
	a = m.M
	av = 0
	l = G
	n = av
	o = 235
	p = av
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = l
	A = n
	B = o
	j = p
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bl = m.G1
	Fn10027(m, bl+17058, B, bl+1596)
	a = m.M
	u = z
	v = 0
	w = A
u:
	if u == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		D = v
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		D = v
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		D = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = v
	goto d
v:
	ap = (2 - l2) & 3
	if ap == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 88 + l2<<2
	aq = ap
M:
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bI == 0 {
		C = aa
		goto a
	}
	ar = aa + 1
	as = aq + -1
	if as != 0 {
		aa = ar
		ab = ab + 4
		aq = as
		goto M
	}
	ac = ar
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	q = ac
	r = b + 88 + ac<<2
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if bJ == 0 {
		C = q
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bK != 0 {
		goto O
	}
	C = q + 1
	goto a
F:
	bG = m.G1
	bH = Fn10147(m, l3, ak, b+72, b+88, l2, E, bG+17087)
	a = m.M
	if bH < 0 {
		goto b
	}
	goto v
s:
	if l2 != 2 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	goto e
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	bB = m.G1
	bC = Fn10147(m, l3, ak, b+72, b+88, l2, E, bB+17087)
	a = m.M
	if bC < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
G:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	goto t
O:
	bL = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bL == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bM == 0 {
		goto J
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto N
	}
	goto e
K:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G16
	bS = m.G1
	if aw == bR {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[166])))
	bT = m.G35
	if aw != bT {
		goto U
	}
T:
	ay = m.Env.PyDict_Size(m, e)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		x = e
		af = 1
		ag = ay
		goto w
	}
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az + aA
	x = e
	af = aA
	ag = ay
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x != 0 {
		f = x
		aJ = af
		aK = ag
		goto x
	}
	aG = 235
	aH = 0
V:
	aI = 0
	z = aI
	A = aI
	B = aG
	j = aH
	goto f
x:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	g = J
	h = J
W:
	bX = Fn10179(m, f, aK, b+108, b+104, b+100, aJ)
	a = m.M
	switch bX + 1 {
	case 0:
		K = g
		L = h
		N = 235
		O = J
		goto X
	case 1:
		goto Y
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if h == aN {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = m.Env.PySequence_Contains(m, d, c)
	a = m.M
	if aQ <= aR {
		goto Z
	}
	y = 236
g:
	bb = y
	bc = 0
aa:
	K = c
	L = ah
	N = bb
	O = bc
X:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		l = K
		n = L
		o = N
		p = O
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		l = K
		n = L
		o = N
		p = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = K
	n = L
	o = N
	p = O
	goto j
y:
	f = k
	aJ = aB
	aK = 0
	goto x
U:
	if ax == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aB = 0
	k = m.Env.PyObject_VectorcallMethod(m, ax, b+72, int32(-2147483647), aB)
	a = m.M
	if k != 0 {
		goto ac
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aG = 235
	aH = aC
	goto V
h:
	x = H
	af = 0
	ag = I
	goto w
ab:
	bW = m.Env.PyObject_GetIter(m, e)
	a = m.M
	H = bW
	I = 0
	goto h
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bU = m.G13
	if aD == bU {
		goto y
	}
	bV = m.G14
	if aD == bV {
		goto y
	}
	ad = m.Env.PyObject_GetIter(m, k)
	a = m.M
	ae = 0
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		H = ad
		I = ae
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		H = ad
		I = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = ad
	I = ae
	goto h
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		u = g
		v = d
		w = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
	u = g
	v = d
	w = h
	goto u
Z:
	if aR != 0 {
		goto r
	}
	aS = 0
	s = m.Env.PyList_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	aT = 237
	if s == aS {
		y = aT
		goto g
	}
	bY = m.Env.PyObject_SetItem(m, d, c, s)
	a = m.M
	if bY < 0 {
		y = aT
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto A
	}
	bZ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = bZ
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ai = 238
	if i == 0 {
		y = ai
		goto g
	}
	t = Fn10167(m, i, ah, 1)
	a = m.M
	if t == 0 {
		y = ai
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	b3 = m.Env.PyObject_SetItem(m, d, c, t)
	a = m.M
	if a3 <= b3 {
		goto ae
	}
	bb = ai
	bc = t
	goto aa
A:
	if aY == 0 {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if b0 != 0 {
		b1 = Fn10035(m, d, c)
		a = m.M
		i = b1
		goto B
	}
af:
	b2 = Fn10036(m, d, c)
	a = m.M
	i = b2
	goto B
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = c
	h = ah
	goto W
}
func Fn10985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, V, bb, t, W, F, X, G, Y, H, bc, bd, I, Z, J int32
	var aa, u, be, bf, bg, K, bh, bi, ab, L, N, ac, bj, ad, ae, O int32
	var k, l, bk, bl, bm, bn, af, bo, P, ag, ah, ai, bp, aj, ak, Q int32
	var al, am, R, an, ao, ap, aq, bq, i, ar, br, as, bs, n, at, au int32
	var bt, bu, bv, bw, bx, av, aw, v, S, by, bz, bA, ax, ay, bB, bC int32
	var j, az, aA, w, bD, bE, g, x, aB, bF, bG, bH, e, aC, bI, bJ int32
	var bK, f, aD, T, bL, bM, bN, bO, bP, aE, aF, aG, aH, aI, aJ, o int32
	var y, aK, aL, aM, aN, bQ, bR, p, aO, aP, z, aQ, aR, aS, aT, U int32
	var aU, aV, d, c, aW, aX, aY, q, aZ, a0, h, A, a1, a2, B, a3 int32
	var a4, r, C, bS, bT, bU, D, a5, a6, E, a7, a8, a9, s int32
	var bV int64
	_, _, _, _ = bg, bs, bx, bU
	ba = m.G0
	b = ba - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	W = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 4816
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+124398, b+16)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a9 = m.G1
	Fn10869(m, a9+4744, 243, a9+2645)
	a = m.M
	s = 0
f:
	m.G0 = b + 128
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 4816
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 27538
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, C+124398, b+48)
	a = m.M
	goto d
y:
	r = k + 2
	goto c
z:
	r = k + 3
	goto c
g:
	bo = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo != P {
		goto A
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		s = h
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		s = h
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		s = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = h
	goto f
m:
	ab = (2 - l2) & 3
	if ab == 0 {
		O = l2
		goto B
	}
	L = l2
	N = b + 80 + l2<<2
	ac = ab
C:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		r = L
		goto c
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		L = ad
		N = N + 4
		ac = ae
		goto C
	}
	O = ad
B:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = O
	l = b + 80 + O<<2
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk == 0 {
		r = k
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bl != 0 {
		goto E
	}
	r = k + 1
	goto c
v:
	K = 0
	bh = m.G1
	bi = Fn10935(m, l3, W, b+96, K, b+80, l2, t, bh+4816, K)
	a = m.M
	if bi < K {
		goto d
	}
	goto m
k:
	if l2 != 2 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	bc = m.G1
	bd = Fn10935(m, l3, W, b+96, H, b+80, l2, t, bc+4816, H)
	a = m.M
	if bd < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto l
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bm == 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bn == 0 {
		goto z
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto D
	}
	goto g
A:
	bp = m.Env.PyObject_Size(m, P)
	a = m.M
	switch bp + 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	am = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[169])))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		i = R
		goto n
	}
	ao = an
	ap = am + 1054072
	aq = R
L:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao + 1
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	i = bq
n:
	ar = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[170])))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[171])))
	bs = m.Env.PyObject_GetOptionalAttr(m, br, as, b+96)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n != 0 {
		goto M
	}
	at = 0
	au = 249
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		d = au
		c = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	bu = m.G1
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+71259, b)
	a = m.M
	d = au
	c = at
a:
	aW = m.G1
	Fn10869(m, aW+4744, d, aW+2645)
	a = m.M
	if i == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	q = 0
	if c == q {
		h = q
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		h = q
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = q
	goto b
K:
	ak = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[172])))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= al {
		i = Q
		goto n
	}
	ao = al
	ap = ak + 1053372
	aq = Q
	goto L
J:
	aj = m.G1
	Fn10869(m, aj+4744, 248, aj+2645)
	a = m.M
	h = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	av = b + 100
	aw = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[173])))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[174])))
	if S != by {
		goto N
	}
	ax = 24
O:
	ay = *(*int32)(unsafe.Add(a, uint32(v+ax)))
	if ay == 0 {
		goto o
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, av, -2147483646, 0)
	a = m.M
	j = bB
P:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	w = 249
	if j != 0 {
		goto Q
	}
	d = w
	c = 0
	goto a
o:
	bC = m.Env.PyObject_VectorcallDict(m, v, av, int32(-2147483646), int32(0))
	a = m.M
	j = bC
	goto P
N:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bz&8 == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	ax = bA
	goto O
Q:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[175])))
	g = m.Env.PyUnicode_Join(m, bE, j)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		goto R
	}
	if 1073741823 < x {
		goto q
	}
	aB = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bF = m.G5
	if i != bF {
		e = i
		goto S
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[176])))
	e = bH
S:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
T:
	bI = m.G5
	if g != bI {
		f = g
		goto U
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[176])))
	f = bK
U:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
V:
	T = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	bM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = 25
	aG = 31
	aH = 2
	aI = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = Fn10949(m, b+96, 6, bO+bP<<1+53, aE<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aE)>>(uint(aH)%32))&aI|(aJ<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aJ)>>(uint(aH)%32))&aI))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto W
	}
	if 1073741823 < y {
		goto r
	}
	aK = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	p = Fn10866(m, bR, b+92, -2147483647, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	z = 250
	if p == 0 {
		d = z
		c = g
		goto a
	}
	Fn10950(m, p, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		d = z
		c = g
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		d = z
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = z
	c = g
	goto a
W:
	if 1073741823 < y {
		goto u
	}
	aT = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	U = 250
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		d = U
		c = g
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		d = U
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = U
	c = g
	goto a
R:
	if !(x <= 1073741823) {
		d = w
		c = 0
		goto a
	}
	aS = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		d = w
		c = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = w
	c = 0
	goto a
}
