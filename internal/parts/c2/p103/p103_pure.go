//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p102"
	"unsafe"
)

func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bz, b, bA, L, N, ab, bB, bC, p, D, bD, bE, bF, E, ac int32
	var e, O, ad, P, bG, bH, F, bI, bJ, bK, ae, af, ag, q, bL, bM int32
	var l, ah, ai, aj, bN, ak, bO, bP, bQ, bR, i, al, am, bS, bT, d int32
	var f, an, ao, ap, aq, ar, bU, Q, bV, x, as, at, au, R, av, aw int32
	var bW, bX, bY, G, ax, ay, az, aA, bZ, b0, b1, aB, b2, b3, b4, aC int32
	var n, b5, aD, b6, aE, b7, b8, g, aF, aG, aH, aI, b9, ca, y, aJ int32
	var aK, cb, cc, S, T, aL, aM, aN, aO, z, aP, t, aQ, c, aR, aS int32
	var aT, aU, aV, aW, cd, ce, cf, cg, aX, aY, r, aZ, a0, ch, U, ci int32
	var A, a1, a2, cj, ck, cl, a3, a4, a5, a6, a7, a8, u, a9, ba, H int32
	var V, cm, cn, co, bb, bc, cp, cq, v, bd, be, cr, cs, o, bf, bg int32
	var B, bh, bi, bj, bk, I, W, bl, bm, bn, X, J, bo, Y, bp, bq int32
	var br, Z, j, k, h, bs, bt, w, s, bu, bv, K, bw, bx, by, C int32
	var ct int64
	_, _, _, _ = bF, bK, bR, b1
	aa = 0
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	bA = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if l3 == aa {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 59294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 125320
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+124861, b+32)
	a = m.M
c:
	by = m.G1
	Fn911(m, by+59272, 110, by+4364)
	a = m.M
	C = 0
e:
	m.G0 = b + 112
	return C
f:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		C = s
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		C = s
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		C = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = s
	goto e
a:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	w = j
	s = k
	goto f
o:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	br = m.G1
	Fn911(m, br+59272, bo, br+4364)
	a = m.M
	Z = 0
	if Y == Z {
		w = X
		s = Z
		goto f
	}
	j = X
	k = Z
	h = Y
	goto a
g:
	bn = m.G1
	Fn911(m, bn+59272, 111, bn+4364)
	a = m.M
	w = e
	s = 0
	goto f
h:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
	l = m.Env.PyUnicode_Split(m, q, bM, int32(-1))
	a = m.M
	if l != 0 {
		goto N
	}
	I = q
	W = 0
O:
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if W == 0 {
		goto g
	}
	X = e
	J = W
	bo = 111
	Y = 0
	goto o
P:
	ag = m.Env.PyObject_Str(m, e)
	a = m.M
	if ag == 0 {
		goto g
	}
	q = ag
	goto h
Q:
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		P = O
		goto R
	}
	ad = O + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	P = ad
R:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G27
	if bG != bH {
		goto P
	}
	if 1073741823 < P {
		q = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	q = e
	goto h
k:
	if l2 != 1 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	e = E
	goto i
l:
	bB = m.G1
	bC = Fn950(m, l3, l1+l2<<2, b+96, b+92, l2, L, bB+59294)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bC < 0 {
		goto Q
	}
	if l2 != 0 {
		e = p
		goto i
	}
	if p != 0 {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D + 59294
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D + 125320
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+124861, b+64)
	a = m.M
	goto c
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto l
N:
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
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bN = m.G14
	if aj == bN {
		goto U
	}
	ak = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 7201
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bO
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, ak+27530, b+16)
	a = m.M
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bk = m.G1
	Fn911(m, bk+59272, 111, bk+4364)
	a = m.M
	w = e
	s = 0
	goto f
U:
	i = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if i == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+112))
	d = m.T0[bT].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if d == 0 {
		goto W
	}
	f = m.Env.PySequence_List(m, i)
	a = m.M
	if f == 0 {
		I = d
		W = i
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Q, bV)
	a = m.M
	if x == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		n = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
	n = x
w:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Y
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, n, aD)
	a = m.M
	g = b7
Z:
	if g != 0 {
		goto aa
	}
	X = d
	J = n
	bo = 113
	Y = f
	goto o
x:
	j = d
	k = 0
	h = f
	goto a
b:
	bh = m.G1
	Fn911(m, bh+59272, 113, bh+4364)
	a = m.M
	goto x
X:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ab
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aC = Fn908(m, Q)
	a = m.M
	if aC == 0 {
		goto b
	}
	n = aC
	goto w
W:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if av == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto d
	}
	bW = m.G25
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = Fn964(m, aw, bX)
	a = m.M
	if bY == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(R)+88))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = ax
	if G == ax {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 27635
	bZ = m.G9
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, aA+53039, b)
	a = m.M
	goto g
Y:
	b8 = m.Env.PyObject_GetAttr(m, n, aD)
	a = m.M
	g = b8
	goto Z
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
ac:
	aI = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	y = m.Env.PyObject_VectorcallMethod(m, ca, b+96, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if y == 0 {
		goto ad
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = m.G12
	if cb == cc {
		goto ae
	}
	z = g
	aP = b + 100
	t = 0
	aQ = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	c = Fn906(m, z, aP, aQ)
	a = m.M
	if t == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if c == 0 {
		goto b
	}
	cd = m.G18
	if c == cd {
		goto D
	}
	ce = m.G17
	if c == ce {
		goto D
	}
	cf = m.G5
	if c != cf {
		goto ag
	}
D:
	cg = m.G18
	aY = base.B2i32(c == cg)
ah:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY == 0 {
		goto ai
	}
	if 1073741823 < r {
		goto E
	}
	aZ = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a0 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ch, U, ci)
	a = m.M
	if A == 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		u = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
	u = A
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a9 = b + 100
	ba = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[8])))
	V = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[9])))
	if V != cm {
		goto ak
	}
	bb = 24
al:
	bc = *(*int32)(unsafe.Add(a, uint32(H+bb)))
	if bc == 0 {
		goto G
	}
	cp = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, a9, -2147483646, 0)
	a = m.M
	v = cp
am:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	o = Fn906(m, cs, b+100, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if o == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		j = d
		k = o
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	if B == 1073741823 {
		j = d
		k = o
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		j = d
		k = o
		h = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = d
	k = o
	h = f
	goto a
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	a8 = m.G1
	Fn911(m, a8+59272, 113, a8+4364)
	a = m.M
	goto x
ae:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
an:
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto K
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	z = S
	aP = b + 96
	t = T
	aQ = 2
	goto af
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ag:
	aX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aX < 0 {
		goto ap
	}
	aY = aX
	goto ah
ai:
	if 1073741823 < r {
		j = d
		k = c
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		j = d
		k = c
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		j = d
		k = c
		h = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = d
	k = c
	h = f
	goto a
aj:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aq
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a2, ck)
	a = m.M
	if cl == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a3 = Fn908(m, U)
	a = m.M
	if a3 != 0 {
		u = a3
		goto F
	}
	goto b
G:
	cq = m.Env.PyObject_VectorcallDict(m, H, a9, int32(-2147483646), int32(0))
	a = m.M
	v = cq
	goto am
ak:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if cn&8 == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)+28))
	bb = co
	goto al
}
func Fn1553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, J, bN, K, L, ad, N, ae, O, af, P, ag, bO, ah, bP int32
	var ai, bQ, aj, bR, ak, s, al, bS, am, bT, an, t, bU, Q, bV, R int32
	var u, ao, ap, v, aq, S, T, U, ar, V, as, bW, at, bX, au, W int32
	var bY, av, bZ, aw, o, b0, ax, ay, b1, b2, b3, j, k, g, b4, b5 int32
	var b6, c, az, aA, aB, aC, w, X, b7, b8, b9, aD, aE, ca, cb, e int32
	var aF, aG, aH, aI, aJ, cc, cd, x, aK, Y, aL, aM, aN, aO, aP, ce int32
	var aQ, cf, aR, cg, ch, aS, ci, aT, cj, aU, ck, cl, aV, cm, aW, cn int32
	var aX, co, cp, aY, h, cq, aZ, cr, a0, cs, ct, a1, a2, a3, a4, cu int32
	var Z, cv, p, a5, a6, cw, cx, cy, a7, f, cz, cA, aa, ab, a8, a9 int32
	var ba, bb, bc, q, bd, l, ac, i, be, bf, bg, bh, cB, bi, cC, bj int32
	var cD, cE, bk, bl, bm, bn, bo, bp, y, z, bq, br, d, bs, n, A int32
	var bt, bu, B, bv, bw, C, bx, by, D, bz, bA, bB, E, cF, cG, cH int32
	var F, bC, bD, G, bE, bF, H, bG, bH, I, bI, bJ, bK, r int32
	var bL, cI, cJ int64
	_, _, _ = b0, b3, cH
	bM = m.G0
	b = bM - 112
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	J = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 4:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	b0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ax = o + 6745
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 2 {
		goto J
	}
	ay = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, o+124861, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bK = m.G1
	Fn1491(m, bK+90970, 198, bK+4270)
	a = m.M
	r = 0
d:
	m.G0 = b + 112
	return r
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, E+124861, b+32)
	a = m.M
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto L
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+51400)
	a = m.M
	d = 204
a:
	bs = m.G1
	Fn1491(m, bs+90970, d, bs+4270)
	a = m.M
	n = 0
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		r = n
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		r = n
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		r = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = n
	goto d
n:
	R = 0
	switch l2 + -2 {
	case 0:
		S = R
		T = R
		goto u
	case 1:
		ap = R
		goto v
	case 2:
		goto M
	default:
		goto G
	}
o:
	bO = m.G1
	ah = 0
	bP = Fn1540(m, l3, l1+l2<<2, b+64, b+96, l2, K, bO+94045, ah)
	a = m.M
	if bP < ah {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai != 0 {
		s = ai
		goto N
	}
	bQ = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aj {
		goto O
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aj + 1
O:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	s = ak
N:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		t = al
		goto P
	}
	bS = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < am {
		goto Q
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = am + 1
Q:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	t = an
P:
	if 1 < uint32(l2) {
		j = t
		k = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		bB = l2
		goto s
	}
	Q = l2 + 1
	if Q == 2 {
		j = t
		k = s
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bV == 0 {
		bB = Q
		goto s
	}
	j = t
	k = s
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto q
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto r
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if T != 0 {
		W = T
		goto X
	}
	bW = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < at {
		goto Y
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	W = au
X:
	if S != 0 {
		j = S
		k = W
		goto b
	}
	bY = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < av {
		goto Z
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = av + 1
Z:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	j = aw
	k = W
	goto b
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	S = ap
	T = v
	goto u
M:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	ap = u
	goto v
H:
	ax = o + 7219
	goto I
J:
	ay = 2
	goto K
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aB = b + 68
	aC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[14])))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[15])))
	if X != b7 {
		goto ad
	}
	aD = 24
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(w+aD)))
	if aE == 0 {
		goto w
	}
	ca = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, aB, -2147483646, 0)
	a = m.M
	e = ca
af:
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
	aH = 204
	if e == 0 {
		d = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
ag:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, cd, b+64, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto l
	}
	Y = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		aM = Y
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL
ah:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if x == 0 {
		d = aH
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ce = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[17])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aR == 0 {
		goto ai
	}
	cg = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, aA)
	a = m.M
	aS = cg
aj:
	if 0 <= aS {
		goto ak
	}
	d = 205
	goto a
w:
	cb = m.Env.PyObject_VectorcallDict(m, w, aB, int32(-2147483646), int32(0))
	a = m.M
	e = cb
	goto af
ad:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if b8&8 == 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aD = b9
	goto ae
ai:
	ch = m.Env.PyObject_SetAttr(m, c, aQ, aA)
	a = m.M
	aS = ch
	goto aj
ak:
	ci = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[18])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aU == 0 {
		goto al
	}
	ck = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, k)
	a = m.M
	aV = ck
am:
	if 0 <= aV {
		goto an
	}
	d = 206
	goto a
al:
	cl = m.Env.PyObject_SetAttr(m, c, aT, k)
	a = m.M
	aV = cl
	goto am
an:
	cm = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[19])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aX == 0 {
		goto ao
	}
	co = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, j)
	a = m.M
	aY = co
ap:
	if 0 <= aY {
		goto aq
	}
	d = 207
	goto a
ao:
	cp = m.Env.PyObject_SetAttr(m, c, aW, j)
	a = m.M
	aY = cp
	goto ap
aq:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = 208
		goto a
	}
	cq = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[20])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if a0 == 0 {
		goto ar
	}
	cs = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, h)
	a = m.M
	a1 = cs
as:
	if 0 <= a1 {
		goto at
	}
	y = h
	z = 208
au:
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		d = z
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
ar:
	ct = m.Env.PyObject_SetAttr(m, c, aZ, h)
	a = m.M
	a1 = ct
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	a4 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[21])))
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[22])))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cu, Z, cv)
	a = m.M
	if p == 0 {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		f = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
	f = p
A:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G12
	if cz == cA {
		goto aw
	}
	bc = b + 68
	q = f
	bd = -2147483648
	l = 0
ax:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn1483(m, q, bc, bd, ac)
	a = m.M
	if l == ac {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if i != 0 {
		goto ay
	}
	d = 209
	goto a
av:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto C
	}
	cw = m.G22
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, a6, cx)
	a = m.M
	if cy != 0 {
		goto az
	}
	d = 209
	goto a
C:
	a7 = Fn1493(m, Z)
	a = m.M
	if a7 != 0 {
		f = a7
		goto A
	}
	d = 209
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aw:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8 + 1
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9 + 1
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bc = b + 64
	q = aa
	bd = 1
	l = ab
	goto ax
ay:
	cB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[23])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+76))
	if bj == 0 {
		goto aC
	}
	cD = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, i)
	a = m.M
	bk = cD
aD:
	if 0 <= bk {
		goto aE
	}
	y = i
	z = 209
	goto au
aC:
	cE = m.Env.PyObject_SetAttr(m, c, bi, i)
	a = m.M
	bk = cE
	goto aD
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = bn
		goto t
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = bp
	goto t
}
func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, L, bN, N, O, af, P, ag, Q, ah, R, ai, bO, aj, bP int32
	var ak, bQ, al, bR, am, u, an, bS, ao, bT, ap, v, bU, S, bV, T int32
	var w, aq, ar, x, as, U, V, W, at, X, au, bW, av, bX, aw, Y int32
	var bY, ax, bZ, ay, o, b0, az, aA, b1, b2, b3, p, q, g, b4, b5 int32
	var b6, e, aB, b7, aC, aD, y, Z, b8, b9, ca, aE, aF, cb, cc, c int32
	var aG, aH, k, aI, cd, h, aJ, ce, cf, z, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, cg, aa, ch, r, aT, aU, ci, cj, ck, aV, aW, ab, aX int32
	var aY, aZ, f, cl, cm, ac, ad, a0, a1, a2, a3, a4, s, a5, l, ae int32
	var i, a6, a7, a8, a9, cn, ba, co, bb, cp, cq, bc, bd, be, j, cr int32
	var bf, cs, bg, ct, cu, bh, bi, bj, cv, bk, cw, bl, cx, cy, cz, cA int32
	var bm, bn, bo, bp, A, B, bq, br, d, bs, n, C, bt, bu, D, bv int32
	var bw, E, bx, by, F, bz, bA, bB, G, cB, cC, cD, H, bC, bD, I int32
	var bE, bF, J, bG, bH, K, bI, bJ, bK, t int32
	var bL, cE, cF int64
	_, _, _ = b0, b3, cD
	bM = m.G0
	b = bM - 112
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	L = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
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
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	b0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	az = o + 6745
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 2 {
		goto L
	}
	aA = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, o+124861, b)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bK = m.G1
	Fn1491(m, bK+90917, 565, bK+4270)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, G+124861, b+32)
	a = m.M
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto N
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+51400)
	a = m.M
	d = 571
a:
	bs = m.G1
	Fn1491(m, bs+90917, d, bs+4270)
	a = m.M
	n = 0
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		t = n
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		t = n
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		t = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = n
	goto d
m:
	T = 0
	switch l2 + -2 {
	case 0:
		U = T
		V = T
		goto t
	case 1:
		ar = T
		goto u
	case 2:
		goto O
	default:
		goto I
	}
n:
	bO = m.G1
	aj = 0
	bP = Fn1540(m, l3, l1+l2<<2, b+64, b+96, l2, N, bO+94045, aj)
	a = m.M
	if bP < aj {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		u = ak
		goto P
	}
	bQ = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < al {
		goto Q
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = al + 1
Q:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	u = am
P:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		v = an
		goto R
	}
	bS = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ao {
		goto S
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	v = ap
R:
	if 1 < uint32(l2) {
		p = v
		q = u
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		bB = l2
		goto r
	}
	S = l2 + 1
	if S == 2 {
		p = v
		q = u
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bV == 0 {
		bB = S
		goto r
	}
	p = v
	q = u
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto n
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto q
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	bW = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < av {
		goto aa
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = av + 1
aa:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	Y = aw
Z:
	if U != 0 {
		p = U
		q = Y
		goto b
	}
	bY = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ax {
		goto ab
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ax + 1
ab:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	p = ay
	q = Y
	goto b
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	U = ar
	V = x
	goto t
O:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ar = w
	goto u
J:
	az = o + 7219
	goto K
L:
	aA = 2
	goto M
N:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = b + 68
	aD = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[14])))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15])))
	if Z != b8 {
		goto af
	}
	aE = 24
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(y+aE)))
	if aF == 0 {
		goto v
	}
	cb = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, aC, -2147483646, 0)
	a = m.M
	c = cb
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	k = 571
	if c == 0 {
		d = k
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cd = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[24])))
	if h == 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ + 1
ak:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[16])))
	z = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), h)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if z == 0 {
		d = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[22])))
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aa, ch)
	a = m.M
	if r == 0 {
		goto al
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		f = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
	f = r
B:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = m.G12
	if cl == cm {
		goto am
	}
	a4 = b + 68
	s = f
	a5 = -2147483648
	l = 0
an:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn1483(m, s, a4, a5, ae)
	a = m.M
	if l == ae {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if i != 0 {
		goto ao
	}
	d = 572
	goto a
v:
	cc = m.Env.PyObject_VectorcallDict(m, y, aC, int32(-2147483646), int32(0))
	a = m.M
	c = cc
	goto ah
af:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if b9&8 == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aE = ca
	goto ag
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		d = k
		goto a
	}
	ab = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		aY = ab
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		d = k
		goto a
	}
	aY = aX
ap:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto a
al:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto D
	}
	ci = m.G22
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aU, cj)
	a = m.M
	if ck != 0 {
		goto aq
	}
	d = 572
	goto a
D:
	aV = Fn1493(m, aa)
	a = m.M
	if aV != 0 {
		f = aV
		goto B
	}
	d = 572
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
am:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
as:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a4 = b + 64
	s = ac
	a5 = 1
	l = ad
	goto an
ao:
	cn = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[25])))
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if bb == 0 {
		goto at
	}
	cp = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, e, ba, i)
	a = m.M
	bc = cp
au:
	if 0 <= bc {
		goto av
	}
	A = i
	B = 572
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		d = B
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		d = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = B
	goto a
at:
	cq = m.Env.PyObject_SetAttr(m, e, ba, i)
	a = m.M
	bc = cq
	goto au
av:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		d = 573
		goto a
	}
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[26])))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if bg == 0 {
		goto ax
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, e, bf, j)
	a = m.M
	bh = ct
ay:
	if 0 <= bh {
		goto az
	}
	A = j
	B = 573
	goto aw
ax:
	cu = m.Env.PyObject_SetAttr(m, e, bf, j)
	a = m.M
	bh = cu
	goto ay
az:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cv = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[27])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bl == 0 {
		goto aA
	}
	cx = m.G5
	cy = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, e, bk, cx)
	a = m.M
	bm = cy
aB:
	if 0 <= bm {
		goto aC
	}
	d = 574
	goto a
aA:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, e, bk, cz)
	a = m.M
	bm = cA
	goto aB
aC:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = bn
		goto s
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = bp
	goto s
}
func Fn2069(m *base.Module) int32 {
	a := m.M
	var ak, b, E, c, o, al, am, an, ao, ap, aq, ar, as, F, d, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var G, H, B, aK, aL, aM, aN, I, h, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, J, s, aY, aZ, a0, a1, a2, a3, K, t, a4, a5, a6 int32
	var a7, a8, L, u, a9, ba, bb, bc, bd, N, q, be, bf, bg, bh, bi int32
	var bj, bk, O, v, bl, bm, bn, bo, bp, P, w, bq, br, bs, bt, bu int32
	var Q, i, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, R, j, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, S, k, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, T, g, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, U, f, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, V, l, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, W, x, cD, cE, cF, cG, cH, X, r, cI, cJ, cK, cL, cM int32
	var cN, cO, Y, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, Z, n, c6, c7, c8, c9, da, db, dc, dd, de int32
	var aa, p, df, dg, ab, dh, di, dj, dk, dl, ac, y, dm, dn, do, dp int32
	var dq, ad, z, dr, ds, dt, du, dv, ae, af, ag, C, ah, D, ai, aj int32
	var A int32
	ak = m.G0
	b = ak - 160
	m.G0 = b
	E = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = E
		goto b
	}
	o = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	F = Fn2094(m, b+92, b+96, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	G = Fn2094(m, b+88, b+96, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = G
	if G == 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	B = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	I = Fn2094(m, b+84, b+96, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54]))) = I
	if I == H {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	J = Fn2094(m, b+80, b+96, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	K = Fn2094(m, b+76, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	L = Fn2094(m, b+72, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	N = Fn2094(m, b+68, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	O = Fn2094(m, b+64, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73]))) = O
	if O == 0 {
		goto a
	}
	v = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	P = Fn2094(m, b+60, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76]))) = P
	if P == 0 {
		goto a
	}
	w = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	Q = Fn2094(m, b+56, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80]))) = Q
	if Q == 0 {
		goto a
	}
	i = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	R = Fn2094(m, b+52, b+96, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	S = Fn2094(m, b+48, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = S
	if S == 0 {
		goto a
	}
	k = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	T = Fn2094(m, b+44, b+96, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93]))) = T
	if T == 0 {
		goto a
	}
	g = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	U = Fn2094(m, b+40, b+96, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	V = Fn2094(m, b+36, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	W = Fn2094(m, b+32, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	X = Fn2094(m, b+28, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	Y = Fn2094(m, b+24, b+96, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110]))) = Y
	if Y == 0 {
		goto a
	}
	e = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	Z = Fn2094(m, b+20, b+96, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	aa = Fn2094(m, b+16, b+96, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	ac = Fn2094(m, b+12, b+96, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125]))) = ac
	if ac == 0 {
		goto a
	}
	y = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	ad = Fn2094(m, b+8, b+96, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129]))) = ad
	if ad == 0 {
		goto a
	}
	z = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	du = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	ae = Fn2094(m, b+4, b+96, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		A = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	C = 0
	if ag == C {
		aj = C
		goto c
	}
	A = C
b:
	m.G0 = b + 160
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		A = E
		goto b
	}
	D = -1
	ai = ah + D
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		A = D
		goto b
	}
	aj = D
	goto c
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, ba, b, c, Y, i, n, Z, o, aa, p, ab, q, ac, r, ad int32
	var s, ae, t, af, u, ag, v, ah, w, ai, bb, bc, x, aj, y, z int32
	var A, ak, al, am, B, C, bd, an, ao, be, bf, D, ap, E, aq, bg int32
	var ar, bh, bi, bj, bk, as, bl, bm, bn, F, at, bo, bp, au, bq, br int32
	var bs, bt, av, bu, bv, bw, bx, aw, by, bz, bA, bB, ax, bC, bD, bE int32
	var bF, ay, bG, bH, bI, bJ, az, bK, bL, bM, bN, aA, bO, bP, aB, G int32
	var aC, H, bQ, aD, aE, I, d, e, bR, bS, bT, bU, aF, J, aG, K int32
	var aH, L, aI, N, aJ, O, aK, P, aL, Q, aM, R, aN, S, aO, T int32
	var aP, bV, bW, aQ, bX, bY, bZ, U, aR, b0, b1, aS, b2, b3, b4, b5 int32
	var aT, b6, b7, b8, b9, aU, ca, cb, cc, cd, aV, ce, cf, cg, ch, aW int32
	var ci, cj, ck, cl, aX, cm, cn, co, cp, aY, cq, cr, f, cs, aZ, a0 int32
	var ct, cu, cv, cw, a1, cx, V, j, a2, a3, cy, a4, g, k, cz, cA int32
	var cB, W, l, a5, a6, a7, a8, a9 int32
	var h, cC, cD, cE, cF, cG, cH int64
	_, _, _ = cs, cv, cB
	X = 0
	ba = m.G0
	b = ba - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	c = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == X {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 50390
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27635
	cs = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	aZ = f + 6745
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 2 {
		goto D
	}
	a0 = 10
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, f+124861, b)
	a = m.M
c:
	W = 0
F:
	l = *(*int32)(unsafe.Add(a, uint32(b+112+W)))
	if l == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	a7 = W + 4
	if a7 != 44 {
		W = a7
		goto F
	}
	a8 = m.G1
	Fn2093(m, a8+50363, 349, a8+4405)
	a = m.M
	a9 = 0
G:
	m.G0 = b + 160
	return a9
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, k+124861, b+32)
	a = m.M
	goto c
H:
	g = e + 2
	goto a
I:
	g = e + 3
	goto a
b:
	cw = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a1 {
		goto J
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = a1 + 1
J:
	V = 0
K:
	j = *(*int32)(unsafe.Add(a, uint32(b+112+V)))
	if j == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	cy = m.G5
	a4 = V + 4
	if a4 != 44 {
		V = a4
		goto K
	}
	a9 = cy
	goto G
f:
	switch l2 + -2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto L
	default:
		goto A
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto M
	}
	x = l2 << 2
	aj = l1 + x
	y = b + 64 + x
	z = 0
N:
	A = z << 2
	ak = *(*int32)(unsafe.Add(a, uint32(l3+16+A)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto O
	}
	am = al
	B = b + 112 + x
	C = y + 4
P:
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if bd == ak {
		goto Q
	}
	an = 4
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if ao != 0 {
		am = ao
		B = B + an
		C = C + an
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	be = m.G1
	bf = Fn2197(m, ak, b+64, y, b+156, be+50390)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto R
	}
y:
	ar = z + 1
	if ar != i {
		z = ar
		goto N
	}
S:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bj != 0 {
		goto T
	}
	bk = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < as {
		goto U
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = as + 1
U:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bn != 0 {
		goto V
	}
	F = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
V:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bo != 0 {
		goto X
	}
	bp = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < au {
		goto Y
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = au + 1
Y:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
X:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bs != 0 {
		goto Z
	}
	bt = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < av {
		goto aa
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = av + 1
aa:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bw != 0 {
		goto ab
	}
	bx = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aw {
		goto ac
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aw + 1
ac:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA != 0 {
		goto ad
	}
	bB = m.G18
	ax = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ax {
		goto ae
	}
	bC = m.G18
	*(*int32)(unsafe.Add(a, uint32(bC))) = ax + 1
ae:
	bD = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bE != 0 {
		goto af
	}
	bF = m.G18
	ay = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ay {
		goto ag
	}
	bG = m.G18
	*(*int32)(unsafe.Add(a, uint32(bG))) = ay + 1
ag:
	bH = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
af:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bI != 0 {
		goto ah
	}
	bJ = m.G18
	az = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < az {
		goto ai
	}
	bK = m.G18
	*(*int32)(unsafe.Add(a, uint32(bK))) = az + 1
ai:
	bL = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bM != 0 {
		goto aj
	}
	bN = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aA {
		goto ak
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aA + 1
ak:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
aj:
	if 1 < l2 {
		goto b
	}
	aB = (2 - l2) & 3
	if aB == 0 {
		I = l2
		goto al
	}
	G = b + 112 + l2<<2
	aC = aB
	H = l2
am:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if bQ == 0 {
		g = H
		goto a
	}
	aD = H + 1
	aE = aC + -1
	if aE != 0 {
		G = G + 4
		aC = aE
		H = aD
		goto am
	}
	I = aD
al:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 112 + I<<2
	e = I
an:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR == 0 {
		g = e
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bS != 0 {
		goto ao
	}
	g = e + 1
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	goto h
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	goto i
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	goto j
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	goto k
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	goto l
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	goto n
p:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	goto o
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	goto p
M:
	bh = m.G1
	bi = Fn2199(m, l3, b+64, b+112, l2, i, bh+50390, 1)
	a = m.M
	if bi < 0 {
		goto c
	}
	goto S
R:
	E = *(*int32)(unsafe.Add(a, uint32(aj+A)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+bg<<2))) = E
	goto y
Q:
	D = *(*int32)(unsafe.Add(a, uint32(aj+A)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto y
ao:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bT == 0 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bU == 0 {
		goto I
	}
	aF = e + 4
	if aF != 2 {
		d = d + 16
		e = aF
		goto an
	}
	goto b
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bV != 0 {
		goto aD
	}
	bW = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aQ {
		goto aE
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aQ + 1
aE:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ != 0 {
		goto aF
	}
	U = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
aF:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b0 != 0 {
		goto aH
	}
	b1 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aS {
		goto aI
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aS + 1
aI:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b3
aH:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b4 != 0 {
		goto aJ
	}
	b5 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aT {
		goto aK
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT + 1
aK:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b8 != 0 {
		goto aL
	}
	b9 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aU {
		goto aM
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aU + 1
aM:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cb
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cc != 0 {
		goto aN
	}
	cd = m.G18
	aV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aV {
		goto aO
	}
	ce = m.G18
	*(*int32)(unsafe.Add(a, uint32(ce))) = aV + 1
aO:
	cf = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cf
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cg != 0 {
		goto aP
	}
	ch = m.G18
	aW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aW {
		goto aQ
	}
	ci = m.G18
	*(*int32)(unsafe.Add(a, uint32(ci))) = aW + 1
aQ:
	cj = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
aP:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck != 0 {
		goto aR
	}
	cl = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aX {
		goto aS
	}
	cm = m.G18
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX + 1
aS:
	cn = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
aR:
	co = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if co != 0 {
		goto b
	}
	cp = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aY {
		goto aT
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aY + 1
aT:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	goto b
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto q
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto r
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	goto u
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	goto w
L:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aG + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	goto x
B:
	aZ = f + 7219
	goto C
D:
	a0 = 2
	goto E
}
func Fn2231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cf, b, aA, cg, ae, ch, z, aB, ci, aC, aD, cj, ck, cl, af, cm int32
	var A, ag, aE, cn, co, aF, cp, ah, cq, B, aG, aH, cr, cs, ct, aI int32
	var k, aJ, cu, ai, cv, C, aK, aL, cw, cx, cy, aM, g, cz, aN, cA int32
	var aO, cB, cC, l, aP, aQ, aR, aS, aT, aU, aV, aW, aX, cD, aY, cE int32
	var aj, cF, D, aZ, a0, cG, cH, cI, a1, cJ, ak, cK, E, a2, a3, cL int32
	var cM, cN, a4, e, a5, cO, al, cP, F, a6, a7, cQ, cR, cS, a8, u int32
	var cT, cU, am, an, a9, ba, bb, bc, G, bd, v, be, cV, cW, i, bf int32
	var bg, bh, bi, bj, bk, bl, cX, ao, cY, H, bm, bn, cZ, c0, c1, bo int32
	var h, c2, c3, ap, aq, bp, bq, br, bs, n, bt, bu, w, c4, c5, o int32
	var bv, T, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, j, bH, c6 int32
	var ar, c7, I, bI, bJ, c8, c9, da, bK, f, bL, db, as, dc, J, bM int32
	var bN, dd, de, df, bO, x, dg, dh, at, au, bP, bQ, bR, bS, K, bT int32
	var y, bU, di, dj, bV, bW, bX, bY, bZ, b0, b1, b2, av, b3, aw, ax int32
	var ay, U, V, W, X, Y, az, b4, b5, L, N, O, P, Q, Z, aa int32
	var ab, ac, ad, b6, b7, p, q, r, s, b8, b9, ca, cb, c, d, cc int32
	var R, S, cd, ce, t int32
	cf = m.G0
	b = cf - 16
	m.G0 = b
	aA = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[140])))
	ae = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[141])))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ae, ch)
	a = m.M
	if z == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB < 1073741824 {
		goto S
	}
	ci = m.G5
	if z == ci {
		goto f
	}
	j = 0
c:
	bH = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[140])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[143])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c6, ar, c7)
	a = m.M
	if I == 0 {
		goto T
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		f = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bI + 1
	f = I
m:
	bL = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[140])))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[141])))
	dc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, db, as, dc)
	a = m.M
	if J == 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		x = J
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bM + 1
	x = J
n:
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dh = m.G12
	if dg == dh {
		goto V
	}
	K = f
	bT = b + 8
	y = 0
	bU = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	bV = Fn2079(m, K, bT, bU)
	a = m.M
	if y == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if bV != 0 {
		R = j
		S = bV
		goto X
	}
q:
	c = j
	d = 607
a:
	cc = m.G1
	Fn2093(m, cc+44425, d, cc+4405)
	a = m.M
	R = c
	S = 0
X:
	if R == 0 {
		t = S
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		t = S
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		t = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	t = S
b:
	m.G0 = b + 16
	return t
r:
	c = 0
	d = 598
	goto a
s:
	c = 0
	d = 601
	goto a
d:
	if q == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if s == 0 {
		c = p
		d = r
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		c = p
		d = r
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		c = p
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = p
	d = r
	goto a
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		p = aa
		q = ab
		r = ac
		s = ad
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		p = aa
		q = ab
		r = ac
		s = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	p = aa
	q = ab
	r = ac
	s = ad
	goto d
e:
	if L == 0 {
		p = N
		q = O
		r = P
		s = Q
		goto d
	}
	Z = L
	aa = N
	ab = O
	ac = P
	ad = Q
	goto t
u:
	az = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		L = V
		N = W
		O = X
		P = Y
		Q = az
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		L = V
		N = W
		O = X
		P = Y
		Q = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = V
	N = W
	O = X
	P = Y
	Q = az
	goto e
i:
	U = k
	V = aw
	W = 0
	X = ax
	Y = ay
	goto u
v:
	b3 = 0
	aw = b3
	ax = b3
	ay = 601
	goto i
w:
	c = 0
	d = 602
	goto a
j:
	c = 0
	d = 604
	goto a
x:
	av = 0
	Z = e
	aa = av
	ab = av
	ac = 604
	ad = av
	goto t
f:
	aF = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[140])))
	ah = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[142])))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ah, cq)
	a = m.M
	if B == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		k = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aG + 1
	k = B
y:
	aJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	ai = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[145])))
	cv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ai, cv)
	a = m.M
	if C == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		g = C
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aK + 1
	g = C
z:
	cz = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[146])))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aO == 0 {
		goto aa
	}
	cB = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	l = cB
ab:
	aP = 601
	if l != 0 {
		goto ac
	}
	aw = g
	ax = 0
	ay = aP
	goto i
A:
	if 1073741823 < ag {
		goto B
	}
	aE = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	cn = m.G5
	if A == cn {
		goto f
	}
	j = 0
	goto c
R:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ad
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aD, ck)
	a = m.M
	if cl == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	af = Fn2096(m, ae)
	a = m.M
	if af == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	A = af
	ag = cm
	goto A
S:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	A = z
	ag = aC
	goto A
B:
	co = m.G5
	if A == co {
		goto f
	}
	j = 0
	goto c
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ae
	}
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aH, cs)
	a = m.M
	if ct == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aI = Fn2096(m, ah)
	a = m.M
	if aI == 0 {
		goto s
	}
	k = aI
	goto y
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto af
	}
	cw = m.G22
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aL, cx)
	a = m.M
	if cy == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aM = Fn2096(m, ai)
	a = m.M
	if aM == 0 {
		goto v
	}
	g = aM
	goto z
aa:
	cC = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	l = cC
	goto ab
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aS = 0
	aT = m.Env.PySequence_Contains(m, l, k)
	a = m.M
	if aT < aS {
		aw = aS
		ax = l
		ay = aP
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	cD = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[140])))
	if aT != 0 {
		goto ag
	}
	cE = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[147])))
	cF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, aY, aj, cF)
	a = m.M
	if D == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		t = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ + 1
	t = D
	goto b
ag:
	cJ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[148])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, aY, ak, cK)
	a = m.M
	if E == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		e = E
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
	e = E
F:
	a5 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[140])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[142])))
	cP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cO, al, cP)
	a = m.M
	if F == 0 {
		goto aj
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		u = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a6 + 1
	u = F
G:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G12
	if cT == cU {
		goto ak
	}
	G = e
	bd = -2147483646
	v = 0
	be = b + 8
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	i = Fn2079(m, G, be, bd)
	a = m.M
	if v == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if i == 0 {
		goto j
	}
	bl = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[140])))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[123])))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ao, cY)
	a = m.M
	if H == 0 {
		goto am
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		h = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
	h = H
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c3 = m.G12
	if c2 == c3 {
		goto an
	}
	n = 0
	bt = b + 8
	bu = -2147483647
	w = h
ao:
	c4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c5 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[149])))
	if o == 0 {
		bD = n
		bE = w
		goto ap
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
aq:
	T = m.Env.PyObject_Vectorcall(m, w, bt, bu, o)
	a = m.M
	if n == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if T != 0 {
		goto ar
	}
	bC = 0
	bD = bC
	bE = bC
ap:
	L = bD
	N = i
	O = 0
	P = 605
	Q = bE
	goto e
ah:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto as
	}
	cG = m.G22
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, a0, cH)
	a = m.M
	if cI == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a1 = Fn2096(m, aj)
	a = m.M
	if a1 == 0 {
		goto w
	}
	t = a1
	goto b
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto at
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, a3, cM)
	a = m.M
	if cN == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a4 = Fn2096(m, ak)
	a = m.M
	if a4 == 0 {
		goto j
	}
	e = a4
	goto F
aj:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto au
	}
	cQ = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, a7, cR)
	a = m.M
	if cS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a8 = Fn2096(m, al)
	a = m.M
	if a8 == 0 {
		goto x
	}
	u = a8
	goto G
ak:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
av:
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ba + 1
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	G = am
	bd = 3
	v = an
	be = b + 4
	goto al
am:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto N
	}
	cZ = m.G22
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bn, c0)
	a = m.M
	if c1 != 0 {
		goto ax
	}
	c = i
	d = 605
	goto a
N:
	bo = Fn2096(m, ao)
	a = m.M
	if bo != 0 {
		h = bo
		goto J
	}
	c = i
	d = 605
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
an:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bp + 1
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq + 1
az:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	n = aq
	bt = b + 4
	bu = 2
	w = ap
	goto ao
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		j = i
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = i
	goto c
P:
	b2 = 0
	U = f
	V = b2
	W = j
	X = b2
	Y = 607
	goto u
T:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aA
	}
	c8 = m.G22
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bJ, c9)
	a = m.M
	if da == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bK = Fn2096(m, ar)
	a = m.M
	if bK == 0 {
		goto q
	}
	f = bK
	goto m
U:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aB
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bN, de)
	a = m.M
	if df == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bO = Fn2096(m, as)
	a = m.M
	if bO == 0 {
		goto P
	}
	x = bO
	goto n
V:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bP + 1
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bQ + 1
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	K = at
	bT = b + 4
	y = au
	bU = 3
	goto W
}
func Fn3370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, e, ai, t, u, aj, v, w, ak, al, am int32
	var x, an, y, z, ao, ap, A, aq, ar, B, C, as, D, at, E, au int32
	var F, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, b int32
	var aI, aJ, G, f, aK, H, g, aL float64
	_, _ = ag, aE
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G10
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G10
	if d != K {
		goto j
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aI, aJ))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ah = m.G26
	if h != ah {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G26
	if e != ai {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = aj * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G26
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aK, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G33
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G33
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G33
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G33
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	if l2 == 0 {
		goto t
	}
	Y = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(Y)
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, ad+125165, c)
	a = m.M
	b = 0
	goto a
f:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aH = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aL))
	a = m.M
	b = aH
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aF = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = aF
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	as = m.G33
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if as != D {
		b = D
		goto a
	}
	at = m.G33
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < E {
		goto c
	}
	au = m.G33
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = F
	if F != 0 {
		goto c
	}
	av = m.G33
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	if l2 == 0 {
		goto v
	}
	aw = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aw)
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, aB+125165, c+16)
	a = m.M
	b = 0
	goto a
l:
	ap = m.G10
	if e != ap {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(aq * (1 - A&3))
	goto f
h:
	an = m.G26
	y = *(*int32)(unsafe.Add(a, uint32(an)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	ao = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ao
	goto a
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto x
	}
	b = l0
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = m.Env.PyLong_FromSsize_t(m, ak*(1-t&3)-v)
	a = m.M
	b = al
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
w:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
u:
	aG = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aG
	goto a
}
func Fn4270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bI, b, bJ, S, T, ai, bK, bL, n, H, bM, bN, bO, I, aj int32
	var c, bP, ak, J, bQ, bR, bS, al, am, an, bT, bU, bV, bW, ao, U int32
	var ap, aq, bX, bY, d, ar, as, at, au, bZ, b0, b1, av, V, aw, ax int32
	var ay, az, b2, b3, b4, b5, b6, aA, W, b7, b8, z, aB, b9, K, X int32
	var aC, e, aD, ca, cb, r, Y, aE, aF, aG, cc, cd, ce, cf, cg, ch int32
	var ci, cj, aH, aI, ck, s, cl, k, aJ, aK, Z, aL, aM, cm, aN, cn int32
	var o, aO, co, cp, f, aP, aQ, aR, aS, aT, cq, cr, aU, cs, ct, aV int32
	var aW, aX, j, cu, aY, aZ, cv, cw, cx, cy, cz, a0, aa, L, ab, N int32
	var a1, a2, A, a3, a4, h, cA, cB, a5, a6, a7, a8, a9, cC, cD, cE int32
	var cF, ac, cG, O, ad, ba, g, cH, bb, bc, cI, cJ, cK, cL, bd, P int32
	var be, bf, bg, bh, bi, cM, cN, cO, cP, cQ, cR, cS, Q, bj, bk, i int32
	var bl, bm, bn, bo, t, bp, B, C, D, E, bq, br, bs, bt, bu, bv int32
	var u, v, F, bw, ae, w, x, y, bx, by, p, q, bz, bA, bB, cT int32
	var af, bC, cU, cV, l, R, bD, bE, G int32
	var cW, cX, cY, bF, ag, cZ, c0, bG, bH int64
	var c1, c2, c3, c4 float64
	_, _, _ = bO, bS, cQ
	ah = 0
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	bJ = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	if l3 == ah {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 54841
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 125320
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+124861, b+16)
	a = m.M
c:
	bB = m.G1
	Fn4121(m, bB+54834, 372, bB+3506)
	a = m.M
	G = 0
h:
	m.G0 = b + 96
	return G
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		G = l
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		G = l
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		G = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	G = l
	goto h
t:
	cT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[152])))
	bC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bC {
		l = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bC + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[152])))
	l = cV
	goto a
L:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G26
	if an != bT {
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = bU & 1
u:
	if U != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
N:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bY, b+80, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d != 0 {
		goto O
	}
	at = 395
P:
	au = m.G1
	Fn4121(m, au+54834, at, au+3506)
	a = m.M
	l = 0
	goto a
Q:
	if n == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
j:
	bP = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[151])))
	if c != ak {
		goto L
	}
	goto t
r:
	if l2 != 1 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	c = I
	goto j
s:
	bK = m.G1
	bL = Fn4214(m, l3, l1+l2<<2, b+80, b+76, l2, S, bK+54841)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL < 0 {
		goto Q
	}
	if l2 != 0 {
		c = n
		goto j
	}
	if n != 0 {
		c = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 54841
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 125320
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, H+124861, b+48)
	a = m.M
	goto c
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto s
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G26
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[154])))
	if bZ != b0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V&1 == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto U
	}
	e = d
l:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G26
	cb = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[155])))
	if aD != ca {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y&1 == 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		k = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	k = r
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		aM = Z
		goto X
	}
	aL = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = aL
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cm = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	aN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	o = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[157])))
	if o == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 1
Z:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[158])))
	f = m.Env.PyObject_VectorcallMethod(m, cp, b+80, int32(-2147483646), o)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if f != 0 {
		goto aa
	}
	t = 396
d:
	bp = m.G1
	Fn4121(m, bp+54834, t, bp+3506)
	a = m.M
ab:
	w = f
	x = 0
	y = k
m:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		p = w
		q = x
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		p = w
		q = x
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = w
	q = x
n:
	if p == 0 {
		l = q
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		l = q
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		l = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = q
	goto a
M:
	bV = m.G10
	if an == bV {
		c1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		U = base.F64_eq(c1, float64(0))
		goto u
	}
	bW = m.Env.PyObject_RichCompare(m, c, ak, int32(2))
	a = m.M
	ao = Fn4224(m, bW)
	a = m.M
	if 0 <= ao {
		U = ao
		goto u
	}
	at = 393
	goto P
e:
	bw = m.G1
	Fn4121(m, bw+54834, F, bw+3506)
	a = m.M
	ae = 0
	if v == ae {
		p = u
		q = ae
		goto n
	}
	w = u
	x = ae
	y = v
	goto m
A:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	u = bs
	v = bu
	F = bv
	goto e
o:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		u = B
		v = D
		F = E
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		u = B
		v = D
		F = E
		goto e
	}
	bs = B
	bt = C
	bu = D
	bv = E
	goto A
B:
	if 1073741823 < X {
		e = K
		goto l
	}
	aC = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		e = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = K
	goto l
i:
	if z != 0 {
		goto ac
	}
	aB = 0
	B = aB
	C = d
	D = aB
	E = 395
	goto o
ad:
	b8 = m.Env.PyLong_FromLong(m, int32(uint32(W)>>3))
	a = m.M
	z = b8
	goto i
k:
	b7 = m.Env.PyNumber_Rshift(m, d, av)
	a = m.M
	z = b7
	goto i
T:
	ay = V & 2
	az = int32(uint32(V) >> 3)
	if az == 1 {
		goto ae
	}
	if az != 2 {
		goto af
	}
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bF = cX<<30 | cY
	if ay != 0 {
		goto ag
	}
	ag = bF
ah:
	if ag < 0 {
		goto k
	}
	b2 = m.Env.PyLong_FromLongLong(m, int64(uint64(ag)>>3))
	a = m.M
	z = b2
	goto i
U:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	K = d
	X = ax
	goto B
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ay != 0 {
		goto ai
	}
	W = aA
aj:
	if 0 <= W {
		goto ad
	}
	goto k
af:
	b3 = m.G26
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	b6 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	z = b6
	goto i
ag:
	ag = 0 - bF
	goto ah
ai:
	W = 0 - aA
	goto aj
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	K = z
	X = b9
	goto B
C:
	t = 399
	goto d
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bo = m.G1
	Fn4121(m, bo+54834, 398, bo+3506)
	a = m.M
	goto ab
b:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if bl <= 1073741823 {
		goto al
	}
	w = i
	x = i
	y = k
	goto m
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if A != 0 {
		goto am
	}
	i = f
	goto b
F:
	if 1073741823 < ab {
		u = 0
		v = L
		F = N
		goto e
	}
	a1 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	a2 = 0
	if a1 != 0 {
		u = a2
		v = L
		F = N
		goto e
	}
	bs = a2
	bt = aa
	bu = L
	bv = N
	goto A
g:
	if s != 0 {
		k = s
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = e
	L = 0
	ab = cl
	N = 395
	goto F
an:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aF != 0 {
		goto ao
	}
	aI = aH
ap:
	ck = m.Env.PyLong_FromLong(m, aI+1)
	a = m.M
	s = ck
	goto g
V:
	ch = m.G10
	if aD != ch {
		goto aq
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_add(c2, float64(1)))
	a = m.M
	s = ci
	goto g
W:
	aF = Y & 2
	aG = int32(uint32(Y) >> 3)
	if aG == 1 {
		goto an
	}
	if aG != 2 {
		goto ar
	}
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bG = cZ<<30 | c0
	if aF != 0 {
		goto as
	}
	bH = bG
at:
	cc = m.Env.PyLong_FromLongLong(m, bH+1)
	a = m.M
	s = cc
	goto g
ar:
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, e, r)
	a = m.M
	s = cg
	goto g
as:
	bH = 0 - bG
	goto at
aq:
	cj = m.Env.PyNumber_Add(m, e, r)
	a = m.M
	s = cj
	goto g
ao:
	aI = 0 - aH
	goto ap
Y:
	aa = c
	L = k
	ab = aM
	N = 396
	goto F
aa:
	aT = 397
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[151])))
	aU = Fn4239(m, c, cr)
	a = m.M
	if aU < 0 {
		t = aT
		goto d
	}
	if aU == 0 {
		i = f
		goto b
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[155])))
	aV = Fn4222(m, k, ct)
	a = m.M
	if aV < 0 {
		t = aT
		goto d
	}
	if aV == 0 {
		i = f
		goto b
	}
	aW = 398
	aX = 1
	j = Fn4131(m, f, -1, aX)
	a = m.M
	if j == 0 {
		t = aW
		goto d
	}
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[159])))
	if j == aY {
		A = aX
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = m.G26
	if aZ != cv {
		goto au
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cw&-6 != 8 {
		A = 0
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	A = base.B2i32(cx == 255)
	goto f
au:
	cy = m.G10
	if aZ == cy {
		c3 = *(*float64)(unsafe.Add(a, uint32(j)+8))
		A = base.F64_eq(c3, float64(255))
		goto f
	}
	cz = m.Env.PyObject_RichCompare(m, j, aY, int32(2))
	a = m.M
	a0 = Fn4224(m, cz)
	a = m.M
	if 0 <= a0 {
		A = a0
		goto f
	}
	B = f
	C = j
	D = k
	E = 398
	goto o
am:
	h = Fn4131(m, f, -2, 1)
	a = m.M
	if h == 0 {
		t = aW
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = m.G26
	if cA != cB {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a5&1 == 0 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a6 <= 1073741823 {
		goto ax
	}
	g = h
p:
	cH = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[151])))
	if g != bb {
		goto ay
	}
	P = 0
q:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if P != 0 {
		goto az
	}
	i = f
	goto b
H:
	if 1073741823 < ad {
		g = O
		goto p
	}
	ba = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		g = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = O
	goto p
I:
	if ac != 0 {
		goto aA
	}
	B = f
	C = h
	D = k
	E = 398
	goto o
av:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[160])))
	cF = m.Env.PyNumber_And(m, h, cE)
	a = m.M
	ac = cF
	goto I
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a5&2 == 0 {
		a9 = a8
		goto aB
	}
	a9 = 1073741824 - a8
aB:
	cC = m.Env.PyLong_FromLong(m, a9&128)
	a = m.M
	ac = cC
	goto I
ax:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	O = h
	ad = a7
	goto H
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	O = ac
	ad = cG
	goto H
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G26
	if bc == cI {
		cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
		P = (cJ ^ -1) & 1
		goto q
	}
	cK = m.G10
	if bc == cK {
		c4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
		P = base.F64_ne(c4, float64(0))
		goto q
	}
	cL = m.Env.PyObject_RichCompare(m, g, bb, int32(3))
	a = m.M
	bd = Fn4224(m, cL)
	a = m.M
	if bd < 0 {
		goto ak
	}
	P = bd
	goto q
az:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bh == 0 {
		goto aC
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bi != 0 {
		goto aD
	}
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	cN = m.G1
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+65850, b)
	a = m.M
	goto C
aD:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[161])))
	Q = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, f, cS)
	a = m.M
	if Q == 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		i = Q
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		i = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = Q
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
	w = i
	x = i
	y = k
	goto m
}
func Fn4347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bJ, b, bK, R, S, ai, bL, bM, n, C, bN, bO, bP, D, aj int32
	var c, ak, E, bQ, T, o, bR, al, U, F, bS, bT, bU, am, an, ao int32
	var V, ap, bV, t, g, h, aq, ar, bW, bX, i, as, at, au, av, aw int32
	var bY, bZ, b0, b1, b2, b3, b4, e, ax, ay, az, aA, b5, b6, p, aB int32
	var W, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, b7, b8, f, aN int32
	var aO, aP, X, b9, ca, aQ, G, aR, cb, aS, cc, cd, ce, aT, H, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, cf, I, q, k, cg int32
	var a6, ch, ci, cj, ck, cl, Y, a7, a8, Z, cm, a9, aa, ba, cn, co int32
	var ab, J, cp, ac, cq, v, bb, bc, cr, cs, ct, bd, j, cu, cv, ad int32
	var ae, be, bf, bg, bh, u, w, bi, bj, cw, cx, x, bk, bl, bm, bn int32
	var K, af, bo, bp, d, bq, L, br, bs, bt, bu, y, bv, bw, l, r int32
	var N, bx, by, O, bz, bA, P, bB, bC, bD, ag, z, A, bE, bF, s int32
	var Q, bG, bH, bI, B int32
	var cy int64
	_, _, _ = bP, bU, b2
	ah = 0
	bJ = m.G0
	b = bJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	bK = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	if l3 == ah {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 70691
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 125320
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, F+124861, b+16)
	a = m.M
b:
	bI = m.G1
	Fn4121(m, bI+70673, 1376, bI+3506)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
L:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bX, b+88, int32(-2147483647), ar)
	a = m.M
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
	if i == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if av == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw != 0 {
		goto N
	}
M:
	bY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = m.G1
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+65850, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cf = m.G60
	I = 1378
	if a5 == a4 {
		d = I
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cf)))
	if q == k {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if a6&67108864 == 0 {
		goto P
	}
	ch = Fn4135(m, q, k)
	a = m.M
	ab = ch
z:
	if ab == 0 {
		d = I
		goto a
	}
h:
	J = m.G1
	Fn4121(m, J+70673, 1378, J+3506)
	a = m.M
	Fn4122(m, E, b+84, b+76, b+80)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[164])))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[165])))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ac, cq)
	a = m.M
	if v == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		j = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bb + 1
	j = v
A:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = m.G12
	if cu == cv {
		goto R
	}
	u = 0
	w = j
	bi = -2147483647
	bj = b + 92
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	x = Fn4130(m, w, bj, bi)
	a = m.M
	if u == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	K = 1380
	if x == 0 {
		d = K
		goto a
	}
	af = 0
	Fn4169(m, x, af, af, af)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		d = K
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = K
a:
	bq = *(*int32)(unsafe.Add(a, uint32(E)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	if L == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	y = 0
	if h == y {
		l = y
		r = d
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		l = y
		r = d
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		l = y
		r = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = y
	r = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	bD = m.G1
	Fn4121(m, bD+70673, r, bD+3506)
	a = m.M
	ag = 0
	if l == ag {
		s = ag
		goto o
	}
	z = ag
	A = l
C:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		s = z
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		s = z
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = z
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = s
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		B = s
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		B = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = s
	goto e
T:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
U:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
V:
	bV = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	t = o
	g = V
	h = bV
	goto w
W:
	if n == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
p:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = bQ
X:
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	if o == 0 {
		goto Y
	}
	bR = m.G5
	if o != bR {
		goto T
	}
Y:
	al = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if al != 0 {
		T = al
		goto X
	}
	U = 0
	t = U
	g = U
	h = U
	goto w
u:
	if l2 != 1 {
		goto K
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	c = D
	goto p
v:
	bL = m.G1
	bM = Fn4214(m, l3, l1+l2<<2, b+88, b+72, l2, R, bL+70691)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bM < 0 {
		goto W
	}
	if l2 != 0 {
		c = n
		goto p
	}
	if n != 0 {
		c = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 70691
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 125320
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+124861, b+48)
	a = m.M
	goto b
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	goto v
d:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		z = aY
		A = p
		goto C
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	z = a0
	A = p
	goto C
ab:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aT = 0
	H = m.Env.PyObject_VectorcallMethod(m, ce, b+88, int32(-2147483646), aT)
	a = m.M
	if H == aT {
		l = p
		r = X
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
E:
	cc = m.Env.PyList_Append(m, c, f)
	a = m.M
	if cc < 0 {
		l = p
		r = X
		goto c
	}
	goto d
y:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	goto g
N:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[161])))
	e = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e == 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
ac:
	aA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	p = m.Env.PyObject_VectorcallMethod(m, b6, b+88, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB < 1073741824 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
q:
	if p == 0 {
		goto y
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	if g == aF {
		goto r
	}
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
	if t == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	f = m.Env.PyObject_VectorcallMethod(m, b8, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	X = 1382
	if f == aP {
		l = p
		r = X
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G14
	if b9 != ca {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= G {
		goto E
	}
	if G <= aQ>>1 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cb+G<<2))) = f
	goto d
ad:
	W = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = W
ah:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto q
ag:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC
	goto ah
P:
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto f
	}
	if -1 < a6 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ck&1073741824 == 0 {
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cl&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if Y == 0 {
		goto ai
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a7 < 1 {
		d = I
		goto a
	}
	a8 = a7
	Z = Y + 16
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cm == k {
		goto h
	}
	a9 = a8 + -1
	if a9 == 0 {
		d = I
		goto a
	}
	a8 = a9
	Z = Z + 4
	goto aj
f:
	co = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ab = co
	goto z
ai:
	aa = q
ak:
	if aa == 0 {
		goto al
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if ba != k {
		aa = ba
		goto ak
	}
	goto h
al:
	cn = m.G24
	ab = base.B2i32(k == cn)
	goto z
Q:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto H
	}
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, bc, cs)
	a = m.M
	if ct != 0 {
		goto am
	}
	d = 1380
	goto a
H:
	bd = Fn4134(m, ac)
	a = m.M
	if bd != 0 {
		j = bd
		goto A
	}
	d = 1380
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
R:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	u = ae
	w = ad
	bi = 2
	bj = b + 88
	goto S
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b0, b, S, b1, T, U, aq, ar, b2, b3, as, b4, at, b5, au int32
	var V, av, b6, w, aw, W, ax, b7, x, ay, X, az, b8, aA, b9, aB int32
	var Y, aC, ca, aD, cb, cc, cd, y, aE, ce, z, aF, cf, aG, cg, aH int32
	var ch, A, ci, cj, ck, B, aI, aJ, C, aK, aL, D, aM, aN, E, aO int32
	var aP, F, aQ, aR, aS, Z, aa, ab, ac, aT, cl, cm, aU, cn, co, G int32
	var cp, cq, o, ad, aV, aW, aX, cr, ae, cs, p, aY, aZ, ct, cu, cv int32
	var a0, d, cw, a1, cx, a2, cy, cz, e, a3, a4, a5, cA, cB, af, ag int32
	var a6, a7, a8, a9, ba, q, l, bb, n, bc, bd, be, bf, bg, cC, ah int32
	var cD, r, bh, bi, cE, cF, cG, bj, f, cH, cI, ai, aj, bk, bl, bm int32
	var bn, i, bo, g, bp, cJ, j, bq, c, br, bs, bt, bu, bv, bw, bx int32
	var by, cK, cL, bz, bA, ak, bB, bC, bD, bE, al, am, an, H, bF, bG int32
	var I, J, K, bH, bI, s, L, bJ, ao, bK, bL, t, u, bM, bN, k int32
	var bO, h, N, bP, bQ, O, bR, bS, P, bT, bU, Q, bV, bW, R, bX int32
	var bY, v int32
	var bZ, cM, cN int64
	_ = ck
	ap = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	S = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	cM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	if l3 == ap {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T <= -1 {
		goto a
	}
	if T == 0 {
		goto r
	}
	if l2 != 1 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	ar = 0
	b2 = m.G1
	b3 = Fn4214(m, l3, l1+l2<<2, b+64, b+32|4, ar, T, b2+27165)
	a = m.M
	if b3 < ar {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if as != 0 {
		V = as
		goto I
	}
	b4 = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < at {
		goto J
	}
	b5 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b5))) = at + 1
J:
	au = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	V = au
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 0 {
		W = av
		goto K
	}
	b6 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[174])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	W = w
K:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax != 0 {
		X = ax
		goto M
	}
	b7 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[175])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	X = x
M:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az != 0 {
		Z = W
		aa = V
		ab = X
		ac = az
		goto t
	}
	b8 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aA {
		goto O
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA + 1
O:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	Z = W
	aa = V
	ab = X
	ac = aB
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+87)))
	if cm&16 == 0 {
		goto P
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	G = 1912
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	o = Fn4130(m, cq, b+68, -2147483647)
	a = m.M
	if o == aU {
		k = G
		goto b
	}
	ad = 0
	Fn4169(m, o, ad, ad, ad)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		k = G
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		k = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = G
b:
	bO = m.G1
	Fn4121(m, bO+27158, k, bO+3506)
	a = m.M
	h = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if N == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if R == 0 {
		v = h
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		v = h
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		v = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	v = h
d:
	m.G0 = b + 96
	return v
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aS = m.G1
	Fn4121(m, aS+27158, 1909, aS+3506)
	a = m.M
	v = 0
	goto d
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 27165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 125320
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, A+124861, b)
	a = m.M
	goto a
r:
	if l2 != 1 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	ca = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aD {
		goto R
	}
	cb = m.G18
	*(*int32)(unsafe.Add(a, uint32(cb))) = aD + 1
R:
	cc = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[174])))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	ce = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[175])))
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aF + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	cf = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aG {
		goto U
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aG + 1
U:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	ch = m.G18
	Z = y
	aa = ch
	ab = z
	ac = aH
	goto t
P:
	aX = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[164])))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[176])))
	cs = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ae, cs)
	a = m.M
	if p == 0 {
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		d = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
	d = p
u:
	cw = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[177])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a2 == 0 {
		goto W
	}
	cy = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	e = cy
X:
	if e != 0 {
		goto Y
	}
	a3 = 0
	al = a3
	am = a3
	an = 1913
	H = d
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if am == 0 {
		s = al
		L = an
		goto m
	}
	I = al
	J = am
	K = an
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		s = I
		L = K
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		s = I
		L = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = I
	L = K
m:
	bJ = m.G1
	Fn4121(m, bJ+27158, L, bJ+3506)
	a = m.M
	ao = 0
	if s == ao {
		h = ao
		goto c
	}
	t = s
	u = ao
w:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		h = u
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto c
V:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto x
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aZ, cu)
	a = m.M
	if cv != 0 {
		goto ab
	}
	k = 1913
	goto b
x:
	a0 = Fn4134(m, ae)
	a = m.M
	if a0 != 0 {
		d = a0
		goto u
	}
	k = 1913
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
W:
	cz = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	e = cz
	goto X
y:
	bL = m.G1
	Fn4121(m, bL+27158, bK, bL+3506)
	a = m.M
	t = n
	u = 0
	goto w
n:
	bK = 1914
	goto y
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G12
	if cA == cB {
		goto ac
	}
	ba = b + 68
	q = e
	l = 0
	bb = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = Fn4130(m, q, ba, bb)
	a = m.M
	if l == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if n != 0 {
		goto ae
	}
	k = 1913
	goto b
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + 1
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ba = b + 64
	q = af
	l = ag
	bb = 2
	goto ad
ae:
	bg = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[164])))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[178])))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ah, cD)
	a = m.M
	if r == 0 {
		goto ah
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		f = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bh + 1
	f = r
C:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = m.G12
	if cH == cI {
		goto ai
	}
	i = f
	bo = b + 64 | 4
	g = 0
	bp = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cJ = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[179])))
	if j == 0 {
		goto ak
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
al:
	c = m.Env.PyObject_Vectorcall(m, i, bo, bp, j)
	a = m.M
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
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
am:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483647), by)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto q
	}
	ak = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		bC = ak
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB
an:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if bz != 0 {
		t = n
		u = bz
		goto w
	}
	bK = 1915
	goto y
ah:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ao
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, bi, cF)
	a = m.M
	if cG == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	bj = Fn4134(m, ah)
	a = m.M
	if bj == 0 {
		goto n
	}
	f = bj
	goto C
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
aq:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	i = ai
	bo = b + 64
	g = aj
	bp = 2
	goto aj
ak:
	bE = 1914
	if g == 0 {
		I = n
		J = i
		K = bE
		goto aa
	}
	al = n
	am = i
	an = bE
	H = g
	goto Z
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bQ, b, N, O, P, al, Q, am, R, an, S, ao, T, ap, bR int32
	var bS, aq, bT, ar, bU, as, j, bV, U, bW, V, bX, W, bY, v, at int32
	var X, Y, au, Z, av, aa, aw, ab, ax, bZ, ay, b0, az, o, b1, aA int32
	var aB, b2, b3, b4, e, aC, w, ac, ad, ae, af, aD, b5, aE, aF, h int32
	var b6, b7, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, f, aQ, b8 int32
	var b9, ca, cb, aR, cc, cd, aS, aT, aU, aV, d, aW, ce, cf, cg, aX int32
	var ch, ci, cj, p, aY, ck, cl, cm, cn, k, q, aZ, co, ag, cp, r int32
	var a0, a1, cq, cr, cs, a2, g, ct, cu, ah, ai, a3, a4, a5, a6, s int32
	var l, a7, a8, cv, a9, ba, bb, bc, bd, be, x, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, t, bp, aj, ak, bq, br, n, i, bs, bt, y int32
	var bu, bv, z, bw, bx, A, by, bz, B, bA, bB, C, bC, bD, D, E int32
	var cw, cx, cy, F, bE, bF, G, bG, bH, H, bI, bJ, I, bK, bL, J int32
	var bM, bN, bO, u int32
	var bP, cz, cA, cB, K int64
	_, _, _, _ = b1, b4, b6, cy
	L = 0
	bQ = m.G0
	b = bQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	N = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == L {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78857
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	b1 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto K
	}
	aA = o + 6745
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 4 {
		goto M
	}
	aB = 5
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, o+124861, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bO = m.G1
	Fn5700(m, bO+78806, 2522, bO+3818)
	a = m.M
	u = 0
d:
	m.G0 = b + 128
	return u
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 78857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, E+124861, b+32)
	a = m.M
	goto f
a:
	aC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[185])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[186])))
	if aD < 1 {
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if b5 != 32 {
		goto y
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[186]))) = aF
	h = *(*int32)(unsafe.Add(a, uint32(aE+1000052+aF<<2)+uint32(_consts[190])))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(h))) = K
	b6 = m.Env.PyObject_Init(m, h, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	c = h
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
T:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
U:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[187])))
	ca = m.Env.PyObject_GetOptionalAttr(m, f, b9, b+64)
	a = m.M
	if ca != 0 {
		goto V
	}
	cb = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aR {
		goto W
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aR + 1
W:
	cd = m.G5
	aT = cd
X:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto Y
	}
	aj = c
	ak = 2531
A:
	bq = m.G1
	Fn5700(m, bq+78806, ak, bq+3818)
	a = m.M
	br = aj
Z:
	n = br
	i = 0
k:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		u = i
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		u = i
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
s:
	switch l2 + -4 {
	case 0:
		X = L
		goto C
	case 1:
		goto aa
	default:
		goto J
	}
t:
	bR = m.G1
	bS = Fn5903(m, l3, l1+l2<<2, b+64, b+96, l2, O, bR+78857)
	a = m.M
	if bS < 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		j = aq
		goto ab
	}
	bT = m.G17
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ar {
		goto ac
	}
	bU = m.G17
	*(*int32)(unsafe.Add(a, uint32(bU))) = ar + 1
ac:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	j = as
ab:
	if 3 < uint32(l2) {
		e = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bV != 0 {
		goto ad
	}
	D = l2
	goto e
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto v
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto w
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto x
ad:
	U = l2 + 1
	if U == 4 {
		e = j
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bW == 0 {
		D = U
		goto e
	}
	V = l2 + 2
	if V == 4 {
		e = j
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bX == 0 {
		D = V
		goto e
	}
	W = l2 + 3
	if W == 4 {
		e = j
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bY == 0 {
		D = W
		goto e
	}
	e = j
	goto a
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if X != 0 {
		e = X
		goto a
	}
	bZ = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ay {
		goto an
	}
	b0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b0))) = ay + 1
an:
	az = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	e = az
	goto a
aa:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	X = v
	goto C
K:
	aA = o + 7219
	goto L
M:
	aB = 4
	goto N
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aG = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto O
	}
	aH = 2522
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		aj = aI
		ak = aH
		goto A
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	aj = aK
	ak = aH
	goto A
b:
	bp = m.G1
	Fn5700(m, bp+78806, t, bp+3818)
	a = m.M
	br = c
	goto Z
D:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	t = bn
	goto b
p:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk <= 1073741823 {
		goto ap
	}
	t = 2531
	goto b
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto ar
	}
	t = 2529
	goto b
V:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		goto aq
	}
	aT = aS
	goto X
Y:
	aW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188])))
	cf = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[189])))
	cg = m.Env.PyDict_SetItem(m, d, ce, cf)
	a = m.M
	if cg < 0 {
		goto p
	}
	aX = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[191])))
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[192])))
	cj = m.Env.PyDict_SetItem(m, d, ch, ci)
	a = m.M
	if cj < 0 {
		goto p
	}
	p = m.G1
	aY = 0
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	k = Fn5688(m, p+858664, aY, ck, c, cl, cm, cn)
	a = m.M
	if k == aY {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aZ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[195])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[197])))
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, co, ag, cp)
	a = m.M
	if r == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		g = r
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
	g = r
E:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = m.G12
	if ct == cu {
		goto at
	}
	s = g
	l = 0
	a7 = b + 68
	a8 = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	a9 = Fn5687(m, s, a7, a8)
	a = m.M
	if l == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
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
	if a9 != 0 {
		x = a9
		goto av
	}
G:
	be = m.G1
	Fn5700(m, be+78806, 2548, be+3818)
	a = m.M
	x = 0
av:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		n = c
		i = x
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		n = c
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = c
	i = x
	goto k
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aw
	}
	cq = m.G22
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a1, cr)
	a = m.M
	if cs == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a2 = Fn5703(m, ag)
	a = m.M
	if a2 == 0 {
		goto G
	}
	g = a2
	goto E
at:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a3 + 1
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	s = ah
	l = ai
	a7 = b + 64
	a8 = 3
	goto au
ar:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	bj = 2529
	if bi == 0 {
		bn = bj
		bo = f
		goto D
	}
	t = bj
	goto b
ap:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	bm = 2531
	if bl != 0 {
		t = bm
		goto b
	}
	bn = bm
	bo = d
	goto D
}
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, as, bY, J, T, at, U, au, bZ, b0, V, av, W, X, Y int32
	var Z, aw, aa, ax, ab, b1, ay, az, aA, ac, aB, b2, ad, aC, aD, b3 int32
	var aE, ae, af, aF, b4, aG, aH, ag, q, r, b5, b6, b7, b8, aI, ah int32
	var aJ, ai, aK, K, b9, ca, cb, aL, cc, cd, ce, aj, cf, y, aM, aN int32
	var cg, ch, ci, aO, f, cj, aP, ck, aQ, cl, cm, g, aR, aS, cn, co int32
	var ak, al, aT, aU, aV, aW, s, aX, z, aY, c, aZ, a0, a1, a2, a3 int32
	var cp, cq, a4, a5, L, a6, cr, a7, am, a8, a9, A, cs, ct, cu, cv int32
	var an, ba, bb, bc, cw, cx, cy, N, bd, ao, be, bf, bg, ap, B, C int32
	var bh, bi, d, bj, bk, bl, cz, aq, e, l, cA, cB, bm, bn, bo, bp int32
	var bq, h, i, t, br, bs, cC, cD, cE, cF, cG, cH, D, n, u, v int32
	var bt, bu, bv, ar, E, F, G, bw, bx, o, p, by, bz, bA, bB, w int32
	var x, bC, bD, bE, bF, bG, bH, cI, bI, bJ, cJ, cK, cL, j, bK, bL int32
	var bM, k, O, bN, bO, P, bP, bQ, H, Q, cM, cN, cO, bR, cP, cQ int32
	var cR, R, bS, bT, S, bU, bV, bW, I int32
	var cS int64
	_, _, _, _, _, _ = cb, cv, cy, cL, cO, cR
	bX = m.G0
	b = bX - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	as = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bY
	cS = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 55637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 27635
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+124861, b+48)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bW = m.G1
	Fn7036(m, bW+55603, 32, bW+2836)
	a = m.M
	I = 0
e:
	m.G0 = b + 160
	return I
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR + 55637
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, bR+125276, b+112)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 55637
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q + 27635
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Q+124861, b+80)
	a = m.M
	goto a
K:
	H = q + 2
	goto b
L:
	H = q + 3
	goto b
f:
	aL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[200])))
	aj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[201])))
	cf = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aj, cf)
	a = m.M
	if y == 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		f = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
	f = y
t:
	cj = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[202])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aQ == 0 {
		goto N
	}
	cl = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, f, aP)
	a = m.M
	g = cl
O:
	if g != 0 {
		goto P
	}
	w = f
	x = 0
k:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		j = x
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		j = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = x
g:
	if j == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bM = m.G1
	Fn7036(m, bM+55603, 43, bM+2836)
	a = m.M
Q:
	k = 0
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		I = k
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		I = k
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = k
	goto e
R:
	if aA != -1 {
		goto J
	}
	goto a
q:
	if l2 != 2 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	goto f
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+87)))
	if b0&4 == 0 {
		goto U
	}
	V = l2 << 2
	av = l1 + V
	W = b + 144 + V
	X = 0
V:
	Y = X << 2
	Z = *(*int32)(unsafe.Add(a, uint32(l3+16+Y)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if aw == 0 {
		goto W
	}
	aa = W + 4
	ax = aw
	ab = b + 128 + V
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b1 == Z {
		goto Y
	}
	ay = 4
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if az != 0 {
		aa = aa + ay
		ax = az
		ab = ab + ay
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aA = Fn7076(m, Z, b+144, W, b+140)
	a = m.M
	if aA != 1 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(av+Y)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+128+b2<<2))) = ac
aa:
	aD = X + 1
	if aD != J {
		X = aD
		goto V
	}
ab:
	if 1 < l2 {
		goto f
	}
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto ac
	}
	ae = l2
	af = b + 128 + l2<<2
	aF = aE
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b4 == 0 {
		H = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto ad
	}
	ag = aG
ac:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = ag
	r = b + 128 + ag<<2
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		H = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto af
	}
	H = q + 1
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	goto r
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	goto s
U:
	b3 = Fn7077(m, l3, b+144, b+128, l2, J)
	a = m.M
	if b3 < 0 {
		goto a
	}
	goto ab
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(av+Y)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto aa
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	aI = q + 4
	if aI != 2 {
		q = aI
		r = r + 16
		goto ae
	}
	goto f
u:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	cI = Fn7079(m)
	a = m.M
	if cI != 0 {
		j = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	bI = m.G1
	if e != 0 {
		goto aj
	}
	bJ = 27635
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cJ = m.G9
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bI+53039, b+32)
	a = m.M
	j = e
	goto g
n:
	bE = m.G1
	Fn7036(m, bE+55603, 43, bE+2836)
	a = m.M
	goto Q
M:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto al
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aN, ch)
	a = m.M
	if ci == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aO = Fn7037(m, aj)
	a = m.M
	if aO == 0 {
		goto n
	}
	f = aO
	goto t
N:
	cm = m.Env.PyObject_GetAttr(m, f, aP)
	a = m.M
	g = cm
	goto O
P:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G12
	if cn == co {
		goto am
	}
	s = 0
	aX = b + 148
	z = g
	aY = -2147483646
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	c = Fn7038(m, z, aX, aY)
	a = m.M
	if s == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if c == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G13
	if a3 == cp {
		goto ao
	}
	cq = m.G14
	if a3 != cq {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 != 2 {
		A = a4
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		a7 = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6 + 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = cr
aq:
	am = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a8 <= 1073741823 {
		bf = a8
		bg = L
		ap = am
		goto z
	}
	B = L
	C = am
A:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		h = B
		i = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = c
		bp = B
		bq = C
		goto B
	}
	h = B
	i = C
i:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto ar
	}
	br = m.G1
	Fn7036(m, br+55603, 47, br+2836)
	a = m.M
	E = 0
	F = h
	G = i
C:
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		o = E
		p = G
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		o = E
		p = G
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = E
	p = G
p:
	if p == 0 {
		k = o
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		k = o
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		k = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = o
	goto h
am:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + 1
at:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	s = al
	aX = b + 144
	z = ak
	aY = 3
	goto an
au:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		w = d
		x = e
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		w = d
		x = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	w = d
	x = e
	goto k
c:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bv = m.G1
	Fn7036(m, bv+55603, D, bv+2836)
	a = m.M
	ar = 0
	if u == ar {
		o = ar
		p = v
		goto p
	}
	E = ar
	F = u
	G = v
	goto C
B:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	h = bp
	i = bq
	goto i
av:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cz)+112))
	e = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e != 0 {
		goto aw
	}
	bF = 0
	goto u
G:
	bj = 0
	D = 43
	n = c
	u = bj
	v = bj
	goto c
ap:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d != 0 {
		goto av
	}
	goto G
z:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	B = bg
	C = ap
	goto A
ax:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bd + 1
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		B = N
		C = ao
		goto A
	}
	bf = be
	bg = N
	ap = ao
	goto z
y:
	if A < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cs = m.G1
	ct = m.G9
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, cs+124945, b)
	a = m.M
	goto G
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 == 2 {
		goto ax
	}
	A = a9
	goto y
az:
	an = 0
	ba = 43
	if !(an <= A) {
		D = ba
		n = c
		u = an
		v = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bb = m.G1
	if A != 0 {
		goto aA
	}
	bc = 27635
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cw = m.G9
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, bb+53039, b+16)
	a = m.M
	D = ba
	n = c
	u = an
	v = 0
	goto c
aA:
	bc = 125320
	goto aB
aw:
	l = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l == 0 {
		bF = 1
		goto u
	}
	cA = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cB = Fn7078(m, cA)
	a = m.M
	if cB < 0 {
		goto au
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		h = e
		i = l
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		h = e
		i = l
		goto i
	}
	bo = d
	bp = e
	bq = l
	goto B
ar:
	bs = 47
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[203])))
	cE = m.Env.PyDict_SetItem(m, t, cD, h)
	a = m.M
	if cE < 0 {
		D = bs
		n = t
		u = h
		v = i
		goto c
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[204])))
	cH = m.Env.PyDict_SetItem(m, t, cG, i)
	a = m.M
	if -1 < cH {
		E = t
		F = h
		G = i
		goto C
	}
	D = bs
	n = t
	u = h
	v = i
	goto c
aj:
	bJ = 125320
	goto ak
}
func Fn7796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, aL, cb, X, aM, ao, aN, ap, aO, cc, cd, aq, aP, ar, aQ int32
	var Y, ce, cf, cg, ch, ci, aR, as, at, aS, cj, aT, aU, au, s, t int32
	var ck, cl, cm, cn, aV, av, u, aW, aX, co, aY, cp, aZ, cq, cr, f int32
	var a0, cs, ct, a1, a2, a3, a4, a5, Z, cu, a6, cv, aw, aa, ab, ac int32
	var a7, ad, d, E, a8, g, c, h, cw, cx, a9, cy, ax, ba, ay, bb int32
	var az, bc, ae, aA, bd, cz, cA, cB, be, bf, bg, bh, e, F, bi, bj int32
	var cC, cD, bk, cE, aB, cF, G, bl, bm, cG, cH, cI, aC, j, cJ, aD int32
	var p, cK, bn, aE, bo, aF, bp, cL, k, l, n, bq, br, bs, bt, cM int32
	var cN, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX, cY, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, aG, cZ, bD, H, bE, bF, bG, bH, aH, bI int32
	var bJ, aI, bK, bL, bM, I, J, K, L, N, bN, bO, v, w, x, y int32
	var z, A, B, C, bP, bQ, O, P, Q, af, bR, bS, ag, bT, bU, bV int32
	var R, bW, bX, S, D, T, c0, ah, aJ, aK, ai, bY, q, i, r, bZ int32
	var b0, aj, b1, b2, ak, b3, b4, U, al, c1, c2, c3, am, b5, b6, an int32
	var b7, b8, b9, V, W int32
	var c4 int64
	_, _ = cg, c3
	ca = m.G0
	b = ca - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	c4 = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	if l3 == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto c
	}
	if X == 0 {
		goto y
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto z
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 53445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27635
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, Y+124861, b)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	b9 = m.G1
	Fn7750(m, b9+53418, 38, b9+2309)
	a = m.M
	V = b
	W = 0
e:
	m.G0 = V + 96
	return W
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b6
	if b6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 53445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 27635
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, al+124861, b+32)
	a = m.M
	goto c
Q:
	U = s + 2
	goto a
R:
	U = s + 3
	goto a
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
S:
	co = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[207])))
	cp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aZ == 0 {
		goto T
	}
	cq = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, av, aY)
	a = m.M
	f = cq
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if f != 0 {
		goto V
	}
	O = 0
	P = u
	Q = 45
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	bV = m.G1
	Fn7750(m, bV+53418, Q, bV+2309)
	a = m.M
	S = O
	D = P
	T = 0
h:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = S
	aJ = c0
	aK = D
	ai = T
W:
	if 1073741823 < aJ {
		q = ah
		i = b
		r = ai
		goto o
	}
	bY = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bY
	if bY != 0 {
		q = ah
		i = b
		r = ai
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	q = ah
	i = b
	r = ai
o:
	if q == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if aj == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if ak == 0 {
		V = i
		W = r
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b3 {
		V = i
		W = r
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b4
	if b4 != 0 {
		V = i
		W = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	V = i
	W = r
	goto e
A:
	aR = (2 - l2) & 3
	if aR == 0 {
		au = l2
		goto X
	}
	as = l2
	at = b + 80 + l2<<2
	aS = aR
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if cj == 0 {
		U = as
		goto a
	}
	aT = as + 1
	aU = aS + -1
	if aU != 0 {
		as = aT
		at = at + 4
		aS = aU
		goto Y
	}
	au = aT
X:
	if uint32(l2+1) < 3 {
		goto f
	}
	s = au
	t = b + 80 + au<<2
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if ck == 0 {
		U = s
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cl != 0 {
		goto aa
	}
	U = s + 1
	goto a
N:
	ch = m.G1
	ci = Fn7790(m, l3, aM, b+64, b+80, l2, X, ch+53445)
	a = m.M
	if ci < 0 {
		goto c
	}
	goto A
y:
	if l2 != 2 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	goto f
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cc = m.G1
	cd = Fn7790(m, l3, aM, b+64, b+80, l2, X, cc+53445)
	a = m.M
	if cd < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
O:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aN + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	goto z
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cm == 0 {
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cn == 0 {
		goto R
	}
	aV = s + 4
	if aV != 2 {
		s = aV
		t = t + 16
		goto Z
	}
	goto f
T:
	cr = m.Env.PyObject_GetAttr(m, av, aY)
	a = m.M
	f = cr
	goto U
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		S = e
		D = c
		T = R
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		S = e
		D = c
		T = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = e
	D = c
	T = R
	goto h
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G14
	if a0 == cs {
		goto af
	}
	ct = m.G13
	if a0 != ct {
		goto ag
	}
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1 <= 1073741823 {
		goto ah
	}
	ad = 0
	d = f
	E = 0
s:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	g = a8
	c = u
	h = ad
i:
	if E != 0 {
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G14
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw != cx {
		goto aj
	}
	if a9 <= h {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(cy+h<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ba < 1073741824 {
		az = ax
		bc = ba
		goto B
	}
	ae = ax
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	e = ae
	F = h + 1
ak:
	if g == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+87)))
	if cD&16 == 0 {
		goto al
	}
	bk = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[208])))
	aB = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[209])))
	cF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cE, aB, cF)
	a = m.M
	if G == 0 {
		goto am
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		R = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bl + 1
	R = G
	goto r
k:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		O = z
		P = A
		Q = B
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		O = z
		P = A
		Q = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	O = z
	P = A
	Q = B
	goto g
b:
	if y == 0 {
		O = v
		P = w
		Q = x
		goto g
	}
	z = v
	A = w
	B = x
	C = y
	goto k
u:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		v = I
		w = K
		x = L
		y = N
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		v = I
		w = K
		x = L
		y = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	v = I
	w = K
	x = L
	y = N
	goto b
D:
	if 1073741823 < aw {
		ad = aa
		d = ab
		E = ac
		goto s
	}
	a7 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		ad = aa
		d = ab
		E = ac
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ad = aa
	d = ab
	E = ac
	goto s
ag:
	a4 = 45
	a5 = 0
	Z = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if Z != 0 {
		goto an
	}
	I = a5
	J = f
	K = u
	L = a4
	N = 0
	goto u
ah:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	a3 = 0
	aw = a2
	aa = a3
	ab = f
	ac = a3
	goto D
an:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if a6 == 0 {
		I = a5
		J = f
		K = u
		L = a4
		N = Z
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = cv
	aa = -1
	ab = Z
	ac = a6
	goto D
ao:
	aG = m.G1
	Fn7750(m, aG+53418, 50, aG+2309)
	a = m.M
	Fn7802(m, j, b+64, b+92, b+88)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[209])))
	bD = Fn7748(m, cZ)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD == 0 {
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn7801(m, j, l, k, n)
	a = m.M
	S = e
	D = c
	T = bD
	goto h
j:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg <= 1073741823 {
		goto aq
	}
	q = g
	i = b
	r = c
	goto o
ai:
	aA = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	if aA != 0 {
		e = aA
		F = h
		goto ak
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto j
	}
	cz = m.G25
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn7797(m, bd, cA)
	a = m.M
	if cB != 0 {
		goto ar
	}
	z = g
	A = c
	B = 45
	C = d
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(az))) = bc + 1
	ae = az
	goto C
aj:
	if a9 <= h {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bb {
		ae = ay
		goto C
	}
	az = ay
	bc = bb
	goto B
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aq:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	ah = g
	aJ = bh
	aK = c
	ai = c
	goto W
al:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	aD = cJ
as:
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	if p == 0 {
		goto at
	}
	cK = m.G5
	if p != cK {
		goto au
	}
at:
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bn != 0 {
		aD = bn
		goto as
	}
	aE = 0
	k = aE
	l = aE
	n = aE
av:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto J
	}
	cM = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	o = cM
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	if o != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cQ = m.G36
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = Fn7800(m, j, cR)
	a = m.M
	if cS != 0 {
		goto v
	}
	cT = m.G21
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = Fn7800(m, j, cU)
	a = m.M
	if cV != 0 {
		goto v
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn7800(m, j, cX)
	a = m.M
	if cY != 0 {
		goto v
	}
	Fn7801(m, j, l, k, n)
	a = m.M
	v = e
	w = c
	x = 50
	y = d
	goto b
am:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto L
	}
	cG = m.G22
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, bm, cH)
	a = m.M
	if cI != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z = e
	A = c
	B = 48
	C = d
	goto k
L:
	aC = Fn7756(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	if aC != 0 {
		R = aC
		goto r
	}
	z = e
	A = c
	B = 48
	C = d
	goto k
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
au:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
az:
	cL = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	k = p
	l = aF
	n = cL
	goto av
J:
	if br == 0 {
		goto aA
	}
	cN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cN != 0 {
		cO = Fn7798(m, c, e)
		a = m.M
		o = cO
		goto K
	}
aA:
	cP = Fn7799(m, c, e)
	a = m.M
	o = cP
	goto K
v:
	goto ao
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	if l == bw {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if n == 0 {
		g = e
		c = o
		h = F
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		g = e
		c = o
		h = F
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		g = e
		c = o
		h = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	c = o
	h = F
	goto i
ap:
	Fn7801(m, j, l, k, n)
	a = m.M
	bM = 52
	if H == 0 {
		v = e
		w = c
		x = bM
		y = d
		goto b
	}
	I = e
	J = H
	K = c
	L = bM
	N = d
	goto u
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, ak, bz, F, al, Q, am, R, an, S, bA, bB, T, ao, U int32
	var ap, G, bC, bD, bE, V, bF, bG, aq, W, X, ar, bH, as, at, Y int32
	var r, s, bI, bJ, bK, bL, au, c, av, o, bM, t, bN, bO, Z, bP int32
	var bQ, bR, bS, aw, h, bT, bU, bV, bW, bX, aa, ax, ay, az, bY, u int32
	var bZ, b0, ab, b1, b2, b3, b4, aA, i, b5, b6, b7, b8, b9, ac, aB int32
	var aC, aD, ca, v, cb, cc, ad, cd, ce, cf, aE, j, cg, ch, ci, cj int32
	var ck, ae, aF, aG, cl, w, aH, aI, aJ, aK, cm, aL, cn, aM, co, cp int32
	var p, aN, aO, aP, cq, aQ, cr, aR, cs, ct, k, cu, cv, cw, aS, cx int32
	var cy, x, aT, aU, cz, aV, af, cA, aW, cB, cC, l, y, cD, ag, H int32
	var cE, cF, cG, aX, e, aY, aZ, cH, I, cI, cJ, cK, a0, n, cL, cM int32
	var a1, cN, cO, ah, a2, a3, a4, a5, z, J, A, a6, a7, B, a8, a9 int32
	var ba, bb, bc, bd, be, bf, cP, cQ, C, bg, bh, bi, bj, bk, bl, f int32
	var g, bm, bn, ai, aj, d, bo, q, K, bp, bq, L, br, bs, D, N int32
	var cR, cS, cT, O, bt, bu, P, bv, bw, bx, E int32
	var cU int64
	_, _ = bE, cT
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	cU = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	if l3 == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto s
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto t
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, G+124861, b)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bx = m.G1
	Fn8325(m, bx+97152, 1591, bx+2515)
	a = m.M
	E = 0
g:
	m.G0 = b + 96
	return E
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27635
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, N+124861, b+32)
	a = m.M
	goto e
R:
	D = r + 2
	goto d
S:
	D = r + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[212])))
	bN = m.G5
	if t != bN {
		goto U
	}
	bO = m.G5
	if c != bO {
		goto i
	}
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	cm = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[213])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aM == 0 {
		goto V
	}
	co = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, o, aL)
	a = m.M
	p = co
W:
	if p != 0 {
		goto X
	}
	d = 1596
a:
	bo = m.G1
	Fn8325(m, bo+97152, d, bo+2515)
	a = m.M
	q = 0
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		E = q
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		E = q
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		E = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = q
	goto g
u:
	aq = (2 - l2) & 3
	if aq == 0 {
		Y = l2
		goto Y
	}
	W = l2
	X = b + 64 + l2<<2
	ar = aq
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if bH == 0 {
		D = W
		goto d
	}
	as = W + 1
	at = ar + -1
	if at != 0 {
		W = as
		X = X + 4
		ar = at
		goto Z
	}
	Y = as
Y:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = Y
	s = b + 64 + Y<<2
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if bI == 0 {
		D = r
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bJ != 0 {
		goto ab
	}
	D = r + 1
	goto d
O:
	V = 0
	bF = m.G1
	bG = Fn8451(m, l3, al, b+80, V, b+64, l2, F, bF+97431, V)
	a = m.M
	if bG < V {
		goto e
	}
	goto u
s:
	if l2 != 2 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto h
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = 0
	bA = m.G1
	bB = Fn8451(m, l3, al, b+80, S, b+64, l2, F, bA+97431, S)
	a = m.M
	if bB < S {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto u
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto t
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bK == 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bL == 0 {
		goto S
	}
	au = r + 4
	if au != 2 {
		r = au
		s = s + 16
		goto aa
	}
	goto h
p:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = aj
	goto a
b:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		d = g
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		d = g
		goto a
	}
	ai = f
	aj = g
	goto p
v:
	cz = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[214])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aW == 0 {
		goto ag
	}
	cB = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, af, aV)
	a = m.M
	l = cB
ah:
	y = 1598
	if l == 0 {
		d = y
		goto a
	}
	cD = m.G1
	ag = 0
	H = m.Env.PyObject_Repr(m, l)
	a = m.M
	if H == ag {
		J = ag
		A = l
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[215])))
	cF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = m.G27
	if cF == cG {
		e = H
		goto ai
	}
	aX = Fn8520(m, H, cE)
	a = m.M
	if aX == 0 {
		J = ag
		A = l
		goto q
	}
	e = aX
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	cH = m.G1
	I = m.Env.PyObject_Repr(m, c)
	a = m.M
	if I != 0 {
		goto aj
	}
	B = e
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		d = y
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	ba = 1598
	if a9 == 0 {
		ai = B
		aj = ba
		goto p
	}
	d = ba
	goto a
y:
	if az != 0 {
		goto c
	}
	bY = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[216])))
	bZ = m.G5
	if u != bZ {
		goto ak
	}
	b0 = m.G5
	if c == b0 {
		goto c
	}
r:
	aA = 1595
	i = m.Env.PyObject_RichCompare(m, c, u, int32(2))
	a = m.M
	if i != 0 {
		goto al
	}
	f = c
	g = aA
	goto b
i:
	aw = 1595
	h = m.Env.PyObject_RichCompare(m, c, t, int32(2))
	a = m.M
	if h != 0 {
		goto am
	}
	f = c
	g = aw
	goto b
U:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G10
	if Z == bP {
		goto i
	}
	bQ = m.G26
	if Z != bQ {
		goto an
	}
	if c == t {
		goto c
	}
	goto i
an:
	bR = m.G27
	if Z != bR {
		goto i
	}
	if c == t {
		goto c
	}
	bS = m.Env.PyUnicode_Equal(m, c, t)
	a = m.M
	az = base.B2i32(bS != 0)
	goto y
am:
	bT = m.G18
	if h == bT {
		goto z
	}
	bU = m.G17
	if h == bU {
		goto z
	}
	bV = m.G5
	if h != bV {
		goto ao
	}
z:
	bW = m.G18
	aa = base.B2i32(h == bW)
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if 0 <= aa {
		az = aa
		goto y
	}
	f = c
	g = aw
	goto b
ao:
	bX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aa = bX
	goto ap
B:
	if aD != 0 {
		goto c
	}
	ca = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[217])))
	cb = m.G5
	if v != cb {
		goto aq
	}
	cc = m.G5
	if c != cc {
		goto j
	}
	w = 1
k:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if w == 0 {
		goto v
	}
	goto m
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G10
	if ab == b1 {
		goto r
	}
	b2 = m.G26
	if ab != b2 {
		goto ar
	}
	if c == u {
		goto c
	}
	goto r
ar:
	b3 = m.G27
	if ab != b3 {
		goto r
	}
	if c == u {
		goto c
	}
	b4 = m.Env.PyUnicode_Equal(m, c, u)
	a = m.M
	aD = base.B2i32(b4 != 0)
	goto B
al:
	b5 = m.G18
	if i == b5 {
		goto D
	}
	b6 = m.G17
	if i == b6 {
		goto D
	}
	b7 = m.G5
	if i != b7 {
		goto as
	}
D:
	b8 = m.G18
	ac = base.B2i32(i == b8)
at:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto E
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if 0 <= ac {
		aD = ac
		goto B
	}
	f = c
	g = aA
	goto b
as:
	b9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ac = b9
	goto at
au:
	cl = m.Env.PyUnicode_Equal(m, c, v)
	a = m.M
	w = base.B2i32(cl != 0)
	goto k
j:
	aE = 1595
	j = m.Env.PyObject_RichCompare(m, c, v, int32(2))
	a = m.M
	if j != 0 {
		goto av
	}
	f = c
	g = aE
	goto b
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = m.G10
	if ad == cd {
		goto j
	}
	ce = m.G26
	if ad != ce {
		goto aw
	}
	if c != v {
		goto j
	}
	w = 1
	goto k
aw:
	cf = m.G27
	if ad != cf {
		goto j
	}
	if c != v {
		goto au
	}
	w = 1
	goto k
av:
	cg = m.G18
	if j == cg {
		goto F
	}
	ch = m.G17
	if j == ch {
		goto F
	}
	ci = m.G5
	if j != ci {
		goto ax
	}
F:
	cj = m.G18
	ae = base.B2i32(j == cj)
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto G
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if 0 <= ae {
		w = ae
		goto k
	}
	f = c
	g = aE
	goto b
ax:
	ck = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ae = ck
	goto ay
V:
	cp = m.Env.PyObject_GetAttr(m, o, aL)
	a = m.M
	p = cp
	goto W
X:
	aN = m.Env.PyObject_HasAttrWithError(m, p, c)
	a = m.M
	if aN == -1 {
		f = p
		g = 1596
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto H
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if aN == 0 {
		goto v
	}
	cq = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[213])))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aR == 0 {
		goto az
	}
	cs = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, o, aQ)
	a = m.M
	k = cs
aA:
	if k != 0 {
		goto aB
	}
	d = 1597
	goto a
az:
	ct = m.Env.PyObject_GetAttr(m, o, aQ)
	a = m.M
	k = ct
	goto aA
aB:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+87)))
	if cv&16 == 0 {
		goto I
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aS == 0 {
		goto I
	}
	cx = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, k, c)
	a = m.M
	x = cx
aC:
	if x != 0 {
		goto aD
	}
	f = k
	g = 1597
	goto b
I:
	cy = m.Env.PyObject_GetAttr(m, k, c)
	a = m.M
	x = cy
	goto aC
aD:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		q = x
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		q = x
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = x
	goto n
ag:
	cC = m.Env.PyObject_GetAttr(m, af, aV)
	a = m.M
	l = cC
	goto ah
aE:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	cP = m.G4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	C = Fn8310(m, cQ, b+76, -2147483647, bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if C == 0 {
		d = y
		goto a
	}
	bi = 0
	Fn8359(m, C, bi, bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		d = y
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	bl = 1598
	if bk != 0 {
		d = bl
		goto a
	}
	ai = C
	aj = bl
	goto p
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	if J == 0 {
		d = y
		goto a
	}
	B = J
	goto x
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[215])))
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cK = m.G27
	if cJ == cK {
		n = I
		goto N
	}
	a0 = Fn8520(m, I, cI)
	a = m.M
	if a0 != 0 {
		n = a0
		goto N
	}
	B = e
	goto x
N:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = 25
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a3 = 31
	a4 = 2
	a5 = 7
	z = Fn8517(m, b+80, cN+cO+ah, a2<<(uint(ah)%32)>>(uint(a3)%32)+int32(uint32(a2)>>(uint(a4)%32))&a5|(a1<<(uint(ah)%32)>>(uint(a3)%32)+int32(uint32(a1)>>(uint(a4)%32))&a5))
	a = m.M
	if z != 0 {
		goto aE
	}
	J = e
	A = n
	goto q
}
func Fn9274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, au, F, av, V, aw, W, ax, X, ay, by, bz, Y, az int32
	var Z, aA, aa, aB, G, bA, bB, bC, bD, bE, aC, aD, ab, ac, bF, ad int32
	var ae, v, w, bG, bH, bI, bJ, aE, af, h, c, d, bK, aF, bL, bM int32
	var f, ag, bN, aG, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, H int32
	var ah, bZ, aH, b0, aI, b1, b2, e, aJ, b3, x, b4, b5, ai, b6, b7 int32
	var b8, i, b9, ca, cb, cc, cd, aj, aK, aL, aM, aN, ak, ce, y, aO int32
	var aP, cf, cg, aQ, aR, aS, g, o, al, ch, aT, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, z, cu, j, I, cv, aU, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, J, aV, aW, k, K, cH, cI, cJ int32
	var cK, aX, L, cL, cM, cN, aY, am, an, ao, aZ, A, a0, a1, a2, a3 int32
	var a4, a5, cO, cP, ap, aq, a6, a7, a8, a9, ba, bb, ar, B, C, bc int32
	var bd, be, bf, bg, bh, bi, N, as, O, p, q, r, s, t, u, bj int32
	var cQ, l, n, bk, bl, P, bm, bn, Q, bo, bp, D, R, cR, cS, cT int32
	var S, bq, br, T, bs, bt, U, bu, bv, bw, E int32
	var cU, cV int64
	_, _ = bC, cT
	at = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == at {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 51295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, G+124861, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bw = m.G1
	Fn9155(m, bw+51268, 344, bw+2093)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 51295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27635
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+124861, b+32)
	a = m.M
	goto d
L:
	D = w + 2
	goto b
M:
	D = w + 3
	goto b
N:
	D = l2 + ac
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch bK + 1 {
	case 0:
		p = h
		q = h
		r = 346
		s = h
		t = h
		u = h
		goto a
	case 1:
		goto O
	default:
	}
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[221])))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto P
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	e = b1
Q:
	aJ = 350
	if e == 0 {
		as = aJ
		goto m
	}
	b3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[222])))
	b4 = m.G5
	if x != b4 {
		goto R
	}
	b5 = m.G5
	if e != b5 {
		goto h
	}
	y = 1
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if y == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G27
	if cf != cg {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	l = c
	n = d
c:
	if n == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		E = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		E = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = l
	goto f
v:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		ae = l2
		goto U
	}
	ab = b + 56 + l2<<2
	ac = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bF == 0 {
		goto N
	}
	ad = ac + 1
	if aD^ad != 3 {
		ab = ab + 4
		ac = ad
		goto V
	}
	ae = l2 + ad
U:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 56 + ae<<2
	w = ae
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		D = w
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bH != 0 {
		goto X
	}
	D = w + 1
	goto b
I:
	bD = m.G1
	bE = Fn9212(m, l3, av, b+80, b+56, l2, F, bD+51295)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto v
r:
	if l2 != 3 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	by = m.G1
	bz = Fn9212(m, l3, av, b+80, b+56, l2, F, by+51295)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
X:
	bI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bJ == 0 {
		goto M
	}
	aE = w + 4
	if aE != 3 {
		v = v + 16
		w = aE
		goto W
	}
	goto g
a:
	Fn9133(m, t)
	a = m.M
	Fn9133(m, q)
	a = m.M
	Fn9133(m, u)
	a = m.M
	Fn9133(m, p)
	a = m.M
	Fn9133(m, s)
	a = m.M
	bj = m.G1
	Fn9155(m, bj+51268, r, bj+2093)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	n = cQ
	goto c
m:
	O = 0
	p = O
	q = O
	r = as
	s = O
	t = h
	u = O
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = m.G27
	if al != ch {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= 1073741823 {
		goto af
	}
	j = o
	I = o
ag:
	cv = m.G27
	if I != cv {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		k = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	k = c
w:
	K = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	L = 7
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = 25
	an = 31
	ao = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = Fn9223(m, b+80, L, cL+cM+cN+81, aY<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aY)>>(uint(ao)%32))&L|(aX<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aX)>>(uint(ao)%32))&L)|(aZ<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aZ)>>(uint(ao)%32))&L))
	a = m.M
	if A != 0 {
		goto ai
	}
	p = j
	q = f
	r = 348
	s = k
	t = h
	u = g
	goto a
O:
	aF = 347
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[227])))
	f = Fn9144(m, bM)
	a = m.M
	if f == 0 {
		as = aF
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G27
	if ag != bN {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto p
aj:
	bO = m.G26
	if ag != bO {
		goto ak
	}
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bR
x:
	if H != 0 {
		g = H
		goto p
	}
	ah = 0
	p = ah
	q = f
	r = 348
	s = ah
	t = h
	u = ah
	goto a
ak:
	bS = m.G10
	if ag == bS {
		bT = m.G10
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bV
		goto x
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[228])))
	bY = m.Env.PyObject_Format(m, d, bX)
	a = m.M
	H = bY
	goto x
P:
	b2 = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	e = b2
	goto Q
al:
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aN = 0
an:
	ak = 0
	p = aN
	q = ak
	r = aJ
	s = ak
	t = e
	u = ak
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G10
	if ai == b6 {
		goto h
	}
	b7 = m.G26
	if ai != b7 {
		goto ao
	}
	if e != x {
		goto h
	}
	y = 1
	goto i
ao:
	b8 = m.G27
	if ai != b8 {
		goto h
	}
	if e != x {
		goto al
	}
	y = 1
	goto i
am:
	b9 = m.G18
	if i == b9 {
		goto y
	}
	ca = m.G17
	if i == ca {
		goto y
	}
	cb = m.G5
	if i != cb {
		goto ap
	}
y:
	cc = m.G18
	aj = base.B2i32(i == cc)
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aM = 0
	if aM <= aj {
		y = aj
		goto i
	}
	aN = aM
	goto an
ap:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aj = cd
	goto aq
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	n = d
	goto c
T:
	aR = m.Env.PyObject_Str(m, c)
	a = m.M
	if aR != 0 {
		l = aR
		n = d
		goto c
	}
	as = 351
	goto m
A:
	p = aV
	q = f
	r = aW
	s = 0
	t = h
	u = g
	goto a
j:
	if z != 0 {
		goto ar
	}
	aV = 0
	aW = 348
	goto A
ae:
	cj = m.G26
	if al != cj {
		goto as
	}
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	z = cm
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ci
	goto j
as:
	cn = m.G10
	if al == cn {
		co = m.G10
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		z = cq
		goto j
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[228])))
	ct = m.Env.PyObject_Format(m, o, cs)
	a = m.M
	z = ct
	goto j
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = z
	I = cu
	goto ag
ah:
	cw = m.G26
	if I != cw {
		goto at
	}
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = cz
B:
	if J != 0 {
		k = J
		goto w
	}
	aV = j
	aW = 348
	goto A
at:
	cA = m.G10
	if I == cA {
		cB = m.G10
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = cD
		goto B
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[228])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	J = cG
	goto B
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G12
	if cO == cP {
		goto au
	}
	ba = b + 76
	bb = -2147483647
	ar = 0
	B = f
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	C = Fn9148(m, B, ba, bb)
	a = m.M
	Fn9133(m, ar)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = 0
	if C == bg {
		goto q
	}
	Fn9224(m, C, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	N = 0
	p = bg
	q = N
	r = aF
	s = N
	t = N
	u = N
	goto a
au:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	ba = b + 72
	bb = 2
	ar = aq
	B = ap
	goto av
}
func Fn9296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, au, F, av, V, aw, W, ax, X, ay, by, bz, Y, az int32
	var Z, aA, aa, aB, G, bA, bB, bC, bD, bE, aC, aD, ab, ac, bF, ad int32
	var ae, v, w, bG, bH, bI, bJ, aE, af, h, c, d, bK, aF, bL, bM int32
	var f, ag, bN, aG, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, H int32
	var ah, bZ, aH, b0, aI, b1, b2, e, aJ, b3, x, b4, b5, ai, b6, b7 int32
	var b8, i, b9, ca, cb, cc, cd, aj, aK, aL, aM, aN, ak, ce, y, aO int32
	var aP, cf, cg, aQ, aR, aS, g, o, al, ch, aT, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, z, cu, j, I, cv, aU, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, J, aV, aW, k, K, cH, cI, cJ int32
	var cK, aX, L, cL, cM, cN, aY, am, an, ao, aZ, A, a0, a1, a2, a3 int32
	var a4, a5, cO, cP, ap, aq, a6, a7, a8, a9, ba, bb, ar, B, C, bc int32
	var bd, be, bf, bg, bh, bi, N, as, O, p, q, r, s, t, u, bj int32
	var cQ, l, n, bk, bl, P, bm, bn, Q, bo, bp, D, R, cR, cS, cT int32
	var S, bq, br, T, bs, bt, U, bu, bv, bw, E int32
	var cU, cV int64
	_, _ = bC, cT
	at = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == at {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 51295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, G+124861, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bw = m.G1
	Fn9155(m, bw+51218, 562, bw+2093)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 51295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27635
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+124861, b+32)
	a = m.M
	goto d
L:
	D = w + 2
	goto b
M:
	D = w + 3
	goto b
N:
	D = l2 + ac
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch bK + 1 {
	case 0:
		p = h
		q = h
		r = 564
		s = h
		t = h
		u = h
		goto a
	case 1:
		goto O
	default:
	}
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[221])))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto P
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	e = b1
Q:
	aJ = 568
	if e == 0 {
		as = aJ
		goto m
	}
	b3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[222])))
	b4 = m.G5
	if x != b4 {
		goto R
	}
	b5 = m.G5
	if e != b5 {
		goto h
	}
	y = 1
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if y == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G27
	if cf != cg {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	l = c
	n = d
c:
	if n == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		E = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		E = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = l
	goto f
v:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		ae = l2
		goto U
	}
	ab = b + 56 + l2<<2
	ac = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bF == 0 {
		goto N
	}
	ad = ac + 1
	if aD^ad != 3 {
		ab = ab + 4
		ac = ad
		goto V
	}
	ae = l2 + ad
U:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 56 + ae<<2
	w = ae
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		D = w
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bH != 0 {
		goto X
	}
	D = w + 1
	goto b
I:
	bD = m.G1
	bE = Fn9212(m, l3, av, b+80, b+56, l2, F, bD+51295)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto v
r:
	if l2 != 3 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	by = m.G1
	bz = Fn9212(m, l3, av, b+80, b+56, l2, F, by+51295)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
X:
	bI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bJ == 0 {
		goto M
	}
	aE = w + 4
	if aE != 3 {
		v = v + 16
		w = aE
		goto W
	}
	goto g
a:
	Fn9133(m, t)
	a = m.M
	Fn9133(m, q)
	a = m.M
	Fn9133(m, u)
	a = m.M
	Fn9133(m, p)
	a = m.M
	Fn9133(m, s)
	a = m.M
	bj = m.G1
	Fn9155(m, bj+51218, r, bj+2093)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	n = cQ
	goto c
m:
	O = 0
	p = O
	q = O
	r = as
	s = O
	t = h
	u = O
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = m.G27
	if al != ch {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= 1073741823 {
		goto af
	}
	j = o
	I = o
ag:
	cv = m.G27
	if I != cv {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		k = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	k = c
w:
	K = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	L = 7
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = 25
	an = 31
	ao = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = Fn9223(m, b+80, L, cL+cM+cN+81, aY<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aY)>>(uint(ao)%32))&L|(aX<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aX)>>(uint(ao)%32))&L)|(aZ<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aZ)>>(uint(ao)%32))&L))
	a = m.M
	if A != 0 {
		goto ai
	}
	p = j
	q = f
	r = 566
	s = k
	t = h
	u = g
	goto a
O:
	aF = 565
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[227])))
	f = Fn9144(m, bM)
	a = m.M
	if f == 0 {
		as = aF
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G27
	if ag != bN {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto p
aj:
	bO = m.G26
	if ag != bO {
		goto ak
	}
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bR
x:
	if H != 0 {
		g = H
		goto p
	}
	ah = 0
	p = ah
	q = f
	r = 566
	s = ah
	t = h
	u = ah
	goto a
ak:
	bS = m.G10
	if ag == bS {
		bT = m.G10
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bV
		goto x
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[228])))
	bY = m.Env.PyObject_Format(m, d, bX)
	a = m.M
	H = bY
	goto x
P:
	b2 = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	e = b2
	goto Q
al:
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aN = 0
an:
	ak = 0
	p = aN
	q = ak
	r = aJ
	s = ak
	t = e
	u = ak
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G10
	if ai == b6 {
		goto h
	}
	b7 = m.G26
	if ai != b7 {
		goto ao
	}
	if e != x {
		goto h
	}
	y = 1
	goto i
ao:
	b8 = m.G27
	if ai != b8 {
		goto h
	}
	if e != x {
		goto al
	}
	y = 1
	goto i
am:
	b9 = m.G18
	if i == b9 {
		goto y
	}
	ca = m.G17
	if i == ca {
		goto y
	}
	cb = m.G5
	if i != cb {
		goto ap
	}
y:
	cc = m.G18
	aj = base.B2i32(i == cc)
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aM = 0
	if aM <= aj {
		y = aj
		goto i
	}
	aN = aM
	goto an
ap:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aj = cd
	goto aq
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	n = d
	goto c
T:
	aR = m.Env.PyObject_Str(m, c)
	a = m.M
	if aR != 0 {
		l = aR
		n = d
		goto c
	}
	as = 569
	goto m
A:
	p = aV
	q = f
	r = aW
	s = 0
	t = h
	u = g
	goto a
j:
	if z != 0 {
		goto ar
	}
	aV = 0
	aW = 566
	goto A
ae:
	cj = m.G26
	if al != cj {
		goto as
	}
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	z = cm
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ci
	goto j
as:
	cn = m.G10
	if al == cn {
		co = m.G10
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		z = cq
		goto j
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[228])))
	ct = m.Env.PyObject_Format(m, o, cs)
	a = m.M
	z = ct
	goto j
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = z
	I = cu
	goto ag
ah:
	cw = m.G26
	if I != cw {
		goto at
	}
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = cz
B:
	if J != 0 {
		k = J
		goto w
	}
	aV = j
	aW = 566
	goto A
at:
	cA = m.G10
	if I == cA {
		cB = m.G10
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = cD
		goto B
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[228])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	J = cG
	goto B
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G12
	if cO == cP {
		goto au
	}
	ba = b + 76
	bb = -2147483647
	ar = 0
	B = f
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	C = Fn9148(m, B, ba, bb)
	a = m.M
	Fn9133(m, ar)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = 0
	if C == bg {
		goto q
	}
	Fn9224(m, C, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	N = 0
	p = bg
	q = N
	r = aF
	s = N
	t = N
	u = N
	goto a
au:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	ba = b + 72
	bb = 2
	ar = aq
	B = ap
	goto av
}
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bP, b, al, A, am, P, an, Q, ao, R, ap, bQ, bR, S, aq int32
	var T, ar, U, as, B, bS, bT, bU, bV, bW, at, au, V, W, bX, X int32
	var Y, k, l, bY, bZ, b0, b1, av, aw, Z, b2, aa, b3, q, ax, ay int32
	var b4, b5, b6, az, e, b7, b8, ab, ac, aA, aB, aC, aD, r, aE, n int32
	var aF, aG, C, aH, aI, aJ, aK, aL, aM, aN, b9, ad, ca, s, aO, aP int32
	var cb, cc, cd, aQ, f, ce, aR, cf, aS, cg, ch, c, aT, aU, ci, aV int32
	var cj, aW, ck, cl, d, aX, cm, ae, cn, t, aY, aZ, co, cp, cq, a0 int32
	var g, cr, a1, cs, a2, ct, cu, h, a3, a4, cv, cw, af, ag, a5, a6 int32
	var a7, a8, u, o, a9, ba, bb, v, bc, bd, be, bf, cx, cy, ah, ai int32
	var bg, bh, bi, bj, p, bk, w, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, D, E, aj, bv, bw, F, bx, by, j, G, bz, bA, i, bB, x int32
	var H, bC, bD, I, bE, bF, J, bG, bH, y, K, cz, cA, cB, L, bI int32
	var bJ, N, bK, bL, O, bM, bN, bO, z int32
	var cC, cD int64
	_, _ = bU, cB
	ak = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ak {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, B+124861, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bO = m.G1
	Fn9155(m, bO+108062, 1074, bO+2093)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27635
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+124861, b+32)
	a = m.M
	goto c
O:
	y = l + 2
	goto b
P:
	y = l + 3
	goto b
Q:
	y = l2 + W
	goto b
f:
	aw = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[231])))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[232])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aa, b3)
	a = m.M
	if q == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		e = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	e = q
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G12
	if b7 == b8 {
		goto S
	}
	r = e
	aE = b + 68
	n = 0
	aF = -2147483648
T:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	C = Fn9148(m, r, aE, aF)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if C != 0 {
		goto U
	}
	i = 1080
a:
	bB = m.G1
	Fn9155(m, bB+108062, i, bB+2093)
	a = m.M
	x = 0
V:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		z = x
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		z = x
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		z = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = x
	goto e
v:
	at = 3
	au = l2 & at
	if au == at {
		Y = l2
		goto W
	}
	V = b + 80 + l2<<2
	W = 0
X:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if bX == 0 {
		goto Q
	}
	X = W + 1
	if au^X != 3 {
		V = V + 4
		W = X
		goto X
	}
	Y = l2 + X
W:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + Y<<2
	l = Y
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if bY == 0 {
		y = l
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bZ != 0 {
		goto Z
	}
	y = l + 1
	goto b
L:
	bV = m.G1
	bW = Fn9212(m, l3, am, b+64, b+80, l2, A, bV+109833)
	a = m.M
	if bW < 0 {
		goto c
	}
	goto v
q:
	if l2 != 3 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	bQ = m.G1
	bR = Fn9212(m, l3, am, b+64, b+80, l2, A, bQ+109833)
	a = m.M
	if bR < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	goto r
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto s
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if b0 == 0 {
		goto O
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b1 == 0 {
		goto P
	}
	av = l + 4
	if av != 3 {
		k = k + 16
		l = av
		goto Y
	}
	goto f
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto w
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ay, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	i = 1080
	goto a
w:
	az = Fn9158(m, aa)
	a = m.M
	if az != 0 {
		e = az
		goto t
	}
	i = 1080
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	r = ab
	aE = b + 64
	n = ac
	aF = 1
	goto T
U:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	aN = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[231])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[233])))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ad, ca)
	a = m.M
	if s == 0 {
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		f = s
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	f = s
z:
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[234])))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aS == 0 {
		goto ak
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	c = cg
al:
	if c == 0 {
		D = f
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[235])))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aW == 0 {
		goto am
	}
	ck = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, Z, aV)
	a = m.M
	d = ck
an:
	if d != 0 {
		goto ao
	}
	F = 0
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		j = F
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		j = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = F
m:
	G = 1081
	if j == 0 {
		i = G
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		i = G
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = G
	goto a
B:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if c == 0 {
		j = aj
		goto m
	}
	F = aj
	goto ap
g:
	E = D
	aj = 0
	goto B
n:
	i = 1081
	goto a
aj:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aP, cc)
	a = m.M
	if cd == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn9158(m, ad)
	a = m.M
	if aQ == 0 {
		goto n
	}
	f = aQ
	goto z
ak:
	ch = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	c = ch
	goto al
am:
	cl = m.Env.PyObject_GetAttr(m, Z, aV)
	a = m.M
	d = cl
	goto an
ao:
	aX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[231])))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[233])))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ae, cn)
	a = m.M
	if t == 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		g = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aY + 1
	g = t
D:
	cr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[236])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a2 == 0 {
		goto as
	}
	ct = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	h = ct
at:
	if h == 0 {
		E = d
		aj = g
		goto B
	}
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
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = m.G12
	if cv == cw {
		goto au
	}
	u = h
	o = 0
	a9 = b + 68
	ba = -2147483648
av:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	v = Fn9148(m, u, a9, ba)
	a = m.M
	if o == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if v == 0 {
		D = d
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G12
	if cx == cy {
		goto aw
	}
	p = 0
	bk = b + 68
	w = c
	bl = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bm = Fn9148(m, w, bk, bl)
	a = m.M
	if p == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bm != 0 {
		x = bm
		goto V
	}
	goto n
ar:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ay
	}
	co = m.G22
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aZ, cp)
	a = m.M
	if cq == 0 {
		D = d
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a0 = Fn9158(m, ae)
	a = m.M
	if a0 == 0 {
		D = d
		goto g
	}
	g = a0
	goto D
as:
	cu = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	h = cu
	goto at
au:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	u = af
	o = ag
	a9 = b + 64
	ba = 1
	goto av
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	p = ai
	bk = b + 64
	w = ah
	bl = 3
	goto ax
}
func Fn9782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, br, c, bs, N, O, ad, bt, bu, s, C, bv, bw, bx, D, ae int32
	var b, af, by, P, bz, v, ag, E, bA, bB, bC, ah, ai, aj, bD, bE int32
	var bF, ak, t, al, am, an, bG, ao, bH, ap, bI, bJ, Q, r, aq, bK int32
	var bL, bM, ar, bN, bO, bP, bQ, as, bR, at, bS, bT, e, w, R, bU int32
	var au, av, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, F, aw, b6 int32
	var S, G, ax, g, b7, ay, b8, az, b9, ca, f, T, cb, aA, aB, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, H, cn, I, U, aC, o int32
	var co, cp, aD, cq, cr, aE, aF, aG, aH, aI, J, aJ, aK, aL, aM, aN int32
	var cs, ct, cu, cv, aO, cw, aP, cx, cy, h, aQ, cz, x, cA, cB, V int32
	var cC, cD, cE, p, cF, cG, cH, cI, cJ, W, aR, aS, aT, aU, cK, y int32
	var aV, aW, cL, X, aX, cM, cN, cO, aY, cP, aZ, cQ, cR, i, a0, cS int32
	var z, cT, cU, Y, cV, cW, cX, q, cY, cZ, c0, c1, c2, Z, a1, a2 int32
	var a3, a4, c3, A, a5, a6, c4, aa, a7, c5, c6, c7, a8, c8, a9, c9 int32
	var da, u, ba, bb, db, dc, bc, bd, be, dd, ab, bf, de, df, bg, K int32
	var bh, bi, bj, bk, bl, bm, j, k, l, n, bn, d, L, bo, bp, bq int32
	var B int32
	var dg int64
	_, _ = bx, bC
	ac = 0
	br = m.G0
	c = br - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	bs = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dg
	if l3 == ac {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 58266
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 125320
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+124861, c)
	a = m.M
c:
	bq = m.G1
	Fn9657(m, bq+58238, 1029, bq+2429)
	a = m.M
	B = 0
d:
	m.G0 = c + 80
	return B
a:
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if L == 0 {
		B = d
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		B = d
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		B = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = d
	goto d
b:
	Fn9629(m, k)
	a = m.M
	Fn9629(m, l)
	a = m.M
	Fn9629(m, j)
	a = m.M
	bn = m.G1
	Fn9657(m, bn+58238, n, bn+2429)
	a = m.M
	d = 0
	goto a
p:
	bm = 0
	j = bk
	k = bm
	l = bm
	n = bl
	goto b
q:
	bk = 0
	bl = 1031
	goto p
j:
	al = m.Env.PyObject_IsInstance(m, b, t)
	a = m.M
	if al != -1 {
		goto I
	}
	bh = 0
	bi = t
	bj = 1031
J:
	j = bh
	k = bi
	l = 0
	n = bj
	goto b
K:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto L
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aj, bE)
	a = m.M
	if bF == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ak = Fn9660(m, P)
	a = m.M
	if ak == 0 {
		goto q
	}
	t = ak
	goto j
M:
	if s == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
k:
	af = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[238])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[239])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if v == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		t = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	t = v
	goto j
n:
	if l2 != 1 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	b = D
	goto k
o:
	bt = m.G1
	bu = Fn9762(m, l3, l1+l2<<2, c+64, c+60, l2, N, bt+58266)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bu < 0 {
		goto M
	}
	if l2 != 0 {
		b = s
		goto k
	}
	if s != 0 {
		b = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 58266
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 125320
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, C+124861, c+32)
	a = m.M
	goto c
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	goto o
I:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if al == 0 {
		goto P
	}
	bG = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[241])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ap == 0 {
		goto Q
	}
	bI = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, b, ao)
	a = m.M
	Q = bI
R:
	if Q != 0 {
		d = Q
		goto a
	}
	bk = 0
	bl = 1032
	goto p
P:
	r = 0
	aq = 1033
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[240])))
	bM = m.Env.PyObject_HasAttrWithError(m, b, bL)
	a = m.M
	switch bM + 1 {
	case 0:
		j = r
		k = r
		l = r
		n = aq
		goto b
	case 1:
		goto s
	default:
	}
	ar = 0
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[241])))
	bP = m.Env.PyObject_HasAttrWithError(m, b, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		j = ar
		k = r
		l = ar
		n = aq
		goto b
	case 1:
		goto s
	default:
	}
	bQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[240])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if at == 0 {
		goto S
	}
	bS = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	e = bS
T:
	w = 1034
	if e == 0 {
		K = w
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = m.G27
	if R != bU {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au <= 1073741823 {
		goto V
	}
	g = e
l:
	b7 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[241])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if az == 0 {
		goto W
	}
	b9 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, b, ay)
	a = m.M
	f = b9
X:
	if f != 0 {
		goto Y
	}
	j = 0
	k = r
	l = g
	n = w
	goto b
Q:
	bJ = m.Env.PyObject_GetAttr(m, b, ao)
	a = m.M
	Q = bJ
	goto R
e:
	bh = 0
	bi = r
	bj = K
	goto J
s:
	aN = 0
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[242])))
	cu = m.Env.PyObject_HasAttrWithError(m, b, ct)
	a = m.M
	switch cu + 1 {
	case 0:
		j = aN
		k = r
		l = aN
		n = 1037
		goto b
	case 1:
		goto t
	default:
	}
	cv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[242])))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aP == 0 {
		goto Z
	}
	cx = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	h = cx
aa:
	aQ = 1038
	if h == 0 {
		K = aQ
		goto e
	}
	cz = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[243])))
	cA = m.G5
	if x != cA {
		goto ab
	}
	cB = m.G5
	if h != cB {
		goto f
	}
	y = 1
g:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if y == 0 {
		goto ac
	}
	cL = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[244])))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		d = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aX + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[244])))
	d = cN
	goto a
S:
	bT = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	e = bT
	goto T
v:
	if 1073741823 < S {
		g = G
		goto l
	}
	ax = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		g = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto l
U:
	bV = m.G26
	if R != bV {
		goto ad
	}
	bW = m.G26
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bY
w:
	if F != 0 {
		goto ae
	}
	aw = 0
	j = aw
	k = e
	l = aw
	n = w
	goto b
V:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	S = av
	G = e
	goto v
ad:
	bZ = m.G10
	if R == bZ {
		b0 = m.G10
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
		b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = b2
		goto w
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[245])))
	b5 = m.Env.PyObject_Format(m, e, b4)
	a = m.M
	F = b5
	goto w
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	S = b6
	G = F
	goto v
W:
	ca = m.Env.PyObject_GetAttr(m, b, ay)
	a = m.M
	f = ca
	goto X
Y:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = m.G27
	if T != cb {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA <= 1073741823 {
		goto ag
	}
	o = f
m:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aF = 25
	aG = 31
	aH = 2
	aI = 7
	J = Fn9783(m, c+64, 3, cq+cr+1, aE<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aE)>>(uint(aH)%32))&aI|(aD<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aD)>>(uint(aH)%32))&aI))
	a = m.M
	if J == 0 {
		j = o
		k = r
		l = g
		n = w
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		d = J
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		d = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = J
	goto a
y:
	if 1073741823 < U {
		o = I
		goto m
	}
	aC = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		o = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = I
	goto m
af:
	cc = m.G26
	if T != cc {
		goto ah
	}
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = cf
z:
	if H != 0 {
		goto ai
	}
	j = 0
	k = f
	l = g
	n = w
	goto b
ag:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	I = f
	U = aB
	goto y
ah:
	cg = m.G10
	if T == cg {
		ch = m.G10
		ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
		cj = m.T0[ci].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		H = cj
		goto z
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[245])))
	cm = m.Env.PyObject_Format(m, f, cl)
	a = m.M
	H = cm
	goto z
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H
	U = cn
	goto y
t:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 1
	d = b
	goto a
Z:
	cy = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	h = cy
	goto aa
aj:
	cK = m.Env.PyUnicode_Equal(m, h, x)
	a = m.M
	y = base.B2i32(cK != 0)
	goto g
f:
	p = m.Env.PyObject_RichCompare(m, h, x, int32(2))
	a = m.M
	if p != 0 {
		goto ak
	}
	aU = 0
al:
	j = aU
	k = h
	l = 0
	n = aQ
	goto b
ab:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = m.G10
	if V == cC {
		goto f
	}
	cD = m.G26
	if V != cD {
		goto am
	}
	if h != x {
		goto f
	}
	y = 1
	goto g
am:
	cE = m.G27
	if V != cE {
		goto f
	}
	if h != x {
		goto aj
	}
	y = 1
	goto g
ak:
	cF = m.G18
	if p == cF {
		goto A
	}
	cG = m.G17
	if p == cG {
		goto A
	}
	cH = m.G5
	if p != cH {
		goto an
	}
A:
	cI = m.G18
	W = base.B2i32(p == cI)
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	aT = 0
	if aT <= W {
		y = W
		goto g
	}
	aU = aT
	goto al
an:
	cJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	W = cJ
	goto ao
ac:
	cO = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[242])))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aZ == 0 {
		goto ap
	}
	cQ = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, b, aY)
	a = m.M
	i = cQ
aq:
	a0 = 1040
	if i == 0 {
		K = a0
		goto e
	}
	cS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[247])))
	cT = m.G5
	if z != cT {
		goto ar
	}
	cU = m.G5
	if i != cU {
		goto h
	}
	A = 1
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if A == 0 {
		goto as
	}
	c4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[248])))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		d = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[248])))
	d = c6
	goto a
ap:
	cR = m.Env.PyObject_GetAttr(m, b, aY)
	a = m.M
	i = cR
	goto aq
at:
	c3 = m.Env.PyUnicode_Equal(m, i, z)
	a = m.M
	A = base.B2i32(c3 != 0)
	goto i
h:
	q = m.Env.PyObject_RichCompare(m, i, z, int32(2))
	a = m.M
	if q != 0 {
		goto au
	}
	a4 = 0
av:
	j = a4
	k = i
	l = 0
	n = a0
	goto b
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G10
	if Y == cV {
		goto h
	}
	cW = m.G26
	if Y != cW {
		goto aw
	}
	if i != z {
		goto h
	}
	A = 1
	goto i
aw:
	cX = m.G27
	if Y != cX {
		goto h
	}
	if i != z {
		goto at
	}
	A = 1
	goto i
au:
	cY = m.G18
	if q == cY {
		goto D
	}
	cZ = m.G17
	if q == cZ {
		goto D
	}
	c0 = m.G5
	if q != c0 {
		goto ax
	}
D:
	c1 = m.G18
	Z = base.B2i32(q == c1)
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	a3 = 0
	if a3 <= Z {
		A = Z
		goto i
	}
	a4 = a3
	goto av
ax:
	c2 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	Z = c2
	goto ay
as:
	c7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[242])))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a9 == 0 {
		goto az
	}
	c9 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	u = c9
aA:
	ba = 1042
	if u == 0 {
		K = ba
		goto e
	}
	bb = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[249])))
	bc = Fn9784(m, u, dc)
	a = m.M
	if bb <= bc {
		goto aB
	}
	j = bb
	k = u
	l = 0
	n = ba
	goto b
az:
	da = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	u = da
	goto aA
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if bc == 0 {
		goto t
	}
	dd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[250])))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		d = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[250])))
	d = df
	goto a
}
func Fn9915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bL, b, ai, A, aj, O, ak, P, al, Q, am, bM, bN, R, an int32
	var S, ao, T, ap, B, bO, bP, bQ, bR, bS, aq, ar, U, V, bT, W int32
	var X, k, l, bU, bV, bW, bX, as, d, at, bY, bZ, b0, Y, Z, au int32
	var av, aw, ax, r, n, ay, az, s, aA, aB, aC, aD, aE, b1, aa, b2 int32
	var t, aF, aG, b3, b4, b5, aH, e, b6, aI, b7, aJ, b8, b9, c, aK int32
	var aL, aM, aN, ca, ab, cb, u, aO, aP, cc, cd, ce, aQ, f, cf, aR int32
	var cg, aS, ch, ci, g, aT, aU, cj, ck, ac, ad, aV, aW, aX, aY, aZ int32
	var v, o, a0, a1, p, a2, a3, a4, a5, cl, cm, ae, af, a6, a7, a8 int32
	var a9, ba, q, h, bb, cn, i, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, C, ag, w, bn, bo, bp, bq, D, x, E, br, bs, bt, bu int32
	var bv, F, bw, bx, j, G, by, bz, H, bA, bB, I, bC, bD, y, J int32
	var co, cp, cq, K, bE, bF, L, bG, bH, N, bI, bJ, bK, z int32
	var cr, cs int64
	_, _ = bQ, cq
	ah = 0
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ai = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ah {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+124861, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bK = m.G1
	Fn9657(m, bK+108643, 3234, bK+2429)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27635
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, J+124861, b+32)
	a = m.M
	goto c
L:
	y = l + 2
	goto b
M:
	y = l + 3
	goto b
N:
	y = l2 + V
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
O:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G12
	if bZ == b0 {
		goto P
	}
	r = d
	n = 0
	ay = b + 68
	az = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	s = Fn9643(m, r, ay, az)
	a = m.M
	if n == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if s == 0 {
		goto R
	}
	aE = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[238])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[253])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b1, aa, b2)
	a = m.M
	if t == 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		e = t
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
	e = t
u:
	b6 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[254])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aJ == 0 {
		goto T
	}
	b8 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	c = b8
U:
	if c != 0 {
		goto V
	}
	aK = 0
	C = e
	ag = aK
	w = aK
W:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if w == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if ag == 0 {
		goto a
	}
	D = ag
k:
	x = 0
	E = D
X:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if x == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a:
	bv = m.G1
	Fn9657(m, bv+108643, 3237, bv+2429)
	a = m.M
	F = 0
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		j = F
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		j = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = F
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		z = j
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		z = j
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = j
	goto e
x:
	aq = 3
	ar = l2 & aq
	if ar == aq {
		X = l2
		goto Z
	}
	U = b + 80 + l2<<2
	V = 0
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	if bT == 0 {
		goto N
	}
	W = V + 1
	if ar^W != 3 {
		U = U + 4
		V = W
		goto aa
	}
	X = l2 + W
Z:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + X<<2
	l = X
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU == 0 {
		y = l
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bV != 0 {
		goto ac
	}
	y = l + 1
	goto b
I:
	bR = m.G1
	bS = Fn9762(m, l3, aj, b+64, b+80, l2, A, bR+109833)
	a = m.M
	if bS < 0 {
		goto c
	}
	goto x
q:
	if l2 != 3 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	goto f
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bM = m.G1
	bN = Fn9762(m, l3, aj, b+64, b+80, l2, A, bM+109833)
	a = m.M
	if bN < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto r
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto s
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bW == 0 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bX == 0 {
		goto M
	}
	as = l + 4
	if as != 3 {
		k = k + 16
		l = as
		goto ab
	}
	goto f
P:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
aj:
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	r = Y
	n = Z
	ay = b + 64
	az = 2
	goto Q
R:
	bm = m.G1
	Fn9657(m, bm+108643, 3236, bm+2429)
	a = m.M
	j = 0
	goto l
S:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto al
	}
	b3 = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aG, b4)
	a = m.M
	if b5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aH = Fn9660(m, aa)
	a = m.M
	if aH == 0 {
		goto a
	}
	e = aH
	goto u
T:
	b9 = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	c = b9
	goto U
V:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[238])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[253])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ab, cb)
	a = m.M
	if u == 0 {
		goto am
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		f = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	f = u
A:
	cf = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[255])))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aS == 0 {
		goto an
	}
	ch = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	g = ch
ao:
	if g == 0 {
		x = f
		E = c
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G12
	if cj == ck {
		goto ap
	}
	aZ = b + 68
	v = g
	o = 0
	a0 = -2147483648
aq:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	p = Fn9643(m, v, aZ, a0)
	a = m.M
	if o == a1 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if p == 0 {
		D = c
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G12
	if cl == cm {
		goto ar
	}
	ba = b + 68
	q = c
	h = 0
	bb = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cn = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[256])))
	if i == 0 {
		C = p
		ag = q
		w = h
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
at:
	bd = m.Env.PyObject_Vectorcall(m, q, ba, bb, i)
	a = m.M
	if h == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if bd != 0 {
		F = bd
		goto Y
	}
	goto a
am:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aP, cd)
	a = m.M
	if ce == 0 {
		D = c
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn9660(m, ab)
	a = m.M
	if aQ == 0 {
		D = c
		goto k
	}
	f = aQ
	goto A
an:
	ci = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	g = ci
	goto ao
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
av:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	aZ = b + 64
	v = ac
	o = ad
	a0 = 1
	goto aq
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	ba = b + 64
	q = ae
	h = af
	bb = 1
	goto as
}
func Fn11345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bT, b, bU, V, W, ap, bV, bW, k, I, bX, bY, bZ, J, aq int32
	var c, X, b0, ar, b1, as, b2, K, b3, b4, b5, at, au, b6, l, Y int32
	var av, aw, ax, b7, A, b8, Z, n, b9, ay, aa, az, ab, aA, ca, o int32
	var p, q, cb, aB, cc, aC, cd, ce, f, cf, aD, cg, aE, ch, ci, v int32
	var aF, aG, ac, aH, aI, aJ, aK, aL, aM, ad, cj, ck, cl, ae, aN, cm int32
	var aO, cn, co, g, af, aP, cp, aQ, cq, aR, cr, cs, h, aS, aT, ct int32
	var aU, cu, aV, cv, cw, ag, aW, aX, cx, cy, cz, d, aY, aZ, cA, ah int32
	var cB, B, a0, a1, cC, cD, cE, a2, ai, i, cF, a3, cG, a4, cH, cI int32
	var w, L, cJ, cK, x, y, a5, a6, aj, ak, a7, a8, j, r, N, O int32
	var a9, e, ba, bb, bc, bd, be, bf, P, cL, cM, cN, al, bg, bh, am int32
	var cO, an, z, bi, bj, cP, bk, cQ, bl, cR, cS, bm, bn, bo, bp, C int32
	var cT, bq, cU, br, cV, cW, Q, s, t, u, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, R, bB, bC, D, bD, bE, E, S, bF, bG, T, bH, bI int32
	var bJ, bK, bL, bM, bN, F, G, bO, bP, U, bQ, bR, bS, H int32
	var cX int64
	_, _ = bZ, b5
	ao = 0
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	bU = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	if l3 == ao {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto a
	}
	if V == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 18024
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 125320
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, K+124861, b)
	a = m.M
a:
	bS = m.G1
	Fn11235(m, bS+17936, 58, bS+1772)
	a = m.M
	H = 0
c:
	m.G0 = b + 80
	return H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if l != 0 {
		goto H
	}
	Y = 0
	D = Y
	bD = Y
	bE = 59
	E = Y
I:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if E == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bN = m.G1
	Fn11235(m, bN+17936, bE, bN+1772)
	a = m.M
	F = 0
	G = bD
J:
	if G == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		H = F
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		H = F
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		H = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = F
	goto c
K:
	b6 = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	l = b6
	goto s
L:
	if k == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
k:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	b0 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[258])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if as == X {
		goto K
	}
	b2 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	l = b2
	goto s
q:
	if l2 != 1 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	c = J
	goto k
r:
	bV = m.G1
	bW = Fn11337(m, l3, l1+l2<<2, b+56, b+52, l2, V, bV+18024)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bW < 0 {
		goto L
	}
	if l2 != 0 {
		c = k
		goto k
	}
	if k != 0 {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 18024
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 125320
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, I+124861, b+32)
	a = m.M
	goto a
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto r
H:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	b7 = m.G5
	if l != b7 {
		C = ax
		goto d
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	Z = b8
O:
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	if n == 0 {
		goto P
	}
	b9 = m.G5
	if n != b9 {
		goto Q
	}
P:
	ay = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ay != 0 {
		Z = ay
		goto O
	}
	aa = 0
	o = aa
	p = aa
	q = aa
R:
	cb = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[259])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aC == 0 {
		goto S
	}
	cd = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	f = cd
T:
	if f == 0 {
		goto u
	}
	cf = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[260])))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aE == 0 {
		goto U
	}
	ch = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, f, aD)
	a = m.M
	v = ch
V:
	if v == 0 {
		goto u
	}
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
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	if p == ac {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if q == 0 {
		d = v
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		d = v
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = v
e:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	aZ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[261])))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[262])))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ah, cB)
	a = m.M
	if B == aY {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	i = B
Y:
	cF = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[263])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a4 == 0 {
		goto Z
	}
	cH = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	w = cH
aa:
	L = 64
	if w != 0 {
		goto ab
	}
	s = d
	t = L
	u = 0
b:
	bx = 0
	by = t
	bz = u
	bA = s
ac:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	D = bx
	bD = bA
	bE = by
	E = bz
	goto I
w:
	Fn11348(m, A, p, o, q)
	a = m.M
	bx = bu
	by = bv
	bz = bw
	bA = ad
	goto ac
x:
	bu = 0
	bv = bs
	bw = bt
	goto w
d:
	cT = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[258])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if br == 0 {
		goto ad
	}
	cV = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	Q = cV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if Q != 0 {
		goto af
	}
	s = C
	t = 65
	u = 0
	goto b
Q:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ah:
	ca = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	p = ab
	q = ca
	goto R
S:
	ce = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	f = ce
	goto T
u:
	Fn11215(m, f)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	cj = m.G4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = Fn11346(m, A, ck)
	a = m.M
	if cl != 0 {
		goto ai
	}
	aP = 61
aj:
	bs = aP
	bt = 0
	goto x
U:
	ci = m.Env.PyObject_GetAttr(m, f, aD)
	a = m.M
	v = ci
	goto V
ak:
	cp = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[264])))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aR == 0 {
		goto al
	}
	cr = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	h = cr
am:
	if h != 0 {
		goto an
	}
	bu = g
	bv = af
	bw = 0
	goto w
ai:
	ae = m.G1
	Fn11235(m, ae+17936, 61, ae+1772)
	a = m.M
	Fn11347(m, A, b+72, b+76, b+68)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[259])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aO == 0 {
		goto ao
	}
	cn = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	g = cn
ap:
	af = 63
	if g != 0 {
		goto ak
	}
	aP = af
	goto aj
ao:
	co = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	g = co
	goto ap
al:
	cs = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	h = cs
	goto am
an:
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
	ct = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[260])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aV == 0 {
		goto aq
	}
	cv = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	ag = cv
ar:
	if ag == 0 {
		bs = af
		bt = h
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11215(m, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11215(m, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn11215(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn11348(m, A, p, o, q)
	a = m.M
	d = ag
	goto e
aq:
	cw = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	ag = cw
	goto ar
W:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	cC = m.G22
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a1, cD)
	a = m.M
	if cE != 0 {
		goto as
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	s = d
	t = 64
	u = a2
	goto b
A:
	ai = Fn11238(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		i = ai
		goto Y
	}
	s = d
	t = 64
	u = 0
	goto b
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Z:
	cI = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	w = cI
	goto aa
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cK = m.G12
	if cJ == cK {
		goto at
	}
	j = 0
	r = i
	N = -2147483646
	O = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	a9 = 0
	e = Fn11241(m, r, O, N, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if j == a9 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if e == P {
		s = d
		t = L
		u = P
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G14
	if cL != cM {
		goto D
	}
	cN = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if cN == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		bh = al
		goto au
	}
	bg = al + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bg
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	an = bh
	z = e
av:
	if 1073741823 < an {
		goto E
	}
	bi = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	cP = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[258])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if bl == bj {
		goto aw
	}
	cR = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, z)
	a = m.M
	bm = cR
ax:
	bn = 0
	if bm < bn {
		s = d
		t = L
		u = bn
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		C = d
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		C = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	C = d
	goto d
at:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aj = 3
	ak = b + 56
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		j = x
		r = y
		N = aj
		O = ak
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		j = x
		r = y
		N = aj
		O = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = x
	r = y
	N = aj
	O = ak
	goto o
D:
	am = m.Env.PySequence_List(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if am == 0 {
		s = d
		t = L
		u = P
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	an = cO
	z = am
	goto av
aw:
	cS = m.Env.PyObject_SetAttr(m, c, bk, z)
	a = m.M
	bm = cS
	goto ax
ad:
	cW = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	Q = cW
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	F = Q
	G = C
	goto J
}
func Fn11726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bD, c, bE, I, J, S, K, bF, bG, i, C, bH, bI, bJ, D int32
	var T, b, U, V, bK, bL, E, W, X, F, bM, bN, bO, Y, Z, aa int32
	var ab, bP, ac, bQ, ad, bR, bS, e, bT, ae, bU, af, bV, bW, j, ag int32
	var ah, ai, bX, L, bY, v, aj, ak, bZ, b0, b1, al, l, am, an, ao int32
	var ap, b2, aq, b3, ar, b4, b5, f, b6, as, b7, at, b8, b9, k, au int32
	var av, aw, ca, N, cb, w, ax, ay, cc, cd, ce, az, n, aA, aB, aC int32
	var aD, aE, aF, aG, aH, cf, cg, G, aI, aJ, aK, aL, ch, aM, ci, aN int32
	var cj, ck, g, aO, cl, O, cm, x, aP, aQ, cn, co, cp, aR, o, aS int32
	var aT, aU, aV, cq, aW, cr, aX, cs, ct, cu, cv, aY, cw, aZ, cx, a0 int32
	var cy, cz, h, a1, a2, cA, P, cB, y, a3, a4, cC, cD, cE, a5, p int32
	var a6, a7, a8, a9, cF, ba, cG, bb, cH, cI, q, bc, bd, cJ, cK, be int32
	var cL, bf, cM, cN, cO, cP, bg, bh, bi, cQ, cR, H, bj, bk, bl, bm int32
	var bn, bo, bp, bq, r, s, br, bs, bt, z, A, bu, bv, bw, bx, d int32
	var by, Q, bz, t, u, bA, bB, bC, B int32
	var cS int64
	_, _ = bJ, bO
	R = 0
	bD = m.G0
	c = bD - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	bE = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cS
	if l3 == R {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 61485
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 125320
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, F+124861, c)
	a = m.M
b:
	bC = m.G1
	Fn11546(m, bC+61455, 537, bC+2541)
	a = m.M
	B = 0
c:
	m.G0 = c + 64
	return B
d:
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		B = t
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	B = t
	goto c
a:
	by = m.G1
	Fn11546(m, by+61455, d, by+2541)
	a = m.M
	Q = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bz == Q {
		B = Q
		goto c
	}
	t = Q
	u = bz
	goto d
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	bP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[267])))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ad == 0 {
		goto R
	}
	bR = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	e = bR
S:
	if e != 0 {
		goto T
	}
	d = 545
	goto a
U:
	if i == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
V:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	E = m.Env.PyObject_VectorcallMethod(m, bL, c+56, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if E != 0 {
		goto Q
	}
	d = 544
	goto a
i:
	if l2 != 1 {
		goto P
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	b = D
	goto f
j:
	K = 0
	bF = m.G1
	bG = Fn11665(m, l3, l1+l2<<2, c+56, K, c+52, l2, I, bF+61485, K)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bG < K {
		goto U
	}
	if l2 != 0 {
		b = i
		goto f
	}
	if i != 0 {
		b = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 61485
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 125320
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, C+124861, c+32)
	a = m.M
	goto b
O:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < S {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = S + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	goto j
R:
	bS = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	e = bS
	goto S
T:
	bT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[268])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if af == 0 {
		goto Y
	}
	bV = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	j = bV
Z:
	if j == 0 {
		bt = e
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ai = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[269])))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[270])))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bX, L, bY)
	a = m.M
	if v == 0 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		l = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	l = v
o:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if j == l {
		goto r
	}
	b2 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[267])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if ar == 0 {
		goto ab
	}
	b4 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	f = b4
ac:
	if f != 0 {
		goto ad
	}
	d = 545
	goto a
Y:
	bW = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	j = bW
	goto Z
s:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bx
	goto a
g:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		d = A
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		d = A
		goto a
	}
	bw = z
	bx = A
	goto s
m:
	z = bt
	A = 545
	goto g
e:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		d = s
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		d = s
		goto a
	}
	bw = r
	bx = s
	goto s
t:
	r = j
	s = 545
	goto e
aa:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ae
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, ak, b0)
	a = m.M
	if b1 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	al = Fn11549(m, L)
	a = m.M
	if al == 0 {
		goto t
	}
	l = al
	goto o
u:
	r = k
	s = 545
	goto e
v:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	t = bq
	u = b
	goto d
af:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 1
ag:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	G = m.Env.PyObject_VectorcallMethod(m, cg, c+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if G != 0 {
		goto ah
	}
	d = 550
	goto a
r:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF < 1073741824 {
		bp = aF
		goto v
	}
	t = aE
	u = b
	goto d
ab:
	b5 = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	f = b5
	goto ac
ad:
	b6 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[268])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if at == 0 {
		goto ai
	}
	b8 = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	k = b8
aj:
	if k == 0 {
		bt = f
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aw = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[269])))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[272])))
	cb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, N, cb)
	a = m.M
	if w == 0 {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		n = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	n = w
y:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if k != n {
		goto af
	}
	goto r
ai:
	b9 = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	k = b9
	goto aj
ak:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto al
	}
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, ay, cd)
	a = m.M
	if ce == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	az = Fn11549(m, N)
	a = m.M
	if az == 0 {
		goto u
	}
	n = az
	goto y
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	ch = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[273])))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aN == 0 {
		goto am
	}
	cj = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	g = cj
an:
	if g != 0 {
		goto ao
	}
	d = 551
	goto a
am:
	ck = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	g = ck
	goto an
ao:
	aO = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[269])))
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[274])))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, O, cm)
	a = m.M
	if x == 0 {
		goto ap
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		o = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	o = x
C:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if g != o {
		goto F
	}
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[273])))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aX == 0 {
		goto aq
	}
	cs = m.G18
	ct = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, b, aW, cs)
	a = m.M
	aY = ct
ar:
	if 0 <= aY {
		goto F
	}
	d = 552
	goto a
ap:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto G
	}
	cn = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aQ, co)
	a = m.M
	if cp != 0 {
		goto as
	}
	z = g
	A = 551
	goto g
G:
	aR = Fn11549(m, O)
	a = m.M
	if aR != 0 {
		o = aR
		goto C
	}
	z = g
	A = 551
	goto g
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
F:
	cw = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[275])))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a0 == 0 {
		goto at
	}
	cy = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	h = cy
au:
	a1 = 553
	if h == 0 {
		d = a1
		goto a
	}
	a2 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[269])))
	P = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[274])))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cA, P, cB)
	a = m.M
	if y == 0 {
		goto av
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		p = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
	p = y
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if h != p {
		goto h
	}
	cF = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[276])))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bb == 0 {
		goto aw
	}
	cH = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, b, ba)
	a = m.M
	q = cH
ax:
	if q == 0 {
		d = a1
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	cJ = m.G5
	if q != cJ {
		goto h
	}
	cK = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[275])))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cL)+76))
	if bf == 0 {
		goto ay
	}
	cM = m.G5
	cN = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, b, be, cM)
	a = m.M
	bg = cN
az:
	if 0 <= bg {
		goto h
	}
	d = 554
	goto a
aq:
	cu = m.G18
	cv = m.Env.PyObject_SetAttr(m, b, aW, cu)
	a = m.M
	aY = cv
	goto ar
at:
	cz = m.Env.PyObject_GetAttr(m, b, aZ)
	a = m.M
	h = cz
	goto au
av:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto L
	}
	cC = m.G22
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a4, cD)
	a = m.M
	if cE != 0 {
		goto aA
	}
	r = h
	s = 553
	goto e
L:
	a5 = Fn11549(m, P)
	a = m.M
	if a5 != 0 {
		p = a5
		goto H
	}
	r = h
	s = 553
	goto e
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
h:
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 1
aB:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bi
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	H = m.Env.PyObject_VectorcallMethod(m, cR, c+56, int32(-2147483647), bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if H != 0 {
		goto aC
	}
	d = 555
	goto a
aw:
	cI = m.Env.PyObject_GetAttr(m, b, ba)
	a = m.M
	q = cI
	goto ax
ay:
	cO = m.G5
	cP = m.Env.PyObject_SetAttr(m, b, be, cO)
	a = m.M
	bg = cP
	goto az
aC:
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= bo {
		t = bn
		u = b
		goto d
	}
	bp = bo
	goto v
}
