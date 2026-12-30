//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p89"
	"unsafe"
)

func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, W, bu, v, X, G, Y, H, Z, I, bv, bw, J, aa, K int32
	var ab, w, bx, by, bz, L, bA, bB, ac, N, O, ad, bC, ae, af, P int32
	var l, n, bD, bE, bF, bG, ag, ah, c, e, bH, Q, bI, q, ai, aj int32
	var bJ, bK, bL, ak, i, bM, al, bN, am, bO, bP, o, bQ, bR, R, S int32
	var an, ao, ap, aq, ar, r, p, as, j, at, au, av, aw, ax, ay, bS int32
	var bT, bU, bV, az, aA, aB, aC, aD, bW, aE, aF, bX, bY, bZ, b0, aG int32
	var T, b1, aH, b2, aI, b3, b4, g, aJ, b5, b6, aK, U, b7, aL, aM int32
	var b8, b9, ca, cb, cc, cd, ce, cf, aN, aO, cg, d, aP, aQ, aR, aS int32
	var aT, ch, ci, cj, ck, h, aU, aV, aW, aX, cl, aY, aZ, a0, a1, a2 int32
	var cm, V, a3, cn, co, a4, cp, cq, a5, a6, a7, a8, a9, ba, s, x int32
	var y, bb, bc, z, A, bd, be, bf, bg, f, bh, k, B, bi, bj, C int32
	var bk, bl, t, D, cr, cs, ct, E, bm, bn, F, bo, bp, bq, u int32
	var cu, cv, cw, br, bs int64
	var cx, cy float64
	_, _ = bz, ct
	bt = m.G0
	b = bt - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	cu = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto n
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 52324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30796
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, w+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	bq = m.G1
	Fn389(m, bq+52305, 1842, bq+2451)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 52324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, D+124823, b+32)
	a = m.M
	goto d
J:
	t = l + 2
	goto b
K:
	t = l + 3
	goto b
g:
	ah = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Q, bI)
	a = m.M
	if q == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		i = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
	i = q
p:
	bM = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if am == 0 {
		goto M
	}
	bO = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	o = bO
N:
	if o != 0 {
		goto O
	}
	z = i
	A = 1844
P:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		f = A
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		f = A
		goto a
	}
	bf = z
	bg = A
Q:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	f = bg
a:
	bh = m.G1
	Fn389(m, bh+52305, f, bh+2451)
	a = m.M
	k = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		u = k
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		u = k
		goto f
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		u = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = k
	goto f
q:
	ac = (2 - l2) & 3
	if ac == 0 {
		P = l2
		goto R
	}
	N = l2
	O = b + 56 + l2<<2
	ad = ac
S:
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if bC == 0 {
		t = N
		goto b
	}
	ae = N + 1
	af = ad + -1
	if af != 0 {
		N = ae
		O = O + 4
		ad = af
		goto S
	}
	P = ae
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = P
	n = b + 56 + P<<2
T:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if bD == 0 {
		t = l
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bE != 0 {
		goto U
	}
	t = l + 1
	goto b
G:
	L = 0
	bA = m.G1
	bB = Fn526(m, l3, X, b+64, L, b+56, l2, v, bA+52324, L)
	a = m.M
	if bB < L {
		goto d
	}
	goto q
n:
	if l2 != 2 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto g
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = 0
	bv = m.G1
	bw = Fn526(m, l3, X, b+64, I, b+56, l2, v, bv+52324, I)
	a = m.M
	if bw < I {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
H:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto o
U:
	bF = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bF == 0 {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bG == 0 {
		goto K
	}
	ag = l + 4
	if ag != 2 {
		l = ag
		n = n + 16
		goto T
	}
	goto g
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto r
	}
	bJ = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aj, bK)
	a = m.M
	if bL != 0 {
		goto Z
	}
	f = 1844
	goto a
r:
	ak = Fn411(m, Q)
	a = m.M
	if ak != 0 {
		i = ak
		goto p
	}
	f = 1844
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bP = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	o = bP
	goto N
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = m.G43
	if bQ == bR {
		goto aa
	}
	ar = b + 68
	r = i
	p = 0
	as = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	j = Fn400(m, r, ar, as)
	a = m.M
	if p == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if j != 0 {
		goto ac
	}
	f = 1844
	goto a
aa:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ae:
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
	ar = b + 64
	r = R
	p = S
	as = 3
	goto ab
ac:
	bS = m.G31
	if j == bS {
		goto v
	}
	bT = m.G30
	if j == bT {
		goto v
	}
	bU = m.G5
	if j != bU {
		goto af
	}
v:
	bV = m.G31
	aB = base.B2i32(j == bV)
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if aB == 0 {
		goto x
	}
	bW = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[5])))
	if c == aE {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G36
	if aF != bX {
		goto ah
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = bY & 1
y:
	if T != 0 {
		goto l
	}
	b1 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aI == 0 {
		goto ai
	}
	b3 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = b3
aj:
	if g != 0 {
		goto ak
	}
	f = 1845
	goto a
m:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if x == 0 {
		f = y
		goto a
	}
	z = x
	A = y
	goto P
af:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if az <= aA {
		aB = aA
		goto ag
	}
	s = j
	x = az
	y = 1844
	goto m
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 <= 1073741823 {
		goto am
	}
	f = 1845
	goto a
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a5 = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if a5 != 0 {
		k = a5
		goto i
	}
	f = 1848
	goto a
l:
	cm = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[7])))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a3 {
		k = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a3 + 1
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[7])))
	k = co
	goto i
ah:
	bZ = m.G35
	if aF == bZ {
		cx = *(*float64)(unsafe.Add(a, uint32(c)+8))
		T = base.F64_eq(cx, float64(0))
		goto y
	}
	b0 = m.Env.PyObject_RichCompare(m, c, aE, int32(2))
	a = m.M
	aG = Fn424(m, b0)
	a = m.M
	if 0 <= aG {
		T = aG
		goto y
	}
	f = 1845
	goto a
ai:
	b4 = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = b4
	goto aj
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G36
	b6 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[8])))
	if aJ != b5 {
		goto ao
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U&1 == 0 {
		goto ap
	}
	b7 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	d = b7
c:
	aP = 1845
	if d != 0 {
		goto aq
	}
	s = g
	x = 0
	y = aP
	goto m
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL != 0 {
		goto as
	}
	aO = aN
at:
	cg = m.Env.PyLong_FromLong(m, aO+-1)
	a = m.M
	d = cg
	goto c
ao:
	cd = m.G35
	if aJ != cd {
		goto au
	}
	cy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ce = m.Env.PyFloat_FromDouble(m, base.F64_add(cy, float64(-1)))
	a = m.M
	d = ce
	goto c
ap:
	aL = U & 2
	aM = int32(uint32(U) >> 3)
	if aM == 1 {
		goto ar
	}
	if aM != 2 {
		goto av
	}
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	br = cv<<30 | cw
	if aL != 0 {
		goto aw
	}
	bs = br
ax:
	b8 = m.Env.PyLong_FromLongLong(m, bs+-1)
	a = m.M
	d = b8
	goto c
av:
	b9 = m.G36
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cc = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	d = cc
	goto c
aw:
	bs = 0 - br
	goto ax
au:
	cf = m.Env.PyNumber_Subtract(m, c, aK)
	a = m.M
	d = cf
	goto c
as:
	aO = 0 - aN
	goto at
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	if aS == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto B
	}
	ch = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	h = ch
C:
	if h != 0 {
		goto ay
	}
	s = g
	x = d
	y = aP
	goto m
B:
	if aR == 0 {
		goto az
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if ci != 0 {
		cj = Fn536(m, g, d)
		a = m.M
		h = cj
		goto C
	}
az:
	ck = Fn537(m, g, d)
	a = m.M
	h = ck
	goto C
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[9])))
	if h != aY {
		goto aA
	}
	a0 = 0
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if a0 != 0 {
		goto x
	}
	goto l
aA:
	aZ = m.Env.PyUnicode_Contains(m, aY, h)
	a = m.M
	if aZ < 0 {
		goto al
	}
	a0 = base.B2i32(aZ != 1)
	goto aB
am:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ba = 1845
	if a9 != 0 {
		f = ba
		goto a
	}
	bf = h
	bg = ba
	goto Q
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, O, bs, E, F, P, G, Q, H, bt, bu, R, bv, S, bw int32
	var T, I, bx, x, by, bz, bA, y, U, V, z, W, J, K, X, bB int32
	var Y, bC, bD, bE, r, bF, Z, aa, ab, bG, bH, bI, A, ac, ad, ae int32
	var d, bJ, c, g, bK, af, bL, ag, bM, bN, bO, bP, ah, ai, aj, ak int32
	var bQ, al, bR, bS, am, bT, an, bU, ao, bV, bW, bX, bY, ap, aq, bZ int32
	var L, b0, t, ar, as, b1, b2, b3, at, k, au, av, aw, b4, ax, b5 int32
	var ay, b6, b7, i, b8, az, b9, aA, ca, cb, aB, aC, aD, cc, aE, cd int32
	var aF, ce, cf, f, cg, ch, aG, aH, aI, ci, B, N, aJ, h, cj, aK int32
	var ck, aL, cl, cm, aM, aN, aO, cn, aP, co, aQ, cp, cq, j, cr, aR int32
	var cs, aS, ct, cu, aT, aU, aV, aW, l, cv, aX, cw, aY, cx, cy, aZ int32
	var a0, a1, n, cz, a2, cA, a3, cB, cC, a4, a5, a6, o, cD, a7, cE int32
	var a8, cF, cG, a9, ba, bb, bc, bd, be, bf, p, q, bg, bh, u, v int32
	var bi, bj, bk, bl, e, bm, s, C, bn, bo, D, bp, bq, w int32
	var cH int64
	_, _, _ = bA, bF, bI
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	cH = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 104311
	bF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto D
	}
	Z = r + 6360
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 1 {
		goto F
	}
	aa = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	if l2 < 1 {
		goto H
	}
	ab = r + 30796
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, r+124823, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	ae = m.G1
	Fn389(m, ae+102584, 5703, ae+2451)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		w = s
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		w = s
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		w = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = s
	goto e
a:
	bm = m.G1
	Fn389(m, bm+102584, e, bm+2451)
	a = m.M
	s = 0
	goto h
p:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	e = bl
	goto a
j:
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		e = v
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		e = v
		goto a
	}
	bk = u
	bl = v
	goto p
c:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		e = q
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		e = q
		goto a
	}
	bk = p
	bl = q
	goto p
b:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		s = bd
		goto h
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	s = bf
	goto h
J:
	aq = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[12])))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, L, b0)
	a = m.M
	if t == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		k = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	k = t
q:
	au = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	if au != -1 {
		goto L
	}
	u = k
	v = 5708
	goto j
r:
	bK = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[13])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if ag == 0 {
		goto M
	}
	bM = m.G5
	bN = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, g, af, bM)
	a = m.M
	ah = bN
N:
	if 0 <= ah {
		goto O
	}
	e = 5705
	goto a
k:
	bJ = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d != bJ {
		goto J
	}
	g = c
	goto r
m:
	switch l2 + -1 {
	case 0:
		J = 0
		goto s
	case 1:
		goto P
	default:
		goto C
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
n:
	H = 0
	bt = m.G1
	bu = Fn526(m, l3, l1+l2<<2, b+56, H, b+72, l2, E, bt+104311, H)
	a = m.M
	if bu < H {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		I = R
		goto Q
	}
	bv = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < S {
		goto R
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = S + 1
R:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	I = T
Q:
	if l2 != 0 {
		d = I
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bx != 0 {
		d = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 125401
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, x+124823, b+32)
	a = m.M
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto n
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto o
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if J != 0 {
		d = J
		goto k
	}
	bB = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Y {
		goto V
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = Y + 1
V:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = bE
	goto r
P:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	J = z
	goto s
D:
	Z = r + 7330
	goto E
F:
	aa = 1
	goto G
H:
	ab = r + 125401
	goto I
M:
	bO = m.G5
	bP = m.Env.PyObject_SetAttr(m, g, af, bO)
	a = m.M
	ah = bP
	goto N
O:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bQ)+76))
	if al == 0 {
		goto X
	}
	bR = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, g, ak, aj)
	a = m.M
	am = bR
Y:
	if 0 <= am {
		goto Z
	}
	e = 5706
	goto a
X:
	bS = m.Env.PyObject_SetAttr(m, g, ak, aj)
	a = m.M
	am = bS
	goto Y
Z:
	bT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[15])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if ao == 0 {
		goto aa
	}
	bV = m.G5
	bW = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, g, an, bV)
	a = m.M
	ap = bW
ab:
	if 0 <= ap {
		goto b
	}
	e = 5707
	goto a
aa:
	bX = m.G5
	bY = m.Env.PyObject_SetAttr(m, g, an, bX)
	a = m.M
	ap = bY
	goto ab
K:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto t
	}
	b1 = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, as, b2)
	a = m.M
	if b3 != 0 {
		goto ac
	}
	e = 5708
	goto a
t:
	at = Fn411(m, L)
	a = m.M
	if at != 0 {
		k = at
		goto q
	}
	e = 5708
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
L:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if au == 0 {
		goto ad
	}
	b4 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[16])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ay == 0 {
		goto ae
	}
	b6 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	i = b6
af:
	if i != 0 {
		goto ag
	}
	e = 5709
	goto a
v:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto b
ad:
	aW = 0
	l = Fn540(m, d, aW, aW)
	a = m.M
	if l != 0 {
		goto ah
	}
	e = 5714
	goto a
ae:
	b7 = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	i = b7
	goto af
ag:
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[13])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aA == 0 {
		goto ai
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, i)
	a = m.M
	aB = ca
aj:
	if 0 <= aB {
		goto ak
	}
	u = i
	v = 5709
	goto j
ai:
	cb = m.Env.PyObject_SetAttr(m, c, az, i)
	a = m.M
	aB = cb
	goto aj
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[4])))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto al
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	f = ce
am:
	if f != 0 {
		goto an
	}
	e = 5710
	goto a
al:
	cf = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	f = cf
	goto am
an:
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ch = m.G36
	if cg != ch {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto ap
	}
	h = f
l:
	cj = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[14])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ck)+76))
	if aL == 0 {
		goto aq
	}
	cl = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, h)
	a = m.M
	aM = cl
ar:
	if 0 <= aM {
		goto as
	}
	p = h
	q = 5710
	goto c
x:
	if 1073741823 < N {
		h = B
		goto l
	}
	aJ = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		h = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = B
	goto l
ao:
	aI = m.Env.PyNumber_Long(m, f)
	a = m.M
	if aI != 0 {
		goto at
	}
	u = f
	v = 5710
	goto j
ap:
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	B = f
	N = aH
	goto x
at:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	B = aI
	N = ci
	goto x
aq:
	cm = m.Env.PyObject_SetAttr(m, c, aK, h)
	a = m.M
	aM = cm
	goto ar
as:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cn = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[17])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aQ == 0 {
		goto au
	}
	cp = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	j = cp
av:
	if j != 0 {
		goto aw
	}
	e = 5711
	goto a
au:
	cq = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	j = cq
	goto av
aw:
	cr = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[15])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aS == 0 {
		goto ax
	}
	ct = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, j)
	a = m.M
	aT = ct
ay:
	if 0 <= aT {
		goto az
	}
	p = j
	q = 5711
	goto c
ax:
	cu = m.Env.PyObject_SetAttr(m, c, aR, j)
	a = m.M
	aT = cu
	goto ay
az:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV == 0 {
		bc = j
		goto v
	}
	goto b
ah:
	cv = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[13])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aY == 0 {
		goto aA
	}
	cx = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, l)
	a = m.M
	aZ = cx
aB:
	if 0 <= aZ {
		goto aC
	}
	p = l
	q = 5714
	goto c
aA:
	cy = m.Env.PyObject_SetAttr(m, c, aX, l)
	a = m.M
	aZ = cy
	goto aB
aC:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	n = Fn540(m, d, 1, 0)
	a = m.M
	if n == 0 {
		e = 5715
		goto a
	}
	cz = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[14])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if a3 == 0 {
		goto aD
	}
	cB = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, n)
	a = m.M
	a4 = cB
aE:
	if 0 <= a4 {
		goto aF
	}
	p = n
	q = 5715
	goto c
aD:
	cC = m.Env.PyObject_SetAttr(m, c, a2, n)
	a = m.M
	a4 = cC
	goto aE
aF:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	o = Fn540(m, d, 2, 0)
	a = m.M
	if o == 0 {
		e = 5716
		goto a
	}
	cD = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[15])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if a8 == 0 {
		goto aG
	}
	cF = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, o)
	a = m.M
	a9 = cF
aH:
	if 0 <= a9 {
		goto aI
	}
	p = o
	q = 5716
	goto c
aG:
	cG = m.Env.PyObject_SetAttr(m, c, a7, o)
	a = m.M
	a9 = cG
	goto aH
aI:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto b
	}
	bc = o
	goto v
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, aG, cj, G, aH, am, aI, an, aJ, ao, ck, cl, ap, aK, aq int32
	var aL, H, cm, cn, co, ar, cp, cq, aM, as, at, aN, cr, aO, aP, au int32
	var o, p, cs, ct, cu, cv, aQ, cw, aR, e, aS, aT, cx, cy, aU, aV int32
	var I, aW, cz, aX, av, aY, aZ, x, cA, cB, cC, cD, aw, a0, a1, a2 int32
	var cE, cF, cG, J, a3, ax, a4, a5, ay, a6, y, z, a7, a8, f, a9 int32
	var ba, cH, az, h, A, bb, cI, cJ, bc, bd, be, bf, bg, c, d, bh int32
	var cK, cL, bi, aA, bj, bk, bl, cM, cN, cO, cP, cQ, cR, cS, cT, B int32
	var bm, i, cU, cV, bn, bo, bp, bq, cW, cX, cY, cZ, aB, j, br, q int32
	var bs, bt, bu, bv, r, bw, bx, by, bz, bA, K, bB, bC, L, bD, bE int32
	var bF, c0, bG, bH, c1, c2, c3, aC, bI, bJ, bK, bL, N, O, P, Q int32
	var R, S, bM, bN, bO, aD, aE, bP, T, U, V, W, X, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, s, t, u, v, w, Y, Z, aa, ab, ac int32
	var bZ, b0, C, D, ad, k, b1, b2, b3, aF, ae, af, ag, b4, b5, l int32
	var n, b6, b7, g, ah, b8, b9, ai, ca, cb, E, aj, c4, c5, c6, ak int32
	var cc, cd, al, ce, cf, cg, F int32
	var c7 int64
	var ch float64
	_, _, _, _, _ = co, cD, cG, c3, c6
	ci = m.G0
	b = ci - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aG = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	c7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	if l3 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto q
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto r
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 7187
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 30796
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, H+124823, b+48)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if al == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	cg = m.G1
	Fn389(m, cg+7176, 5799, cg+2451)
	a = m.M
	F = 0
e:
	m.G0 = b + 128
	return F
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ak == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 7187
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 30796
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, aj+124823, b+80)
	a = m.M
	goto c
Q:
	E = o + 2
	goto a
R:
	E = o + 3
	goto a
f:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = m.Env.PyNumber_Divmod(m, cw, aR)
	a = m.M
	if e != 0 {
		goto S
	}
	aS = m.G1
	Fn389(m, aS+7176, 5804, aS+2451)
	a = m.M
T:
	g = 0
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == 0 {
		F = g
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ca {
		F = g
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb
	if cb != 0 {
		F = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	F = g
	goto e
s:
	aM = (2 - l2) & 3
	if aM == 0 {
		au = l2
		goto U
	}
	as = l2
	at = b + 120 + l2<<2
	aN = aM
V:
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	if cr == 0 {
		E = as
		goto a
	}
	aO = as + 1
	aP = aN + -1
	if aP != 0 {
		as = aO
		at = at + 4
		aN = aP
		goto V
	}
	au = aO
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = au
	p = b + 120 + au<<2
W:
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	if cs == 0 {
		E = o
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ct != 0 {
		goto X
	}
	E = o + 1
	goto a
N:
	ar = 0
	cp = m.G1
	cq = Fn526(m, l3, aH, b+104, ar, b+120, l2, G, cp+7187, ar)
	a = m.M
	if cq < ar {
		goto c
	}
	goto s
q:
	if l2 != 2 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto f
r:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = 0
	ck = m.G1
	cl = Fn526(m, l3, aH, b+104, ao, b+120, l2, G, ck+7187, ao)
	a = m.M
	if cl < ao {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
O:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	goto r
X:
	cu = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cu == 0 {
		goto Q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cv == 0 {
		goto R
	}
	aQ = o + 4
	if aQ != 2 {
		o = aQ
		p = p + 16
		goto W
	}
	goto f
h:
	if n == 0 {
		g = l
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		g = l
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		g = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
	goto g
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b4 {
		l = ae
		n = ag
		goto h
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b5
	if b5 != 0 {
		l = ae
		n = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	l = ae
	n = ag
	goto h
i:
	if k == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	b3 = m.G1
	Fn389(m, b3+7176, ad, b3+2451)
	a = m.M
	aF = 0
	if C == aF {
		l = aF
		n = D
		goto h
	}
	ae = aF
	af = C
	ag = D
	goto t
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bZ {
		C = Z
		D = aa
		ad = ab
		k = ac
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b0
	if b0 != 0 {
		C = Z
		D = aa
		ad = ab
		k = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = Z
	D = aa
	ad = ab
	k = ac
	goto i
b:
	if s == 0 {
		C = t
		D = u
		ad = v
		k = w
		goto i
	}
	Y = s
	Z = t
	aa = u
	ab = v
	ac = w
	goto u
v:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	s = bT
	t = bV
	u = bW
	v = bX
	w = bY
	goto b
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		s = T
		t = V
		u = W
		v = X
		w = 0
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	bS = 0
	if bR != 0 {
		s = T
		t = V
		u = W
		v = X
		w = bS
		goto b
	}
	bT = T
	bU = U
	bV = V
	bW = W
	bX = X
	bY = bS
	goto v
p:
	bP = 0
	T = bP
	U = e
	V = aD
	W = bP
	X = aE
	goto w
S:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G21
	if aT == cx {
		goto ac
	}
	cy = m.G20
	if aT != cy {
		goto ad
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aU != 2 {
		x = aU
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		aX = aV
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
	cz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = cz
ae:
	av = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if aY <= 1073741823 {
		a5 = aY
		ay = av
		a6 = I
		goto y
	}
	y = av
	z = I
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		c = y
		d = z
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 == 0 {
		be = y
		bf = e
		bg = z
		goto A
	}
	c = y
	d = z
j:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = m.G36
	cL = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[20])))
	if bh != cK {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA&1 == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		i = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
	i = c
B:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = m.G36
	if cU != cV {
		goto ah
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn&1 == 0 {
		goto ai
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		j = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
	j = d
C:
	br = 0
	q = Fn592(m, i, j, br)
	a = m.M
	if q == br {
		bx = j
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = Fn887(m, q, aR)
	a = m.M
	if r != 0 {
		goto aj
	}
	bw = 0
	N = bw
	O = q
	P = d
	Q = c
	R = 5805
	S = bw
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		s = N
		t = P
		u = Q
		v = R
		w = S
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		s = N
		t = P
		u = Q
		v = R
		w = S
		goto b
	}
	bT = N
	bU = O
	bV = P
	bW = Q
	bX = R
	bY = S
	goto v
al:
	bO = m.G1
	Fn389(m, bO+7176, 5804, bO+2451)
	a = m.M
	goto T
G:
	N = bI
	O = h
	P = 0
	Q = bJ
	R = bK
	S = bL
	goto ak
H:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	c0 = Fn555(m)
	a = m.M
	if c0 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bG = m.G1
	if h != 0 {
		goto an
	}
	bH = 30796
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG + bH
	c1 = m.G25
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, bG+60307, b+32)
	a = m.M
am:
	if h == 0 {
		goto al
	}
	aC = 0
	bI = aC
	bJ = aC
	bK = 5804
	bL = aC
	goto G
A:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	c = be
	d = bg
	goto j
ap:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cH)+112))
	h = m.T0[az].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if h != 0 {
		goto aq
	}
	bD = 0
	goto H
K:
	aD = 0
	aE = 5804
	goto p
ad:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto ap
	}
	goto K
y:
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
	y = ay
	z = a6
	goto z
ar:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a3 + 1
as:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741824 <= a4 {
		y = ax
		z = J
		goto z
	}
	a5 = a4
	ay = ax
	a6 = J
	goto y
x:
	if x < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cA = m.G1
	cB = m.G25
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+124907, b)
	a = m.M
	goto K
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aZ == 2 {
		goto ar
	}
	x = aZ
	goto x
at:
	aw = 0
	a0 = 5804
	if x < aw {
		aD = aw
		aE = a0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	a1 = m.G1
	if x == 1 {
		goto au
	}
	a2 = 30796
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1 + a2
	cE = m.G25
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, a1+60307, b+16)
	a = m.M
	aD = aw
	aE = a0
	goto p
au:
	a2 = 125401
	goto av
aq:
	A = m.T0[az].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if A == 0 {
		bD = 1
		goto H
	}
	bb = 0
	cI = m.T0[az].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cJ = Fn558(m, cI)
	a = m.M
	if !(bb <= cJ) {
		bI = A
		bJ = bb
		bK = 5804
		bL = f
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		c = A
		d = h
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		c = A
		d = h
		goto j
	}
	be = A
	bf = f
	bg = h
	goto A
k:
	ae = L
	af = d
	ag = c
	goto t
l:
	if B != 0 {
		i = B
		goto B
	}
	bm = m.G1
	Fn389(m, bm+7176, 5805, bm+2451)
	a = m.M
	L = 0
	goto k
af:
	cR = m.G35
	if bh != cR {
		goto aw
	}
	ch = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cS = m.Env.PyFloat_FromDouble(m, base.F64_add(ch, ch))
	a = m.M
	B = cS
	goto l
ag:
	if aA&-8 != 8 {
		goto ax
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aA&2 != 0 {
		goto ay
	}
	bl = bk
az:
	cM = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bl)<<1)
	a = m.M
	B = cM
	goto l
ax:
	cN = m.G36
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	cQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, bi, c)
	a = m.M
	B = cQ
	goto l
ay:
	bl = 0 - bk
	goto az
aw:
	cT = m.Env.PyNumber_Multiply(m, bi, c)
	a = m.M
	B = cT
	goto l
aj:
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bA = 0
	K = Fn592(m, d, r, bA)
	a = m.M
	if K != 0 {
		goto aA
	}
	Y = r
	Z = d
	aa = c
	ab = 5805
	ac = bA
	goto u
D:
	T = bx
	U = i
	V = d
	W = c
	X = 5805
	goto w
M:
	if aB != 0 {
		j = aB
		goto C
	}
	bx = 0
	goto D
ah:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[8])))
	cZ = m.Env.PyNumber_And(m, d, cY)
	a = m.M
	aB = cZ
	goto M
ai:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bn&2 == 0 {
		bq = bp
		goto aB
	}
	bq = 1073741824 - bp
aB:
	cW = m.Env.PyLong_FromLong(m, bq&1)
	a = m.M
	aB = cW
	goto M
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		L = K
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		L = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	L = K
	goto k
an:
	bH = 125401
	goto ao
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, p, bl, D, E, O, F, P, G, bm, bn, Q, bo, R, bp int32
	var S, i, T, bq, U, br, V, j, W, bs, X, bt, Y, k, bu, H int32
	var bv, I, bw, bx, by, bz, q, bA, bB, bC, Z, r, bD, bE, bF, l int32
	var aa, bG, bH, bI, bJ, bK, s, ab, ac, t, ad, ae, u, af, ag, v int32
	var ah, ai, w, aj, ak, x, al, am, an, g, c, h, bL, bM, bN, ao int32
	var ap, aq, y, J, bO, bP, bQ, ar, as, bR, bS, d, at, au, av, bT int32
	var bU, z, aw, K, ax, ay, az, aA, aB, bV, aC, bW, aD, bX, bY, aE int32
	var aF, bZ, aG, b0, aH, b1, b2, aI, b3, aJ, b4, aK, b5, b6, aL, b7 int32
	var aM, b8, aN, b9, ca, aO, A, aP, f, cb, aQ, cc, aR, cd, ce, aS int32
	var B, aT, aU, aV, aW, cf, aX, cg, ch, aY, ci, aZ, cj, a0, ck, cl int32
	var a1, a2, a3, a4, a5, e, a6, a7, L, n, a8, a9, o, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, C int32
	var N, cm, cn, co int64
	_, _, _, _ = bz, bC, bF, bK
	bk = m.G0
	b = bk - 160
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	p = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	cm = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = co
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 30796
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, q+124823, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if v == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if x == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	an = m.G1
	Fn1374(m, an+100853, 688, an+2848)
	a = m.M
	C = 0
i:
	m.G0 = b + 160
	return C
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto D
	}
	bL = m.G1
	bM = m.G6
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+55529)
	a = m.M
r:
	a7 = m.G1
	Fn1374(m, a7+100853, 689, a7+2848)
	a = m.M
	L = 0
	if c == L {
		o = L
		goto j
	}
	n = L
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		o = n
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		o = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = n
j:
	if g == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		C = o
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		C = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	C = o
	goto i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l != 0 {
		goto C
	}
	aa = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aa+115467, b+48)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 30796
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, r+124823, b+64)
	a = m.M
	goto b
o:
	if l2 != 2 {
		goto B
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 104311
	bw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, I+115467, b)
	a = m.M
	goto b
p:
	G = 0
	bm = m.G1
	bn = Fn1500(m, l3, l1+l2<<2, b+96, G, b+128, l2, D, bm+104311, G)
	a = m.M
	if bn < G {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q != 0 {
		i = Q
		goto E
	}
	bo = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < R {
		goto F
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = R + 1
F:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	i = S
E:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if T != 0 {
		j = T
		goto G
	}
	bq = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < U {
		goto H
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = U + 1
H:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	j = V
G:
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if W != 0 {
		k = W
		goto I
	}
	bs = m.G30
	X = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < X {
		goto J
	}
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(bt))) = X + 1
J:
	Y = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	k = Y
I:
	if 2 <= uint32(l2) {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bu == 0 {
		Z = l2
		goto v
	}
	H = l2 + 1
	if H == 2 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+128+H<<2)))
	if bv != 0 {
		goto m
	}
	Z = H
	goto v
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	goto p
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	goto q
D:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ao + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ap = b + 100
	aq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[26])))
	J = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	if J != bO {
		goto N
	}
	ar = 24
O:
	as = *(*int32)(unsafe.Add(a, uint32(y+ar)))
	if as == 0 {
		goto w
	}
	bR = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, ap, -2147483646, 0)
	a = m.M
	d = bR
P:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if d == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	z = m.Env.PyObject_VectorcallMethod(m, bU, b+96, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto n
	}
	K = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		ay = K
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax
R:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if z == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[29])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aD == 0 {
		goto S
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, g)
	a = m.M
	aE = bX
T:
	aF = 0
	if aF <= aE {
		goto U
	}
	e = 690
a:
	a6 = m.G1
	Fn1374(m, a6+100853, e, a6+2848)
	a = m.M
	n = aF
	goto k
w:
	bS = m.Env.PyObject_VectorcallDict(m, y, ap, int32(-2147483646), int32(0))
	a = m.M
	d = bS
	goto P
N:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bP&8 == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bQ
	goto O
S:
	bY = m.Env.PyObject_SetAttr(m, c, aC, g)
	a = m.M
	aE = bY
	goto T
U:
	bZ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[30])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aH == 0 {
		goto V
	}
	b1 = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, i)
	a = m.M
	aI = b1
W:
	if 0 <= aI {
		goto X
	}
	e = 691
	goto a
V:
	b2 = m.Env.PyObject_SetAttr(m, c, aG, i)
	a = m.M
	aI = b2
	goto W
X:
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[31])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aK == 0 {
		goto Y
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, j)
	a = m.M
	aL = b5
Z:
	if 0 <= aL {
		goto aa
	}
	e = 692
	goto a
Y:
	b6 = m.Env.PyObject_SetAttr(m, c, aJ, j)
	a = m.M
	aL = b6
	goto Z
aa:
	b7 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[32])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if aN == 0 {
		goto ab
	}
	b9 = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, k)
	a = m.M
	aO = b9
ac:
	if 0 <= aO {
		goto ad
	}
	e = 693
	goto a
ab:
	ca = m.Env.PyObject_SetAttr(m, c, aM, k)
	a = m.M
	aO = ca
	goto ac
ad:
	A = 694
	aP = 0
	f = m.Env.PyList_New(m, aP)
	a = m.M
	if f == aP {
		e = A
		goto a
	}
	cb = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[33])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if aR == 0 {
		goto ae
	}
	cd = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, f)
	a = m.M
	aS = cd
af:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS < 0 {
		goto ag
	}
	if 1073741823 < B {
		goto z
	}
	aT = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[35])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aX == 0 {
		goto ah
	}
	cg = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aV)
	a = m.M
	aY = cg
ai:
	if 0 <= aY {
		goto aj
	}
	e = 695
	goto a
ae:
	ce = m.Env.PyObject_SetAttr(m, c, aQ, f)
	a = m.M
	aS = ce
	goto af
ag:
	if 1073741823 < B {
		e = A
		goto a
	}
	a5 = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = A
	goto a
ah:
	ch = m.Env.PyObject_SetAttr(m, c, aW, aV)
	a = m.M
	aY = ch
	goto ai
aj:
	ci = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[25])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a0 == 0 {
		goto ak
	}
	ck = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, l)
	a = m.M
	a1 = ck
al:
	if 0 <= a1 {
		goto am
	}
	e = 696
	goto a
ak:
	cl = m.Env.PyObject_SetAttr(m, c, aZ, l)
	a = m.M
	a1 = cl
	goto al
am:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		n = a2
		goto k
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	n = a4
	goto k
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, c, ai, bG, A, aj, R, ak, S, al, T, bH, bI, U, am, V int32
	var an, B, bJ, bK, bL, W, bM, bN, ao, X, Y, ap, bO, aq, ar, Z int32
	var n, o, bP, bQ, bR, bS, as, bT, at, aa, ab, bU, au, bV, bW, e int32
	var av, bX, bY, aw, ax, ay, az, aA, C, bZ, aB, b0, D, ac, E, F int32
	var aC, G, d, t, j, i, b1, b2, aD, b3, ad, aE, ae, aF, aG, af int32
	var ag, aH, aI, b4, b5, b6, aJ, aK, aL, aM, aN, H, b, aO, aP, aQ int32
	var b7, ah, b8, u, aR, aS, b9, ca, cb, aT, k, cc, aU, cd, aV, ce int32
	var cf, aW, aX, aY, cg, aZ, ch, a0, ci, cj, ck, cl, a1, cm, a2, cn int32
	var a3, co, cp, p, cq, cr, a4, a5, cs, a6, ct, a7, cu, cv, l, cw int32
	var a8, cx, a9, cy, cz, ba, bb, bc, cA, bd, cB, be, cC, cD, cE, cF int32
	var bf, cG, cH, bg, cI, bh, cJ, cK, q, bi, bj, cL, cM, bk, cN, bl int32
	var cO, cP, bm, bn, bo, v, I, J, K, bp, bq, f, g, h, br, bs int32
	var w, x, bt, r, s, bu, bv, L, bw, bx, N, by, bz, y, O, cQ int32
	var cR, cS, P, bA, bB, Q, bC, bD, bE, z int32
	var cT int64
	_, _ = bL, cS
	bF = m.G0
	c = bF - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ai = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bG
	cT = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cT
	if l3 == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto o
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 3655
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 30796
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, B+124823, c)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Q == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	bE = m.G1
	Fn1374(m, bE+3624, 709, bE+2848)
	a = m.M
	z = 0
e:
	m.G0 = c + 80
	return z
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if P == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O + 3655
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O + 30796
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, O+124823, c+32)
	a = m.M
	goto c
I:
	y = n + 2
	goto b
J:
	y = n + 3
	goto b
f:
	bT = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[33])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if au == 0 {
		goto K
	}
	bV = m.T0[au].(func(*base.Module, int32, int32) int32)(m, ab, at)
	a = m.M
	e = bV
L:
	if e != 0 {
		goto M
	}
	w = 710
	x = 0
g:
	bt = m.G1
	Fn1374(m, bt+3624, w, bt+2848)
	a = m.M
	r = x
	s = 0
q:
	if r == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if L == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if N == 0 {
		z = s
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		z = s
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = s
	goto e
r:
	ao = (2 - l2) & 3
	if ao == 0 {
		Z = l2
		goto N
	}
	X = l2
	Y = c + 72 + l2<<2
	ap = ao
O:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bO == 0 {
		y = X
		goto b
	}
	aq = X + 1
	ar = ap + -1
	if ar != 0 {
		X = aq
		Y = Y + 4
		ap = ar
		goto O
	}
	Z = aq
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Z
	o = c + 72 + Z<<2
P:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP == 0 {
		y = n
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bQ != 0 {
		goto Q
	}
	y = n + 1
	goto b
F:
	W = 0
	bM = m.G1
	bN = Fn1500(m, l3, aj, c+56, W, c+72, l2, A, bM+3655, W)
	a = m.M
	if bN < W {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
	goto f
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	T = 0
	bH = m.G1
	bI = Fn1500(m, l3, aj, c+56, T, c+72, l2, A, bH+3655, T)
	a = m.M
	if bI < T {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = R
	goto p
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bR == 0 {
		goto I
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bS == 0 {
		goto J
	}
	as = n + 4
	if as != 2 {
		n = as
		o = o + 16
		goto P
	}
	goto f
K:
	bW = m.Env.PyObject_GetAttr(m, ab, at)
	a = m.M
	e = bW
	goto L
M:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = m.G20
	if av == bX {
		goto V
	}
	bY = m.G21
	if av != bY {
		goto W
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw <= 1073741823 {
		goto X
	}
	G = 0
	d = e
	t = 0
l:
	j = G
	i = 0
m:
	if t != 0 {
		goto Y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G20
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b1 != b2 {
		goto Z
	}
	if aD <= j {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b3+j<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aE < 1073741824 {
		aG = aE
		af = ad
		goto s
	}
	ag = ad
t:
	H = j + 1
	b = ag
aa:
	if i == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aQ = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[38])))
	ah = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ah, b8)
	a = m.M
	if u == 0 {
		goto ab
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		k = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
	k = u
u:
	cc = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[40])))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aV == 0 {
		goto ac
	}
	ce = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, b, aU, k)
	a = m.M
	aW = ce
ad:
	if 0 <= aW {
		goto ae
	}
	bn = k
	bo = 711
af:
	v = bn
	I = bo
	J = b
	K = d
v:
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	if K == 0 {
		w = I
		x = J
		goto g
	}
	f = I
	g = J
	h = K
a:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		w = f
		x = g
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		w = f
		x = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = f
	x = g
	goto g
x:
	f = 711
	g = b
	h = d
	goto a
y:
	if 1073741823 < ac {
		G = D
		d = E
		t = F
		goto l
	}
	aC = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		G = D
		d = E
		t = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = D
	d = E
	t = F
	goto l
W:
	az = 0
	aA = 710
	C = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if C != 0 {
		goto ag
	}
	v = e
	I = aA
	J = az
	K = 0
	goto v
X:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 0
	D = ay
	ac = ax
	E = e
	F = ay
	goto y
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aB == 0 {
		v = e
		I = aA
		J = az
		K = C
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	D = -1
	ac = b0
	E = C
	F = aB
	goto y
ah:
	f = 717
	g = b
	h = d
	goto a
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		r = i
		s = aL
		goto q
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	r = i
	s = aN
	goto q
Y:
	aH = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aH != 0 {
		H = j
		b = aH
		goto aa
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto h
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn1396(m, aI, b5)
	a = m.M
	if b6 != 0 {
		goto ai
	}
	f = 710
	g = i
	h = d
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
	ag = af
	goto t
Z:
	if aD <= j {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		ag = ae
		goto t
	}
	aG = aF
	af = ae
	goto s
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ab:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aj
	}
	b9 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aS, ca)
	a = m.M
	if cb == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aT = Fn1377(m, ah)
	a = m.M
	if aT == 0 {
		goto x
	}
	k = aT
	goto u
ac:
	cf = m.Env.PyObject_SetAttr(m, b, aU, k)
	a = m.M
	aW = cf
	goto ad
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cg = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[41])))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a0 == 0 {
		goto ak
	}
	ci = m.G5
	cj = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, b, aZ, ci)
	a = m.M
	a1 = cj
al:
	if 0 <= a1 {
		goto am
	}
	f = 712
	g = b
	h = d
	goto a
ak:
	ck = m.G5
	cl = m.Env.PyObject_SetAttr(m, b, aZ, ck)
	a = m.M
	a1 = cl
	goto al
am:
	cm = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[42])))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a3 == 0 {
		goto an
	}
	co = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, b, a2)
	a = m.M
	p = co
ao:
	if p != 0 {
		goto ap
	}
	f = 713
	g = b
	h = d
	goto a
an:
	cp = m.Env.PyObject_GetAttr(m, b, a2)
	a = m.M
	p = cp
	goto ao
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if cr&268435456 == 0 {
		goto C
	}
	cs = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[42])))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a7 == 0 {
		goto aq
	}
	cu = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	l = cu
ar:
	if l != 0 {
		goto as
	}
	f = 714
	g = b
	h = d
	goto a
C:
	cG = m.G5
	if aa == cG {
		j = H
		i = b
		goto m
	}
	cH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[43])))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bh == 0 {
		goto at
	}
	cJ = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	q = cJ
au:
	if q != 0 {
		goto av
	}
	f = 716
	g = b
	h = d
	goto a
aq:
	cv = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	l = cv
	goto ar
as:
	cw = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[44])))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if a9 == 0 {
		goto aw
	}
	cy = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, b, a8, l)
	a = m.M
	ba = cy
ax:
	if 0 <= ba {
		goto ay
	}
	bn = l
	bo = 714
	goto af
aw:
	cz = m.Env.PyObject_SetAttr(m, b, a8, l)
	a = m.M
	ba = cz
	goto ax
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cA = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[42])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if be == 0 {
		goto az
	}
	cC = m.G5
	cD = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, b, bd, cC)
	a = m.M
	bf = cD
aA:
	if 0 <= bf {
		goto C
	}
	f = 715
	g = b
	h = d
	goto a
az:
	cE = m.G5
	cF = m.Env.PyObject_SetAttr(m, b, bd, cE)
	a = m.M
	bf = cF
	goto aA
at:
	cK = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	q = cK
	goto au
av:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	cL = m.G5
	if q != cL {
		j = H
		i = b
		goto m
	}
	cM = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[43])))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bl == 0 {
		goto aB
	}
	cO = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, b, bk, aa)
	a = m.M
	bm = cO
aC:
	if 0 <= bm {
		j = H
		i = b
		goto m
	}
	goto ah
aB:
	cP = m.Env.PyObject_SetAttr(m, b, bk, aa)
	a = m.M
	bm = cP
	goto aC
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bB, b, ac, ad, f, ae, bC, P, Q, af, ag, ah, bD, bE, ai int32
	var bF, aj, bG, ak, k, al, R, S, am, bH, an, ao, T, q, r, bI int32
	var bJ, bK, bL, ap, aq, ar, as, bM, U, bN, s, at, V, au, bO, av int32
	var bP, aw, bQ, B, bR, bS, bT, ax, bU, bV, bW, ay, l, az, aA, aB int32
	var bX, aC, bY, aD, bZ, b0, g, b1, aE, b2, aF, b3, b4, d, aG, aH int32
	var W, b5, aI, aJ, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, C int32
	var ch, D, X, aK, i, ci, cj, t, aL, aM, ck, cl, u, aN, aO, aP int32
	var Y, aQ, aR, aS, E, F, aT, aU, j, G, aV, cm, Z, cn, v, aW int32
	var aX, co, cp, cq, aY, h, cr, aZ, cs, a0, ct, cu, e, a1, a2, cv int32
	var a3, aa, cw, cx, a4, cy, cz, cA, cB, a5, n, a6, a7, cC, a8, cD int32
	var a9, cE, cF, ba, bb, bc, cG, bd, cH, be, cI, cJ, bf, bg, bh, bi int32
	var o, p, bj, bk, w, x, bl, bm, H, I, c, bn, y, J, bo, bp int32
	var K, bq, br, bs, bt, z, L, cK, cL, cM, N, bu, bv, O, bw, bx int32
	var by, bz, bA, A int32
	var cN int64
	_, _ = bT, cM
	ab = 0
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = 1
	if ac < l2 {
		goto F
	}
	ad = ac
G:
	f = m.Env.PyTuple_FromArray(m, l1+4, ad+-1)
	a = m.M
	if f == 0 {
		A = ab
		goto c
	}
	ae = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	cN = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto q
	}
	if P == 0 {
		goto p
	}
	if l2 == 0 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
H:
	ag = 1
	if l2 < ag {
		goto J
	}
	ah = ag
K:
	bD = m.G1
	bE = Fn2878(m, l3, l1+l2<<2, b+56, b+72, ah, P, bD+104311)
	a = m.M
	if bE < 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai != 0 {
		k = ai
		goto L
	}
	bF = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aj {
		goto M
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = aj + 1
M:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	k = ak
L:
	if 0 < l2 {
		goto g
	}
	al = (1 - l2) & 3
	if al == 0 {
		T = l2
		goto N
	}
	R = l2
	S = b + 72 + l2<<2
	am = al
O:
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH == 0 {
		z = R
		goto d
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		R = an
		S = S + 4
		am = ao
		goto O
	}
	T = an
N:
	if uint32(l2+2) < 3 {
		goto g
	}
	q = T
	r = b + 72 + T<<2
P:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if bI == 0 {
		z = q
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bJ != 0 {
		goto Q
	}
	z = q + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 125401
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, L+124823, b+32)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bA = m.G1
	Fn2382(m, bA+103239, 365, bA+2328)
	a = m.M
	A = ab
c:
	m.G0 = b + 80
	return A
F:
	ad = l2
	goto G
R:
	z = q + 2
	goto d
S:
	z = q + 3
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bs {
		A = y
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		A = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	A = y
	goto c
a:
	bn = m.G1
	Fn2382(m, bn+103239, c, bn+2328)
	a = m.M
	y = 0
	goto i
f:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = I
	goto a
l:
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		c = x
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		c = x
		goto a
	}
	H = w
	I = x
	goto f
b:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		c = p
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		c = p
		goto a
	}
	H = o
	I = p
	goto f
m:
	aV = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[47])))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[48])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cm, Z, cn)
	a = m.M
	if v == 0 {
		goto T
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		h = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
	h = v
s:
	cr = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[49])))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a0 == 0 {
		goto U
	}
	ct = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	e = ct
V:
	if e != 0 {
		goto W
	}
	w = h
	x = 374
	goto l
n:
	az = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if az != -1 {
		goto X
	}
	w = l
	x = 368
	goto l
Y:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto t
	}
	bU = m.G11
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, ax, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	c = 368
	goto a
p:
	if l2 < 1 {
		goto aa
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bO = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < av {
		goto ac
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = av + 1
ac:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = bQ
	G = aw
	goto m
J:
	ah = l2
	goto K
g:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == aq {
		j = ar
		G = aq
		goto m
	}
	as = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[47])))
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[50])))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bM, U, bN)
	a = m.M
	if s == 0 {
		goto Y
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		l = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	l = s
	goto n
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bK == 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bL == 0 {
		goto S
	}
	ap = q + 4
	if ap != 1 {
		q = ap
		r = r + 16
		goto P
	}
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125401
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, B+124823, b)
	a = m.M
	goto e
t:
	ay = Fn2385(m, U)
	a = m.M
	if ay != 0 {
		l = ay
		goto n
	}
	c = 368
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if az != 0 {
		j = ar
		G = k
		goto m
	}
	bX = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[51])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aD == 0 {
		goto ad
	}
	bZ = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, k, aC)
	a = m.M
	g = bZ
ae:
	if g != 0 {
		goto af
	}
	c = 371
	goto a
ad:
	b0 = m.Env.PyObject_GetAttr(m, k, aC)
	a = m.M
	g = b0
	goto ae
af:
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[52])))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto ag
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	d = b3
ah:
	if d != 0 {
		goto ai
	}
	E = g
	F = 371
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		c = F
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU == 0 {
		H = E
		I = F
		goto f
	}
	c = F
	goto a
ag:
	b4 = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	d = b4
	goto ah
ai:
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
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G17
	if W != b5 {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI <= 1073741823 {
		goto al
	}
	i = d
o:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[53])))
	t = m.Env.PyUnicode_Concat(m, cj, i)
	a = m.M
	if t != 0 {
		goto am
	}
	E = i
	F = 370
	goto aj
w:
	if 1073741823 < X {
		i = D
		goto o
	}
	aK = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		i = D
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = D
	goto o
ak:
	b6 = m.G36
	if W != b6 {
		goto an
	}
	b7 = m.G36
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = b9
x:
	if C != 0 {
		goto ao
	}
	o = d
	p = 371
	goto b
al:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	D = d
	X = aJ
	goto w
an:
	ca = m.G35
	if W == ca {
		cb = m.G35
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = cd
		goto x
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[54])))
	cg = m.Env.PyObject_Format(m, d, cf)
	a = m.M
	C = cg
	goto x
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C
	X = ch
	goto w
am:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	u = Fn2378(m, cl, b+60, -2147483647)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aP = 369
	if u == 0 {
		c = aP
		goto a
	}
	Y = 0
	Fn2417(m, u, Y, Y, Y)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		c = aP
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	aS = 369
	if aR != 0 {
		c = aS
		goto a
	}
	H = u
	I = aS
	goto f
T:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto A
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aX, cp)
	a = m.M
	if cq != 0 {
		goto ap
	}
	c = 374
	goto a
A:
	aY = Fn2385(m, Z)
	a = m.M
	if aY != 0 {
		h = aY
		goto s
	}
	c = 374
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	cu = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	e = cu
	goto V
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+64))
	if a3 == 0 {
		goto aq
	}
	aa = 374
	cw = m.G1
	cx = m.Env.Py_EnterRecursiveCall(m, cw+19531)
	a = m.M
	if cx != 0 {
		o = e
		p = aa
		goto b
	}
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, e, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		n = a4
		goto C
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		o = e
		p = aa
		goto b
	}
	cz = m.G1
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetString(m, cB, cz+56327)
	a = m.M
	o = e
	p = aa
	goto b
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cC = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[55])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)+76))
	if a9 == 0 {
		goto ar
	}
	cE = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, j, a8, n)
	a = m.M
	ba = cE
as:
	if 0 <= ba {
		goto at
	}
	w = n
	x = 374
	goto l
aq:
	a5 = m.Env.PyObject_Call(m, e, f, int32(0))
	a = m.M
	if a5 != 0 {
		n = a5
		goto C
	}
	o = e
	p = 374
	goto b
ar:
	cF = m.Env.PyObject_SetAttr(m, j, a8, n)
	a = m.M
	ba = cF
	goto as
at:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cG = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[56])))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if be == 0 {
		goto au
	}
	cI = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, j, bd, G)
	a = m.M
	bf = cI
av:
	if 0 <= bf {
		goto aw
	}
	c = 375
	goto a
au:
	cJ = m.Env.PyObject_SetAttr(m, j, bd, G)
	a = m.M
	bf = cJ
	goto av
aw:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		y = bg
		goto i
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	y = bi
	goto i
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, b, q, bV, N, O, al, P, am, Q, an, R, ao, S, ap, T int32
	var aq, bW, bX, ar, bY, as, bZ, at, U, au, b0, av, b1, aw, V, ax int32
	var b2, ay, b3, az, W, aA, b4, aB, b5, aC, X, aD, b6, aE, b7, aF int32
	var Y, b8, r, b9, ca, cb, s, aG, aH, c, t, aI, aJ, u, aK, aL int32
	var aM, v, aN, aO, aP, aQ, w, aR, aS, aT, aU, aV, x, aW, Z, aa int32
	var ab, ac, ad, ae, aX, cc, aY, cd, aZ, af, ce, a0, cf, a1, ag, cg int32
	var a2, ch, a3, ah, ci, a4, cj, a5, ai, ck, a6, cl, a7, g, h, i int32
	var j, k, a8, y, aj, a9, cm, ba, bb, f, cn, l, co, bc, bd, be int32
	var cp, cq, cr, z, bf, bg, A, bh, bi, B, bj, bk, C, bl, bm, D int32
	var bn, bo, bp, cs, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, ct int32
	var n, cu, cv, cw, cx, cy, E, bA, bB, o, bC, bD, bE, bF, bG, bH int32
	var e, F, bI, bJ, G, bK, bL, H, bM, bN, I, bO, bP, J, bQ, bR int32
	var K, bS, bT, p int32
	var ak, cz, cA, cB, L int64
	_, _, _, _ = cb, cn, co, cr
	bU = m.G0
	b = bU - 128
	m.G0 = b
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	q = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	cz = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 52516
	co = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	bc = l + 6360
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto J
	}
	bd = 6
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto L
	}
	be = l + 30796
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, l+124823, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bp = m.G1
	Fn2382(m, bp+52491, 783, bp+2328)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		p = e
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		p = e
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = e
	goto c
x:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	e = bH
	goto a
p:
	bC = m.G1
	Fn2382(m, bC+52491, 783, bC+2328)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		e = 0
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	bF = 0
	if bE != 0 {
		e = bF
		goto a
	}
	bG = o
	bH = bF
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bz + 1
S:
	ct = m.G2
	n = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	E = Fn2895(m, cu, ct+1428, cv, d, cw, cx, cy)
	a = m.M
	if E == 0 {
		o = d
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		e = E
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB == 0 {
		bG = d
		bH = E
		goto x
	}
	e = E
	goto a
z:
	cs = *(*int32)(unsafe.Add(a, uint32(y)+152))
	bq = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if bq != 0 {
		d = bq
		goto y
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		o = br
		goto p
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	o = bt
	goto p
d:
	a8 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[61])))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[62])))
	if a9 < 1 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cm != 32 {
		goto z
	}
	ba = m.G1
	bb = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[62]))) = bb
	f = *(*int32)(unsafe.Add(a, uint32(ba+933860+bb<<2)+uint32(_consts[68])))
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	cn = m.Env.PyObject_Init(m, f, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	d = f
	goto y
q:
	c = 0
	switch l2 + -1 {
	case 0:
		Z = c
		aa = c
		ab = c
		ac = c
		ad = c
		goto A
	case 1:
		aS = c
		aT = c
		aU = c
		aV = c
		goto B
	case 2:
		aO = c
		aP = c
		aQ = c
		goto C
	case 3:
		aL = c
		aM = c
		goto D
	case 4:
		aJ = c
		goto E
	case 5:
		goto T
	default:
		goto G
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
r:
	bW = m.G1
	bX = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, N, bW+52516)
	a = m.M
	if bX < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar != 0 {
		U = ar
		goto U
	}
	bY = m.G61
	as = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < as {
		goto V
	}
	bZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bZ))) = as + 1
V:
	at = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	U = at
U:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au != 0 {
		V = au
		goto W
	}
	b0 = m.G61
	av = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < av {
		goto X
	}
	b1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b1))) = av + 1
X:
	aw = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	V = aw
W:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		W = ax
		goto Y
	}
	b2 = m.G61
	ay = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ay {
		goto Z
	}
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b3))) = ay + 1
Z:
	az = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	W = az
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aA != 0 {
		X = aA
		goto aa
	}
	b4 = m.G61
	aB = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aB {
		goto ab
	}
	b5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b5))) = aB + 1
ab:
	aC = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	X = aC
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD != 0 {
		Y = aD
		goto ac
	}
	b6 = m.G61
	aE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aE {
		goto ad
	}
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b7))) = aE + 1
ad:
	aF = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	Y = aF
ac:
	if l2 != 0 {
		g = V
		h = U
		i = W
		j = X
		k = Y
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != 0 {
		g = V
		h = U
		i = W
		j = X
		k = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 52516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, r+124823, b+32)
	a = m.M
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto r
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto u
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto v
F:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	goto w
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if aa != 0 {
		af = aa
		goto al
	}
	cc = m.G61
	aY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aY {
		goto am
	}
	cd = m.G61
	*(*int32)(unsafe.Add(a, uint32(cd))) = aY + 1
am:
	aZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	af = aZ
al:
	if Z != 0 {
		ag = Z
		goto an
	}
	ce = m.G61
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < a0 {
		goto ao
	}
	cf = m.G61
	*(*int32)(unsafe.Add(a, uint32(cf))) = a0 + 1
ao:
	a1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	ag = a1
an:
	if ab != 0 {
		ah = ab
		goto ap
	}
	cg = m.G61
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < a2 {
		goto aq
	}
	ch = m.G61
	*(*int32)(unsafe.Add(a, uint32(ch))) = a2 + 1
aq:
	a3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	ah = a3
ap:
	if ac != 0 {
		ai = ac
		goto ar
	}
	ci = m.G61
	a4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < a4 {
		goto as
	}
	cj = m.G61
	*(*int32)(unsafe.Add(a, uint32(cj))) = a4 + 1
as:
	a5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	ai = a5
ar:
	if ad != 0 {
		g = ag
		h = af
		i = ah
		j = ai
		k = ad
		goto d
	}
	ck = m.G61
	a6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a6 {
		goto at
	}
	cl = m.G61
	*(*int32)(unsafe.Add(a, uint32(cl))) = a6 + 1
at:
	a7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	g = ag
	h = af
	i = ah
	j = ai
	k = a7
	goto d
B:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	Z = aV
	aa = x
	ab = aU
	ac = aT
	ad = aS
	goto A
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aS = aO
	aT = aP
	aU = aQ
	aV = w
	goto B
D:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aO = aL
	aP = aM
	aQ = v
	goto C
E:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aK + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aL = aJ
	aM = u
	goto D
T:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aI + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	aJ = t
	goto E
H:
	bc = l + 7330
	goto I
J:
	bd = 1
	goto K
L:
	be = l + 125401
	goto M
}
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, b, q, bV, R, S, ap, T, aq, U, ar, V, as, W, at, X int32
	var au, bW, bX, av, bY, r, aw, Y, ax, bZ, s, ay, Z, az, b0, aA int32
	var b1, aB, aa, aC, b2, aD, b3, aE, ab, aF, b4, aG, b5, aH, ac, b6 int32
	var t, b7, b8, b9, u, aI, aJ, c, v, aK, aL, w, aM, aN, aO, x int32
	var aP, aQ, aR, aS, y, aT, aU, aV, aW, aX, z, aY, ad, ae, af, ag int32
	var ah, ai, aZ, ca, A, a0, aj, cb, B, a1, ak, cc, a2, cd, a3, al int32
	var ce, a4, cf, a5, am, cg, a6, ch, a7, g, h, i, j, k, a8, C int32
	var an, a9, ci, ba, bb, e, cj, l, ck, bc, bd, be, cl, cm, cn, D int32
	var bf, bg, E, bh, bi, F, bj, bk, G, bl, bm, H, bn, bo, bp, co int32
	var bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, cp, n, cq, cr, cs int32
	var ct, cu, I, bA, bB, o, bC, bD, bE, bF, bG, bH, f, J, bI, bJ int32
	var K, bK, bL, L, bM, bN, N, bO, bP, O, bQ, bR, P, bS, bT, p int32
	var ao, cv, cw, cx, Q int64
	_, _, _, _ = b9, cj, ck, cn
	bU = m.G0
	b = bU - 128
	m.G0 = b
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	q = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	cv = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	if l3 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 52516
	ck = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	bc = l + 6360
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto J
	}
	bd = 6
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto L
	}
	be = l + 30796
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, l+124823, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bp = m.G1
	Fn2382(m, bp+52491, 793, bp+2328)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		p = f
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		p = f
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	p = f
	goto c
x:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	f = bH
	goto a
p:
	bC = m.G1
	Fn2382(m, bC+52491, 793, bC+2328)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		f = 0
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	bF = 0
	if bE != 0 {
		f = bF
		goto a
	}
	bG = o
	bH = bF
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bu + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bz + 1
S:
	cp = m.G2
	n = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	I = Fn2895(m, cq, cp+1429, cr, d, cs, ct, cu)
	a = m.M
	if I == 0 {
		o = d
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		f = I
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB == 0 {
		bG = d
		bH = I
		goto x
	}
	f = I
	goto a
z:
	co = *(*int32)(unsafe.Add(a, uint32(C)+152))
	bq = m.T0[co].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if bq != 0 {
		d = bq
		goto y
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		o = br
		goto p
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	o = bt
	goto p
d:
	a8 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[71])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[72])))
	if a9 < 1 {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if ci != 36 {
		goto z
	}
	ba = m.G1
	bb = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[72]))) = bb
	e = *(*int32)(unsafe.Add(a, uint32(ba+933860+bb<<2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	cj = m.Env.PyObject_Init(m, e, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
	goto y
q:
	c = 0
	switch l2 + -1 {
	case 0:
		ad = c
		ae = c
		af = c
		ag = c
		ah = c
		goto A
	case 1:
		aU = c
		aV = c
		aW = c
		aX = c
		goto B
	case 2:
		aQ = c
		aR = c
		aS = c
		goto C
	case 3:
		aN = c
		aO = c
		goto D
	case 4:
		aL = c
		goto E
	case 5:
		goto T
	default:
		goto G
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
r:
	bW = m.G1
	bX = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, R, bW+52516)
	a = m.M
	if bX < 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av != 0 {
		Y = av
		goto U
	}
	bY = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[69])))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	Y = r
U:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax != 0 {
		Z = ax
		goto W
	}
	bZ = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[70])))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	Z = s
W:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		aa = az
		goto Y
	}
	b0 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aA {
		goto Z
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aA + 1
Z:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	aa = aB
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aC != 0 {
		ab = aC
		goto aa
	}
	b2 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aD {
		goto ab
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aD + 1
ab:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	ab = aE
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF != 0 {
		ac = aF
		goto ac
	}
	b4 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aG {
		goto ad
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aG + 1
ad:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	ac = aH
ac:
	if l2 != 0 {
		g = Z
		h = Y
		i = aa
		j = ab
		k = ac
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b6 != 0 {
		g = Z
		h = Y
		i = aa
		j = ab
		k = ac
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125401
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, t+124823, b+32)
	a = m.M
	goto e
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto u
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto v
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	goto w
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	if ae != 0 {
		aj = ae
		goto al
	}
	ca = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[69])))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	aj = A
al:
	if ad != 0 {
		ak = ad
		goto an
	}
	cb = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[70])))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	ak = B
an:
	if af != 0 {
		al = af
		goto ap
	}
	cc = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < a2 {
		goto aq
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = a2 + 1
aq:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	al = a3
ap:
	if ag != 0 {
		am = ag
		goto ar
	}
	ce = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < a4 {
		goto as
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	am = a5
ar:
	if ah != 0 {
		g = ak
		h = aj
		i = al
		j = am
		k = ah
		goto d
	}
	cg = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < a6 {
		goto at
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	g = ak
	h = aj
	i = al
	j = am
	k = a7
	goto d
B:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	ad = aX
	ae = z
	af = aW
	ag = aV
	ah = aU
	goto A
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	aU = aQ
	aV = aR
	aW = aS
	aX = y
	goto B
D:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aQ = aN
	aR = aO
	aS = x
	goto C
E:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aN = aL
	aO = w
	goto D
T:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	aL = v
	goto E
H:
	bc = l + 7330
	goto I
J:
	bd = 1
	goto K
L:
	be = l + 125401
	goto M
}
func Fn3357(m *base.Module) int32 {
	a := m.M
	var e, h, i, t, I, p, c, u, v, w, q, J, r, f, x, d int32
	var j, y, s, z, k, A, l, n, o, B, C, b, D, E, g, K int32
	var F, G, H int32
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		return -1
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto e
	}
	g = 0
b:
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[81]))) = g
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if g != 0 {
		goto f
	}
	H = -1
g:
	return H
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	v = m.Env.PyDict_SetDefault(m, e, c, c)
	a = m.M
	if v != 0 {
		goto i
	}
	b = 0
a:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		g = b
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		g = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = b
	goto b
i:
	w = 0
	if i == w {
		d = w
		goto c
	}
	q = 0
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	r = J<<1&-4 + 4
	f = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if f == q {
		b = q
		goto a
	}
	x = m.Env.PyBytes_AsString(m, f)
	a = m.M
	if x != 0 {
		goto j
	}
	n = f
	o = 0
k:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		b = o
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b = o
	goto a
c:
	j = 0
	y = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	if d != 0 {
		goto l
	}
	z = s
m:
	k = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	if i != 0 {
		goto n
	}
	A = s
o:
	l = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, j, j, j, int32(1), j, int32(7), z, k, k, v, k, k, I, t, t, int32(10), A, s)
	a = m.M
	if l == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+120)) = 0
p:
	if d == 0 {
		b = l
		goto a
	}
	n = d
	o = l
	goto k
j:
	if r == 0 {
		d = f
		goto c
	}
	base.MemoryFill(m, x, int32(0), r)
	d = f
	goto c
l:
	z = d
	goto m
n:
	A = i
	goto o
f:
	H = 0
	goto g
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bu, b, bv, K, L, ag, bw, bx, o, B, by, bz, bA, C, ah int32
	var s, bB, ai, bC, aj, bD, D, bE, bF, bG, ak, al, bH, f, E, am int32
	var an, bI, bJ, l, ao, N, ap, aq, ar, bK, as, bL, at, bM, bN, d int32
	var au, av, aw, bO, O, bP, t, ax, ay, bQ, bR, bS, az, g, bT, bU int32
	var P, Q, aA, aB, aC, aD, u, aE, q, aF, aG, c, aH, aI, aJ, aK int32
	var v, bV, aL, bW, bX, R, aM, bY, S, aN, T, h, bZ, b0, b1, b2 int32
	var b3, F, aO, aP, b4, aQ, b5, G, U, aR, aS, aT, aU, aV, w, aW int32
	var V, W, X, b6, b7, Y, aX, b8, Z, aY, b9, aa, aZ, ab, i, ca int32
	var cb, cc, cd, ce, H, a0, a1, cf, cg, ch, ci, cj, a2, ck, cl, cm int32
	var cn, co, a3, cp, cq, cr, cs, j, ct, cu, cv, cw, cx, I, a4, a5 int32
	var ac, ad, n, p, a6, a7, a8, a9, ba, cy, cz, ae, e, bb, bc, bd int32
	var be, bf, cA, cB, bg, cC, cD, x, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, k, bq, r, J, br, bs, bt, y int32
	var cE int64
	var cF, cG, z, A float64
	_, _ = bA, bG
	af = 0
	bu = m.G0
	b = bu - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bv = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cE
	if l3 == af {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 89862
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125401
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, D+124823, b)
	a = m.M
e:
	bt = m.G1
	Fn4009(m, bt+89823, 297, bt+2358)
	a = m.M
	y = 0
h:
	m.G0 = b + 64
	return y
q:
	E = 298
	if f == 0 {
		k = E
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
F:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	l = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto j
	}
	N = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		aq = N
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap
G:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if l == 0 {
		k = E
		goto b
	}
	bK = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[84])))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if at == 0 {
		goto H
	}
	bM = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l, as)
	a = m.M
	d = bM
I:
	if d == 0 {
		p = l
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	aw = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[85])))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if t == 0 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		g = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	g = t
s:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bU = m.G43
	if bT == bU {
		goto K
	}
	u = g
	aE = b + 60
	q = 0
	aF = -2147483648
L:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	c = Fn4001(m, u, aE, aF)
	a = m.M
	if q == aG {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if c == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G35
	if v != bV {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G35
	if aL != bW {
		goto N
	}
	cF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(cF, cG) != 0 {
		goto c
	}
	e = 1
a:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if e == 0 {
		goto O
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	bg = 299
	cC = m.G6
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	x = Fn4001(m, cD, b+60, -2147483647)
	a = m.M
	if x == bf {
		k = bg
		goto b
	}
	bh = 0
	Fn4042(m, x, bh, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		k = bg
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	bk = 299
	if bj == 0 {
		bo = x
		bp = bk
		goto w
	}
	k = bk
b:
	bq = m.G1
	Fn4009(m, bq+89823, k, bq+2358)
	a = m.M
	r = 0
x:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		y = r
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		y = r
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		y = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = r
	goto h
P:
	bH = m.Env.PyObject_GetAttr(m, s, ai)
	a = m.M
	f = bH
	goto q
Q:
	if o == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
l:
	bB = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[88])))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aj == 0 {
		goto P
	}
	bD = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, s, ai)
	a = m.M
	f = bD
	goto q
o:
	if l2 != 1 {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	s = C
	goto l
p:
	bw = m.G1
	bx = Fn4222(m, l3, l1+l2<<2, b+56, b+52, l2, K, bw+89862)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bx < 0 {
		goto Q
	}
	if l2 != 0 {
		s = o
		goto l
	}
	if o != 0 {
		s = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 89862
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125401
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, B+124823, b+32)
	a = m.M
	goto e
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto p
H:
	bN = m.Env.PyObject_GetAttr(m, l, as)
	a = m.M
	d = bN
	goto I
w:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	k = bp
	goto b
m:
	e = base.B2i32(ae != 0)
	goto a
c:
	e = 0
	goto a
T:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = cy - cz
	goto m
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		k = E
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	ba = 298
	if a9 != 0 {
		k = ba
		goto b
	}
	bo = d
	bp = ba
	goto w
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if d == 0 {
		k = E
		goto b
	}
	goto i
J:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto U
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ay, bR)
	a = m.M
	if bS == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	az = Fn4012(m, O)
	a = m.M
	if az == 0 {
		goto i
	}
	g = az
	goto s
K:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA + 1
V:
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
W:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	u = P
	aE = b + 56
	q = Q
	aF = 1
	goto L
d:
	if 0 <= n {
		e = n
		goto a
	}
	p = c
	goto g
n:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	n = ad
	goto d
f:
	j = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if j == 0 {
		p = c
		goto g
	}
	ct = m.G31
	if j == ct {
		goto A
	}
	cu = m.G30
	if j == cu {
		goto A
	}
	cv = m.G5
	if j != cv {
		goto X
	}
A:
	cw = m.G31
	I = base.B2i32(j == cw)
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		n = I
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		n = I
		goto d
	}
	ac = j
	ad = I
	goto n
M:
	b4 = m.G36
	if v != b4 {
		goto Z
	}
	if d == c {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G36
	if aQ != b5 {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != U {
		goto ab
	}
	w = int32(uint32(G) >> 3)
ac:
	if w != 0 {
		goto ad
	}
	e = 0
	goto a
N:
	bX = m.G36
	if aL != bX {
		goto f
	}
	z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(R) {
		goto ae
	}
	aM = 1
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(z, base.F64_convert_i32_s(bY*(aM-R&3))) != 0 {
		goto c
	}
	e = aM
	goto a
ae:
	S = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(z)<<1) {
		e = S
		goto a
	}
	aN = R & 3
	if base.F64_ge(z, float64(0)) == 0 {
		goto af
	}
	T = 1
	if uint32(T) < uint32(aN) {
		e = T
		goto a
	}
	if base.F64_lt(z, float64(1.073741824e+09)) != 0 {
		e = T
		goto a
	}
ag:
	h = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if h == 0 {
		p = c
		goto g
	}
	bZ = m.G31
	if h == bZ {
		goto B
	}
	b0 = m.G30
	if h == b0 {
		goto B
	}
	b1 = m.G5
	if h != b1 {
		goto ah
	}
B:
	b2 = m.G31
	F = base.B2i32(h == b2)
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		n = F
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP == 0 {
		ac = h
		ad = F
		goto n
	}
	n = F
	goto d
af:
	if aN == 0 {
		e = S
		goto a
	}
	if base.F64_gt(z, float64(-1.073741824e+09)) != 0 {
		e = S
		goto a
	}
	goto ag
ah:
	b3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	F = b3
	goto ai
Z:
	cf = m.G17
	if v != cf {
		goto aj
	}
	if d == c {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G17
	if cg != ch {
		goto f
	}
	ci = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(ci == 0)
	goto a
aa:
	b8 = m.G35
	if aQ != b8 {
		goto f
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto ak
	}
	aY = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(A, base.F64_convert_i32_s(b9*(aY-Z&3))) != 0 {
		e = aY
		goto a
	}
	goto c
ab:
	aR = 3
	aS = G & aR
	if aS != U&aR {
		e = 1
		goto a
	}
	aT = 1
	aU = 3
	aV = int32(uint32(G) >> (uint(aU) % 32))
	if base.B2i32(aV-int32(uint32(U)>>(uint(aU)%32)) != 0)&base.B2i32(aS != aT) != 0 {
		e = aT
		goto a
	}
	w = aV
	goto ac
ad:
	if w == 1 {
		goto T
	}
	aW = w<<2 + 8
	V = w
	W = d + aW
	X = c + aW
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = b6 - b7
	if uint32(V) < 2 {
		ae = Y
		goto m
	}
	aX = -4
	if Y == 0 {
		V = V + -1
		W = W + aX
		X = X + aX
		goto al
	}
	ae = Y
	goto m
ak:
	aa = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(A)<<1) {
		e = aa
		goto a
	}
	aZ = Z & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto am
	}
	ab = 1
	if uint32(ab) < uint32(aZ) {
		e = ab
		goto a
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		e = ab
		goto a
	}
an:
	i = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if i == 0 {
		p = c
		goto g
	}
	ca = m.G31
	if i == ca {
		goto C
	}
	cb = m.G30
	if i == cb {
		goto C
	}
	cc = m.G5
	if i != cc {
		goto ao
	}
C:
	cd = m.G31
	H = base.B2i32(i == cd)
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		n = H
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 == 0 {
		ac = i
		ad = H
		goto n
	}
	n = H
	goto d
am:
	if aZ == 0 {
		e = aa
		goto a
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		e = aa
		goto a
	}
	goto an
ao:
	ce = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	H = ce
	goto ap
aj:
	cj = m.G37
	if v != cj {
		goto aq
	}
	if d == c {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G37
	if a2 != ck {
		goto ar
	}
	cl = Fn4277(m, d, c)
	a = m.M
	e = cl
	goto a
aq:
	co = m.G38
	if v != co {
		goto f
	}
	if d == c {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G38
	if a3 != cp {
		goto as
	}
	cq = Fn4279(m, d, c)
	a = m.M
	e = cq
	goto a
ar:
	cm = m.G38
	if a2 != cm {
		goto f
	}
	cn = Fn4278(m, d, c)
	a = m.M
	e = cn
	goto a
as:
	cr = m.G37
	if a3 != cr {
		goto f
	}
	cs = Fn4280(m, d, c)
	a = m.M
	e = cs
	goto a
X:
	cx = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	I = cx
	goto Y
O:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		r = bl
		goto x
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	r = bn
	goto x
}
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, aj, bK, L, N, ak, O, al, bL, bM, am, bN, an, bO, ao int32
	var P, bP, z, bQ, bR, bS, A, ap, aq, B, ar, Q, C, as, bT, at int32
	var bU, au, R, bV, S, av, bW, bX, aw, bY, T, bZ, p, ax, k, b0 int32
	var ay, az, aA, b1, b2, b3, D, aB, aC, aD, aE, b4, b5, b6, aF, e int32
	var b7, b8, U, V, aG, aH, aI, aJ, aK, q, l, aL, aM, d, aN, aO int32
	var aP, aQ, aR, aS, b9, ca, n, aT, W, aU, aV, aW, E, X, aX, aY int32
	var cb, Y, cc, r, aZ, a0, cd, ce, cf, a1, f, cg, a2, ch, a3, ci int32
	var cj, s, a4, a5, a6, a7, h, a8, ck, Z, cl, t, a9, ba, cm, cn int32
	var co, bb, g, cp, cq, aa, ab, bc, bd, be, bf, bg, u, o, bh, bi int32
	var c, bj, bk, bl, bm, ac, bn, bo, cr, j, bp, cs, ct, bq, br, bs int32
	var bt, bu, bv, bw, bx, ad, ae, af, ag, ah, by, F, G, H, bz, bA int32
	var v, I, bB, ai, w, x, bC, bD, bE, i, J, bF, bG, K, bH, bI int32
	var y int32
	var cu int64
	_, _, _ = bS, b0, b3
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cu = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
	}
	if L == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 37921
	b0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	ay = k + 6360
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 1 {
		goto M
	}
	az = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	if l2 < 1 {
		goto O
	}
	aA = k + 30796
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, k+124823, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aD = m.G1
	Fn4395(m, aD+37902, 201, aD+1687)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		y = i
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		y = i
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = i
	goto e
a:
	bE = m.G1
	Fn4395(m, bE+37902, 217, bE+1687)
	a = m.M
	i = 0
	goto b
j:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		i = x
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		i = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = x
	goto b
f:
	bB = m.G1
	Fn4395(m, bB+37902, I, bB+1687)
	a = m.M
	ai = 0
	if v == ai {
		i = ai
		goto b
	}
	w = v
	x = ai
	goto j
t:
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		v = F
		I = H
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		v = F
		I = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = F
	I = H
	goto f
u:
	if 1073741823 < af {
		goto v
	}
	by = af + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if ag == 0 {
		v = ad
		I = ah
		goto f
	}
	F = ad
	G = ag
	H = ah
	goto t
c:
	a8 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[91])))
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[94])))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, ck, Z, cl)
	a = m.M
	if t == 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		g = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a9 + 1
	g = t
w:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G43
	if cp == cq {
		goto R
	}
	bg = b + 68
	u = g
	o = 0
	bh = -2147483648
S:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	c = Fn4386(m, u, bg, bh)
	a = m.M
	if o == bi {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto x
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if c == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		bo = ac
		goto T
	}
	bn = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	bo = bn
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cr = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[95])))
	if j == 0 {
		goto U
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
V:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[96])))
	bq = m.Env.PyObject_VectorcallMethod(m, ct, b+64, int32(-2147483647), j)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if bq != 0 {
		w = h
		x = bq
		goto j
	}
l:
	bx = m.G1
	Fn4395(m, bx+37902, 219, bx+1687)
	a = m.M
	w = h
	x = 0
	goto j
B:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	h = a6
	goto c
W:
	cb = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[92])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aw, Y, cc)
	a = m.M
	if r == 0 {
		goto X
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		f = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ + 1
	f = r
C:
	cg = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[93])))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a3 == 0 {
		goto Y
	}
	ci = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, f, a2)
	a = m.M
	s = ci
Z:
	if s != 0 {
		goto aa
	}
	F = 0
	G = f
	H = 217
	goto t
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G43
	if b7 == b8 {
		goto ab
	}
	aK = b + 68
	q = e
	l = 0
	aL = -2147483648
ac:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	d = Fn4386(m, q, aK, aL)
	a = m.M
	if l == aM {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if d == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
ad:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = m.Env.PyObject_VectorcallMethod(m, ca, b+64, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto o
	}
	W = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		aV = W
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU
ae:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if n == 0 {
		goto a
	}
	E = Fn4546(m, n, S)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if E != 0 {
		goto af
	}
	aX = 0
	ad = aX
	ae = n
	af = X
	ag = aX
	ah = 217
	goto u
ag:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ah
	}
	b4 = m.G11
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aE, b5)
	a = m.M
	if b6 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aF = Fn4398(m, T)
	a = m.M
	if aF == 0 {
		goto a
	}
	e = aF
	goto m
E:
	bW = m.G5
	bX = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[91])))
	if S == bW {
		goto W
	}
	bY = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[94])))
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aw, T, bZ)
	a = m.M
	if p == 0 {
		goto ag
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		e = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
	e = p
	goto m
p:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = bV
	av = R
	goto E
q:
	switch l2 + -1 {
	case 0:
		Q = 0
		goto F
	case 1:
		goto ai
	default:
		goto J
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
r:
	bL = m.G1
	bM = Fn4519(m, l3, l1+l2<<2, b+64, b+56, l2, L, bL+37921)
	a = m.M
	if bM < 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am != 0 {
		P = am
		goto aj
	}
	bN = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < an {
		goto ak
	}
	bO = m.G30
	*(*int32)(unsafe.Add(a, uint32(bO))) = an + 1
ak:
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	P = ao
aj:
	if l2 != 0 {
		R = P
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP != 0 {
		R = P
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 37921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125401
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, z+124823, b+32)
	a = m.M
	goto g
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	goto r
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto s
F:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	if Q != 0 {
		S = C
		av = Q
		goto E
	}
	bT = m.G30
	at = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < at {
		goto ao
	}
	bU = m.G30
	*(*int32)(unsafe.Add(a, uint32(bU))) = at + 1
ao:
	au = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	R = au
	goto p
ai:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	Q = B
	goto F
K:
	ay = k + 7330
	goto L
M:
	az = 1
	goto N
O:
	aA = k + 125401
	goto P
ab:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto G
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	aK = b + 64
	q = U
	l = V
	aL = 1
	goto ac
af:
	if 1073741823 < X {
		h = E
		goto c
	}
	aY = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY == 0 {
		a6 = E
		a7 = n
		goto B
	}
	h = E
	goto c
X:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto as
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, a0, ce)
	a = m.M
	if cf == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a1 = Fn4398(m, Y)
	a = m.M
	if a1 == 0 {
		goto a
	}
	f = a1
	goto C
Y:
	cj = m.Env.PyObject_GetAttr(m, f, a2)
	a = m.M
	s = cj
	goto Z
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		h = s
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		h = s
		goto c
	}
	a6 = s
	a7 = f
	goto B
U:
	ad = h
	ae = c
	af = bo
	ag = c
	ah = 219
	goto u
Q:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto at
	}
	cm = m.G11
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, ba, cn)
	a = m.M
	if co == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bb = Fn4398(m, Z)
	a = m.M
	if bb == 0 {
		goto l
	}
	g = bb
	goto w
R:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
au:
	bd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bd + 1
av:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bg = b + 64
	u = aa
	o = ab
	bh = 1
	goto S
}
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, bt, d, i, bu, bv, ab, bw, bx, by, c, bz, ac, J, bA, ad int32
	var bB, bC, q, y, bD, bE, bF, ae, af, bG, ag, K, bH, ah, bI, bJ int32
	var r, bK, bL, bM, ai, aj, bN, ak, L, bO, al, bP, bQ, s, bR, bS int32
	var bT, am, an, bU, ao, N, bV, ap, bW, bX, t, bY, bZ, b0, aq, ar int32
	var as, b1, O, b2, z, at, au, b3, b4, b5, av, aw, k, b6, ax, b7 int32
	var ay, b8, b9, o, az, aA, aB, ca, cb, l, cc, cd, ce, cf, cg, P int32
	var aC, aD, aE, aF, ch, aG, Q, ci, aH, cj, ck, u, cl, cm, cn, co int32
	var aI, aJ, aK, cp, R, cq, A, aL, aM, cr, cs, ct, aN, j, cu, aO int32
	var cv, aP, cw, cx, e, H, aQ, S, B, cy, cz, cA, cB, C, cC, cD int32
	var T, U, aR, aS, aT, aU, x, D, aV, aW, E, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, cE, I, a7, a8, p, cF, a9, V, cG, ba, cH int32
	var cI, bb, bc, bd, cJ, be, W, cK, bf, cL, cM, n, cN, bg, cO, bh int32
	var cP, cQ, X, bi, bj, Y, bk, Z, bl, bm, f, g, h, bn, bo, F int32
	var G, v, w, bp, bq, b, cR, br, cS, bs int32
	aa = 0
	bt = m.G0
	d = bt - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bu {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bs = aa
	}
F:
	m.G0 = d + 16
	return bs
k:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = cS
	goto F
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto k
a:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == 0 {
		goto f
	}
	br = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, br+110382, b, br+2676)
	a = m.M
	goto f
c:
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		b = w
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		b = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = w
	goto a
d:
	if F == 0 {
		b = G
		goto a
	}
	v = F
	w = G
	goto c
b:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		F = f
		G = h
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		F = f
		G = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = f
	G = h
	goto d
G:
	Z = 503
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		b = Z
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		b = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = Z
	goto a
H:
	Y = 502
	if 1073741823 < H {
		b = Y
		goto a
	}
	bk = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		b = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = Y
	goto a
g:
	cF = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[100])))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if ba == 0 {
		goto I
	}
	cH = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, V, a9, p)
	a = m.M
	bb = cH
J:
	if 0 <= bb {
		goto K
	}
	F = p
	G = 502
	goto d
h:
	b6 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[101])))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ay == 0 {
		goto L
	}
	b8 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	o = b8
M:
	if o != 0 {
		goto N
	}
	f = 0
	g = k
	h = 499
	goto b
E:
	if l2 != 0 {
		goto O
	}
	b = 502
	goto a
D:
	bv = m.G5
	if l2 == bv {
		goto P
	}
	ab = 492
	if l2 == 0 {
		b = ab
		goto a
	}
	bw = m.G1
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.Env.PyErr_SetString(m, by, bw+79133)
	a = m.M
	b = ab
	goto a
P:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		b = 494
		goto a
	}
	bz = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[98])))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ad == 0 {
		goto Q
	}
	bB = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, J, ac)
	a = m.M
	q = bB
R:
	y = 494
	if q != 0 {
		goto S
	}
	f = 0
	g = c
	h = y
	goto b
Q:
	bC = m.Env.PyObject_GetAttr(m, J, ac)
	a = m.M
	q = bC
	goto R
S:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[98])))
	bF = m.Env.PyDict_SetItem(m, c, bE, q)
	a = m.M
	if bF < 0 {
		f = q
		g = c
		h = y
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[99])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ah == 0 {
		goto T
	}
	bI = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, K, ag)
	a = m.M
	r = bI
U:
	if r != 0 {
		goto V
	}
	f = 0
	g = c
	h = 495
	goto b
T:
	bJ = m.Env.PyObject_GetAttr(m, K, ag)
	a = m.M
	r = bJ
	goto U
V:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[99])))
	bM = m.Env.PyDict_SetItem(m, c, bL, r)
	a = m.M
	if bM < 0 {
		f = r
		g = c
		h = y
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	bN = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[102])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if al == 0 {
		goto W
	}
	bP = m.T0[al].(func(*base.Module, int32, int32) int32)(m, L, ak)
	a = m.M
	s = bP
X:
	if s != 0 {
		goto Y
	}
	f = 0
	g = c
	h = 496
	goto b
W:
	bQ = m.Env.PyObject_GetAttr(m, L, ak)
	a = m.M
	s = bQ
	goto X
Y:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[102])))
	bT = m.Env.PyDict_SetItem(m, c, bS, s)
	a = m.M
	if bT < 0 {
		f = s
		g = c
		h = y
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bU = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[103])))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ap == 0 {
		goto Z
	}
	bW = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, N, ao)
	a = m.M
	t = bW
aa:
	if t != 0 {
		goto ab
	}
	f = 0
	g = c
	h = 497
	goto b
Z:
	bX = m.Env.PyObject_GetAttr(m, N, ao)
	a = m.M
	t = bX
	goto aa
ab:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[103])))
	b0 = m.Env.PyDict_SetItem(m, c, bZ, t)
	a = m.M
	if b0 < 0 {
		f = t
		g = c
		h = y
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	as = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[104])))
	O = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[105])))
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b1, O, b2)
	a = m.M
	if z == 0 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		k = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = at + 1
	k = z
	goto h
ac:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto p
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, au, b4)
	a = m.M
	if b5 != 0 {
		goto ad
	}
	b = 499
	goto a
p:
	av = Fn4636(m, O)
	a = m.M
	if av != 0 {
		k = av
		goto h
	}
	b = 499
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
O:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aw {
		p = l2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw + 1
	p = l2
	goto g
L:
	b9 = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	o = b9
	goto M
N:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aB = 499
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[106])))
	l = m.Env.PyObject_RichCompare(m, o, cb, int32(5))
	a = m.M
	if l == 0 {
		v = o
		w = aB
		goto c
	}
	cc = m.G31
	if l == cc {
		goto r
	}
	cd = m.G30
	if l == cd {
		goto r
	}
	ce = m.G5
	if l != ce {
		goto ae
	}
r:
	cf = m.G31
	P = base.B2i32(l == cf)
af:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if P < 0 {
		v = o
		w = aB
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if P == 0 {
		goto e
	}
	ch = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[107])))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aH == 0 {
		goto ag
	}
	cj = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, Q, aG)
	a = m.M
	u = cj
ah:
	if u != 0 {
		goto ai
	}
	b = 500
	goto a
ae:
	cg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	P = cg
	goto af
e:
	aK = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[104])))
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[108])))
	cq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cp, R, cq)
	a = m.M
	if A == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		j = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aL + 1
	j = A
u:
	cu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[109])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aP == 0 {
		goto ak
	}
	cw = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, j, aO)
	a = m.M
	e = cw
al:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto H
	}
	if 1073741823 < H {
		goto v
	}
	aQ = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	S = 0
	B = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[110])))
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	cA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112])))
	C = Fn4628(m, B+746396, S, cy, i, cz, cA, cB)
	a = m.M
	if C == S {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cD = m.G43
	if cC == cD {
		goto am
	}
	x = S
	D = e
	aV = d + 8
	aW = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	E = Fn4629(m, D, aV, aW)
	a = m.M
	if x == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	a3 = 502
	if E == 0 {
		b = a3
		goto a
	}
	a4 = Fn4904(m, l0, E, d+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	if a4 == 1 {
		goto ao
	}
	if a4 != 0 {
		b = a3
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	p = cE
	goto g
ag:
	ck = m.Env.PyObject_GetAttr(m, Q, aG)
	a = m.M
	u = ck
	goto ah
ai:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[107])))
	co = m.Env.PyDict_SetItem(m, cm, cn, u)
	a = m.M
	if !(0 <= co) {
		v = u
		w = 500
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto z
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aM, cs)
	a = m.M
	if ct != 0 {
		goto ap
	}
	b = 502
	goto a
z:
	aN = Fn4636(m, R)
	a = m.M
	if aN != 0 {
		j = aN
		goto u
	}
	b = 502
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ak:
	cx = m.Env.PyObject_GetAttr(m, j, aO)
	a = m.M
	e = cx
	goto al
am:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	x = U
	D = T
	aV = d + 4
	aW = 2
	goto an
ao:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
I:
	cI = m.Env.PyObject_SetAttr(m, V, a9, p)
	a = m.M
	bb = cI
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cJ = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[100])))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bf == 0 {
		goto as
	}
	cL = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, W, be)
	a = m.M
	n = cL
at:
	if n != 0 {
		goto au
	}
	b = 505
	goto a
as:
	cM = m.Env.PyObject_GetAttr(m, W, be)
	a = m.M
	n = cM
	goto at
au:
	cN = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[113])))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bh == 0 {
		goto av
	}
	cP = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, n, bg)
	a = m.M
	X = cP
aw:
	if X != 0 {
		goto ax
	}
	v = n
	w = 505
	goto c
av:
	cQ = m.Env.PyObject_GetAttr(m, n, bg)
	a = m.M
	X = cQ
	goto aw
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	goto f
}
func Fn5110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, bM, b, bN, bO, ah, bP, bQ, bR, ai, bS, I, bT, v, aj, ak int32
	var bU, bV, bW, al, n, bX, bY, J, K, am, an, ao, ap, aq, w, ar int32
	var r, as, l, at, au, av, aw, L, ax, ay, bZ, b0, c, az, N, aA int32
	var aB, aC, b1, O, b2, b3, b4, b5, b6, b7, aD, aE, b8, aF, aG, aH int32
	var aI, b9, ca, cb, cc, aJ, cd, ce, C, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, f, cs, P, ct, cu, cv, cw, cx, Q, aK int32
	var aL, cy, cz, cA, cB, cC, cD, R, aM, aN, d, cE, aO, cF, cG, cH int32
	var cI, cJ, cK, aP, aQ, cL, aR, aS, x, aT, aU, cM, aV, cN, aW, aX int32
	var cO, cP, D, aY, aZ, E, F, e, a0, a1, S, a2, a3, a4, a5, cQ int32
	var G, a6, a7, s, cR, y, T, cS, g, cT, h, cU, cV, cW, cX, a8 int32
	var cY, a9, U, ba, V, W, bb, bc, X, bd, cZ, z, be, Y, Z, bf int32
	var c0, bg, aa, t, c1, c2, c3, H, ab, bh, ac, bi, c4, bj, ad, bk int32
	var c5, bl, A, ae, c6, af, c7, i, bm, bn, c8, bo, j, bp, k, bq int32
	var br, bs, bt, B, bu, bv, bw, bx, o, p, q, by, bz, bA, bB, bC int32
	var bD, bE, c9, da, u, bF, bG, db, dc, bH, bI, bJ, bK, dd, bL int32
	_, _ = cr, cx
	ag = 0
	bM = m.G0
	b = bM - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bN {
	case 0:
		goto L
	case 1:
		goto M
	default:
		bL = ag
	}
N:
	m.G0 = b + 48
	return bL
v:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bL = dd
	goto N
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5014(m, l0)
	a = m.M
	goto v
b:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == 0 {
		goto h
	}
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if T != 0 {
		goto O
	}
	g = 0
P:
	cT = m.G22
	h = *(*int32)(unsafe.Add(a, uint32(cT)))
	if g == h {
		i = T
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto k
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cW&64 == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cX)+84))
	if -1 < a8 {
		goto w
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cY&64 == 0 {
		goto w
	}
	a9 = 1
	if g == h {
		z = a9
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if U == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 1 <= ba {
		goto S
	}
	be = 0
T:
	af = be
x:
	if af == 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+88))
	i = c7
Q:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bm
	if i != 0 {
		goto U
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+92))
	c8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	o = c8
	p = bm
	q = bo
e:
	if o == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if p == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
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
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bE + 51359
	c9 = m.G6
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	u = m.Env.PyObject_CallFunction(m, da, bE+30796, b)
	a = m.M
	if u != 0 {
		goto V
	}
	if i == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG == 0 {
		bJ = i
		goto y
	}
c:
	bK = m.G1
	Fn5005(m, bK+91195, s, bK+2519)
	a = m.M
	goto h
W:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
i:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		goto h
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a5 + 1
	goto h
p:
	bX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bY = m.G43
	if bX == bY {
		goto X
	}
	aq = b + 40
	w = n
	ar = -2147483648
	r = 0
Y:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	l = Fn5030(m, w, aq, ar)
	a = m.M
	if r == as {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	L = 82
	if l == 0 {
		s = L
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
Z:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	c = m.Env.PyObject_VectorcallMethod(m, b0, b+36, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto r
	}
	N = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		aB = N
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA
aa:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if c == 0 {
		s = L
		goto b
	}
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[115])))
	if O != b2 {
		goto ab
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b3 == 0 {
		goto ac
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+3668)
	a = m.M
	e = -1
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if e == 1 {
		goto W
	}
	if e != 0 {
		s = L
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto i
s:
	s = 82
	goto b
M:
	if l2 != 0 {
		goto i
	}
	goto s
L:
	bO = m.G5
	if l2 == bO {
		goto ad
	}
	ah = 80
	if l2 == 0 {
		s = ah
		goto b
	}
	bP = m.G1
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+79133)
	a = m.M
	s = ah
	goto b
ad:
	ai = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[116])))
	I = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[117])))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bS, I, bT)
	a = m.M
	if v == 0 {
		goto ae
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		n = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	n = v
	goto p
ae:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto af
	}
	bU = m.G11
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, ak, bV)
	a = m.M
	if bW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	al = Fn5046(m, I)
	a = m.M
	if al != 0 {
		n = al
		goto p
	}
	goto s
X:
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ag:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto B
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	aq = b + 36
	w = J
	ar = 1
	r = K
	goto Y
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if aH == 0 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		goto C
	}
	b9 = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = b9
t:
	if f != 0 {
		goto ai
	}
	Fn5111(m, c)
	a = m.M
	e = -1
	goto a
ac:
	b7 = m.G5
	aD = Fn5019(m, c, b7, b+44)
	a = m.M
	if aD != 1 {
		e = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	if aF == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if aG == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aG
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
j:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = F
	goto a
u:
	cE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[115])))
	if aO != cF {
		goto ak
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cG == 0 {
		goto al
	}
	cH = m.G1
	cI = m.G6
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+3668)
	a = m.M
	x = -1
E:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = x
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		E = d
		F = x
		goto j
	}
	e = x
	goto a
C:
	ca = m.G64
	if O != ca {
		goto F
	}
	cb = m.Env.PyGen_GetCode(m, c)
	a = m.M
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+25)))
	if cc&1 == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aJ {
		d = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
	d = c
	goto u
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[118])))
	C = m.Env.PyObject_VectorcallMethod(m, ce, b+36, int32(-2147483647), int32(0))
	a = m.M
	if C != 0 {
		f = C
		goto t
	}
	cf = m.G4
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_ExceptionMatches(m, cg)
	a = m.M
	if ch == 0 {
		f = C
		goto t
	}
	ci = m.G1
	cj = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[118])))
	cl = m.Env.PyObject_HasAttr(m, c, ck)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, cj)
	a = m.M
	if cl != 0 {
		f = C
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cn
	co = m.G1
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, co+51505, b+32)
	a = m.M
	e = -1
	goto a
ai:
	cs = m.Env.PyIter_Check(m, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cs != 0 {
		goto am
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = m.G1
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, cu+125133, b+16)
	a = m.M
	Q = -1
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		e = Q
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL == 0 {
		E = f
		F = Q
		goto j
	}
	e = Q
	goto a
am:
	cy = m.G65
	cz = m.G1
	if P == cy {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[115])))
	if P != cA {
		d = f
		goto u
	}
an:
	cB = m.G1
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+79260)
	a = m.M
	R = -1
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		e = R
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN == 0 {
		E = f
		F = R
		goto j
	}
	e = R
	goto a
ak:
	cM = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	aV = m.T0[cM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	if aV == 0 {
		goto ao
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cN)+40))
	if aW == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if aX == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aX
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
al:
	cK = m.G5
	aP = Fn5019(m, d, cK, b+44)
	a = m.M
	if aP != 1 {
		x = aP
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cL)+40))
	if aR == 0 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto E
ao:
	cO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = Fn5035(m, cO, b+44)
	a = m.M
	if cP != 0 {
		goto aq
	}
	D = 0
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		e = D
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		e = D
		goto a
	}
	E = d
	F = D
	goto j
aq:
	D = -1
	goto ar
O:
	cS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = cS
	goto P
k:
	c6 = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	af = c6
	goto x
w:
	if a8&67108864 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= Y {
		goto as
	}
	ae = 0
I:
	af = ae
	goto x
d:
	be = z
	goto T
R:
	X = g
at:
	if X == 0 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if bd != h {
		X = bd
		goto at
	}
	z = a9
	goto d
S:
	V = U + 16
	W = ba + -1
av:
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	bc = base.B2i32(bb == h)
	if bb == h {
		z = bc
		goto d
	}
	if W != 0 {
		V = V + 4
		W = W + -1
		goto av
	}
	z = bc
	goto d
au:
	cZ = m.G14
	z = base.B2i32(h == cZ)
	goto d
as:
	Z = h + 16
	bf = Y
aw:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g == c0 {
		goto ax
	}
	bg = bf + -1
	if bg != 0 {
		Z = Z + 4
		bf = bg
		goto aw
	}
	aa = 0
ay:
	t = *(*int32)(unsafe.Add(a, uint32(h+16+aa<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto f
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if c3&64 == 0 {
		goto f
	}
	H = 1
	if g == t {
		A = H
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if ab == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bh < 1 {
		goto f
	}
	ac = ab + 16
	bi = bh
aA:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c4 == t {
		A = H
		goto g
	}
	bj = bi + -1
	if bj == 0 {
		goto f
	}
	ac = ac + 4
	bi = bj
	goto aA
ax:
	ae = 1
	goto I
g:
	ae = A
	goto I
aB:
	A = 0
	goto g
f:
	bl = aa + 1
	if bl != Y {
		aa = bl
		goto ay
	}
	goto aB
az:
	ad = g
aC:
	if ad == 0 {
		goto aD
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if bk != t {
		ad = bk
		goto aC
	}
	A = H
	goto g
aD:
	c5 = m.G14
	if t == c5 {
		A = H
		goto g
	}
	goto f
U:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
aE:
	k = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if k == 0 {
		goto J
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
J:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(y)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = i
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if k == 0 {
		o = B
		p = j
		q = 0
		goto e
	}
aH:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		o = B
		p = j
		q = k
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		o = B
		p = j
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = B
	p = j
	q = k
	goto e
K:
	if k != 0 {
		goto aH
	}
	o = B
	p = j
	q = 0
	goto e
y:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto c
V:
	m.Env.PyException_SetCause(m, u, i)
	a = m.M
	db = m.G6
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetObject(m, dc, u)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	if bI != 0 {
		goto c
	}
	bJ = u
	goto y
}
func Fn5491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, bC, b, c, bD, bE, P, ab, bF, bG, bH, j, ac, bI, bJ, h int32
	var ad, bK, bL, e, ae, af, ag, ah, ai, aj, bM, ak, al, k, bN, am int32
	var an, bO, bP, ao, ap, aq, ar, as, f, bQ, at, au, l, av, aw, ax int32
	var F, bR, ay, n, bS, G, Q, az, aA, aB, aC, r, v, aD, aE, R int32
	var w, aF, aG, aH, aI, aJ, aK, aL, aM, aN, bT, S, o, bU, aO, T int32
	var aP, U, aQ, bV, x, y, z, p, aR, aS, bW, bX, A, aT, aU, aV int32
	var aW, aX, aY, V, aZ, a0, B, C, i, D, a1, a2, a3, a4, a5, a6 int32
	var bY, a7, bZ, a8, b0, H, a9, ba, I, J, s, K, bb, b1, b2, b3 int32
	var E, g, bc, bd, be, bf, b4, b5, b6, b7, b8, W, bg, bh, b9, ca int32
	var cb, cc, X, cd, ce, bi, cf, cg, ch, ci, t, bj, bk, bl, bm, cj int32
	var ck, Y, Z, bn, bo, cl, aa, cm, cn, bp, bq, co, q, d, L, br int32
	var bs, bt, bu, N, bv, bw, O, bx, by, cp, bz, cq, bA int32
	var bB int64
	u = 0
	bC = m.G0
	b = bC - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bD {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bA = u
	}
L:
	m.G0 = b + 32
	return bA
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = cq
	goto L
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5265(m, l0)
	a = m.M
	goto s
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	if d == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if O == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == 0 {
		goto c
	}
	bz = m.G1
	Fn5480(m)
	a = m.M
	Fn5252(m, bz+10451, q, bz+2253)
	a = m.M
	goto c
d:
	q = 138
	d = 0
	goto a
b:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		goto c
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = bq + 1
	goto c
M:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5209(m, cl)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5209(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5209(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn5492(m, l1, I, J, K)
	a = m.M
	goto b
i:
	Y = 0
	Z = 138
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		q = Z
		d = Y
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		q = Z
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = Z
	d = Y
	goto a
N:
	cj = m.G4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetObject(m, ck, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto i
j:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if t == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
O:
	cd = m.G1
	ce = m.Env.Py_EnterRecursiveCall(m, cd+19531)
	a = m.M
	if ce != 0 {
		goto u
	}
	bi = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, i, a7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bi != 0 {
		t = bi
		goto j
	}
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf != 0 {
		goto u
	}
	cg = m.G1
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetString(m, ci, cg+56327)
	a = m.M
u:
	t = 0
	goto j
k:
	bb = m.G1
	Fn5252(m, bb+10417, 139, bb+2253)
	a = m.M
	Fn5481(m, l1, b+24, b+20, b+16)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	E = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if E == 0 {
		goto l
	}
	g = Fn5287(m, s, E, 0)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if g == 0 {
		goto l
	}
	b4 = m.G31
	if g == b4 {
		goto x
	}
	b5 = m.G30
	if g == b5 {
		goto x
	}
	b6 = m.G5
	if g != b6 {
		goto P
	}
x:
	b7 = m.G31
	W = base.B2i32(g == b7)
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto y
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if W < 0 {
		goto l
	}
	if W != 0 {
		goto M
	}
	b9 = m.Env.PyThreadState_Get(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5281(m, b9, ca, cb, cc)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
l:
	Fn5492(m, l1, I, J, K)
	a = m.M
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
z:
	if B == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if i == 0 {
		goto b
	}
	bY = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[119])))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(bZ)+64))
	if a8 != 0 {
		goto O
	}
	b0 = m.Env.PyObject_Call(m, i, a7, int32(0))
	a = m.M
	t = b0
	goto j
q:
	bQ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	l = m.Env.X_PyType_Lookup(m, at, au)
	a = m.M
	if l == 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+136))
	if aw != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ay = av
	n = l
U:
	bS = m.G43
	if ay == bS {
		goto V
	}
	r = 0
	v = n
	aD = b + 8
	aE = -2147483648
W:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	w = Fn5244(m, v, aD, aE, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if r == R {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	if w == aJ {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	S = bT
X:
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	if o == 0 {
		goto Y
	}
	bU = m.G5
	if o != bU {
		goto Z
	}
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aO != 0 {
		S = aO
		goto X
	}
	T = 0
	x = T
	y = T
	z = T
aa:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
ab:
	aS = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	A = m.Env.PyObject_VectorcallMethod(m, bX, b+4, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	if A == aV {
		I = x
		J = y
		s = f
		K = z
		goto k
	}
	aW = Fn5488(m, l0, A, b+28)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aW == 1 {
		goto R
	}
	if aW != 0 {
		I = x
		J = y
		s = f
		K = z
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = x
	C = y
	i = f
	D = z
	goto z
K:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bB
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bB
	if l2 != 0 {
		B = ap
		C = as
		i = aq
		D = ar
		goto z
	}
	I = ap
	J = as
	s = aq
	K = ar
	goto k
J:
	bE = m.G5
	if l2 == bE {
		goto ac
	}
	P = 0
	ab = 129
	if l2 == P {
		q = ab
		d = P
		goto a
	}
	bF = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+79133)
	a = m.M
	q = ab
	d = P
	goto a
ac:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
ad:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	bJ = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		aj = j
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
af:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[124])))
	e = m.Env.PyObject_VectorcallMethod(m, bL, b+4, int32(-2147483647), h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto G
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto H
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	if e != 0 {
		goto ag
	}
	aj = ai
ae:
	q = 138
	d = aj
	goto a
ag:
	bM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[125])))
	k = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if k == 0 {
		goto ah
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bN)+136))
	if am != 0 {
		goto ai
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		f = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	f = k
	goto q
ai:
	ao = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, k, e, ak)
	a = m.M
	if ao != 0 {
		f = ao
		goto q
	}
	goto d
ah:
	bO = m.G4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetObject(m, bP, al)
	a = m.M
	goto d
S:
	F = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, l, e, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if F == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ay = bR
	n = F
	goto U
V:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto I
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	r = Q
	v = G
	aD = b + 4
	aE = 1
	goto W
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aP + 1
al:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ + 1
am:
	bV = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	x = U
	y = o
	z = bV
	goto aa
P:
	b8 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	W = b8
	goto Q
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bM, b, P, bN, Q, R, aj, v, bO, bP, g, bQ, ak, bR, al int32
	var S, am, bS, w, an, T, ao, bT, ap, bU, aq, U, ar, bV, as, bW int32
	var at, V, au, bX, av, bY, aw, W, ax, X, ay, az, Y, x, bZ, y int32
	var aA, b0, z, b1, aB, b2, b3, b4, aC, b5, aD, aE, h, b6, aF, aG int32
	var b7, b8, b9, aH, aI, A, aJ, aK, B, aL, aM, C, aN, aO, D, aP int32
	var aQ, aR, E, n, F, G, H, ca, aS, cb, Z, cc, o, aT, aU, cd int32
	var ce, cf, aV, cg, ch, aW, ci, cj, I, ck, cl, p, aa, aX, aY, aZ int32
	var cm, ab, cn, q, a0, a1, co, cp, cq, a2, d, cr, cs, ac, ad, a3 int32
	var a4, a5, a6, i, r, a7, a8, f, a9, ba, bb, bc, bd, ct, cu, ae int32
	var af, be, bf, bg, bh, s, j, bi, bj, bk, bl, bm, bn, bo, e, cv int32
	var cw, ag, ah, bp, bq, br, bs, k, t, bt, bu, bv, bw, bx, by, bz int32
	var c, bA, l, J, bB, bC, K, bD, bE, L, bF, bG, N, bH, bI, O int32
	var bJ, bK, u int32
	var bL, cx, cy int64
	_ = b9
	ai = 0
	bM = m.G0
	b = bM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	P = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cx = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == ai {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q <= -1 {
		goto b
	}
	if Q == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83077
	b6 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	if -1 < l2 {
		goto H
	}
	aF = h + 7330
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if -1 < l2 {
		goto J
	}
	aG = h + 30796
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, h+124823, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if A == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if C == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	aR = m.G1
	Fn6820(m, aR+83061, 296, aR+1532)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
h:
	ca = m.G5
	if n != ca {
		goto L
	}
	aS = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[130])))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[131])))
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cb, Z, cc)
	a = m.M
	if o == 0 {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		e = o
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	e = o
s:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = m.G43
	if cv == cw {
		goto N
	}
	k = 0
	t = e
	bt = b + 64 | 4
	bu = -2147483644
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bv = Fn6812(m, t, bt, bu)
	a = m.M
	if k == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if bv != 0 {
		l = bv
		goto u
	}
	c = 319
a:
	bA = m.G1
	Fn6820(m, bA+83061, c, bA+1532)
	a = m.M
	l = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if N == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if O == 0 {
		u = l
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		u = l
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		u = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	u = l
	goto c
P:
	if g == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
q:
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto G
	}
r:
	v = 0
	bO = m.G1
	bP = Fn6957(m, l3, l1+l2<<2, b+64, v, b+32|4, v, Q, bO+83077, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bP < v {
		goto P
	}
	if g != 0 {
		S = g
		goto S
	}
	bQ = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ak {
		goto T
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ak + 1
T:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	S = al
S:
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if am != 0 {
		T = am
		goto U
	}
	bS = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[129])))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	T = w
U:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao != 0 {
		U = ao
		goto W
	}
	bT = m.G30
	ap = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ap {
		goto X
	}
	bU = m.G30
	*(*int32)(unsafe.Add(a, uint32(bU))) = ap + 1
X:
	aq = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	U = aq
W:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar != 0 {
		V = ar
		goto Y
	}
	bV = m.G30
	as = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < as {
		goto Z
	}
	bW = m.G30
	*(*int32)(unsafe.Add(a, uint32(bW))) = as + 1
Z:
	at = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	V = at
Y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au != 0 {
		E = T
		n = S
		F = V
		G = au
		H = U
		goto h
	}
	bX = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < av {
		goto aa
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = av + 1
aa:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	E = T
	n = S
	F = V
	G = aw
	H = U
	goto h
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	bZ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[129])))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	b0 = m.G30
	z = *(*int32)(unsafe.Add(a, uint32(b0)))
	if z < 1073741824 {
		goto ad
	}
	b1 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
v:
	b3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	b4 = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aC {
		goto ae
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aC + 1
ae:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = m.G30
	E = y
	n = x
	F = aE
	G = aD
	H = aE
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
	x = Y
	goto n
Q:
	X = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		x = X
		goto n
	}
	az = ay
	Y = X
	goto w
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if ax < 1073741824 {
		az = ax
		Y = W
		goto w
	}
	x = W
	goto n
ad:
	aB = m.G30
	*(*int32)(unsafe.Add(a, uint32(aB))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	if z == 1073741823 {
		goto v
	}
	b2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b2))) = z + 2
	goto v
H:
	aF = h + 6360
	goto I
J:
	aG = h + 125401
	goto K
L:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if ch != 0 {
		goto af
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	I = 322
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	p = Fn6812(m, cl, b+68, -2147483647)
	a = m.M
	if p == aW {
		c = I
		goto a
	}
	aa = 0
	Fn6855(m, p, aa, aa, aa)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		c = I
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = I
	goto a
M:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto x
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aU, ce)
	a = m.M
	if cf != 0 {
		goto ag
	}
	c = 319
	goto a
x:
	aV = Fn6823(m, Z)
	a = m.M
	if aV != 0 {
		e = aV
		goto s
	}
	c = 319
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
af:
	aZ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[130])))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[131])))
	cn = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ab, cn)
	a = m.M
	if q == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		d = q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
	d = q
y:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G43
	if cr == cs {
		goto ai
	}
	i = 0
	r = d
	a7 = b + 64 | 4
	a8 = -2147483644
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	f = Fn6812(m, r, a7, a8)
	a = m.M
	if i == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bd = 324
	if f == 0 {
		c = bd
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = m.G43
	if ct == cu {
		goto ak
	}
	s = f
	j = 0
	bi = b + 68
	bj = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bk = Fn6812(m, s, bi, bj)
	a = m.M
	if j == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if bk != 0 {
		l = bk
		goto u
	}
	c = bd
	goto a
ah:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto B
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, a1, cp)
	a = m.M
	if cq != 0 {
		goto am
	}
	c = 324
	goto a
B:
	a2 = Fn6823(m, ab)
	a = m.M
	if a2 != 0 {
		d = a2
		goto y
	}
	c = 324
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ai:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4 + 1
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	i = ad
	r = ac
	a7 = b + 64
	a8 = 5
	goto aj
ak:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = be + 1
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bf + 1
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	s = ae
	j = af
	bi = b + 64
	bj = 2
	goto al
N:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
as:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	k = ah
	t = ag
	bt = b + 64
	bu = 5
	goto O
}
func Fn7574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bI, b, bJ, B, ar, Q, as, bK, bL, bM, bN, bO, C, bP, bQ int32
	var bR, R, at, S, au, bS, T, bT, w, av, D, bU, bV, bW, aw, bX int32
	var bY, bZ, ax, U, f, b0, b1, E, F, ay, az, aA, aB, s, aC, x int32
	var aD, aE, g, aF, aG, V, aH, aI, aJ, W, X, aK, b2, aL, b3, aM int32
	var b4, b5, c, Y, aN, aO, t, b6, Z, l, b7, aP, aa, aQ, ab, aR int32
	var b8, n, G, o, aS, b9, ac, ca, y, aT, aU, cb, cc, cd, aV, ad int32
	var aW, e, aX, aY, aZ, a0, ce, cf, cg, ch, p, a1, a2, a3, H, ae int32
	var a4, a5, a6, a7, I, a8, a9, af, z, ci, cj, ck, ba, ag, d, bb int32
	var cl, cm, u, cn, bc, bd, be, ah, bf, bg, ai, bh, bi, aj, bj, bk int32
	var ak, bl, bm, bn, al, am, an, J, h, v, ao, K, bo, bp, L, bq int32
	var br, N, bs, bt, bu, bv, bw, bx, by, ap, i, j, k, bz, bA, q int32
	var r, bB, bC, O, bD, bE, P, bF, bG, bH, A int32
	var co int64
	_, _ = bR, bW
	aq = 0
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	bJ = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	if l3 == aq {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto q
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 24311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125401
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, D+124823, b)
	a = m.M
a:
	bH = m.G1
	Fn7445(m, bH+24289, 151, bH+2426)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
d:
	if q == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		A = r
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		A = r
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		A = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = r
	goto c
b:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		q = j
		r = k
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		q = j
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = j
	r = k
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	by = m.G1
	Fn7445(m, by+24289, ao, by+2426)
	a = m.M
	ap = 0
	if J == ap {
		q = h
		r = ap
		goto d
	}
	i = J
	j = h
	k = ap
	goto b
L:
	b2 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[134])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aM == 0 {
		goto M
	}
	b4 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, g, aL)
	a = m.M
	c = b4
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Y = 0
	if c == Y {
		J = Y
		h = Y
		v = V
		ao = aJ
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	Z = b6
O:
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l == 0 {
		goto P
	}
	b7 = m.G5
	if l != b7 {
		goto Q
	}
P:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aP != 0 {
		Z = aP
		goto O
	}
	aa = 0
	n = aa
	G = aa
	o = aa
R:
	aS = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[135])))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[136])))
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ac, ca)
	a = m.M
	if y == 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	e = y
U:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if aZ == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto t
	}
	ce = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	p = ce
u:
	if p != 0 {
		goto V
	}
	af = e
v:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	Fn7422(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	ci = m.G54
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn7575(m, t, cj)
	a = m.M
	if ck != 0 {
		goto W
	}
	bn = 155
X:
	al = 0
	am = z
	an = bn
w:
	Fn7576(m, t, n, G, o)
	a = m.M
	J = c
	h = al
	v = am
	ao = an
	goto f
l:
	aK = 0
	J = aK
	h = aK
	v = W
	ao = X
	goto f
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = m.G43
	if b0 == b1 {
		goto Y
	}
	s = 0
	aC = b + 60
	x = f
	aD = -2147483648
Z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	g = Fn7436(m, x, aC, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if s == aE {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aJ = 153
	if g != 0 {
		goto L
	}
	W = V
	X = aJ
	goto l
aa:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto z
	}
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aw, bY)
	a = m.M
	if bZ != 0 {
		goto ab
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	W = ax
	X = 153
	goto l
n:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	au = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[135])))
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[137])))
	bT = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bS, T, bT)
	a = m.M
	if w == S {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	f = w
	goto x
q:
	if l2 != 1 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto n
I:
	bM = m.G1
	bN = Fn7566(m, l3, ar, b+56, b+52, l2, B, bM+24311)
	a = m.M
	if bN < 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bO != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 24311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125401
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, C+124823, b+32)
	a = m.M
	goto a
J:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	bK = m.G1
	bL = Fn7566(m, l3, ar, b+56, b+52, l2, B, bK+24311)
	a = m.M
	if 0 <= bL {
		goto n
	}
	goto r
z:
	U = Fn7448(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	if U != 0 {
		f = U
		goto x
	}
	W = 0
	X = 153
	goto l
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Y:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay + 1
af:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	s = E
	aC = b + 56
	x = F
	aD = 1
	goto Z
M:
	b5 = m.Env.PyObject_GetAttr(m, g, aL)
	a = m.M
	c = b5
	goto N
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
ai:
	b8 = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = ab
	G = l
	o = b8
	goto R
S:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto B
	}
	cb = m.G11
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aU, cc)
	a = m.M
	if cd != 0 {
		goto aj
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	af = aV
	goto v
B:
	ad = Fn7448(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	aW = 0
	if ad == aW {
		af = aW
		goto v
	}
	e = ad
	goto U
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
t:
	if aY == 0 {
		goto ak
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cf != 0 {
		cg = Fn7453(m, e, c)
		a = m.M
		p = cg
		goto u
	}
ak:
	ch = Fn7454(m, e, c)
	a = m.M
	p = ch
	goto u
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = G
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	if H == ae {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	I = 0
	if o == 0 {
		i = c
		j = I
		k = p
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(a8 <= 1073741823) {
		i = c
		j = I
		k = p
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		i = c
		j = I
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = c
	j = I
	k = p
	goto b
W:
	ba = m.G1
	Fn7445(m, ba+24289, 155, ba+2426)
	a = m.M
	Fn7556(m, t, b+76, b+68, b+72)
	a = m.M
	ag = 157
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		bn = ag
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
al:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[136])))
	u = Fn7435(m, cm)
	a = m.M
	if u == 0 {
		al = d
		am = z
		an = ag
		goto w
	}
	cn = m.Env.PyObject_SetItem(m, u, c, d)
	a = m.M
	if !(0 <= cn) {
		al = d
		am = u
		an = ag
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto E
	}
	ah = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		bg = ah
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf
am:
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
E:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn7576(m, t, n, G, o)
	a = m.M
	i = c
	j = d
	k = d
	goto b
}
func Fn9617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bq, b, T, U, g, V, G, H, W, I, X, Y, Z, br, aa int32
	var bs, ab, bt, ac, bu, ad, q, ae, J, K, af, bv, ag, ah, L, j int32
	var k, bw, bx, by, bz, ai, N, aj, O, ak, bA, al, bB, am, r, c int32
	var an, ao, ap, bC, bD, s, aq, ar, t, bE, bF, bG, as, at, bH, au int32
	var bI, av, bJ, bK, e, bL, bM, bN, bO, aw, ax, ay, az, aA, aB, aC int32
	var bP, bQ, u, aD, aE, aF, aG, aH, aI, bR, bS, v, aJ, aK, aL, aM int32
	var aN, bT, bU, d, aO, aP, bV, aQ, bW, aR, bX, bY, f, bZ, b0, b1 int32
	var b2, aS, aT, aU, aV, b3, aW, b4, aX, b5, b6, i, b7, aY, aZ, a0 int32
	var a1, a2, a3, P, w, l, a4, a5, a6, Q, b8, R, S, x, a7, n int32
	var a8, h, y, a9, ba, z, bb, bc, A, bd, be, bf, bg, o, B, b9 int32
	var ca, cb, C, bh, bi, D, bj, bk, E, bl, bm, bn, bo, bp, p int32
	var cc, cd int64
	_, _ = bG, cb
	F = 0
	bq = m.G0
	b = bq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = 2
	if T < l2 {
		goto E
	}
	U = T
F:
	g = m.Env.PyTuple_FromArray(m, l1+8, U+-2)
	a = m.M
	if g == 0 {
		p = F
		goto c
	}
	V = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto p
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
G:
	Y = 2
	if l2 < Y {
		goto K
	}
	Z = Y
L:
	br = m.G1
	aa = 0
	bs = Fn9492(m, l3, l1+l2<<2, b+80, 0, b+64, Z, G, br+49843, aa)
	a = m.M
	if bs < aa {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		q = ab
		goto M
	}
	bt = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ac {
		goto N
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ac + 1
N:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	q = ad
M:
	if 1 < l2 {
		r = q
		goto d
	}
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto O
	}
	J = b + 64 + l2<<2
	K = l2
	af = ae
P:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if bv == 0 {
		o = K
		goto e
	}
	ag = K + 1
	ah = af + -1
	if ah != 0 {
		J = J + 4
		K = ag
		af = ah
		goto P
	}
	L = ag
O:
	if uint32(l2+1) < 3 {
		r = q
		goto d
	}
	j = b + 64 + L<<2
	k = L
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if bw == 0 {
		o = k
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bx != 0 {
		goto R
	}
	o = k + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 49843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30796
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, B+124823, b+32)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bp = m.G1
	Fn9193(m, bp+49809, 822, bp+967)
	a = m.M
	p = F
c:
	m.G0 = b + 96
	return p
E:
	U = l2
	goto F
S:
	o = k + 2
	goto e
T:
	o = k + 3
	goto e
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bf {
		p = h
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = h
	goto c
b:
	a8 = m.G1
	Fn9193(m, a8+49809, n, a8+967)
	a = m.M
	h = 0
	goto a
U:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[140])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto V
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	e = bJ
W:
	if e != 0 {
		goto X
	}
	n = 833
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, t+124823, b)
	a = m.M
	goto f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bD, b+80, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if s != 0 {
		goto U
	}
	n = 832
	goto b
o:
	if l2 < 2 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	bA = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < al {
		goto ac
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	r = am
	goto d
K:
	Z = l2
	goto L
R:
	by = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if by == 0 {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bz == 0 {
		goto T
	}
	ai = k + 4
	if ai != 2 {
		j = j + 16
		k = ai
		goto Q
	}
	r = q
	goto d
V:
	bK = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	e = bK
	goto W
X:
	bL = m.G31
	if e == bL {
		goto t
	}
	bM = m.G30
	if e == bM {
		goto t
	}
	bN = m.G5
	if e != bN {
		goto ad
	}
t:
	bO = m.G31
	ay = base.B2i32(e == bO)
ae:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ay == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
af:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bQ, b+80, int32(-2147483647), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if u != 0 {
		goto ag
	}
	n = 834
	goto b
w:
	if 1073741823 < R {
		h = x
		goto a
	}
	a7 = R + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a7
	if a7 != 0 {
		h = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = x
	goto a
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = b8
	S = Q
	x = 0
	goto w
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a6 = m.G1
	Fn9193(m, a6+49809, P, a6+967)
	a = m.M
	if w != 0 {
		Q = w
		goto x
	}
	h = 0
	goto a
ad:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aw <= ax {
		ay = ax
		goto ae
	}
	P = 833
	w = aw
	l = e
	goto n
g:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bU, b+80, int32(-2147483644), int32(0))
	a = m.M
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
	if d != 0 {
		goto ai
	}
	n = 836
	goto b
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	aI = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bS, b+80, int32(-2147483645), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if v == 0 {
		n = 835
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto g
ai:
	bV = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[146])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aR == 0 {
		goto ak
	}
	bX = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	f = bX
al:
	if f != 0 {
		goto am
	}
	a2 = 837
an:
	a3 = m.G1
	Fn9193(m, a3+49809, a2, a3+967)
	a = m.M
	Q = d
	goto x
ak:
	bY = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	f = bY
	goto al
am:
	bZ = m.G31
	if f == bZ {
		goto C
	}
	b0 = m.G30
	if f == b0 {
		goto C
	}
	b1 = m.G5
	if f != b1 {
		goto ao
	}
C:
	b2 = m.G31
	aT = base.B2i32(f == b2)
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if aT == 0 {
		goto h
	}
	b3 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[146])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aX == 0 {
		goto aq
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	i = b5
ar:
	if i != 0 {
		goto as
	}
	a2 = 838
	goto an
ao:
	aS = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ap
	}
	P = 837
	w = d
	l = f
	goto n
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 <= 1073741823 {
		goto at
	}
	h = d
	goto a
aq:
	b6 = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	i = b6
	goto ar
as:
	b7 = Fn9572(m, i)
	a = m.M
	if !(0 <= b7) {
		P = 838
		w = d
		l = i
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto h
at:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	R = a1
	S = d
	x = d
	goto w
}
func Fn9676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, o, bB, R, S, ai, T, aj, U, ak, V, al, W, bC, bD int32
	var am, bE, an, bF, ao, i, ap, bG, aq, bH, ar, j, as, bI, at, bJ int32
	var au, k, av, bK, aw, bL, ax, l, bM, X, bN, Y, bO, Z, bP, aa int32
	var ay, ab, az, ac, aA, ad, aB, bQ, aC, bR, bS, bT, n, bU, aD, bV int32
	var aE, bW, s, bX, t, bY, bZ, b0, d, e, f, g, aF, u, ae, af int32
	var ag, ah, aG, b1, aH, aI, v, b2, b3, aJ, aK, aL, aM, c, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, b4, p, b5, b6, b7, b8, b9, w, aV, aW int32
	var q, aX, aY, aZ, a0, a1, a2, h, x, a3, a4, y, a5, a6, z, a7 int32
	var a8, A, a9, ba, B, bb, bc, C, bd, be, D, bf, bg, E, bh, bi int32
	var F, G, ca, cb, cc, H, bj, bk, I, bl, bm, J, bn, bo, K, bp int32
	var bq, L, br, bs, N, bt, bu, O, bv, bw, P, bx, by, bz, r int32
	var Q, cd, ce, cf, cg int64
	_, _, _ = b0, b2, cc
	bA = m.G0
	b = bA - 144
	m.G0 = b
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	o = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	cd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	if l3 == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 25900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+124823, b)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if N == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if O == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	bz = m.G1
	Fn9193(m, bz+25866, 1326, bz+967)
	a = m.M
	r = 0
c:
	m.G0 = b + 144
	return r
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 25900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30796
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, G+124823, b+32)
	a = m.M
	goto f
a:
	aF = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[152])))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[153])))
	if aG < 1 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b1 != 80 {
		goto A
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[153]))) = aI
	v = *(*int32)(unsafe.Add(a, uint32(aH+981428+aI<<2)+uint32(_consts[154])))
	base.MemoryFill(m, v, int32(0), int32(80))
	b2 = m.Env.PyObject_Init(m, v, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
N:
	b4 = m.G2
	p = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	w = Fn9518(m, b5, b4+5789, b6, c, b7, b8, b9)
	a = m.M
	if w == 0 {
		q = c
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		h = w
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW == 0 {
		a1 = w
		a2 = c
		goto B
	}
	h = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto u
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		r = h
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		r = h
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		r = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	r = h
	goto c
v:
	if l2 != 4 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	bQ = m.G30
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aC {
		goto S
	}
	bR = m.G30
	*(*int32)(unsafe.Add(a, uint32(bR))) = aC + 1
S:
	bS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bT)))
	if n < 1073741824 {
		goto T
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
U:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bV
C:
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	bX = m.G30
	d = s
	e = bX
	f = s
	g = s
	goto a
w:
	W = 0
	bC = m.G1
	bD = Fn9492(m, l3, l1+l2<<2, b+64, W, b+112, l2, R, bC+25900, W)
	a = m.M
	if bD < W {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if am != 0 {
		i = am
		goto V
	}
	bE = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < an {
		goto W
	}
	bF = m.G30
	*(*int32)(unsafe.Add(a, uint32(bF))) = an + 1
W:
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	i = ao
V:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		j = ap
		goto X
	}
	bG = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aq {
		goto Y
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	j = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if as != 0 {
		k = as
		goto Z
	}
	bI = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < at {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	k = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av != 0 {
		l = av
		goto ab
	}
	bK = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aw {
		goto ac
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	l = ax
ab:
	if 3 < uint32(l2) {
		d = l
		e = i
		f = j
		g = k
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bM != 0 {
		goto ad
	}
	F = l2
	goto d
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto w
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	goto y
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	goto z
ad:
	X = l2 + 1
	if X == 4 {
		d = l
		e = i
		f = j
		g = k
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+112+X<<2)))
	if bN == 0 {
		F = X
		goto d
	}
	Y = l2 + 2
	if Y == 4 {
		d = l
		e = i
		f = j
		g = k
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+112+Y<<2)))
	if bO == 0 {
		F = Y
		goto d
	}
	Z = l2 + 3
	if Z == 4 {
		d = l
		e = i
		f = j
		g = k
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+112+Z<<2)))
	if bP == 0 {
		F = Z
		goto d
	}
	d = l
	e = i
	f = j
	g = k
	goto a
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	if 1073741821 < n {
		goto C
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = n + 3
	goto C
T:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	if n != 1073741823 {
		goto ai
	}
	goto U
B:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	h = a1
	goto e
n:
	aX = m.G1
	Fn9193(m, aX+25866, 1326, aX+967)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		h = 0
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	a0 = 0
	if aZ != 0 {
		h = a0
		goto e
	}
	a1 = a0
	a2 = q
	goto B
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	aJ = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if aJ != 0 {
		c = aJ
		goto F
	}
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		q = aK
		goto n
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	q = aM
	goto n
}
func Fn9688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, bW, b, c, bX, bY, aq, bZ, b0, b1, ar, as, at, au, b2, b3 int32
	var b4, b5, b6, b7, b8, d, av, b9, ca, aw, ax, K, ay, cb, az, T int32
	var aA, aB, y, cc, cd, ce, cf, U, aC, aD, aE, aF, cg, ch, ci, aG int32
	var L, aH, V, aI, aJ, W, aK, z, A, aL, aM, h, X, aN, aO, cj int32
	var Y, p, B, ck, cl, aP, aQ, aR, aS, aT, C, D, aU, cm, Z, cn int32
	var E, aV, aW, co, cp, cq, aX, aY, e, x, N, f, aZ, aa, a0, cr int32
	var a1, ab, a2, cs, a3, ac, a4, ct, a5, ad, a6, cu, a7, ae, a8, cv int32
	var a9, ba, bb, bc, bd, cw, cx, cy, cz, cA, cB, cC, i, cD, cE, be int32
	var bf, bg, cF, O, af, bh, q, r, bi, bj, bk, bl, cG, bm, cH, cI int32
	var ag, bn, cJ, cK, cL, cM, ah, bo, ai, bp, bq, br, bs, cN, aj, ak int32
	var bt, cO, bu, cP, s, bv, cQ, cR, cS, cT, cU, cV, cW, t, bw, cX int32
	var cY, F, bx, by, bz, bA, bB, bC, bD, bE, al, j, k, l, n, o int32
	var bF, bG, bH, bI, bJ, bK, bL, cZ, bM, bN, c0, c1, c2, am, an, ao int32
	var G, H, I, J, P, Q, R, S, bO, bP, u, v, w, bQ, bR, bS int32
	var bT, g, c3, bU, c4, bV int32
	_, _, _, _, _ = b6, cf, ci, cA, c2
	ap = 0
	bW = m.G0
	b = bW - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bX {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bV = ap
	}
H:
	m.G0 = b + 112
	return bV
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = c4
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto l
a:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c3 == 0 {
		goto c
	}
	bU = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, bU+87938, g, bU+967)
	a = m.M
	goto c
d:
	if v == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if w == 0 {
		g = u
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		g = u
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		g = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = u
	goto a
m:
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		u = Q
		v = R
		w = S
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		u = Q
		v = R
		w = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	u = Q
	v = R
	w = S
	goto d
e:
	if G == 0 {
		u = H
		v = I
		w = J
		goto d
	}
	P = G
	Q = H
	R = I
	S = J
	goto m
h:
	G = am
	H = an
	I = ao
	J = 0
	goto e
n:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bK = 1523
	bL = 0
	cZ = Fn9576(m)
	a = m.M
	if cZ != 0 {
		am = p
		an = bK
		ao = bL
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bM = m.G1
	if p != 0 {
		goto I
	}
	bN = 30796
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM + bN
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, bM+60307, b+64)
	a = m.M
	am = p
	an = bK
	ao = bL
	goto h
b:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		G = j
		H = l
		I = n
		J = o
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		G = j
		H = l
		I = n
		J = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	G = j
	H = l
	I = n
	J = o
	goto e
i:
	x = 1524
	N = 0
	f = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if f != 0 {
		goto K
	}
	aZ = 0
	j = aZ
	k = e
	l = x
	n = aZ
	o = N
	goto b
G:
	if l2 != 0 {
		goto L
	}
	g = 1529
	goto a
F:
	bY = m.G5
	if l2 == bY {
		goto M
	}
	aq = 1520
	if l2 == 0 {
		g = aq
		goto a
	}
	bZ = m.G1
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+79133)
	a = m.M
	g = aq
	goto a
M:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+56))
	if at == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au != 0 {
		goto O
	}
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = m.G1
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, b3+82676, b)
	a = m.M
	g = 1523
	goto a
O:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[160])))
	d = m.T0[au].(func(*base.Module, int32, int32) int32)(m, ar, b8)
	a = m.M
	if d == 0 {
		g = 1523
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = m.G21
	if av == b9 {
		goto P
	}
	ca = m.G20
	if av != ca {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aw != 2 {
		y = aw
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		az = ax
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = cb
R:
	T = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if aA <= 1073741823 {
		aJ = K
		W = T
		aK = aA
		goto q
	}
	z = K
	A = T
r:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		C = z
		D = A
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM == 0 {
		aR = z
		aS = d
		aT = A
		goto s
	}
	C = z
	D = A
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	aU = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[161])))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[162])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cm, Z, cn)
	a = m.M
	if E == 0 {
		goto S
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		e = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aV + 1
	e = E
	goto i
s:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	C = aR
	D = aT
	goto f
T:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	p = m.T0[Y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto U
	}
	bH = 0
	goto n
u:
	X = 0
	j = X
	k = d
	l = 1523
	n = X
	o = X
	goto b
Q:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto T
	}
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(W))) = aK + 1
	z = aJ
	A = W
	goto r
V:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
W:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aI {
		z = L
		A = V
		goto r
	}
	aJ = L
	W = V
	aK = aI
	goto q
p:
	if y < 3 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cc = m.G1
	cd = m.G25
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+124907, b+32)
	a = m.M
	goto u
P:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB == 2 {
		goto V
	}
	y = aB
	goto p
X:
	U = 0
	aC = 1523
	if !(U <= y) {
		aD = 0
		j = U
		k = d
		l = aC
		n = aD
		o = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	aE = m.G1
	if y == 1 {
		goto Y
	}
	aF = 30796
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + aF
	cg = m.G25
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aE+60307, b+48)
	a = m.M
	aG = 0
	j = U
	k = d
	l = aC
	n = aG
	o = aG
	goto b
Y:
	aF = 125401
	goto Z
U:
	B = m.T0[Y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if B == 0 {
		bH = 1
		goto n
	}
	ck = m.T0[Y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cl = Fn9579(m, ck, 2)
	a = m.M
	if !(0 <= cl) {
		P = p
		Q = 1523
		R = B
		S = h
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		C = p
		D = B
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		C = p
		D = B
		goto f
	}
	aR = p
	aS = h
	aT = B
	goto s
S:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto v
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aW, cp)
	a = m.M
	if cq != 0 {
		goto aa
	}
	g = 1524
	goto a
v:
	aX = Fn9213(m, Z)
	a = m.M
	if aX != 0 {
		e = aX
		goto i
	}
	g = 1524
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
L:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	goto c
K:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a0 {
		a1 = aa
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0 + 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = cr
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a2 {
		a3 = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2 + 1
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = cs
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a3
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a4 {
		a5 = ac
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4 + 1
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = ct
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a5
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a6 {
		a7 = ad
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a6 + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = cu
af:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = a7
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a8 {
		a9 = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a8 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = cv
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	if bc == 0 {
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd != 0 {
		goto ai
	}
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = m.G1
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, cx+82676, b+16)
	a = m.M
aj:
	j = 0
	k = e
	l = x
	n = f
	o = N
	goto b
ai:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[163])))
	i = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ba, cC)
	a = m.M
	if i == 0 {
		goto aj
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G21
	if cD != cE {
		goto ak
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if be <= 1073741823 {
		goto al
	}
	q = i
j:
	r = m.Env.PyNumber_Add(m, f, q)
	a = m.M
	if r != 0 {
		goto am
	}
	j = 0
	k = e
	l = x
	n = f
	o = q
	goto b
w:
	if 1073741823 < af {
		q = O
		goto j
	}
	bh = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		q = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = O
	goto j
ak:
	bg = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if bg == 0 {
		j = i
		k = e
		l = x
		n = f
		o = N
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	O = bg
	af = cF
	goto w
al:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	O = i
	af = bf
	goto w
am:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if bm == 0 {
		goto an
	}
	cH = m.G1
	cI = m.Env.Py_EnterRecursiveCall(m, cH+19531)
	a = m.M
	if cI == 0 {
		goto ao
	}
	j = r
	k = e
	l = x
	n = 0
	o = N
	goto b
k:
	j = r
	k = e
	l = x
	n = al
	o = 0
	goto b
z:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	cN = m.G5
	if ai == cN {
		goto ap
	}
	aj = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aj != 0 {
		goto aq
	}
	g = 1527
	goto a
an:
	ah = 0
	bo = m.Env.PyObject_Call(m, e, r, ah)
	a = m.M
	if bo == ah {
		al = ah
		goto k
	}
	ai = bo
	goto z
ao:
	ag = 0
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, e, r, ag)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bn != 0 {
		ai = bn
		goto z
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		al = ag
		goto k
	}
	cK = m.G1
	cL = m.G12
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+56327)
	a = m.M
	al = ag
	goto k
ap:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bv + 1
ar:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	cU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	cW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[164])))
	if t == 0 {
		bB = s
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bw + 1
at:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[165])))
	F = m.Env.PyObject_VectorcallMethod(m, cY, b+80, int32(-2147483645), t)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto C
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if F != 0 {
		goto au
	}
	bB = 0
as:
	am = bB
	an = 1529
	ao = 0
	goto h
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		bu = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = cO
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bu
	goto c
au:
	bC = Fn9534(m, l0, F, b+108)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto E
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if bC == 1 {
		goto aw
	}
	if bC == 0 {
		goto c
	}
	g = 1529
	goto a
aw:
	Fn9231(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
I:
	bN = 125401
	goto J
}
func Fn11198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bF, b, ar, B, as, Q, at, R, au, S, av, bG, bH, T, aw int32
	var U, ax, V, ay, C, bI, bJ, bK, bL, bM, az, aA, W, X, bN, Y int32
	var Z, q, r, bO, bP, bQ, bR, aB, bS, bT, s, l, bU, aa, n, bV int32
	var aC, ab, aD, ac, aE, bW, ad, e, f, aF, bX, bY, c, aG, aH, bZ int32
	var b0, aI, b1, aJ, b2, b3, o, b4, ae, aK, b5, aL, d, aM, aN, b6 int32
	var b7, b8, b9, ca, aO, aP, cb, v, cc, aQ, p, g, af, ag, cd, aR int32
	var ce, cf, cg, ch, ci, ah, cj, aS, ai, aT, ck, aU, aj, ak, aV, al int32
	var aW, cl, cm, am, an, cn, D, aX, E, aY, aZ, a0, ao, a1, a2, a3 int32
	var a4, co, cp, F, a5, a6, ap, a7, t, u, a8, G, a9, ba, bb, bc int32
	var bd, be, w, h, x, y, i, bf, H, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, cq, j, k, bq, br, I, bs, bt, J, bu, bv, K, bw int32
	var bx, z, L, cr, cs, ct, N, by, bz, O, bA, bB, P, bC, bD, bE int32
	var A int32
	var cu, cv int64
	_, _ = bK, ct
	aq = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ar = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == aq {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto y
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10892
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30796
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, C+124823, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bE = m.G1
	Fn11032(m, bE+10868, 42, bE+933)
	a = m.M
	A = 0
d:
	m.G0 = b + 96
	return A
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 10892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30796
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, L+124823, b+32)
	a = m.M
	goto b
N:
	z = r + 2
	goto a
O:
	z = r + 3
	goto a
P:
	z = l2 + X
	goto a
e:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aa = bU
Q:
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n == 0 {
		goto R
	}
	bV = m.G5
	if n != bV {
		goto S
	}
R:
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aC != 0 {
		aa = aC
		goto Q
	}
	ab = 0
	ad = ab
	e = ab
	f = ab
T:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aF + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	c = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	bZ = m.G1
	if c == 0 {
		goto V
	}
	b0 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[169])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aJ == 0 {
		goto W
	}
	b2 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	o = b2
X:
	b4 = m.G1
	ae = 50
	if o != 0 {
		goto Y
	}
	aK = 0
	w = c
	h = aK
	x = ae
	y = b4 + 933
	i = aK
f:
	bf = *(*int32)(unsafe.Add(a, uint32(l)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad
	if H == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	cq = m.G1
	Fn11032(m, cq+10868, x, y)
	a = m.M
	j = w
	k = 0
g:
	if j == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		A = k
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		A = k
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = k
	goto d
C:
	az = 3
	aA = l2 & az
	if aA == az {
		Z = l2
		goto Z
	}
	W = b + 80 + l2<<2
	X = 0
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if bN == 0 {
		goto P
	}
	Y = X + 1
	if aA^Y != 3 {
		W = W + 4
		X = Y
		goto aa
	}
	Z = l2 + Y
Z:
	if uint32(l2) < 3 {
		goto e
	}
	q = b + 80 + Z<<2
	r = Z
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if bO == 0 {
		z = r
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bP != 0 {
		goto ac
	}
	z = r + 1
	goto a
K:
	bL = m.G1
	bM = Fn11199(m, l3, as, b+64, b+80, l2, B, bL+10892)
	a = m.M
	if bM < 0 {
		goto b
	}
	goto C
y:
	if l2 != 3 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto e
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bG = m.G1
	bH = Fn11199(m, l3, as, b+64, b+80, l2, B, bG+10892)
	a = m.M
	if bH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto C
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto z
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto A
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bQ == 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bR == 0 {
		goto O
	}
	aB = r + 4
	if aB != 3 {
		q = q + 16
		r = aB
		goto ab
	}
	goto e
S:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ak:
	bW = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	ad = n
	e = ac
	f = bW
	goto T
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad
	if G == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if f == 0 {
		j = t
		k = u
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		j = t
		k = u
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		j = t
		k = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = t
	k = u
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
	t = a6
	u = ap
	goto t
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	co = m.G30
	cp = m.G31
	if a2 != 0 {
		goto al
	}
	F = co
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= a5 {
		t = c
		u = F
		goto t
	}
	a6 = c
	ap = F
	a7 = a5
	goto D
V:
	cb = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cc = m.G54
	aQ = 0
	if v != 0 {
		goto an
	}
	aj = 46
	ak = cb + 933
G:
	aV = 0
	w = aV
	h = aV
	x = aj
	y = ak
	i = aQ
	goto f
W:
	b3 = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	o = b3
	goto X
Y:
	b5 = m.G1
	aL = 0
	d = Fn11200(m, o, bS, aL)
	a = m.M
	if d == 0 {
		w = c
		h = o
		x = ae
		y = b5 + 933
		i = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	b6 = m.G31
	if d == b6 {
		goto I
	}
	b7 = m.G30
	if d == b7 {
		goto I
	}
	b8 = m.G5
	if d != b8 {
		goto ao
	}
I:
	b9 = m.G31
	a2 = base.B2i32(d == b9)
	goto E
ao:
	ca = m.G1
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aO <= aP {
		a2 = aP
		goto E
	}
	w = c
	h = aO
	x = ae
	y = ca + 933
	i = d
	goto f
h:
	a0 = 0
	ao = m.G30
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a1 {
		t = a0
		u = ao
		goto t
	}
	a6 = a0
	ap = ao
	a7 = a1
	goto D
J:
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aX
	if D == aX {
		goto h
	}
	E = D
	goto J
x:
	an = 0
	if am == an {
		w = an
		h = an
		x = af
		y = ag
		i = aQ
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)+88))
	D = cn
	goto w
i:
	cm = m.Env.PyErr_GivenExceptionMatches(m, p, g)
	a = m.M
	am = cm
	goto x
ap:
	al = p
aq:
	if al == 0 {
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(al)+128))
	if aW != g {
		al = aW
		goto aq
	}
	D = v
	goto w
an:
	p = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int32)(unsafe.Add(a, uint32(cc)))
	if p == g {
		*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
		E = v
		goto J
	}
	if c != 0 {
		goto as
	}
	af = 46
at:
	if c != 0 {
		goto au
	}
	ag = bZ + 933
av:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+84))
	if aR&67108864 == 0 {
		goto aw
	}
	ce = Fn11051(m, p, g)
	a = m.M
	am = ce
	goto x
as:
	af = 0
	goto at
au:
	ag = 0
	goto av
aw:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if -1 < cg {
		goto i
	}
	if -1 < aR {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if ch&1073741824 == 0 {
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if ci&64 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if ah == 0 {
		goto ap
	}
	cj = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if !(1 <= aS) {
		aj = 46
		ak = cj + 933
		goto G
	}
	ai = ah + 16
	aT = aS
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ck == g {
		D = v
		goto w
	}
	aU = aT + -1
	if aU != 0 {
		ai = ai + 4
		aT = aU
		goto ax
	}
	aj = af
	ak = ag
	goto G
ar:
	cl = m.G14
	am = base.B2i32(g == cl)
	goto x
al:
	F = cp
	goto am
}
func Fn12467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bE, c, bF, d, bG, ac, bH, bI, bJ, bK, ad, I, bL, ae, bM, bN int32
	var l, af, bO, J, bP, r, ag, ah, bQ, bR, bS, ai, g, bT, aj, bU int32
	var ak, bV, bW, o, al, am, an, ao, ap, aq, ar, bX, bY, x, bZ, b0 int32
	var s, K, as, at, au, b1, L, b2, t, av, aw, b3, b4, b5, ax, h int32
	var b6, ay, b7, az, b8, b9, i, aA, aB, ca, cb, N, O, aC, aD, aE int32
	var aF, u, p, aG, aH, aI, P, aJ, aK, aL, aM, cc, aN, cd, ce, y int32
	var cf, cg, v, Q, aO, aP, aQ, ch, R, ci, w, aR, aS, cj, ck, cl int32
	var aT, f, cm, aU, cn, aV, co, cp, j, z, aW, cq, aX, S, cr, aY int32
	var cs, ct, aZ, a0, a1, cu, a2, a3, T, cv, a4, cw, cx, a5, cy, a6 int32
	var U, cz, a7, cA, cB, e, a8, a9, ba, cC, cD, n, bb, V, bc, bd int32
	var be, cE, bf, W, cF, bg, cG, cH, bh, bi, bj, k, bk, cI, A, cJ int32
	var bl, cK, bm, cL, cM, q, cN, cO, B, bn, bo, bp, bq, br, bs, X int32
	var bt, cP, Y, bu, C, D, bv, bw, bx, E, Z, aa, by, bz, F, G int32
	var bA, bB, b, ab, cQ, bC, H, bD int32
	bE = m.G0
	c = bE - 16
	m.G0 = c
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bF != 0 {
		bD = 0
		goto A
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bG = m.G5
	if l2 == bG {
		goto B
	}
	ac = 84
	if l2 == 0 {
		b = ac
		goto a
	}
	bH = m.G1
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+79133)
	a = m.M
	b = ac
a:
	ab = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cQ == ab {
		H = ab
		goto b
	}
	bC = m.G1
	Fn12469(m)
	a = m.M
	Fn12351(m, bC+110382, b, bC+847)
	a = m.M
	H = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12362(m, l0)
	a = m.M
	bD = H
A:
	m.G0 = c + 16
	return bD
B:
	bK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[170])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ae == 0 {
		goto C
	}
	bM = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	l = bM
D:
	if l != 0 {
		goto E
	}
	b = 85
	goto a
C:
	bN = m.Env.PyObject_GetAttr(m, I, ad)
	a = m.M
	l = bN
	goto D
E:
	af = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[171])))
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[172])))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bO, J, bP)
	a = m.M
	if r == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		g = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	g = r
e:
	bT = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[173])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ak == 0 {
		goto G
	}
	bV = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	o = bV
H:
	if o == 0 {
		bx = g
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if l == o {
		goto I
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	x = 86
	bZ = m.G6
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s = Fn12350(m, b0, c+12, -2147483647)
	a = m.M
	if s == ar {
		b = x
		goto a
	}
	K = 0
	Fn12382(m, s, K, K, K)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		b = x
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		b = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = x
	goto a
j:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		b = G
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		b = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = G
	goto a
k:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if Z == 0 {
		b = aa
		goto a
	}
	F = Z
	G = aa
	goto j
f:
	E = l
	Z = bx
	aa = 85
	goto k
m:
	bx = 0
	goto f
F:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto J
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ah, bR)
	a = m.M
	if bS == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ai = Fn12354(m, J)
	a = m.M
	if ai == 0 {
		goto m
	}
	g = ai
	goto e
G:
	bW = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	o = bW
	goto H
I:
	au = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[171])))
	L = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[175])))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b1, L, b2)
	a = m.M
	if t == 0 {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		h = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
	h = t
n:
	b6 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[176])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if az == 0 {
		goto L
	}
	b8 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, h, ay)
	a = m.M
	i = b8
M:
	if i != 0 {
		goto N
	}
	F = h
	G = 87
	goto j
K:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto o
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aw, b4)
	a = m.M
	if b5 != 0 {
		goto O
	}
	b = 87
	goto a
o:
	ax = Fn12354(m, L)
	a = m.M
	if ax != 0 {
		h = ax
		goto n
	}
	b = 87
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
L:
	b9 = m.Env.PyObject_GetAttr(m, h, ay)
	a = m.M
	i = b9
	goto M
N:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = m.G43
	if ca == cb {
		goto P
	}
	u = i
	p = 0
	aG = c + 12
	aH = -2147483648
Q:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	P = Fn12350(m, u, aG, aH)
	a = m.M
	if p == aI {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if P != 0 {
		goto R
	}
	b = 87
	goto a
P:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
S:
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + 1
T:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	u = N
	p = O
	aG = c + 8
	aH = 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	cc = m.G5
	if P != cc {
		goto U
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	y = 89
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	v = Fn12350(m, cg, c+12, -2147483647)
	a = m.M
	if v == aN {
		b = y
		goto a
	}
	Q = 0
	Fn12382(m, v, Q, Q, Q)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		b = y
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = y
	goto a
U:
	aQ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[172])))
	ci = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ch, R, ci)
	a = m.M
	if w == 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		f = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	f = w
s:
	cm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[178])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aV == 0 {
		goto W
	}
	co = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, f, aU)
	a = m.M
	j = co
X:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto Y
	}
	if 1073741823 < z {
		goto t
	}
	aW = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[170])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aY == 0 {
		goto Z
	}
	cs = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, S, aX, j)
	a = m.M
	aZ = cs
aa:
	if 0 <= aZ {
		goto ab
	}
	C = j
	D = 90
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		b = D
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		b = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	b = D
	goto a
V:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto u
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aS, ck)
	a = m.M
	if cl != 0 {
		goto ad
	}
	b = 90
	goto a
u:
	aT = Fn12354(m, R)
	a = m.M
	if aT != 0 {
		f = aT
		goto s
	}
	b = 90
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
W:
	cp = m.Env.PyObject_GetAttr(m, f, aU)
	a = m.M
	j = cp
	goto X
Y:
	Y = 90
	if 1073741823 < z {
		b = Y
		goto a
	}
	bu = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		b = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = Y
	goto a
Z:
	ct = m.Env.PyObject_SetAttr(m, S, aX, j)
	a = m.M
	aZ = ct
	goto aa
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cu = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[179])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if a4 == 0 {
		goto ae
	}
	cw = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, T, a2, a3)
	a = m.M
	a5 = cw
af:
	if 0 <= a5 {
		goto ag
	}
	b = 91
	goto a
ae:
	cx = m.Env.PyObject_SetAttr(m, T, a2, a3)
	a = m.M
	a5 = cx
	goto af
ag:
	cy = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[179])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a7 == 0 {
		goto ah
	}
	cA = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, U, a6)
	a = m.M
	e = cA
ai:
	a8 = 92
	if e == 0 {
		b = a8
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
aj:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	n = m.Env.PyObject_VectorcallMethod(m, cD, c+8, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto d
	}
	V = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		bd = V
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc
ak:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if n == 0 {
		b = a8
		goto a
	}
	cE = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[181])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if bg == 0 {
		goto al
	}
	cG = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, W, bf, n)
	a = m.M
	bh = cG
am:
	if 0 <= bh {
		goto an
	}
	C = n
	D = 92
	goto ac
ah:
	cB = m.Env.PyObject_GetAttr(m, U, a6)
	a = m.M
	e = cB
	goto ai
al:
	cH = m.Env.PyObject_SetAttr(m, W, bf, n)
	a = m.M
	bh = cH
	goto am
an:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		A = k
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bk + 1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = cI
ao:
	cJ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[182])))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bm == 0 {
		goto ap
	}
	cL = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, A, bl)
	a = m.M
	q = cL
aq:
	if q != 0 {
		goto ar
	}
	E = k
	Z = 0
	aa = 93
	goto k
ap:
	cM = m.Env.PyObject_GetAttr(m, A, bl)
	a = m.M
	q = cM
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	B = m.Env.PyObject_VectorcallMethod(m, cO, c+8, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto y
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if B == 0 {
		b = 93
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bt {
		H = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bt + 1
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = cP
	goto b
}
func Fn12906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bz, b, bA, E, F, U, G, bB, bC, o, w, bD, bE, bF, x int32
	var V, c, bG, W, bH, X, bI, y, bJ, bK, bL, Y, Z, bM, f, aa int32
	var bN, bO, bP, bQ, ab, ac, ad, ae, bR, af, bS, ag, bT, bU, g, bV int32
	var bW, bX, bY, ah, ai, aj, ak, bZ, al, b0, am, b1, b2, b3, b4, an int32
	var b5, ao, b6, ap, b7, b8, d, aq, ar, b9, as, ca, at, cb, cc, j int32
	var cd, au, ce, av, cf, cg, r, ch, ci, z, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, cj, aG, ck, aH, cl, cm, h, aI, aJ, aK, cn, co int32
	var i, aL, H, aM, aN, aO, cp, cq, cr, cs, aP, aQ, I, aR, aS, aT int32
	var aU, ct, J, cu, t, aV, aW, cv, cw, cx, aX, k, cy, aY, cz, aZ int32
	var cA, cB, l, a0, a1, cC, cD, K, L, a2, a3, a4, a5, s, u, a6 int32
	var a7, cE, cF, a8, A, a9, ba, bb, bc, bd, be, bf, bg, bh, N, O int32
	var P, bi, bj, Q, R, S, bk, p, q, bl, bm, bn, B, C, bo, bp int32
	var bq, br, e, bs, bt, bu, bv, n, D, bw, bx, by, v int32
	var cG int64
	_, _ = bF, bL
	T = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	bA = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	if l3 == T {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 65451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125401
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, y+124823, b)
	a = m.M
b:
	by = m.G1
	Fn12702(m, by+65360, 574, by+903)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
l:
	aa = 575
	if f == 0 {
		e = aa
		goto a
	}
	bN = m.G31
	if f == bN {
		goto m
	}
	bO = m.G30
	if f == bO {
		goto m
	}
	bP = m.G5
	if f != bP {
		goto J
	}
m:
	bQ = m.G31
	ac = base.B2i32(f == bQ)
K:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if ac != 0 {
		goto o
	}
	bR = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[186])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ag == 0 {
		goto L
	}
	bT = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	g = bT
M:
	if g == 0 {
		e = aa
		goto a
	}
	bV = m.G31
	if g == bV {
		goto p
	}
	bW = m.G30
	if g == bW {
		goto p
	}
	bX = m.G5
	if g != bX {
		goto N
	}
p:
	bY = m.G31
	ai = base.B2i32(g == bY)
O:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if ai == 0 {
		goto o
	}
	bZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[186])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if am == 0 {
		goto P
	}
	b1 = m.G30
	b2 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, b1)
	a = m.M
	an = b2
Q:
	if 0 <= an {
		goto R
	}
	e = 577
a:
	bs = m.G1
	Fn12702(m, bs+65360, e, bs+903)
	a = m.M
	n = 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = n
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		v = n
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = n
	goto c
S:
	bM = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	f = bM
	goto l
T:
	if o == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
f:
	bG = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[185])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if X == 0 {
		goto S
	}
	bI = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	f = bI
	goto l
j:
	if l2 != 1 {
		goto I
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto f
k:
	G = 0
	bB = m.G1
	bC = Fn12822(m, l3, l1+l2<<2, b+64, G, b+60, l2, E, bB+65451, G)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bC < G {
		goto T
	}
	if l2 != 0 {
		c = o
		goto f
	}
	if o != 0 {
		c = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 65451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125401
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+124823, b+32)
	a = m.M
	goto b
H:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto k
o:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		n = bt
		goto d
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	n = bv
	goto d
r:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	e = br
	goto a
s:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		e = C
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		e = C
		goto a
	}
	bq = B
	br = C
	goto r
t:
	B = bn
	C = 575
	goto s
J:
	ab = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ab < 0 {
		bn = f
		goto t
	}
	ac = ab
	goto K
L:
	bU = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	g = bU
	goto M
N:
	ah = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ah < 0 {
		bn = g
		goto t
	}
	ai = ah
	goto O
P:
	b3 = m.G30
	b4 = m.Env.PyObject_SetAttr(m, c, al, b3)
	a = m.M
	an = b4
	goto Q
R:
	b5 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[187])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ap == 0 {
		goto W
	}
	b7 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	d = b7
X:
	aq = 578
	if d == 0 {
		e = aq
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
Y:
	b9 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[188])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if at == 0 {
		goto Z
	}
	cb = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	j = cb
aa:
	if j == 0 {
		goto u
	}
	cd = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[189])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if av == 0 {
		goto ab
	}
	cf = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	r = cf
ac:
	if r == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	z = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483645), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if z == 0 {
		e = aq
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	cj = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[187])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aH == 0 {
		goto ad
	}
	cl = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	h = cl
ae:
	aI = 579
	if h == 0 {
		e = aI
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ + 1
af:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483647), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto g
	}
	H = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		aN = H
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM
ag:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		e = aI
		goto a
	}
	cp = m.G31
	if i == cp {
		goto A
	}
	cq = m.G30
	if i == cq {
		goto A
	}
	cr = m.G5
	if i != cr {
		goto ah
	}
A:
	cs = m.G31
	aR = base.B2i32(i == cs)
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if aR == 0 {
		goto e
	}
	aU = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[192])))
	J = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[193])))
	cu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, ct, J, cu)
	a = m.M
	if t == 0 {
		goto aj
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		k = t
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aV + 1
	k = t
C:
	cy = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[194])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aZ == 0 {
		goto ak
	}
	cA = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, k, aY)
	a = m.M
	l = cA
al:
	if l != 0 {
		goto am
	}
	N = k
	O = 0
	P = 580
an:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		p = O
		q = P
		goto h
	}
	bj = bi
	Q = N
	R = O
	S = P
ao:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		p = R
		q = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	p = R
	q = S
h:
	if p == 0 {
		e = q
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		e = q
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		e = q
		goto a
	}
	bq = p
	br = q
	goto r
W:
	b8 = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	d = b8
	goto X
Z:
	cc = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	j = cc
	goto aa
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		p = j
		q = 578
		goto h
	}
	I = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		bj = I
		Q = d
		R = j
		S = 578
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = d
	O = j
	P = 578
	goto an
ab:
	cg = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	r = cg
	goto ac
ad:
	cm = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	h = cm
	goto ae
ah:
	aP = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aP {
		aR = aP
		goto ai
	}
	B = i
	C = 579
	goto s
e:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		n = bf
		goto d
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	n = bh
	goto d
aj:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto D
	}
	cv = m.G11
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aW, cw)
	a = m.M
	if cx != 0 {
		goto ap
	}
	e = 580
	goto a
D:
	aX = Fn12705(m, J)
	a = m.M
	if aX != 0 {
		k = aX
		goto C
	}
	e = 580
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ak:
	cB = m.Env.PyObject_GetAttr(m, k, aY)
	a = m.M
	l = cB
	goto al
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cD = m.G43
	if cC == cD {
		goto aq
	}
	s = 0
	u = l
	a6 = b + 68
	a7 = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	a8 = 0
	A = Fn12691(m, u, a6, a7, a8)
	a = m.M
	if s == a8 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if A != 0 {
		goto as
	}
	e = 580
	goto a
aq:
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	s = L
	u = K
	a6 = b + 64
	a7 = 3
	goto ar
as:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
}
func Fn13793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bO, b, ah, w, R, S, ai, T, bP, bQ, aj, x, ak, U, al int32
	var y, am, V, bR, z, bS, bT, bU, A, an, ao, W, ap, B, aq, C int32
	var ar, c, g, bV, as, h, bW, at, bX, D, bY, bZ, b0, E, au, av int32
	var F, aw, ax, ay, b1, d, az, b2, b3, b4, b5, aA, aB, aC, aD, aE int32
	var aF, aG, b6, aH, b7, aI, b8, b9, ca, cb, aJ, l, cc, X, n, cd int32
	var aK, Y, aL, Z, aM, ce, o, f, e, aN, cf, aO, cg, aP, ch, ci int32
	var r, cj, ck, s, t, aQ, aR, aa, ab, aS, aT, i, p, G, H, aU int32
	var I, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, u, q, cl, bb, cm, cn, co, cp, cq, ac, bc, ad, bd, cr, be int32
	var ae, bf, cs, ct, af, cu, J, bg, K, bh, bi, bj, L, bk, bl, bm int32
	var bn, bo, bp, bq, N, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, j, bE, bF, bG, bH, k, O, bI, bJ, P, bK, bL, Q, bM int32
	var bN, v int32
	var cv, cw int64
	_, _ = bU, b0
	ag = 0
	bO = m.G0
	b = bO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ag {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto i
	}
	if R == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 67422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125401
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, D+124823, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	ay = m.G1
	Fn13705(m, ay+67386, 160, ay+2899)
	a = m.M
	v = 0
d:
	m.G0 = b + 96
	return v
z:
	az = 164
	if d == 0 {
		j = az
		goto a
	}
	b2 = m.G31
	if d == b2 {
		goto A
	}
	b3 = m.G30
	if d == b3 {
		goto A
	}
	b4 = m.G5
	if d != b4 {
		goto L
	}
A:
	b5 = m.G31
	aB = base.B2i32(d == b5)
M:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if aB != 0 {
		goto N
	}
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		k = aE
		goto e
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	k = aG
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		v = k
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		v = k
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	v = k
	goto d
O:
	b1 = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	d = b1
	goto z
n:
	bV = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[198])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if at == 0 {
		goto O
	}
	bX = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	d = bX
	goto z
x:
	if l2 != 1 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	B = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	c = C
	g = B
	goto n
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
y:
	T = 0
	bP = m.G1
	bQ = Fn13751(m, l3, l1+l2<<2, b+64, T, b+80, l2, R, bP+67422, T)
	a = m.M
	if bQ < T {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj != 0 {
		U = aj
		goto S
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	U = x
S:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al != 0 {
		V = al
		goto U
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	V = y
U:
	if l2 != 0 {
		c = V
		g = U
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bR != 0 {
		c = V
		g = U
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125401
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, z+124823, b+32)
	a = m.M
	goto i
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto y
b:
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		k = bF
		goto e
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	k = bH
	goto e
C:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
a:
	bE = m.G1
	Fn13705(m, bE+67386, j, bE+2899)
	a = m.M
	k = 0
	goto e
D:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	j = bD
	goto a
X:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		j = az
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	bB = 164
	if bA != 0 {
		j = bB
		goto a
	}
	bC = d
	bD = bB
	goto D
L:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aA < 0 {
		goto X
	}
	aB = aA
	goto M
N:
	b6 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[198])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+76))
	if aI == 0 {
		goto Y
	}
	b8 = m.G30
	b9 = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, h, aH, b8)
	a = m.M
	aJ = b9
Z:
	if 0 <= aJ {
		goto aa
	}
	j = 166
	goto a
Y:
	ca = m.G30
	cb = m.Env.PyObject_SetAttr(m, h, aH, ca)
	a = m.M
	aJ = cb
	goto Z
aa:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l)+92))
	X = cc
ab:
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	if n == 0 {
		goto ac
	}
	cd = m.G5
	if n != cd {
		goto ad
	}
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aK != 0 {
		X = aK
		goto ab
	}
	Y = 0
	o = Y
	f = Y
	e = Y
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
af:
	cf = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[199])))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aP == 0 {
		goto ag
	}
	ch = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	r = ch
ah:
	if r == 0 {
		goto ai
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G43
	if cj == ck {
		goto aj
	}
	i = 0
	p = c
	G = b + 68
	H = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aU = 0
	I = Fn13702(m, p, G, H, aU)
	a = m.M
	if i == aU {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if I == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if e == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if f == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto b
	}
	goto C
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
al:
	ce = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	f = ce
	e = Z
	goto ae
ag:
	ci = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	r = ci
	goto ah
f:
	u = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if u == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if q != g {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	K = u
an:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = o
	if L == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if f == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp == 0 {
		goto C
	}
	goto b
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aj:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aR + 1
ap:
	aa = 2
	ab = b + 64
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		i = t
		p = s
		G = ab
		H = aa
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		i = t
		p = s
		G = ab
		H = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = t
	p = s
	G = ab
	H = aa
	goto o
g:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = o
	if N == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bv = 168
	if f == 0 {
		j = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		j = bv
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	by = 168
	if bx == 0 {
		bC = f
		bD = by
		goto D
	}
	j = by
	goto a
am:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if bb&67108864 == 0 {
		goto aq
	}
	cm = Fn13761(m, q, g)
	a = m.M
	af = cm
H:
	if af == 0 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+88))
	J = cu
I:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bg
	if J == bg {
		goto s
	}
	K = J
	goto an
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < bb {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cq&64 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ac == 0 {
		goto ar
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bc < 1 {
		goto g
	}
	ad = ac + 16
	bd = bc
as:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cr == g {
		J = u
		goto I
	}
	be = bd + -1
	if be == 0 {
		goto g
	}
	ad = ad + 4
	bd = be
	goto as
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, q, g)
	a = m.M
	af = ct
	goto H
ar:
	ae = q
at:
	if ae == 0 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if bf != g {
		ae = bf
		goto at
	}
	J = u
	goto I
au:
	cs = m.G14
	af = base.B2i32(g == cs)
	goto H
}
